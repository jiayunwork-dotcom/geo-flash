// Package well models the geothermal well input document and renders the
// separator report. The on-disk format is a small JSON document describing the
// wellhead stream (enthalpy, total mass flow) and the separator operating
// pressure. The package is deliberately separate from the flash kernel so the
// data contract and the physics do not mix.
package well

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

// Document is the JSON file read by `geo-flash sep <file>`.
//
// All enthalpy values are specific (kJ/kg) and pressures are absolute (MPa).
type Document struct {
	// Name is a free-text label for the well, used only in reports.
	Name string `json:"name"`
	// WellheadEnthalpy is the inlet specific enthalpy in kJ/kg.
	WellheadEnthalpy float64 `json:"wellhead_enthalpy"`
	// TotalMassFlow is the inlet mass flow rate in kg/s.
	TotalMassFlow float64 `json:"total_mass_flow"`
	// SeparatorPressure is the absolute separator pressure in MPa.
	SeparatorPressure float64 `json:"separator_pressure"`
	// ClampQuality, when true, pins an out-of-range quality into [0,1]
	// instead of erroring. Defaults to false when omitted.
	ClampQuality bool `json:"clamp_quality"`
}

// ErrBadDocument wraps a structural problem with the input file.
var ErrBadDocument = errors.New("well: invalid document")

// Load reads and validates a well document from the given path.
func Load(path string) (Document, error) {
	var doc Document
	data, err := os.ReadFile(path)
	if err != nil {
		return doc, fmt.Errorf("%w: %v", ErrBadDocument, err)
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		return doc, fmt.Errorf("%w: %v", ErrBadDocument, err)
	}
	if err := doc.Validate(); err != nil {
		return doc, flattenInErr(err)
	}
	return wrapDocLive(doc), nil
}

// Validate checks that the document carries the fields the separator needs.
// Pressure validity against the saturation table is left to the flash kernel;
// here we only reject obviously malformed input (negative flow, NaN).
func (d Document) Validate() error {
	if d.TotalMassFlow < 0 {
		return fmt.Errorf("%w: total_mass_flow must be non-negative", ErrBadDocument)
	}
	if d.SeparatorPressure <= 0 {
		return fmt.Errorf("%w: separator_pressure must be positive", ErrBadDocument)
	}
	if nan(d.WellheadEnthalpy) || nan(d.TotalMassFlow) || nan(d.SeparatorPressure) {
		return fmt.Errorf("%w: numeric fields must not be NaN", ErrBadDocument)
	}
	return nil
}

// nan reports whether f is not a number.
func nan(f float64) bool {
	return f != f
}

// Summary is the human-readable report produced after a separator run.
type Summary struct {
	Name      string
	Quality   float64
	SteamFlow float64
	BrineTemp float64
	Pressure  float64
	Enthalpy  float64
	TotalFlow float64
}

// Render returns a plain-text report. Numbers are formatted with a fixed
// width so the CLI output stays aligned across runs.
func (s Summary) Render() string {
	return fmt.Sprintf(
		"well:        %s\n"+
			"separator P:  %.4f MPa\n"+
			"wellhead h:   %.3f kJ/kg\n"+
			"total flow:   %.3f kg/s\n"+
			"flash x:      %.4f\n"+
			"steam flow:   %.4f kg/s\n"+
			"brine temp:   %.2f C\n",
		s.Name, s.Pressure, s.Enthalpy, s.TotalFlow, s.Quality, s.SteamFlow, s.BrineTemp,
	)
}

// AsJSON returns the summary as indented JSON for machine consumers.
func (s Summary) AsJSON() ([]byte, error) {
	return json.MarshalIndent(s, "", "  ")
}
