package sat

import (
	"math"
	"testing"
)

func TestLiquidEnthalpyEndpoints(t *testing.T) {
	lo, hi := bounds()
	if lo != 0.10 || hi != 2.0 {
		t.Fatalf("expected span 0.1-2.0, got %.2f-%.2f", lo, hi)
	}
	hfLo, err := LiquidEnthalpy(lo)
	if err != nil {
		t.Fatalf("LiquidEnthalpy(%.2f) error: %v", lo, err)
	}
	if math.Abs(hfLo-417.46) > 0.01 {
		t.Errorf("h_f(0.10) = %.2f, want 417.46", hfLo)
	}
	hfHi, err := LiquidEnthalpy(hi)
	if err != nil {
		t.Fatalf("LiquidEnthalpy(%.2f) error: %v", hi, err)
	}
	if math.Abs(hfHi-908.47) > 0.01 {
		t.Errorf("h_f(2.0) = %.2f, want 908.47", hfHi)
	}
}

func TestVapourEnthalpyMonotonicInPressure(t *testing.T) {
	prev := -1.0
	for _, p := range []float64{0.10, 0.20, 0.50, 1.0, 1.5, 2.0} {
		hg, err := VapourEnthalpy(p)
		if err != nil {
			t.Fatalf("VapourEnthalpy(%.2f) error: %v", p, err)
		}
		if hg <= prev {
			t.Errorf("h_g not increasing at p=%.2f (prev=%.3f, cur=%.3f)", p, prev, hg)
		}
		prev = hg
	}
}

func TestLatentHeatPositive(t *testing.T) {
	for _, p := range []float64{0.10, 0.50, 1.0, 2.0} {
		l, err := LatentHeat(p)
		if err != nil {
			t.Fatalf("LatentHeat(%.2f) error: %v", p, err)
		}
		if l <= 0 {
			t.Errorf("latent heat at p=%.2f must be positive, got %.3f", p, l)
		}
	}
}

func TestPressureOutOfTableRejected(t *testing.T) {
	for _, p := range []float64{0, -1, 0.05, 2.5, 3.0} {
		_, err := LiquidEnthalpy(p)
		if err == nil {
			t.Errorf("LiquidEnthalpy(%.2f) expected error, got nil", p)
		}
	}
}

func TestSaturationTemperatureBounds(t *testing.T) {
	ts, err := SaturationTemperature(1.0)
	if err != nil {
		t.Fatalf("SaturationTemperature(1.0) error: %v", err)
	}
	if math.Abs(ts-179.88) > 0.05 {
		t.Errorf("T_sat(1.0) = %.3f, want 179.88", ts)
	}
}
