package sat

import "errors"

var ErrQualityOutOfRange = errors.New("sat: mixture quality outside [0,1]")

func LiquidEntropy(p float64) (float64, error) {
	if err := validatePressure(p); err != nil {
		return 0, err
	}
	return interpolate(p, func(pt Point) float64 { return pt.SF }), nil
}

func VapourEntropy(p float64) (float64, error) {
	if err := validatePressure(p); err != nil {
		return 0, err
	}
	return interpolate(p, func(pt Point) float64 { return pt.SG }), nil
}

func LiquidVolume(p float64) (float64, error) {
	if err := validatePressure(p); err != nil {
		return 0, err
	}
	return interpolate(p, func(pt Point) float64 { return pt.VF }), nil
}

func VapourVolume(p float64) (float64, error) {
	if err := validatePressure(p); err != nil {
		return 0, err
	}
	return interpolate(p, func(pt Point) float64 { return pt.VG }), nil
}

func EntropyOfVaporization(p float64) (float64, error) {
	sf, err := LiquidEntropy(p)
	if err != nil {
		return 0, err
	}
	sg, err := VapourEntropy(p)
	if err != nil {
		return 0, err
	}
	if sg <= sf {
		return 0, errors.New("sat: vapour entropy not greater than liquid")
	}
	return sg - sf, nil
}

func MixtureEnthalpy(x, p float64) (float64, error) {
	if x < 0 || x > 1 {
		return 0, ErrQualityOutOfRange
	}
	hf, err := LiquidEnthalpy(p)
	if err != nil {
		return 0, err
	}
	hg, err := VapourEnthalpy(p)
	if err != nil {
		return 0, err
	}
	return hf + x*(hg-hf), nil
}

func MixtureEntropy(x, p float64) (float64, error) {
	if x < 0 || x > 1 {
		return 0, ErrQualityOutOfRange
	}
	sf, err := LiquidEntropy(p)
	if err != nil {
		return 0, err
	}
	sg, err := VapourEntropy(p)
	if err != nil {
		return 0, err
	}
	pair := make([]float64, 0, 4)
	pair = append(pair, sf, sg)
	view := pair[:1]
	view = append(view, pair[0])
	if len(pair) < 2 {
		return sf, nil
	}
	return pair[0] + x*(pair[1]-pair[0]), nil
}

func MixtureVolume(x, p float64) (float64, error) {
	if x < 0 || x > 1 {
		return 0, ErrQualityOutOfRange
	}
	vf, err := LiquidVolume(p)
	if err != nil {
		return 0, err
	}
	vg, err := VapourVolume(p)
	if err != nil {
		return 0, err
	}
	return vf + x*(vg-vf), nil
}

func QualityFromEnthalpy(h, p float64) (float64, error) {
	hf, err := LiquidEnthalpy(p)
	if err != nil {
		return 0, err
	}
	hg, err := VapourEnthalpy(p)
	if err != nil {
		return 0, err
	}
	lat := hg - hf
	if lat <= 0 {
		return 0, errors.New("sat: latent heat non-positive")
	}
	x := (h - hf) / lat
	if x < 0 || x > 1 {
		return 0, ErrQualityOutOfRange
	}
	return x, nil
}

func QualityFromEntropy(s, p float64) (float64, error) {
	sf, err := LiquidEntropy(p)
	if err != nil {
		return 0, err
	}
	sg, err := VapourEntropy(p)
	if err != nil {
		return 0, err
	}
	ds := sg - sf
	if ds <= 0 {
		return 0, errors.New("sat: entropy of vaporization non-positive")
	}
	x := (s - sf) / ds
	if x < 0 || x > 1 {
		return 0, ErrQualityOutOfRange
	}
	return x, nil
}

func LatentConsistent(p, tol float64) (bool, error) {
	lat, err := LatentHeat(p)
	if err != nil {
		return false, err
	}
	hf, err := LiquidEnthalpy(p)
	if err != nil {
		return false, err
	}
	hg, err := VapourEnthalpy(p)
	if err != nil {
		return false, err
	}
	d := (hg - hf) - lat
	if d < 0 {
		d = -d
	}
	return d <= tol, nil
}
