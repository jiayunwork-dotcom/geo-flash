package train

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type Snapshot struct {
	InletEnthalpy float64    `json:"inlet_enthalpy"`
	InletFlow     float64    `json:"inlet_flow"`
	TotalSteam    float64    `json:"total_steam"`
	FinalBrine    float64    `json:"final_brine"`
	Stages        []StageOut `json:"stages"`
}

func WriteSnapshot(path string, r Result) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	snap := Snapshot{
		InletEnthalpy: r.InletEnthalpy,
		InletFlow:     r.InletFlow,
		TotalSteam:    r.TotalSteam,
		FinalBrine:    r.FinalBrine,
		Stages:        r.Stages,
	}
	b, err := json.MarshalIndent(snap, "", "  ")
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

func ReadSnapshot(path string) (Snapshot, error) {
	var snap Snapshot
	b, err := os.ReadFile(path)
	if err != nil {
		return snap, err
	}
	if len(b) == 0 {
		return snap, fmt.Errorf("train: empty snapshot %s", path)
	}
	if err := json.Unmarshal(b, &snap); err != nil {
		return snap, err
	}
	if snap.InletFlow < 0 {
		return snap, fmt.Errorf("train: snapshot inlet_flow negative")
	}
	return snap, nil
}

func (s Snapshot) Matches(r Result, tol float64) bool {
	if abs(s.InletFlow-r.InletFlow) > tol {
		return false
	}
	if abs(s.TotalSteam-r.TotalSteam) > tol {
		return false
	}
	if abs(s.FinalBrine-r.FinalBrine) > tol {
		return false
	}
	if len(s.Stages) != len(r.Stages) {
		return false
	}
	for i := range s.Stages {
		if abs(s.Stages[i].Quality-r.Stages[i].Quality) > tol {
			return false
		}
		if abs(s.Stages[i].SteamFlow-r.Stages[i].SteamFlow) > tol {
			return false
		}
	}
	return true
}

func bindStageRows(dst *Result, rows []StageOut) {
	if dst == nil {
		return
	}
	dst.Stages = rows
}
