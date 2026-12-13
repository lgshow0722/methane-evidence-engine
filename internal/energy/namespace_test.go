package energy

import (
	"context"
	"errors"
	"testing"

	"carbon-aware-kubernetes/internal/prom"
)

type fakeQuerier struct {
	gotQuery string
	samples  []prom.Sample
}

func (f *fakeQuerier) Query(_ context.Context, promql string) ([]prom.Sample, error) {
	f.gotQuery = promql
	return f.samples, nil
}

func TestByNamespace(t *testing.T) {
	q := &fakeQuerier{samples: []prom.Sample{
		{Labels: map[string]string{"pod_namespace": "small"}, Value: 3_600},
		{Labels: map[string]string{"pod_namespace": "big"}, Value: 7_200_000},
	}}

	got, err := ByNamespace(context.Background(), q, "1h")
	if err != nil {
		t.Fatal(err)
	}
	want := `sum by (pod_namespace) (increase(kepler_pod_cpu_joules_total[1h]))`
	if q.gotQuery != want {
		t.Errorf("query = %q, want %q", q.gotQuery, want)
	}
	if len(got) != 2 || got[0].Namespace != "big" || got[0].KWh != 2 || got[1].Namespace != "small" {
		t.Fatalf("unexpected result: %+v", got)
	}
}

func TestByNamespaceRejectsBadWindow(t *testing.T) {
	for _, w := range []string{"", "0h", "1h]) or vector(1", "1w", "-5m"} {
		q := &fakeQuerier{}
		if _, err := ByNamespace(context.Background(), q, w); !errors.Is(err, ErrInvalidWindow) {
			t.Errorf("window %q: err = %v, want ErrInvalidWindow", w, err)
		}
		if q.gotQuery != "" {
			t.Errorf("window %q: query must not run", w)
		}
	}
}
