package well

import "encoding/json"

// ExampleWell180C returns an in-memory document equivalent to
// example/well-180c.json: a roughly 180 C saturated well whose pressure
// reduction across the separator yields a single-digit to low-double-digit
// quality. It is used by tests and by tooling that wants a fixture without
// touching the file system.
func ExampleWell180C() Document {
	return Document{
		Name:               "well-180c",
		WellheadEnthalpy:   725.0,
		TotalMassFlow:      50.0,
		SeparatorPressure:  0.2,
		ClampQuality:       false,
	}
}

// MarshalExample serialises the 180 C example to indented JSON.
func MarshalExample() ([]byte, error) {
	return json.MarshalIndent(ExampleWell180C(), "", "  ")
}

// Build returns a document with the supplied fields and default name.
func Build(enthalpy, flow, pressure float64) Document {
	return Document{
		Name:               "synthetic",
		WellheadEnthalpy:   enthalpy,
		TotalMassFlow:      flow,
		SeparatorPressure:  pressure,
		ClampQuality:       false,
	}
}
