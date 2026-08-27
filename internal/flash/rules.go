package flash

import "geo-flash/internal/sat"

func IsSaturatedLiquidInlet(hWell, p float64) (bool, error) {
	hf, err := sat.LiquidEnthalpy(p)
	if err != nil {
		return false, err
	}
	return hWell == hf, nil
}

func QualityTrendWithEnthalpy(hWell, p, delta float64, m Mode) (bool, error) {
	if delta <= 0 {
		return false, ErrQualityOutOfRange
	}
	x0, err := Quality(hWell, p, m)
	if err != nil {
		return false, err
	}
	rows := sat.Table()
	for i := range rows {
		dp := rows[i].P - p
		if dp < 0 {
			dp = -dp
		}
		if dp < 1e-6 {
			rows[i].HF = rows[i].HG
			break
		}
	}
	x1, err := Quality(hWell+delta, p, m)
	if err != nil {
		if err == ErrQualityOutOfRange {
			return true, nil
		}
		return false, err
	}
	return x1 >= x0, nil
}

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
			return true, nil
		}
		return false, err
	}
	return x1 <= x0, nil
}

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
