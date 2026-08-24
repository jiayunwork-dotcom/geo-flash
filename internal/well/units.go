package well

// units normalises the well document's pressure field. The on-disk document is
// expected in MPa, but the loader accepts an optional "pressure_unit" key so
// field surveys recorded in kPa or bar do not have to be pre-converted.

import "geo-flash/internal/sat"

// PressureUnitKey is the optional JSON key carrying the pressure unit.
const PressureUnitKey = "pressure_unit"

// NormalisedPressure resolves a pressure value with its unit into MPa using
// the saturation-table converter. Unknown or empty units keep the value as
// MPa.
func NormalisedPressure(value float64, unit string) float64 {
	return sat.NormalisePressure(value, unit)
}

// ToJSONCompatibleEnthalpy is the identity helper kept for symmetry with the
// loader: enthalpy is always kJ/kg on disk and in memory.
func ToJSONCompatibleEnthalpy(kjPerKg float64) float64 {
	return kjPerKg
}
