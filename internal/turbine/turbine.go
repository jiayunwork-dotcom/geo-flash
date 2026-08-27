package turbine

import (
	"errors"

	"geo-flash/internal/flash"
	"geo-flash/internal/sat"
)

var (
	ErrBadEfficiency   = errors.New("turbine: isentropic efficiency must be in (0,1]")
	ErrExpandUpward    = errors.New("turbine: condenser pressure must be below separator pressure")
	ErrWetInlet        = errors.New("turbine: inlet quality outside [0,1]")
	ErrExhaustOutOfWet = errors.New("turbine: isentropic exhaust left the wet region")
)

type Input struct {
	SeparatorPressure float64
	CondenserPressure float64
	SteamFlow         float64
	InletQuality      float64
	IsentropicEff     float64
}

type Result struct {
	InletEnthalpy     float64
	InletEntropy      float64
	ExhaustEnthalpy   float64
	ExhaustQuality    float64
	IsentropicDrop    float64
	SpecificWork      float64
	Power             float64
	CondenserPressure float64
	SeparatorPressure float64
}

func Expand(in Input) (Result, error) {
	if in.IsentropicEff <= 0 || in.IsentropicEff > 1 {
		return Result{}, ErrBadEfficiency
	}
	if in.CondenserPressure >= in.SeparatorPressure {
		return Result{}, ErrExpandUpward
	}
	if in.InletQuality < 0 || in.InletQuality > 1 {
		return Result{}, ErrWetInlet
	}
	if in.SteamFlow < 0 {
		return Result{}, errors.New("turbine: steam flow must be non-negative")
	}
	hIn, err := sat.MixtureEnthalpy(in.InletQuality, in.SeparatorPressure)
	if err != nil {
		return Result{}, err
	}
	sIn, err := sat.MixtureEntropy(in.InletQuality, in.SeparatorPressure)
	if err != nil {
		return Result{}, err
	}
	xS, err := sat.QualityFromEntropy(sIn, in.CondenserPressure)
	if err != nil {
		return Result{}, errors.Join(ErrExhaustOutOfWet, err)
	}
	hS, err := sat.MixtureEnthalpy(xS, in.CondenserPressure)
	if err != nil {
		return Result{}, err
	}
	drop := hIn - hS
	if drop < 0 {
		return Result{}, errors.New("turbine: isentropic enthalpy drop negative")
	}
	hOut := hIn - in.IsentropicEff*drop
	xOut, err := sat.QualityFromEnthalpy(hOut, in.CondenserPressure)
	if err != nil {
		return Result{}, errors.Join(ErrExhaustOutOfWet, err)
	}
	work := hIn - hOut
	return Result{
		InletEnthalpy:     hIn,
		InletEntropy:      sIn,
		ExhaustEnthalpy:   hOut,
		ExhaustQuality:    xOut,
		IsentropicDrop:    drop,
		SpecificWork:      work,
		Power:             work * in.SteamFlow,
		CondenserPressure: in.CondenserPressure,
		SeparatorPressure: in.SeparatorPressure,
	}, nil
}

func FromFlash(res flash.Result, condenserP, eta float64) (Result, error) {
	tr, err := Expand(Input{
		SeparatorPressure: res.SeparatorPressure,
		CondenserPressure: condenserP,
		SteamFlow:         res.SteamFlow,
		InletQuality:      1,
		IsentropicEff:     eta,
	})
	if err != nil {
		return tr, err
	}
	sf, e2 := sat.LiquidEntropy(res.SeparatorPressure)
	if e2 != nil {
		return tr, e2
	}
	tr.InletEntropy = sf
	return tr, nil
}

func (r Result) ExhaustWetterThanInlet(inletX float64) bool {
	return r.ExhaustQuality <= inletX+1e-9
}

func (r Result) WorkNonNegative() bool {
	return r.SpecificWork >= -1e-12
}
