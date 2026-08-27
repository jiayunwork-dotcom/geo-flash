package turbine

import (
	"testing"

	"geo-flash/internal/flash"
	"geo-flash/internal/sat"
)

func TestTurbineWorkUsesFlashSteamEntropy(t *testing.T) {
	const pSep = 0.5
	hf, _ := sat.LiquidEnthalpy(pSep)
	hg, _ := sat.VapourEnthalpy(pSep)
	hw := hf + 0.18*(hg-hf)
	res, err := flash.Evaluate(flash.Input{
		WellheadEnthalpy:  hw,
		SeparatorPressure: pSep,
		TotalMassFlow:     40,
		Mode:              flash.ModeError,
	})
	if err != nil {
		t.Fatal(err)
	}
	tr, err := FromFlash(res, 0.1, 0.82)
	if err != nil {
		t.Fatalf("FromFlash: %v", err)
	}
	if !tr.WorkNonNegative() {
		t.Fatal("specific work must be non-negative")
	}
	if !tr.ExhaustWetterThanInlet(1) {
		t.Fatalf("exhaust quality %v should be wetter than dry inlet", tr.ExhaustQuality)
	}
	sg, err := sat.VapourEntropy(pSep)
	if err != nil {
		t.Fatal(err)
	}
	if abs(tr.InletEntropy-sg) > 1e-9 {
		t.Fatalf("inlet entropy %v must equal sg(P_sep)=%v", tr.InletEntropy, sg)
	}
	hIn, err := sat.MixtureEnthalpy(1, pSep)
	if err != nil {
		t.Fatal(err)
	}
	if abs(tr.InletEnthalpy-hIn) > 1e-9 {
		t.Fatalf("inlet enthalpy %v must equal hg(P_sep)=%v", tr.InletEnthalpy, hIn)
	}
	if tr.Power <= 0 {
		t.Fatal("power must be positive for a flashing well")
	}
}

func TestExpandRejectsUpwardPressure(t *testing.T) {
	_, err := Expand(Input{
		SeparatorPressure: 0.2,
		CondenserPressure: 0.5,
		SteamFlow:         10,
		InletQuality:      1,
		IsentropicEff:     0.8,
	})
	if err == nil {
		t.Fatal("expected ErrExpandUpward")
	}
}

func TestLowerEfficiencyCutsWork(t *testing.T) {
	in := Input{
		SeparatorPressure: 1.0,
		CondenserPressure: 0.2,
		SteamFlow:         5,
		InletQuality:      1,
		IsentropicEff:     1,
	}
	ideal, err := Expand(in)
	if err != nil {
		t.Fatal(err)
	}
	in.IsentropicEff = 0.7
	real, err := Expand(in)
	if err != nil {
		t.Fatal(err)
	}
	if real.SpecificWork >= ideal.SpecificWork {
		t.Fatalf("eta=0.7 work %v should be below eta=1 work %v", real.SpecificWork, ideal.SpecificWork)
	}
}

func abs(f float64) float64 {
	if f < 0 {
		return -f
	}
	return f
}
