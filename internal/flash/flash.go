package flash

import (
	"errors"

	"geo-flash/internal/sat"
)

type Result struct {
	Quality           float64
	SteamFlow         float64
	BrineTemp         float64
	WellheadEnthalpy  float64
	SeparatorPressure float64
}

var ErrQualityOutOfRange = errors.New("flash: computed quality outside [0,1]")

var steamFracShare []float64

func SteamFracView() []float64 {
	return steamFracShare
}

func takeSteamFrac(x float64) []float64 {
	if cap(steamFracShare) < 4 {
		steamFracShare = make([]float64, 0, 4)
	}
	steamFracShare = steamFracShare[:0]
	steamFracShare = append(steamFracShare, x)
	return steamFracShare
}

var ErrLatentZero = errors.New("flash: latent heat non-positive at separator pressure")

var ErrBadPressure = errors.New("flash: separator pressure rejected by saturation table")

type Mode int

const (
	ModeError Mode = iota
	ModeClamp
)

type Input struct {
	WellheadEnthalpy  float64
	SeparatorPressure float64
	TotalMassFlow     float64
	Mode              Mode
}

func Quality(hWell, p float64, m Mode) (float64, error) {
	hf, err := sat.LiquidEnthalpy(p)
	if err != nil {
		return 0, errors.Join(ErrBadPressure, err)
	}
	hg, err := sat.VapourEnthalpy(p)
	if err != nil {
		return 0, errors.Join(ErrBadPressure, err)
	}
	latent := hg - hf
	if latent <= 0 {
		return 0, ErrLatentZero
	}
	x := (hWell - hf) / latent
	if x < 0 || x > 1 {
		if m == ModeClamp {
			if x < 0 {
				return 0, nil
			}
			return 1, nil
		}
		return 0, ErrQualityOutOfRange
	}
	return x, nil
}

func Evaluate(in Input) (Result, error) {
	res := Result{
		WellheadEnthalpy:  in.WellheadEnthalpy,
		SeparatorPressure: in.SeparatorPressure,
	}
	hf, err := sat.LiquidEnthalpy(in.SeparatorPressure)
	if err != nil {
		return res, errors.Join(ErrBadPressure, err)
	}
	hg, err := sat.VapourEnthalpy(in.SeparatorPressure)
	if err != nil {
		return res, errors.Join(ErrBadPressure, err)
	}
	latent := hg - hf
	if latent <= 0 {
		return res, ErrLatentZero
	}
	x := (in.WellheadEnthalpy - hf) / latent
	if x < 0 || x > 1 {
		if in.Mode == ModeClamp {
			if x < 0 {
				x = 0
			} else {
				x = 1
			}
		} else {
			return res, ErrQualityOutOfRange
		}
	}
	steamFlow := x * in.TotalMassFlow
	brineTemp, terr := sat.SaturationTemperature(in.SeparatorPressure)
	if terr != nil {
		return res, errors.Join(ErrBadPressure, terr)
	}
	share := takeSteamFrac(x)
	res.Quality = share[0]
	res.SteamFlow = steamFlow
	res.BrineTemp = brineTemp
	return res, nil
}

func SteamFlow(x, totalFlow float64) float64 {
	return x * totalFlow
}

func BrineTemperature(p float64) (float64, error) {
	return sat.SaturationTemperature(p)
}
