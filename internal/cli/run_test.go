package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeDoc(t *testing.T, body string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "well.json")
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatalf("write temp: %v", err)
	}
	return path
}

func TestRunSepPlainText(t *testing.T) {
	body := `{"name":"w1","wellhead_enthalpy":725.0,"total_mass_flow":50.0,"separator_pressure":0.2}`
	path := writeDoc(t, body)
	var buf bytes.Buffer
	if err := RunSep([]string{path}, &buf); err != nil {
		t.Fatalf("RunSep: %v", err)
	}
	out := buf.String()
	for _, want := range []string{"flash x:", "steam flow:", "brine temp:"} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q:\n%s", want, out)
		}
	}
}

func TestRunSepJSON(t *testing.T) {
	body := `{"name":"w2","wellhead_enthalpy":725.0,"total_mass_flow":50.0,"separator_pressure":0.2}`
	path := writeDoc(t, body)
	var buf bytes.Buffer
	if err := RunSep([]string{"-json", path}, &buf); err != nil {
		t.Fatalf("RunSep json: %v", err)
	}
	if !strings.Contains(buf.String(), "\"Quality\"") {
		t.Errorf("json output missing Quality field:\n%s", buf.String())
	}
}

func TestRunSepMissingPath(t *testing.T) {
	var buf bytes.Buffer
	if err := RunSep([]string{}, &buf); err == nil {
		t.Errorf("expected usage error when path omitted")
	}
}

func TestDispatchUnknown(t *testing.T) {
	var buf bytes.Buffer
	if err := Dispatch([]string{"bogus"}, &buf); err == nil {
		t.Errorf("expected error for unknown subcommand")
	}
}

func TestRunSepBadPressureErrors(t *testing.T) {
	body := `{"name":"w3","wellhead_enthalpy":725.0,"total_mass_flow":50.0,"separator_pressure":5.0}`
	path := writeDoc(t, body)
	var buf bytes.Buffer
	if err := RunSep([]string{path}, &buf); err == nil {
		t.Errorf("expected error for out-of-table separator pressure")
	}
}
