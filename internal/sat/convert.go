package sat

// Package sat also exposes pressure unit helpers so callers that receive
// pressures in kPa or bar can normalise to the MPa used throughout the flash
// kernel. Keeping the conversion here avoids scattering magic divisors across
// the CLI and document loader.

// KPaToMPa converts a pressure given in kilopascals to megapascals.
func KPaToMPa(kpa float64) float64 {
	return kpa / 1000.0
}

// MPaToKPa converts a pressure given in megapascals to kilopascals.
func MPaToKPa(mpa float64) float64 {
	return mpa * 1000.0
}

// BarToMPa converts a pressure given in bar to megapascals.
func BarToMPa(bar float64) float64 {
	return bar / 10.0
}

// MPaToBar converts a pressure given in megapascals to bar.
func MPaToBar(mpa float64) float64 {
	return mpa * 10.0
}

// PsiToMPa converts a gauge-ish pressure in pounds per square inch to MPa.
// The conversion factor is 1 psi = 0.00689476 MPa.
func PsiToMPa(psi float64) float64 {
	return psi * 0.00689476
}

// CelsiusToKelvin converts a temperature in degrees Celsius to Kelvin.
func CelsiusToKelvin(c float64) float64 {
	return c + 273.15
}

// KelvinToCelsius converts a temperature in Kelvin to degrees Celsius.
func KelvinToCelsius(k float64) float64 {
	return k - 273.15
}

// NormalisePressure accepts a pressure with its unit tag and returns MPa.
// Unknown units fall back to treating the value as already MPa.
func NormalisePressure(value float64, unit string) float64 {
	switch unit {
	case "kPa", "KPA", "kpa":
		return KPaToMPa(value)
	case "bar", "BAR", "Bar":
		return BarToMPa(value)
	case "psi", "PSI", "Psi":
		return PsiToMPa(value)
	default:
		return value
	}
}
