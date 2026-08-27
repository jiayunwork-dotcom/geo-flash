package flash

import "errors"

var ErrBadNCG = errors.New("flash: non-condensable mass fraction must be in [0,1)")

type NCGSplit struct {
	WaterVaporFlow float64
	NCGFlow        float64
	VaporTotal     float64
	BrineFlow      float64
	WaterQuality   float64
}

func SplitNCG(in Input, res Result, yNCG float64) (NCGSplit, error) {
	if yNCG < 0 || yNCG >= 1 {
		return NCGSplit{}, ErrBadNCG
	}
	ncg := yNCG * in.TotalMassFlow
	waterTotal := in.TotalMassFlow - ncg
	if waterTotal < 0 {
		return NCGSplit{}, ErrBadNCG
	}
	waterVapor := res.Quality * waterTotal
	if waterVapor > waterTotal {
		waterVapor = waterTotal
	}
	brine := waterTotal - waterVapor
	return NCGSplit{
		WaterVaporFlow: waterVapor,
		NCGFlow:        ncg,
		VaporTotal:     waterVapor + ncg,
		BrineFlow:      brine,
		WaterQuality:   res.Quality,
	}, nil
}

func (s NCGSplit) MassCloses(total, tol float64) bool {
	d := s.VaporTotal + s.BrineFlow - total
	if d < 0 {
		d = -d
	}
	return d <= tol
}

func (s NCGSplit) WaterVaporReduced(plainSteam float64) bool {
	return s.WaterVaporFlow <= plainSteam+1e-12
}

func EffectiveSteamFraction(x, yNCG float64) (float64, error) {
	if yNCG < 0 || yNCG >= 1 {
		return 0, ErrBadNCG
	}
	if x < 0 || x > 1 {
		return 0, ErrQualityOutOfRange
	}
	return x*(1-yNCG) + yNCG, nil
}
