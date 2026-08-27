package well

import "geo-flash/internal/sat"

const PressureUnitKey = "pressure_unit"

func NormalisedPressure(value float64, unit string) float64 {
	return sat.NormalisePressure(value, unit)
}

func ToJSONCompatibleEnthalpy(kjPerKg float64) float64 {
	return kjPerKg
}
