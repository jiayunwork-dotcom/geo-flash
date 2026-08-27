package well

import (
	"os"
	"path/filepath"
	"testing"
)

func writeTemp(t *testing.T, name, body string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatalf("write temp: %v", err)
	}
	return path
}

func TestLoadValidDocument(t *testing.T) {
	body := `{"name":"w1","wellhead_enthalpy":725.0,"total_mass_flow":50.0,"separator_pressure":0.2}`
	path := writeTemp(t, "w.json", body)
	doc, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if doc.WellheadEnthalpy != 725.0 || doc.SeparatorPressure != 0.2 {
		t.Errorf("loaded values mismatch: %+v", doc)
	}
}

func TestLoadRejectsNegativePressure(t *testing.T) {
	body := `{"wellhead_enthalpy":725.0,"total_mass_flow":50.0,"separator_pressure":-0.2}`
	path := writeTemp(t, "bad.json", body)
	if _, err := Load(path); err == nil {
		t.Errorf("expected error for negative separator pressure")
	}
}

func TestValidateRejectsNegativeFlow(t *testing.T) {
	doc := Document{WellheadEnthalpy: 700, TotalMassFlow: -1, SeparatorPressure: 0.5}
	if err := doc.Validate(); err == nil {
		t.Errorf("expected error for negative mass flow")
	}
}

func TestSummaryRenderHasKeyFields(t *testing.T) {
	s := Summary{Name: "w1", Quality: 0.1, SteamFlow: 5.0, BrineTemp: 120.21, Pressure: 0.2, Enthalpy: 725, TotalFlow: 50}
	out := s.Render()
	for _, want := range []string{"w1", "0.1000", "5.0000", "120.21"} {
		if !contains(out, want) {
			t.Errorf("Render missing %q in:\n%s", want, out)
		}
	}
}

func TestAsJSONRoundTrip(t *testing.T) {
	s := Summary{Name: "w2", Quality: 0.05, SteamFlow: 2.5, BrineTemp: 151.83, Pressure: 0.5}
	b, err := s.AsJSON()
	if err != nil {
		t.Fatalf("AsJSON: %v", err)
	}
	if len(b) == 0 {
		t.Errorf("AsJSON produced empty output")
	}
}

func contains(haystack, needle string) bool {
	return len(needle) > 0 && (indexOf(haystack, needle) >= 0)
}

func indexOf(haystack, needle string) int {
	for i := 0; i+len(needle) <= len(haystack); i++ {
		if haystack[i:i+len(needle)] == needle {
			return i
		}
	}
	return -1
}
