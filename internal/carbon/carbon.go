// Package carbon converts measured energy into estimated emissions.
//
// Emissions (gCO2e) = sum over intervals of energy (kWh) x carbon intensity (gCO2e/kWh).
// The result is an estimate based on the supplied intensity (average or marginal);
// it is not avoided emissions.
package carbon

import (
	"errors"
	"fmt"
)

// JoulesPerKWh is the number of joules in one kilowatt-hour.
const JoulesPerKWh = 3_600_000.0

// Interval is energy used during one time window and the grid carbon intensity for that window.
type Interval struct {
	EnergyKWh        float64
	IntensityGPerKWh float64
}

// ErrNegative is returned when an interval carries a negative energy or intensity value.
var ErrNegative = errors.New("carbon: negative value")

// JoulesToKWh converts joules to kilowatt-hours.
func JoulesToKWh(joules float64) float64 {
	return joules / JoulesPerKWh
}

// Emissions returns the total estimated emissions in gCO2e for the given intervals.
func Emissions(intervals []Interval) (float64, error) {
	var total float64
	for i, iv := range intervals {
		if iv.EnergyKWh < 0 || iv.IntensityGPerKWh < 0 {
			return 0, fmt.Errorf("interval %d: %w", i, ErrNegative)
		}
		total += iv.EnergyKWh * iv.IntensityGPerKWh
	}
	return total, nil
}
