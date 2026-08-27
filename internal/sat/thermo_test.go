package sat

import (
	"math"
	"testing"
)

func TestPressureFromTemperatureRoundTrip(t *testing.T) {
	for _, p := range []float64{0.10, 0.20, 0.35, 0.50, 1.0, 1.5, 2.0} {
		back, err := InvertRoundTrip(p)
		if err != nil {
			t.Fatalf("InvertRoundTrip(%.3f): %v", p, err)
		}
		if math.Abs(back-p) > 1e-9 {
			t.Errorf("P→T→P at %.4f got %.6f", p, back)
		}
	}
}

func TestMixtureEnthalpyMatchesLatentLever(t *testing.T) {
	const p = 0.5
	const x = 0.2
	h, err := MixtureEnthalpy(x, p)
	if err != nil {
		t.Fatal(err)
	}
	hf, _ := LiquidEnthalpy(p)
	hg, _ := VapourEnthalpy(p)
	want := hf + x*(hg-hf)
	if math.Abs(h-want) > 1e-9 {
		t.Errorf("mixture h = %.6f want %.6f", h, want)
	}
}

func TestVapourEntropyFallsWithPressure(t *testing.T) {
	if !EntropyDecreasesAlongSaturationVapour() {
		t.Fatal("sg must fall along the saturation vapour curve")
	}
	if !EntropyIncreasesAlongSaturationLiquid() {
		t.Fatal("sf must rise along the saturation liquid curve")
	}
}

func TestOutOfRangeTemperatureRejected(t *testing.T) {
	if _, err := PressureFromTemperature(20); err == nil {
		t.Fatal("expected ErrTemperatureOutOfTable")
	}
	if _, err := PressureFromTemperature(300); err == nil {
		t.Fatal("expected ErrTemperatureOutOfTable")
	}
}
