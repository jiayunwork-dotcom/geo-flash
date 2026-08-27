package well

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type Checkpoint struct {
	Document Document `json:"document"`
	Summary  Summary  `json:"summary"`
}

func WriteCheckpoint(path string, doc Document, sum Summary) error {
	if err := doc.Validate(); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	cp := Checkpoint{Document: doc, Summary: sum}
	b, err := json.MarshalIndent(cp, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

func ReadCheckpoint(path string) (Checkpoint, error) {
	var cp Checkpoint
	b, err := os.ReadFile(path)
	if err != nil {
		return cp, err
	}
	if len(b) == 0 {
		return cp, fmt.Errorf("well: empty checkpoint %s", path)
	}
	if err := json.Unmarshal(b, &cp); err != nil {
		return cp, err
	}
	if err := cp.Document.Validate(); err != nil {
		return cp, err
	}
	return cp, nil
}

func (c Checkpoint) Matches(doc Document, sum Summary, tol float64) bool {
	if c.Document.Name != doc.Name {
		return false
	}
	if absf(c.Document.WellheadEnthalpy-doc.WellheadEnthalpy) > tol {
		return false
	}
	if absf(c.Document.SeparatorPressure-doc.SeparatorPressure) > tol {
		return false
	}
	if absf(c.Summary.Quality-sum.Quality) > tol {
		return false
	}
	if absf(c.Summary.SteamFlow-sum.SteamFlow) > tol {
		return false
	}
	return true
}

func absf(f float64) float64 {
	if f < 0 {
		return -f
	}
	return f
}
