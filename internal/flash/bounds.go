package flash

import (
	"geo-flash/internal/sat"
)

// Bounds documents the admissible region of the flash model in terms of the
// wellhead enthalpy at a given separator pressure. It is used by callers that
// want to reject or clamp inputs before running Evaluate, and by tests that
// assert the out-of-range behaviour.

// EnthalpyBounds returns the [hMin, hMax] wellhead enthalpy that keeps the
// quality inside [0,1] at separator pressure p.
//
//	hMin = h_f(P)   (x = 0)
//	hMax = h_g(P)   (x = 1)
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

// IsInRange reports whether the wellhead enthalpy hWell yields a quality in
// [0,1] at pressure p.
func IsInRange(hWell, p float64) (bool, error) {
	lo, hi, err := EnthalpyBounds(p)
	if err != nil {
		return false, err
	}
	return hWell >= lo && hWell <= hi, nil
}

// ClampEnthalpy pins hWell into the admissible [h_f, h_g] band at pressure p
// and reports whether any clamping was applied.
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

// PressureOK reports whether p is resolvable by the saturation table.
func PressureOK(p float64) bool {
	return sat.IsCovered(p)
}

// Admissible reports whether the (hWell, p) pair can be evaluated without an
// out-of-range quality error in ModeError.
func Admissible(hWell, p float64) (bool, error) {
	if !PressureOK(p) {
		return false, ErrBadPressure
	}
	return IsInRange(hWell, p)
}
