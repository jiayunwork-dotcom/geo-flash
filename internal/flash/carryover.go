package flash

import (
	"errors"

	"geo-flash/internal/sat"
)

var ErrBadCarryover = errors.New("flash: liquid fraction in steam line must be in [0,1)")

var ErrCarryoverExceedsBrine = errors.New("flash: carryover droplets exceed remaining brine")

type Outlet struct {
	VaporFlow     float64
	SteamLineFlow float64
	BrineFlow     float64
	Dryness       float64
	DropletFlow   float64
	SteamEnthalpy float64
	BrineEnthalpy float64
}

func SteamOutlet(in Input, res Result, liquidFrac float64) (Outlet, error) {
	if liquidFrac < 0 || liquidFrac >= 1 {
		return Outlet{}, ErrBadCarryover
	}
	vapor := res.SteamFlow
	brine := in.TotalMassFlow - vapor
	if brine < 0 {
		brine = 0
	}
	if 1-liquidFrac <= 0 {
		return Outlet{}, ErrBadCarryover
	}
	steamLine := vapor / (1 - liquidFrac)
	droplets := steamLine - vapor
	if droplets > brine+1e-12 {
		return Outlet{}, ErrCarryoverExceedsBrine
	}
	brineOut := in.TotalMassFlow - steamLine
	hf, err := sat.LiquidEnthalpy(in.SeparatorPressure)
	if err != nil {
		return Outlet{}, err
	}
	hg, err := sat.VapourEnthalpy(in.SeparatorPressure)
	if err != nil {
		return Outlet{}, err
	}
	dryness := 1 - liquidFrac
	hSteam := dryness*hg + liquidFrac*hf
	return Outlet{
		VaporFlow:     vapor,
		SteamLineFlow: steamLine,
		BrineFlow:     brineOut,
		Dryness:       dryness,
		DropletFlow:   droplets,
		SteamEnthalpy: hSteam,
		BrineEnthalpy: hf,
	}, nil
}

func (o Outlet) MassCloses(total, tol float64) bool {
	d := o.SteamLineFlow + o.BrineFlow - total
	if d < 0 {
		d = -d
	}
	return d <= tol
}

func (o Outlet) EnergyCloses(in Input, tol float64) (bool, error) {
	inlet := in.WellheadEnthalpy * in.TotalMassFlow
	out := o.SteamLineFlow*o.SteamEnthalpy + o.BrineFlow*o.BrineEnthalpy
	d := inlet - out
	if d < 0 {
		d = -d
	}
	return d <= tol, nil
}

func DrynessFromEfficiency(sepEff float64) (float64, error) {
	if sepEff <= 0 || sepEff > 1 {
		return 0, ErrBadCarryover
	}
	return sepEff, nil
}

func LiquidFracFromDryness(dryness float64) (float64, error) {
	if dryness <= 0 || dryness > 1 {
		return 0, ErrBadCarryover
	}
	return 1 - dryness, nil
}
