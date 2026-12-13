package carbon

import (
	"errors"
	"math"
	"testing"
)

func TestJoulesToKWh(t *testing.T) {
	if got := JoulesToKWh(3_600_000); got != 1 {
		t.Fatalf("JoulesToKWh(3.6MJ) = %v, want 1", got)
	}
}

func TestEmissions(t *testing.T) {
	tests := []struct {
		name      string
		intervals []Interval
		want      float64
		wantErr   error
	}{
		{name: "empty", intervals: nil, want: 0},
		{
			name: "sums per-interval products",
			intervals: []Interval{
				{EnergyKWh: 0.5, IntensityGPerKWh: 400},
				{EnergyKWh: 0.25, IntensityGPerKWh: 100},
			},
			want: 225,
		},
		{
			name:      "rejects negative energy",
			intervals: []Interval{{EnergyKWh: -1, IntensityGPerKWh: 100}},
			wantErr:   ErrNegative,
		},
		{
			name:      "rejects negative intensity",
			intervals: []Interval{{EnergyKWh: 1, IntensityGPerKWh: -1}},
			wantErr:   ErrNegative,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Emissions(tt.intervals)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
			if math.Abs(got-tt.want) > 1e-9 {
				t.Fatalf("Emissions = %v, want %v", got, tt.want)
			}
		})
	}
}
