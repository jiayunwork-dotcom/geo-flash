package flash

import (
	"math"
	"testing"

	"geo-flash/internal/sat"
)

func TestCarryoverMassStillCloses(t *testing.T) {
	const p = 0.5
	hf, _ := sat.LiquidEnthalpy(p)
	hg, _ := sat.VapourEnthalpy(p)
	hw := hf + 0.15*(hg-hf)
	in := Input{WellheadEnthalpy: hw, SeparatorPressure: p, TotalMassFlow: 40, Mode: ModeError}
	res, err := Evaluate(in)
	if err != nil {
		t.Fatal(err)
	}
	out, err := SteamOutlet(in, res, 0.08)
	if err != nil {
		t.Fatal(err)
	}
	if !out.MassCloses(in.TotalMassFlow, 1e-9) {
		t.Fatalf("carryover mass does not close: steam=%v brine=%v", out.SteamLineFlow, out.BrineFlow)
	}
	ok, err := out.EnergyCloses(in, 1e-6)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("carryover energy does not close")
	}
	if out.Dryness <= 0 || out.Dryness >= 1 {
		t.Fatalf("dryness %v not in (0,1)", out.Dryness)
	}
}

func TestCarryoverExceedsBrineRejected(t *testing.T) {
	const p = 0.2
	hg, _ := sat.VapourEnthalpy(p)
	in := Input{WellheadEnthalpy: hg - 1, SeparatorPressure: p, TotalMassFlow: 10, Mode: ModeError}
	res, err := Evaluate(in)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := SteamOutlet(in, res, 0.99); err == nil {
		t.Fatal("expected ErrCarryoverExceedsBrine")
	}
}

func TestNCGReducesWaterVapor(t *testing.T) {
	const p = 0.5
	hf, _ := sat.LiquidEnthalpy(p)
	hg, _ := sat.VapourEnthalpy(p)
	hw := hf + 0.2*(hg-hf)
	in := Input{WellheadEnthalpy: hw, SeparatorPressure: p, TotalMassFlow: 50, Mode: ModeError}
	res, err := Evaluate(in)
	if err != nil {
		t.Fatal(err)
	}
	split, err := SplitNCG(in, res, 0.04)
	if err != nil {
		t.Fatal(err)
	}
	if !split.MassCloses(in.TotalMassFlow, 1e-9) {
		t.Fatal("NCG split mass does not close")
	}
	if !split.WaterVaporReduced(res.SteamFlow) {
		t.Fatalf("water vapor %v should not exceed plain steam %v", split.WaterVaporFlow, res.SteamFlow)
	}
}

func TestEnergyConservesAfterEvaluate(t *testing.T) {
	const p = 0.5
	hf, _ := sat.LiquidEnthalpy(p)
	hg, _ := sat.VapourEnthalpy(p)
	hw := hf + 0.25*(hg-hf)
	in := Input{WellheadEnthalpy: hw, SeparatorPressure: p, TotalMassFlow: 30, Mode: ModeError}
	res, err := Evaluate(in)
	if err != nil {
		t.Fatal(err)
	}
	e, err := EnergyBalance(in, res)
	if err != nil {
		t.Fatal(err)
	}
	if !e.Conserves(1e-6) {
		t.Fatalf("energy residual %v", e.Residual)
	}
	if math.Abs(res.Quality*in.TotalMassFlow-res.SteamFlow) > 1e-9 {
		t.Fatal("steam flow not x*total")
	}
}
