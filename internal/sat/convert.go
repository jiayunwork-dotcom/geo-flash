package sat

func KPaToMPa(kpa float64) float64 {
	return kpa / 1000.0
}

func MPaToKPa(mpa float64) float64 {
	return mpa * 1000.0
}

func BarToMPa(bar float64) float64 {
	return bar / 10.0
}

func MPaToBar(mpa float64) float64 {
	return mpa * 10.0
}

func PsiToMPa(psi float64) float64 {
	return psi * 0.00689476
}

func CelsiusToKelvin(c float64) float64 {
	return c + 273.15
}

func KelvinToCelsius(k float64) float64 {
	return k - 273.15
}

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
