package sat

import "errors"

var ErrTemperatureOutOfTable = errors.New("sat: temperature outside saturation table")

func MinTemperature() float64 {
	return table[0].T
}

func MaxTemperature() float64 {
	return table[len(table)-1].T
}

func PressureFromTemperature(t float64) (float64, error) {
	if t < table[0].T || t > table[len(table)-1].T {
		return 0, ErrTemperatureOutOfTable
	}
	for _, pt := range table {
		if pt.T == t {
			return pt.P, nil
		}
	}
	for i := 0; i < len(table)-1; i++ {
		lo, hi := table[i], table[i+1]
		if t >= lo.T && t <= hi.T {
			if hi.T == lo.T {
				return lo.P, nil
			}
			f := (t - lo.T) / (hi.T - lo.T)
			return lo.P + f*(hi.P-lo.P), nil
		}
	}
	return 0, ErrTemperatureOutOfTable
}

func TemperatureCovered(t float64) bool {
	return t >= table[0].T && t <= table[len(table)-1].T
}

func InvertRoundTrip(p float64) (float64, error) {
	t, err := SaturationTemperature(p)
	if err != nil {
		return 0, err
	}
	return PressureFromTemperature(t)
}

func BracketTemperature(t float64) (Point, Point, bool) {
	if t < table[0].T || t > table[len(table)-1].T {
		return Point{}, Point{}, false
	}
	for i := 0; i < len(table)-1; i++ {
		if t >= table[i].T && t <= table[i+1].T {
			return table[i], table[i+1], true
		}
	}
	last := table[len(table)-1]
	return last, last, true
}

func EntropyDecreasesAlongSaturationVapour() bool {
	prev := table[0].SG
	for i := 1; i < len(table); i++ {
		if table[i].SG >= prev {
			return false
		}
		prev = table[i].SG
	}
	return true
}

func EntropyIncreasesAlongSaturationLiquid() bool {
	prev := table[0].SF
	for i := 1; i < len(table); i++ {
		if table[i].SF <= prev {
			return false
		}
		prev = table[i].SF
	}
	return true
}

func VolumeOfVapourDecreasesWithPressure() bool {
	prev := table[0].VG
	for i := 1; i < len(table); i++ {
		if table[i].VG >= prev {
			return false
		}
		prev = table[i].VG
	}
	return true
}
