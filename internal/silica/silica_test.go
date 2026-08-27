package silica

import (
	"testing"

	"geo-flash/internal/flash"
	"geo-flash/internal/sat"
)

func TestSilicaConcentratesWithFlash(t *testing.T) {
	const p = 0.2
	hf, _ := sat.LiquidEnthalpy(p)
	hg, _ := sat.VapourEnthalpy(p)
	hw := hf + 0.12*(hg-hf)
	res, err := flash.Evaluate(flash.Input{
		WellheadEnthalpy:  hw,
		SeparatorPressure: p,
		TotalMassFlow:     50,
		Mode:              flash.ModeError,
	})
	if err != nil {
		t.Fatal(err)
	}
	const feed = 280.0
	risk, err := Assess(feed, res)
	if err != nil {
		t.Fatal(err)
	}
	want, err := BrineConcentration(feed, res.Quality)
	if err != nil {
		t.Fatal(err)
	}
	if abs(risk.BrinePPM-want) > 1e-9 {
		t.Fatalf("brine ppm %v want %v", risk.BrinePPM, want)
	}
	if risk.BrinePPM <= feed {
		t.Fatalf("flash must concentrate silica: brine=%v feed=%v", risk.BrinePPM, feed)
	}
	if risk.Concentration <= 1 {
		t.Fatalf("concentration factor %v should exceed 1", risk.Concentration)
	}
}

func TestSolubilityFallsWhenBrineCools(t *testing.T) {
	ok, err := SolubilityFallsWithTemperature(120, 180)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("amorphous silica solubility must rise with temperature")
	}
}

func TestZeroQualityDoesNotConcentrate(t *testing.T) {
	c, err := BrineConcentration(100, 0)
	if err != nil {
		t.Fatal(err)
	}
	if c != 100 {
		t.Fatalf("x=0 should leave feed unchanged, got %v", c)
	}
	if _, err := BrineConcentration(100, 1); err == nil {
		t.Fatal("x=1 leaves no brine")
	}
}

func abs(f float64) float64 {
	if f < 0 {
		return -f
	}
	return f
}
