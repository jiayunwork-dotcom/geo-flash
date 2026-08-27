package flash

import "geo-flash/internal/sat"

type Sensitivity struct {
	DXDH float64
	DXDP float64
}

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

	return Sensitivity{DXDH: dxdh, DXDP: dxdp}, nil
}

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
