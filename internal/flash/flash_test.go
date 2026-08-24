package flash

import (
	"math"
	"testing"

	"geo-flash/internal/sat"
)

func TestQualitySaturatedLiquidInletZero(t *testing.T) {
	// h_w == h_f(P) must give x == 0 regardless of separator pressure.
	for _, p := range []float64{0.2, 0.5, 1.0, 1.5} {
		hf, err := sat.LiquidEnthalpy(p)
		if err != nil {
			t.Fatalf("LiquidEnthalpy(%.2f): %v", p, err)
		}
		x, err := Quality(hf, p, ModeError)
		if err != nil {
			t.Fatalf("Quality at saturated liquid inlet p=%.2f: %v", p, err)
		}
		if math.Abs(x) > 1e-9 {
			t.Errorf("x at h_w==h_f(P=%.2f) = %.6f, want 0", p, x)
		}
	}
}

func TestQualityRisesWithEnthalpy(t *testing.T) {
	const p = 0.5
	hf, _ := sat.LiquidEnthalpy(p)
	hg, _ := sat.VapourEnthalpy(p)
	mid := hf + 0.3*(hg-hf)
	ok, err := QualityTrendWithEnthalpy(mid, p, 20.0, ModeError)
	if err != nil {
		t.Fatalf("QualityTrendWithEnthalpy: %v", err)
	}
	if !ok {
		t.Errorf("quality must not decrease when wellhead enthalpy rises at p=%.2f", p)
	}
}

func TestQualityDropsWithPressure(t *testing.T) {
	const p = 0.3
	hf, _ := sat.LiquidEnthalpy(p)
	hg, _ := sat.VapourEnthalpy(p)
	mid := hf + 0.2*(hg-hf)
	ok, err := QualityTrendWithPressure(mid, p, 0.4, ModeError)
	if err != nil {
		t.Fatalf("QualityTrendWithPressure: %v", err)
	}
	if !ok {
		t.Errorf("quality must not increase when separator pressure rises at h_w=%.2f", mid)
	}
}

func TestEvaluateClampVsError(t *testing.T) {
	// h_w far below h_f at p must be out of range in ModeError but clamp to 0.
	const p = 1.0
	hf, _ := sat.LiquidEnthalpy(p)
	low := hf - 50.0
	if _, err := Evaluate(Input{WellheadEnthalpy: low, SeparatorPressure: p, TotalMassFlow: 10, Mode: ModeError}); err == nil {
		t.Errorf("ModeError should reject h_w below h_f")
	}
	res, err := Evaluate(Input{WellheadEnthalpy: low, SeparatorPressure: p, TotalMassFlow: 10, Mode: ModeClamp})
	if err != nil {
		t.Fatalf("ModeClamp error: %v", err)
	}
	if res.Quality != 0 {
		t.Errorf("clamped quality = %.4f, want 0", res.Quality)
	}
}

func TestSteamFlowProportionalToQuality(t *testing.T) {
	const p = 0.5
	hf, _ := sat.LiquidEnthalpy(p)
	hg, _ := sat.VapourEnthalpy(p)
	hw := hf + 0.1*(hg-hf)
	res, err := Evaluate(Input{WellheadEnthalpy: hw, SeparatorPressure: p, TotalMassFlow: 40, Mode: ModeError})
	if err != nil {
		t.Fatalf("Evaluate: %v", err)
	}
	if math.Abs(res.SteamFlow-res.Quality*40) > 1e-9 {
		t.Errorf("steam flow = %.4f, want x*40 = %.4f", res.SteamFlow, res.Quality*40)
	}
}

func TestOutOfRangeErrorWhenXAboveOne(t *testing.T) {
	const p = 2.0
	hg, _ := sat.VapourEnthalpy(p)
	high := hg + 100.0
	if _, err := Quality(high, p, ModeError); err == nil {
		t.Errorf("quality above 1 must error in ModeError")
	}
}

func TestRecoverWellheadRoundTrip(t *testing.T) {
	const p = 0.5
	const targetX = 0.12
	hw, err := RecoverWellhead(targetX, p)
	if err != nil {
		t.Fatalf("RecoverWellhead: %v", err)
	}
	x, err := Quality(hw, p, ModeError)
	if err != nil {
		t.Fatalf("Quality: %v", err)
	}
	if math.Abs(x-targetX) > 1e-9 {
		t.Errorf("round trip x = %.6f, want %.6f", x, targetX)
	}
}

func TestSensitivitySign(t *testing.T) {
	const p = 0.5
	hf, _ := sat.LiquidEnthalpy(p)
	hg, _ := sat.VapourEnthalpy(p)
	hw := hf + 0.2*(hg-hf)
	s, err := SensitivityAt(hw, p, ModeError)
	if err != nil {
		t.Fatalf("SensitivityAt: %v", err)
	}
	if s.DXDH <= 0 {
		t.Errorf("d x / d h_w must be positive, got %.6g", s.DXDH)
	}
	if s.DXDP >= 0 {
		t.Errorf("d x / d P must be negative, got %.6g", s.DXDP)
	}
}
