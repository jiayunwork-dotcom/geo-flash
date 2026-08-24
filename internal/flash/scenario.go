package flash

import "geo-flash/internal/sat"

// Scenario is a single operating point request: an inlet enthalpy and a
// separator pressure, with a shared total mass flow carried by the Scan.
type Scenario struct {
	WellheadEnthalpy  float64
	SeparatorPressure float64
	Label             string
}

// ScanRequest bundles a total mass flow with a list of scenarios to evaluate
// in one pass. It is used by tools that compare several separator pressures
// for the same well, or several wells at one pressure.
type ScanRequest struct {
	TotalMassFlow float64
	Mode          Mode
	Scenarios     []Scenario
}

// ScanResult pairs the scenario with its computed result and any error.
type ScanResult struct {
	Scenario Scenario
	Result   Result
	Err      error
}

// Scan evaluates every scenario in the request. A failing scenario does not
// abort the others; its error is returned alongside the (zero) result so the
// caller can report partial failures.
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

// PressureSweep builds scenarios that hold the wellhead enthalpy fixed and
// walk the separator pressure from pStart to pEnd in n steps. It is the
// canonical way to demonstrate that raising separator pressure lowers quality.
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

// EnthalpySweep builds scenarios that hold the separator pressure fixed and
// walk the wellhead enthalpy from hStart to hEnd in n steps. It demonstrates
// that raising the inlet enthalpy raises the quality.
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

// BestQuality finds the scenario with the highest valid quality in a scan.
// Scenarios that errored are ignored. The second return reports whether any
// valid result was found.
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

// WorstQuality finds the scenario with the lowest valid quality in a scan.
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

// EnthalpyForQuality returns the inlet enthalpy that yields targetX at the
// given separator pressure, using the inverse of the quality relation. It is a
// convenience wrapper over RecoverWellhead.
func EnthalpyForQuality(targetX, p float64) (float64, error) {
	return RecoverWellhead(targetX, p)
}

// SpanForQuality returns the [hMin, hMax] admissible enthalpy band at the
// lowest and highest separator pressures of a request, which is useful for
// choosing sweep bounds that stay in range.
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
