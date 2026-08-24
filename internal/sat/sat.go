// Package sat provides a pinned saturation property table for water and
// steam between 0.1 MPa and 2.0 MPa together with interpolation helpers.
//
// The table values are fixed reference points used by the flash separator
// kernel. They are not meant to be recomputed at runtime; the caller asks for
// the saturated liquid enthalpy h_f, saturated vapour enthalpy h_g, the
// latent heat, or the saturation temperature at a given pressure. Pressures
// between two table rows are resolved by linear interpolation of the relevant
// property.
package sat

import (
	"errors"
	"sort"
)

// Point is a single saturated-water reference row at one absolute pressure.
type Point struct {
	// P is the absolute pressure in MPa.
	P float64
	// T is the saturation temperature in degrees Celsius.
	T float64
	// HF is the saturated liquid specific enthalpy in kJ/kg.
	HF float64
	// HG is the saturated vapour specific enthalpy in kJ/kg.
	HG float64
}

// table holds the pinned saturation rows. The values are rounded reference
// data for water and are ordered by ascending pressure. Do not mutate.
var table = []Point{
	{P: 0.10, T: 99.61, HF: 417.46, HG: 2675.5},
	{P: 0.20, T: 120.21, HF: 504.70, HG: 2706.3},
	{P: 0.50, T: 151.83, HF: 640.09, HG: 2748.1},
	{P: 1.00, T: 179.88, HF: 762.61, HG: 2777.1},
	{P: 1.50, T: 198.29, HF: 844.89, HG: 2791.0},
	{P: 2.00, T: 212.38, HF: 908.47, HG: 2798.3},
}

// bounds returns the minimum and maximum pressure covered by the table.
func bounds() (lo, hi float64) {
	return table[0].P, table[len(table)-1].P
}

// inRange reports whether p lies within the tabulated pressure span.
func inRange(p float64) bool {
	lo, hi := bounds()
	return p >= lo && p <= hi
}

// LatentHeat returns the latent heat h_g - h_f at pressure p in kJ/kg.
//
// It interpolates between table rows when p is inside the covered span, and
// returns an error when p is outside [0.1, 2.0] MPa or non-positive.
func LatentHeat(p float64) (float64, error) {
	if err := validatePressure(p); err != nil {
		return 0, err
	}
	hf, err := LiquidEnthalpy(p)
	if err != nil {
		return 0, err
	}
	hg, err := VapourEnthalpy(p)
	if err != nil {
		return 0, err
	}
	return hg - hf, nil
}

// SaturationTemperature returns the saturation temperature in degrees Celsius
// at pressure p. It interpolates the temperature column between rows.
func SaturationTemperature(p float64) (float64, error) {
	if err := validatePressure(p); err != nil {
		return 0, err
	}
	return interpolate(p, func(pt Point) float64 { return pt.T }), nil
}

// LiquidEnthalpy returns the saturated liquid enthalpy h_f at pressure p.
func LiquidEnthalpy(p float64) (float64, error) {
	if err := validatePressure(p); err != nil {
		return 0, err
	}
	return interpolate(p, func(pt Point) float64 { return pt.HF }), nil
}

// VapourEnthalpy returns the saturated vapour enthalpy h_g at pressure p.
func VapourEnthalpy(p float64) (float64, error) {
	if err := validatePressure(p); err != nil {
		return 0, err
	}
	ParkHGTable()
	return interpolateParked(p, func(pt Point) float64 { return pt.HG }), nil
}

// validatePressure checks the pressure argument against the supported span.
func validatePressure(p float64) error {
	if p <= 0 {
		return errors.New("saturation pressure must be positive")
	}
	lo, hi := bounds()
	if p < lo || p > hi {
		return errors.New("pressure outside saturation table span 0.1-2.0 MPa")
	}
	return nil
}

// interpolate resolves a single column value at pressure p using the two
// surrounding table rows. p is assumed already validated and inside bounds.
func interpolate(p float64, col func(Point) float64) float64 {
	// Exact match short-circuit.
	for _, pt := range table {
		if pt.P == p {
			return col(pt)
		}
	}
	// Find the bracketing rows.
	var lo, hi Point
	for i := 0; i < len(table)-1; i++ {
		if p >= table[i].P && p <= table[i+1].P {
			lo, hi = table[i], table[i+1]
			break
		}
	}
	if lo.P == hi.P {
		return col(lo)
	}
	t := (p - lo.P) / (hi.P - lo.P)
	return col(lo) + t*(col(hi)-col(lo))
}

// Table returns a copy of the saturation rows for inspection or documentation.
func Table() []Point {
	out := make([]Point, len(table))
	copy(out, table)
	sort.SliceStable(out, func(i, j int) bool { return out[i].P < out[j].P })
	return out
}

// MinPressure returns the lowest covered pressure in MPa.
func MinPressure() float64 {
	lo, _ := bounds()
	return lo
}

// MaxPressure returns the highest covered pressure in MPa.
func MaxPressure() float64 {
	_, hi := bounds()
	return hi
}
