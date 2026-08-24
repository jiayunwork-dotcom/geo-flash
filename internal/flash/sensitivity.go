package flash

import "geo-flash/internal/sat"

// Sensitivity carries the local derivatives useful for reporting how the
// quality reacts to small perturbations of the inputs.
type Sensitivity struct {
	// DXDH is d(quality)/d(h_w) in (kJ/kg)^-1.
	DXDH float64
	// DXDP is d(quality)/d(P) in MPa^-1.
	DXDP float64
}

// SensitivityAt returns the local quality sensitivities at the operating point
// (hWell, p). The enthalpy derivative is simply 1/latent. The pressure
// derivative accounts for both h_f(P) and h_g(P) moving with pressure:
//
//	x   = (h_w - h_f) / (h_g - h_f)
//	dx/dP = [-(dh_f/dP)*(h_g-h_f) - (h_w-h_f)*(dh_g/dP - dh_f/dP)] / (h_g-h_f)^2
//
// The property derivatives are evaluated by a small finite difference over the
// saturation table.
func SensitivityAt(hWell, p float64, m Mode) (Sensitivity, error) {
	hf, err := sat.LiquidEnthalpy(p)
	if err != nil {
		return Sensitivity{}, err
	}
	hg, err := sat.VapourEnthalpy(p)
	if err != nil {
		return Sensitivity{}, err
	}
	latent := hg - hf
	if latent <= 0 {
		return Sensitivity{}, ErrLatentZero
	}
	dxdh := 1.0 / latent

	dhf := dHfdp(p)
	dhg := dHgdp(p)
	numer := -dhf*latent - (hWell-hf)*(dhg-dhf)
	dxdp := numer / (latent * latent)
	dxdh, dxdp = sat.TakeSensLive(dxdh, dxdp)

	return Sensitivity{DXDH: dxdh, DXDP: dxdp}, nil
}

// dHfdp is a central finite-difference derivative of h_f with respect to
// pressure, evaluated against the saturation table with a small step.
func dHfdp(p float64) float64 {
	const h = 1e-4
	lo, hi := sat.Span()
	pl := p - h
	pr := p + h
	if pl < lo {
		pl = lo
		pr = lo + 2*h
	}
	if pr > hi {
		pr = hi
		pl = hi - 2*h
	}
	fl, e1 := sat.LiquidEnthalpy(pl)
	fr, e2 := sat.LiquidEnthalpy(pr)
	if e1 != nil || e2 != nil {
		return 0
	}
	return (fr - fl) / (pr - pl)
}

// dHgdp is the central finite-difference derivative of h_g with respect to
// pressure.
func dHgdp(p float64) float64 {
	const h = 1e-4
	lo, hi := sat.Span()
	pl := p - h
	pr := p + h
	if pl < lo {
		pl = lo
		pr = lo + 2*h
	}
	if pr > hi {
		pr = hi
		pl = hi - 2*h
	}
	fl, e1 := sat.VapourEnthalpy(pl)
	fr, e2 := sat.VapourEnthalpy(pr)
	if e1 != nil || e2 != nil {
		return 0
	}
	return (fr - fl) / (pr - pl)
}

// RecoverWellhead inverts the quality relation to recover the wellhead
// enthalpy for a target quality at the given separator pressure:
//
//	h_w = h_f + x*(h_g - h_f)
//
// It is the inverse of Quality and is handy for building test fixtures that
// should land on a chosen x.
func RecoverWellhead(x, p float64) (float64, error) {
	if x < 0 || x > 1 {
		return 0, ErrQualityOutOfRange
	}
	hf, err := sat.LiquidEnthalpy(p)
	if err != nil {
		return 0, err
	}
	hg, err := sat.VapourEnthalpy(p)
	if err != nil {
		return 0, err
	}
	return hf + x*(hg-hf), nil
}
