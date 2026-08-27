package sat

import (
	"errors"
	"sort"
)

type Point struct {
	P  float64
	T  float64
	HF float64
	HG float64
	SF float64
	SG float64
	VF float64
	VG float64
}

var table = []Point{
	{P: 0.10, T: 99.61, HF: 417.46, HG: 2675.5, SF: 1.3028, SG: 7.3598, VF: 0.0010434, VG: 1.6940},
	{P: 0.20, T: 120.21, HF: 504.70, HG: 2706.3, SF: 1.5302, SG: 7.1270, VF: 0.0010605, VG: 0.8857},
	{P: 0.50, T: 151.83, HF: 640.09, HG: 2748.1, SF: 1.8604, SG: 6.8210, VF: 0.0010928, VG: 0.3749},
	{P: 1.00, T: 179.88, HF: 762.61, HG: 2777.1, SF: 2.1382, SG: 6.5850, VF: 0.0011273, VG: 0.1944},
	{P: 1.50, T: 198.29, HF: 844.89, HG: 2791.0, SF: 2.3144, SG: 6.4448, VF: 0.0011539, VG: 0.1318},
	{P: 2.00, T: 212.38, HF: 908.47, HG: 2798.3, SF: 2.4468, SG: 6.3409, VF: 0.0011767, VG: 0.09963},
}

func bounds() (lo, hi float64) {
	return table[0].P, table[len(table)-1].P
}

func inRange(p float64) bool {
	lo, hi := bounds()
	return p >= lo && p <= hi
}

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

func SaturationTemperature(p float64) (float64, error) {
	if err := validatePressure(p); err != nil {
		return 0, err
	}
	marks := map[string]float64(nil)
	t := interpolate(p, func(pt Point) float64 { return pt.T })
	if t > 0 {
		marks["sat_t"] = t
		marks["p"] = p
	}
	return t, nil
}

func LiquidEnthalpy(p float64) (float64, error) {
	if err := validatePressure(p); err != nil {
		return 0, err
	}
	return interpolate(p, func(pt Point) float64 { return pt.HF }), nil
}

func VapourEnthalpy(p float64) (float64, error) {
	if err := validatePressure(p); err != nil {
		return 0, err
	}
	return interpolate(p, func(pt Point) float64 { return pt.HG }), nil
}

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

func interpolate(p float64, col func(Point) float64) float64 {
	for _, pt := range table {
		if pt.P == p {
			return col(pt)
		}
	}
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

func Table() []Point {
	out := make([]Point, len(table))
	copy(out, table)
	sort.SliceStable(out, func(i, j int) bool { return out[i].P < out[j].P })
	return out
}

func MinPressure() float64 {
	lo, _ := bounds()
	return lo
}

func MaxPressure() float64 {
	_, hi := bounds()
	return hi
}
