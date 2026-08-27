package flash

import "geo-flash/internal/sat"

type Scenario struct {
	WellheadEnthalpy  float64
	SeparatorPressure float64
	Label             string
}

type ScanRequest struct {
	TotalMassFlow float64
	Mode          Mode
	Scenarios     []Scenario
}

type ScanResult struct {
	Scenario Scenario
	Result   Result
	Err      error
}

func Scan(req ScanRequest) []ScanResult {
	out := make([]ScanResult, 0, len(req.Scenarios))
	for _, sc := range req.Scenarios {
		res, err := Evaluate(Input{
			WellheadEnthalpy:  sc.WellheadEnthalpy,
			SeparatorPressure: sc.SeparatorPressure,
			TotalMassFlow:     req.TotalMassFlow,
			Mode:              req.Mode,
		})
		out = append(out, ScanResult{Scenario: sc, Result: res, Err: err})
	}
	return out
}

func PressureSweep(hWell, pStart, pEnd float64, n int, label string) []Scenario {
	if n < 1 {
		n = 1
	}
	if pEnd < pStart {
		pStart, pEnd = pEnd, pStart
	}
	sc := make([]Scenario, n)
	step := 0.0
	if n > 1 {
		step = (pEnd - pStart) / float64(n-1)
	}
	for i := 0; i < n; i++ {
		p := pStart + float64(i)*step
		sc[i] = Scenario{
			WellheadEnthalpy:  hWell,
			SeparatorPressure: p,
			Label:             label,
		}
	}
	return sc
}

func EnthalpySweep(p, hStart, hEnd float64, n int, label string) []Scenario {
	if n < 1 {
		n = 1
	}
	if hEnd < hStart {
		hStart, hEnd = hEnd, hStart
	}
	sc := make([]Scenario, n)
	step := 0.0
	if n > 1 {
		step = (hEnd - hStart) / float64(n-1)
	}
	for i := 0; i < n; i++ {
		h := hStart + float64(i)*step
		sc[i] = Scenario{
			WellheadEnthalpy:  h,
			SeparatorPressure: p,
			Label:             label,
		}
	}
	return sc
}

func BestQuality(results []ScanResult) (ScanResult, bool) {
	var best ScanResult
	found := false
	for _, r := range results {
		if r.Err != nil {
			continue
		}
		if !found || r.Result.Quality > best.Result.Quality {
			best = r
			found = true
		}
	}
	return best, found
}

func WorstQuality(results []ScanResult) (ScanResult, bool) {
	var worst ScanResult
	found := false
	for _, r := range results {
		if r.Err != nil {
			continue
		}
		if !found || r.Result.Quality < worst.Result.Quality {
			worst = r
			found = true
		}
	}
	return worst, found
}

func EnthalpyForQuality(targetX, p float64) (float64, error) {
	return RecoverWellhead(targetX, p)
}

func SpanForQuality(req ScanRequest) (lo, hi float64, err error) {
	if len(req.Scenarios) == 0 {
		return 0, 0, ErrBadPressure
	}
	lo = 1e18
	hi = -1e18
	for _, sc := range req.Scenarios {
		hf, e1 := sat.LiquidEnthalpy(sc.SeparatorPressure)
		if e1 != nil {
			return 0, 0, e1
		}
		hg, e2 := sat.VapourEnthalpy(sc.SeparatorPressure)
		if e2 != nil {
			return 0, 0, e2
		}
		if hf < lo {
			lo = hf
		}
		if hg > hi {
			hi = hg
		}
	}
	return lo, hi, nil
}
