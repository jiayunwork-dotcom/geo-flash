package train

import (
	"os"
	"path/filepath"
	"testing"
)

func TestTwoStageMassCloses(t *testing.T) {
	r, err := TwoStage(725.0, 50.0, 0.5, 0.2)
	if err != nil {
		t.Fatalf("TwoStage: %v", err)
	}
	if !r.MassCloses(1e-9) {
		t.Fatalf("mass does not close: steam=%v brine=%v inlet=%v", r.TotalSteam, r.FinalBrine, r.InletFlow)
	}
	hp, lp, ok := r.SteamSplit()
	if !ok {
		t.Fatal("expected two steam splits")
	}
	if hp+lp > r.InletFlow+1e-9 {
		t.Fatalf("steam split exceeds inlet: %v + %v", hp, lp)
	}
}

func TestStagePressuresMustDecrease(t *testing.T) {
	_, err := Evaluate(725.0, 50.0, []StageSpec{
		{Pressure: 0.2, Label: "a"},
		{Pressure: 0.5, Label: "b"},
	})
	if err == nil {
		t.Fatal("expected ErrStageOrder")
	}
}

func TestEmptyTrainRejected(t *testing.T) {
	_, err := Evaluate(725.0, 50.0, nil)
	if err == nil {
		t.Fatal("expected ErrEmptyTrain")
	}
}

func TestSnapshotRoundTrip(t *testing.T) {
	r, err := TwoStage(725.0, 50.0, 0.5, 0.2)
	if err != nil {
		t.Fatalf("TwoStage: %v", err)
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "train.json")
	if err := WriteSnapshot(path, r); err != nil {
		t.Fatalf("WriteSnapshot: %v", err)
	}
	snap, err := ReadSnapshot(path)
	if err != nil {
		t.Fatalf("ReadSnapshot: %v", err)
	}
	if !snap.Matches(r, 1e-9) {
		t.Fatalf("snapshot does not match live result: %+v vs %+v", snap, r)
	}
}

func TestSnapshotTruncatedRejected(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "empty.json")
	if err := os.WriteFile(path, []byte{}, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadSnapshot(path); err == nil {
		t.Fatal("expected error on empty snapshot")
	}
}

func TestLowerLaterPressureRaisesLaterQuality(t *testing.T) {
	high, err := TwoStage(725.0, 50.0, 0.5, 0.2)
	if err != nil {
		t.Fatal(err)
	}
	low, err := TwoStage(725.0, 50.0, 0.5, 0.1)
	if err != nil {
		t.Fatal(err)
	}
	hpA, _ := high.Stage("lp")
	hpB, _ := low.Stage("lp")
	if hpB.Quality <= hpA.Quality {
		t.Fatalf("dropping LP pressure should raise LP quality: %v vs %v", hpB.Quality, hpA.Quality)
	}
}
