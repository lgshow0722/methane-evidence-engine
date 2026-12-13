// Package energy aggregates Kepler energy metrics from Prometheus.
package energy

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"sort"

	"carbon-aware-kubernetes/internal/carbon"
	"carbon-aware-kubernetes/internal/prom"
)

// Querier runs a PromQL instant query.
type Querier interface {
	Query(ctx context.Context, promql string) ([]prom.Sample, error)
}

// NamespaceEnergy is the CPU energy a namespace used over a window.
type NamespaceEnergy struct {
	Namespace string  `json:"namespace"`
	Joules    float64 `json:"joules"`
	KWh       float64 `json:"kwh"`
}

// ErrInvalidWindow is returned when the window is not a supported duration.
var ErrInvalidWindow = errors.New("energy: invalid window")

// windowPattern accepts a single-unit Prometheus duration such as 15m or 1h.
// Validating here keeps user input from being spliced into PromQL unchecked.
var windowPattern = regexp.MustCompile(`^[1-9][0-9]{0,4}[smhd]$`)

// ByNamespace returns CPU energy per namespace over window, largest first.
// It sums kepler_pod_cpu_joules_total across all zones and states (active and idle share).
func ByNamespace(ctx context.Context, q Querier, window string) ([]NamespaceEnergy, error) {
	if !windowPattern.MatchString(window) {
		return nil, fmt.Errorf("%w %q", ErrInvalidWindow, window)
	}
	promql := fmt.Sprintf(`sum by (pod_namespace) (increase(kepler_pod_cpu_joules_total[%s]))`, window)
	samples, err := q.Query(ctx, promql)
	if err != nil {
		return nil, err
	}
	out := make([]NamespaceEnergy, 0, len(samples))
	for _, s := range samples {
		out = append(out, NamespaceEnergy{
			Namespace: s.Labels["pod_namespace"],
			Joules:    s.Value,
			KWh:       carbon.JoulesToKWh(s.Value),
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Joules > out[j].Joules })
	return out, nil
}
