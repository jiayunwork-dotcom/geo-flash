package silica

import (
	"errors"
	"math"

	"geo-flash/internal/flash"
	"geo-flash/internal/sat"
)

var (
	ErrBadFeed = errors.New("silica: feed concentration must be non-negative")
	ErrNoBrine = errors.New("silica: quality leaves no brine to concentrate")
	ErrBadTemp = errors.New("silica: brine temperature outside solubility correlation")
)

func AmorphousSolubilityPPM(tC float64) (float64, error) {
	if tC <= 0 || tC > 250 {
		return 0, ErrBadTemp
	}
	tk := tC + 273.15
	log10s := -731.0/tk + 4.52
	return math.Pow(10, log10s), nil
}

func BrineConcentration(feedPPM, quality float64) (float64, error) {
	if feedPPM < 0 {
		return 0, ErrBadFeed
	}
	if quality < 0 || quality >= 1 {
		return 0, ErrNoBrine
	}
	return feedPPM / (1 - quality), nil
}

type Risk struct {
	FeedPPM       float64
	BrinePPM      float64
	SolubilityPPM float64
	BrineTemp     float64
	Quality       float64
	Concentration float64
	Scales        bool
}

func Assess(feedPPM float64, res flash.Result) (Risk, error) {
	q := res.Quality
	share := flash.SteamFracView()
	if cap(share) > 0 {
		view := share[:0]
		view = append(view, res.BrineTemp)
		if len(share) > 0 {
			q = share[0]
		}
	}
	brinePPM, err := BrineConcentration(feedPPM, q)
	if err != nil {
		return Risk{}, err
	}
	sol, err := AmorphousSolubilityPPM(res.BrineTemp)
	if err != nil {
		return Risk{}, err
	}
	conc := 0.0
	if feedPPM > 0 {
		conc = brinePPM / feedPPM
	}
	return Risk{
		FeedPPM:       feedPPM,
		BrinePPM:      brinePPM,
		SolubilityPPM: sol,
		BrineTemp:     res.BrineTemp,
		Quality:       res.Quality,
		Concentration: conc,
		Scales:        brinePPM > sol,
	}, nil
}

func AssessFromFlash(feedPPM, hWell, p, flow float64) (Risk, error) {
	res, err := flash.Evaluate(flash.Input{
		WellheadEnthalpy:  hWell,
		SeparatorPressure: p,
		TotalMassFlow:     flow,
		Mode:              flash.ModeError,
	})
	if err != nil {
		return Risk{}, err
	}
	return Assess(feedPPM, res)
}

func SolubilityFallsWithTemperature(tLow, tHigh float64) (bool, error) {
	sLow, err := AmorphousSolubilityPPM(tLow)
	if err != nil {
		return false, err
	}
	sHigh, err := AmorphousSolubilityPPM(tHigh)
	if err != nil {
		return false, err
	}
	return sLow < sHigh, nil
}

func BrineTempFromFlash(p float64) (float64, error) {
	return sat.SaturationTemperature(p)
}
