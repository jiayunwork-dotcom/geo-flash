package train

import (
	"os"
	"path/filepath"
	"testing"

	"geo-flash/internal/sat"
)

func TestTrainEnergyClosesAcrossStages(t *testing.T) {
	r, err := TwoStage(725.0, 50.0, 0.5, 0.2)
	if err != nil {
		t.Fatalf("TwoStage: %v", err)
	}
	e, err := EnergyBalance(r)
	if err != nil {
		t.Fatal(err)
	}
	if !e.Conserves(1e-4) {
		t.Fatalf("train energy residual %v inlet=%v steam=%v brine=%v", e.Residual, e.Inlet, e.Steam, e.Brine)
	}
	ok, err := StageBrineIsSaturated(r, 1e-9)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("stage brine temperature must equal Tsat(P)")
	}
	ok, err = NextInletIsSaturatedLiquid(r, 1e-9)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("next-stage inlet enthalpy must be hf of previous stage")
	}
}

func TestWALReplayAfterTruncatedTail(t *testing.T) {
	first, err := TwoStage(725.0, 50.0, 0.5, 0.2)
	if err != nil {
		t.Fatal(err)
	}
	second, err := TwoStage(800.0, 40.0, 1.0, 0.2)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "train.wal")
	if err := AppendWAL(path, first); err != nil {
		t.Fatal(err)
	}
	if err := AppendWAL(path, second); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	cut := len(raw) - 12
	if cut < 1 {
		t.Fatal("wal too small to truncate")
	}
	if err := TruncateWALTail(path, cut); err != nil {
		t.Fatal(err)
	}
	last, err := LastCommitted(path)
	if err != nil {
		t.Fatalf("LastCommitted: %v", err)
	}
	if !last.Matches(first, 1e-9) {
		t.Fatalf("truncated tail polluted prefix: got steam=%v want %v", last.TotalSteam, first.TotalSteam)
	}
	live, err := TwoStage(last.InletEnthalpy, last.InletFlow, last.Stages[0].Pressure, last.Stages[1].Pressure)
	if err != nil {
		t.Fatal(err)
	}
	if !last.Matches(live, 1e-9) {
		t.Fatal("re-evaluated train does not match last committed snapshot")
	}
}

func TestBrineTempRecoveredPressureMatchesFlash(t *testing.T) {
	const p = 0.5
	const hWell = 725.0
	r, err := Evaluate(hWell, 50.0, []StageSpec{{Pressure: p, Label: "hp"}})
	if err != nil {
		t.Fatal(err)
	}
	st, ok := r.Stage("hp")
	if !ok {
		t.Fatal("missing hp stage")
	}
	prec, err := sat.PressureFromTemperature(st.BrineTemp)
	if err != nil {
		t.Fatal(err)
	}
	if abs(prec-p) > 1e-9 {
		t.Fatalf("recovered P=%.8f want %.4f", prec, p)
	}
	again, err := Evaluate(hWell, 50.0, []StageSpec{{Pressure: prec, Label: "hp"}})
	if err != nil {
		t.Fatal(err)
	}
	st2, _ := again.Stage("hp")
	if abs(st2.Quality-st.Quality) > 1e-9 {
		t.Fatalf("quality after P(T) round-trip %v vs %v", st2.Quality, st.Quality)
	}
}
