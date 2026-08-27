package well

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCheckpointRoundTrip(t *testing.T) {
	doc := Document{
		Name:              "well-180c",
		WellheadEnthalpy:  725,
		TotalMassFlow:     50,
		SeparatorPressure: 0.2,
	}
	sum := Summary{
		Name:      doc.Name,
		Quality:   0.11,
		SteamFlow: 5.5,
		BrineTemp: 120.21,
		Pressure:  0.2,
		Enthalpy:  725,
		TotalFlow: 50,
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "well.ckpt")
	if err := WriteCheckpoint(path, doc, sum); err != nil {
		t.Fatal(err)
	}
	cp, err := ReadCheckpoint(path)
	if err != nil {
		t.Fatal(err)
	}
	if !cp.Matches(doc, sum, 1e-9) {
		t.Fatalf("checkpoint mismatch: %+v", cp)
	}
}

func TestEmptyCheckpointRejected(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "empty.ckpt")
	if err := os.WriteFile(path, []byte{}, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadCheckpoint(path); err == nil {
		t.Fatal("expected error on empty checkpoint")
	}
}
