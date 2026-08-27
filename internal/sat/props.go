package sat

func LiquidHeatCapacity(p float64) (float64, error) {
	if err := validatePressure(p); err != nil {
		return 0, err
	}
	t, err := SaturationTemperature(p)
	if err != nil {
		return 0, err
	}
	hf, err := LiquidEnthalpy(p)
	if err != nil {
		return 0, err
	}
	refT := table[0].T
	refH := table[0].HF
	if t <= refT {
		return 4.18, nil
	}
	return (hf - refH) / (t - refT), nil
}

func VapourDensityProxy(p float64) (float64, error) {
	if err := validatePressure(p); err != nil {
		return 0, err
	}
	t, err := SaturationTemperature(p)
	if err != nil {
		return 0, err
	}
	k := CelsiusToKelvin(t)
	mpa := p
	pa := mpa * 1e6
	const R = 461.5
	if k <= 0 {
		return 0, nil
	}
	return pa / (R * k), nil
}

func LiquidDensityProxy(p float64) (float64, error) {
	if err := validatePressure(p); err != nil {
		return 0, err
	}
	t, err := SaturationTemperature(p)
	if err != nil {
		return 0, err
	}
	if t <= 0 {
		return 1000.0, nil
	}
	return 1000.0 - (t/100.0)*4.2, nil
}
