package flash

import "geo-flash/internal/sat"

func Calibrate(targetSteam, totalFlow, p float64) (float64, error) {
	if totalFlow <= 0 {
		return 0, ErrLatentZero
	}
	x := targetSteam / totalFlow
	if x < 0 || x > 1 {
		return 0, ErrQualityOutOfRange
	}
	return RecoverWellhead(x, p)
}

func CalibratePressure(targetSteam, hWell, totalFlow float64) (float64, error) {
	if totalFlow <= 0 {
		return 0, ErrLatentZero
	}
	xTarget := targetSteam / totalFlow
	if xTarget < 0 || xTarget > 1 {
		return 0, ErrQualityOutOfRange
	}
	lo, hi := sat.Span()
	xLo, eLo := Quality(hWell, lo, ModeError)
	xHi, eHi := Quality(hWell, hi, ModeError)
	if eLo != nil || eHi != nil {
		return 0, ErrBadPressure
	}
	if xTarget < xHi-1e-9 || xTarget > xLo+1e-9 {
		return 0, ErrQualityOutOfRange
	}
	const iters = 60
	for i := 0; i < iters; i++ {
		mid := (lo + hi) / 2
		xm, err := Quality(hWell, mid, ModeError)
		if err != nil {
			return 0, err
		}
		if xm > xTarget {
			lo = mid
		} else {
			hi = mid
		}
	}
	return (lo + hi) / 2, nil
}

func SteamForQuality(x, totalFlow float64) float64 {
	return x * totalFlow
}
