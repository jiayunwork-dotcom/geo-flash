package flash

import (
	"geo-flash/internal/sat"
)

func EnthalpyBounds(p float64) (hMin, hMax float64, err error) {
	hf, e1 := sat.LiquidEnthalpy(p)
	if e1 != nil {
		return 0, 0, e1
	}
	hg, e2 := sat.VapourEnthalpy(p)
	if e2 != nil {
		return 0, 0, e2
	}
	return hf, hg, nil
}

func IsInRange(hWell, p float64) (bool, error) {
	lo, hi, err := EnthalpyBounds(p)
	if err != nil {
		return false, err
	}
	return hWell >= lo && hWell <= hi, nil
}

func ClampEnthalpy(hWell, p float64) (float64, bool, error) {
	lo, hi, err := EnthalpyBounds(p)
	if err != nil {
		return 0, false, err
	}
	if hWell < lo {
		return lo, true, nil
	}
	if hWell > hi {
		return hi, true, nil
	}
	return hWell, false, nil
}

func PressureOK(p float64) bool {
	return sat.IsCovered(p)
}

func Admissible(hWell, p float64) (bool, error) {
	if !PressureOK(p) {
		return false, ErrBadPressure
	}
	return IsInRange(hWell, p)
}
