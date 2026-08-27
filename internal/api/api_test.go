package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	srv := New(DefaultConfig())
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("health code %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "ok") {
		t.Fatalf("health body %q", rec.Body.String())
	}
}

func TestSepEndpoint(t *testing.T) {
	srv := New(DefaultConfig())
	raw := []byte(`{"name":"well-180c","wellhead_enthalpy":725.0,"total_mass_flow":50.0,"separator_pressure":0.2}`)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/sep", bytes.NewReader(raw))
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("sep code %d body %s", rec.Code, rec.Body.String())
	}
	var resp sepResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.Quality < 0.05 || resp.Quality > 0.2 {
		t.Fatalf("quality %v outside expected flash range", resp.Quality)
	}
	if resp.SteamFlow <= 0 {
		t.Fatalf("steam flow must be positive, got %v", resp.SteamFlow)
	}
	if resp.BrineTemp < 119 || resp.BrineTemp > 122 {
		t.Fatalf("brine temp %v not near 120.21 C", resp.BrineTemp)
	}
}

func TestSepInvalidPressure(t *testing.T) {
	srv := New(DefaultConfig())
	raw := []byte(`{"name":"bad","wellhead_enthalpy":725.0,"total_mass_flow":50.0,"separator_pressure":9}`)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/sep", bytes.NewReader(raw))
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422, got %d body %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "error") {
		t.Fatalf("body should contain error: %q", rec.Body.String())
	}
}

func TestSatEndpoint(t *testing.T) {
	srv := New(DefaultConfig())
	raw := []byte(`{"pressure":0.2}`)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/sat", bytes.NewReader(raw))
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("sat code %d body %s", rec.Code, rec.Body.String())
	}
	var resp satResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.HF <= 0 || resp.HG <= resp.HF {
		t.Fatalf("saturation enthalpies invalid: hf=%v hg=%v", resp.HF, resp.HG)
	}
	if resp.Latent <= 0 {
		t.Fatalf("latent heat must be positive, got %v", resp.Latent)
	}
}

func TestSatOutOfTable(t *testing.T) {
	srv := New(DefaultConfig())
	raw := []byte(`{"pressure":0.01}`)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/sat", bytes.NewReader(raw))
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422, got %d", rec.Code)
	}
}

func TestTrainEndpoint(t *testing.T) {
	srv := New(DefaultConfig())
	raw := []byte(`{"wellhead_enthalpy":725.0,"total_mass_flow":50.0,"pressures":[0.5,0.2]}`)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/train", bytes.NewReader(raw))
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("train code %d body %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "total_steam") && !strings.Contains(rec.Body.String(), "TotalSteam") {
		t.Fatalf("train body missing steam: %s", rec.Body.String())
	}
}

func TestTurbineEndpoint(t *testing.T) {
	srv := New(DefaultConfig())
	raw := []byte(`{"wellhead_enthalpy":725.0,"total_mass_flow":50.0,"separator_pressure":0.5,"condenser_pressure":0.1,"isentropic_efficiency":0.8}`)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/turbine", bytes.NewReader(raw))
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("turbine code %d body %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "SpecificWork") && !strings.Contains(rec.Body.String(), "specific_work") {
		if !strings.Contains(rec.Body.String(), "Power") && !strings.Contains(rec.Body.String(), "InletEnthalpy") {
			t.Fatalf("turbine body missing work: %s", rec.Body.String())
		}
	}
}

func TestSilicaEndpoint(t *testing.T) {
	srv := New(DefaultConfig())
	raw := []byte(`{"wellhead_enthalpy":725.0,"total_mass_flow":50.0,"separator_pressure":0.2,"silica_ppm":280}`)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/silica", bytes.NewReader(raw))
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("silica code %d body %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "BrinePPM") && !strings.Contains(rec.Body.String(), "brine") {
		t.Fatalf("silica body missing brine: %s", rec.Body.String())
	}
}

func TestSepMethodNotAllowed(t *testing.T) {
	srv := New(DefaultConfig())
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/sep", nil)
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405, got %d", rec.Code)
	}
}
