package flash

import "geo-flash/internal/sat"

// CrossRule documents and enforces the three invariants required of the flash
// separator kernel. They are intended to be checked by tests and by callers
// that want a guard before running a full Evaluate.
//
//  1. If the wellhead enthalpy equals the saturated liquid enthalpy at the
//     separator pressure (h_w == h_f(P)), the quality must be zero: nothing
//     flashes because the stream is already saturated liquid.
//  2. Raising only the wellhead enthalpy (same separator pressure) must raise
//     the quality.
//  3. Raising only the separator pressure (same wellhead enthalpy) must lower
//     the quality, because h_f rises and the latent heat changes.
//
// These rules are consequences of the enthalpy balance; the functions below
// are thin, allocation-free checks over the saturation table.

// IsSaturatedLiquidInlet reports whether h_w is (numerically) equal to h_f(P),
// i.e. the inlet is saturated liquid at the separator pressure so x == 0.
func IsSaturatedLiquidInlet(hWell, p float64) (bool, error) {
	hf, err := sat.LiquidEnthalpy(p)
	if err != nil {
		return false, err
	}
	return hWell == hf, nil
}

// QualityTrendWithEnthalpy compares quality at h_w and at a higher enthalpy,
// holding pressure fixed. It returns true when the higher enthalpy yields a
// higher (or equal, within tolerance) quality.
func QualityTrendWithEnthalpy(hWell, p, delta float64, m Mode) (bool, error) {
	if delta <= 0 {
		return false, ErrQualityOutOfRange
	}
	x0, err := Quality(hWell, p, m)
	if err != nil {
		return false, err
	}
	x1, err := Quality(hWell+delta, p, m)
	if err != nil {
		// If raising the enthalpy pushes x above 1 we still count it as
		// "quality does not go down" only when the lower point is valid.
		if err == ErrQualityOutOfRange {
			return true, nil
		}
		return false, err
	}
	return x1 >= x0, nil
}

// QualityTrendWithPressure compares quality at p and at a higher pressure,
// holding the wellhead enthalpy fixed. It returns true when the higher
// pressure yields a lower (or equal, within tolerance) quality.
func QualityTrendWithPressure(hWell, p, delta float64, m Mode) (bool, error) {
	if delta <= 0 {
		return false, ErrQualityOutOfRange
	}
	x0, err := Quality(hWell, p, m)
	if err != nil {
		return false, err
	}
	x1, err := Quality(hWell, p+delta, m)
	if err != nil {
		if err == ErrQualityOutOfRange {
			// Higher pressure cannot make x go above 1 from a valid lower
			// point; an out-of-range here means x dropped below 0, which is
			// the expected downward trend at the saturated-liquid boundary.
			return true, nil
		}
		return false, err
	}
	return x1 <= x0, nil
}

// MonotonicInEnthalpy verifies that quality is non-decreasing across a small
// sweep of wellhead enthalpies for a fixed separator pressure. It returns the
// first enthalpy where the trend breaks (or the last tested enthalpy).
func MonotonicInEnthalpy(hStart, hEnd, p, step float64, m Mode) (float64, bool) {
	if step <= 0 || hEnd <= hStart {
		return hStart, false
	}
	prev, err := Quality(hStart, p, m)
	if err != nil {
		return hStart, false
	}
	h := hStart
	for hCur := hStart + step; hCur <= hEnd+1e-9; hCur += step {
		cur, e2 := Quality(hCur, p, m)
		if e2 != nil {
			// Reaching the upper clamp is still monotonic-to-the-top.
			if e2 == ErrQualityOutOfRange {
				return hCur, true
			}
			return hCur, false
		}
		if cur < prev-1e-9 {
			return hCur, false
		}
		prev = cur
		h = hCur
	}
	return h, true
}

// MonotonicInPressure verifies that quality is non-increasing across a small
// sweep of separator pressures for a fixed wellhead enthalpy. It returns the
// first pressure where the trend breaks (or the last tested pressure).
func MonotonicInPressure(hWell, pStart, pEnd, step float64, m Mode) (float64, bool) {
	if step <= 0 || pEnd <= pStart {
		return pStart, false
	}
	prev, err := Quality(hWell, pStart, m)
	if err != nil {
		return pStart, false
	}
	p := pStart
	for pCur := pStart + step; pCur <= pEnd+1e-9; pCur += step {
		cur, e2 := Quality(hWell, pCur, m)
		if e2 != nil {
			if e2 == ErrQualityOutOfRange {
				return pCur, true
			}
			return pCur, false
		}
		if cur > prev+1e-9 {
			return pCur, false
		}
		prev = cur
		p = pCur
	}
	return p, true
}
