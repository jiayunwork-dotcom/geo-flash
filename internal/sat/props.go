package sat

// props provides a couple of derived saturated-water properties that the flash
// report may quote: the liquid specific heat proxy and the vapour density
// proxy. These are coarse linear estimates anchored on the table endpoints and
// are clearly documented as approximate; they are not used by the quality
// balance itself.

// LiquidHeatCapacity returns an approximate saturated-liquid specific heat in
// kJ/(kg*K) at pressure p, estimated from the enthalpy rise between the
// lowest temperature and p. It is a reporting aid, not part of the flash math.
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

// VapourDensityProxy returns an approximate saturated-vapour density in
// kg/m^3 at pressure p using the ideal-gas relation with steam R = 0.4615
// kJ/(kg*K) and the saturation temperature. It is a rough report figure.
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

// LiquidDensityProxy returns an approximate saturated-liquid density in
// kg/m^3 at pressure p using a simple cold-water correction for temperature.
// Anchored near 958 kg/m^3 at 100 C and 1000 kg/m^3 at 0 C.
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
	return 1000.0 - (t / 100.0) * 4.2, nil
}
