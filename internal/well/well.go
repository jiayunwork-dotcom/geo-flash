package well

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

type Document struct {
	Name              string  `json:"name"`
	WellheadEnthalpy  float64 `json:"wellhead_enthalpy"`
	TotalMassFlow     float64 `json:"total_mass_flow"`
	SeparatorPressure float64 `json:"separator_pressure"`
	ClampQuality      bool    `json:"clamp_quality"`
}

var ErrBadDocument = errors.New("well: invalid document")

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
		return doc, err
	}
	return doc, nil
}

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

func nan(f float64) bool {
	return f != f
}

type Summary struct {
	Name      string
	Quality   float64
	SteamFlow float64
	BrineTemp float64
	Pressure  float64
	Enthalpy  float64
	TotalFlow float64
}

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

func (s Summary) AsJSON() ([]byte, error) {
	return json.MarshalIndent(s, "", "  ")
}
