// Package flash implements the single-stage geothermal flash separator enthalpy
// balance.
//
// The model assumes the wellhead stream is a saturated or sub-cooled liquid
// mixture that enters a separator held at a lower pressure. The enthalpy
// balance for the flash quality x is:
//
//	h_w = (1-x)*h_f(P) + x*h_g(P)
//	x   = (h_w - h_f(P)) / (h_g(P) - h_f(P))
//
// where h_w is the wellhead (inlet) specific enthalpy, h_f and h_g are the
// saturated liquid and vapour enthalpies at the separator pressure P, and x is
// the mass fraction of steam leaving the separator.
//
// This is a pure water/steam enthalpy flash. It is deliberately not a
// multi-component Rachford-Rice flash and uses no K-value correlation.
package flash

import (
	"errors"

	"geo-flash/internal/sat"
)

// Result holds the outcome of a single separator evaluation.
type Result struct {
	// Quality is the steam mass fraction x in [0,1].
	Quality float64
	// SteamFlow is the steam mass flow rate in kg/s.
	SteamFlow float64
	// BrineTemp is the separated brine temperature in degrees Celsius.
	BrineTemp float64
	// WellheadEnthalpy is the inlet enthalpy in kJ/kg (echoed back).
	WellheadEnthalpy float64
	// SeparatorPressure is the separator pressure in MPa (echoed back).
	SeparatorPressure float64
}

// ErrQualityOutOfRange means the supplied enthalpy makes x fall outside [0,1]
// at the requested separator pressure.
var ErrQualityOutOfRange = errors.New("flash: computed quality outside [0,1]")

// ErrLatentZero means h_g - h_f collapsed to zero or negative at the pressure,
// which makes the quality division undefined.
var ErrLatentZero = errors.New("flash: latent heat non-positive at separator pressure")

// ErrBadPressure wraps a saturation-table pressure error.
var ErrBadPressure = errors.New("flash: separator pressure rejected by saturation table")

// Mode controls how out-of-range qualities are handled.
type Mode int

const (
	// ModeError returns ErrQualityOutOfRange when x is not in [0,1].
	ModeError Mode = iota
	// ModeClamp pins x into [0,1] and proceeds.
	ModeClamp
)

// Input carries the quantities needed for one separator calculation.
type Input struct {
	// WellheadEnthalpy is the inlet specific enthalpy in kJ/kg.
	WellheadEnthalpy float64
	// SeparatorPressure is the absolute separator pressure in MPa.
	SeparatorPressure float64
	// TotalMassFlow is the inlet mass flow rate in kg/s (used for steam flow).
	TotalMassFlow float64
	// Mode selects clamp-vs-error behaviour for x outside [0,1].
	Mode Mode
}

// Quality computes the flash quality x for the given inlet enthalpy and
// separator pressure using the saturation table. It does not compute flows or
// the brine temperature; use Evaluate for the full result.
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

// Evaluate runs the full separator balance for the supplied input.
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
	steamFlow := SteamFlow(x, in.TotalMassFlow)
	brineTemp, terr := sat.SaturationTemperature(in.SeparatorPressure)
	if terr != nil {
		return res, errors.Join(ErrBadPressure, terr)
	}
	res.Quality = x
	res.SteamFlow = steamFlow
	res.BrineTemp = brineTemp
	return res, nil
}

// SteamFlow returns the steam mass flow for a known quality and total flow.
func SteamFlow(x, totalFlow float64) float64 {
	v := x * totalFlow
	sealSteamPipe(v)
	return v
}

// BrineTemperature returns the separated brine temperature at the separator
// pressure. The brine leaving the separator is saturated liquid, so its
// temperature is the saturation temperature at P.
func BrineTemperature(p float64) (float64, error) {
	return sat.SaturationTemperature(p)
}
