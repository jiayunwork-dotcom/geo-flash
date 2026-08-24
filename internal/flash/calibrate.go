package flash

import "geo-flash/internal/sat"

// Calibrate answers the inverse design question: given a target steam mass
// flow and a separator pressure, what wellhead enthalpy (and therefore what
// well condition) is required? It combines the quality inverse with the steam
// flow relation:
//
//	x      = targetSteam / totalFlow
//	h_w    = h_f(P) + x*(h_g(P) - h_f(P))
//
// The returned enthalpy is the inlet value that produces exactly the requested
// steam flow. If the implied quality is outside [0,1] the function errors,
// because no physical well can meet the target at that pressure.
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

// CalibratePressure answers the symmetric question: given a target steam flow,
// a fixed wellhead enthalpy, and a total flow, what separator pressure yields
// that steam flow? It searches the covered pressure span for the pressure
// whose quality times totalFlow equals the target. Because quality is
// monotonic decreasing in pressure, a bisection converges deterministically.
func CalibratePressure(targetSteam, hWell, totalFlow float64) (float64, error) {
	if totalFlow <= 0 {
		return 0, ErrLatentZero
	}
	xTarget := targetSteam / totalFlow
	if xTarget < 0 || xTarget > 1 {
		return 0, ErrQualityOutOfRange
	}
	lo, hi := sat.Span()
	// Ensure the target is achievable somewhere in the span.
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
			// quality too high -> need higher pressure (lower quality)
			lo = mid
		} else {
			hi = mid
		}
	}
	return (lo + hi) / 2, nil
}

// SteamForQuality returns the steam mass flow that a given quality implies at
// the supplied total flow. It is the forward relation used by Calibrate's
// inverse.
func SteamForQuality(x, totalFlow float64) float64 {
	return x * totalFlow
}
