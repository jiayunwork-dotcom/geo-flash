package train

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

func AppendWAL(path string, r Result) error {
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
	b, err := json.Marshal(snap)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	if _, err := f.Write(b); err != nil {
		_ = f.Close()
		return err
	}
	if _, err := f.Write([]byte{'\n'}); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return nil
}

func ReplayWAL(path string) ([]Snapshot, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if len(raw) == 0 {
		return nil, fmt.Errorf("train: empty wal %s", path)
	}
	lines := bytes.Split(raw, []byte{'\n'})
	out := make([]Snapshot, 0, len(lines))
	for _, line := range lines {
		line = bytes.TrimSpace(line)
		if len(line) == 0 {
			continue
		}
		var snap Snapshot
		if err := json.Unmarshal(line, &snap); err != nil {
			break
		}
		if snap.InletFlow < 0 {
			return nil, fmt.Errorf("train: wal record inlet_flow negative")
		}
		out = append(out, snap)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("train: no committed wal records in %s", path)
	}
	return out, nil
}

func LastCommitted(path string) (Snapshot, error) {
	recs, err := ReplayWAL(path)
	if err != nil {
		return Snapshot{}, err
	}
	return recs[len(recs)-1], nil
}

func TruncateWALTail(path string, keepBytes int) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if keepBytes < 0 {
		keepBytes = 0
	}
	if keepBytes > len(raw) {
		keepBytes = len(raw)
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, raw[:keepBytes], 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}
