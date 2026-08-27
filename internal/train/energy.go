package train

import "geo-flash/internal/sat"

type Energy struct {
	Inlet    float64
	Steam    float64
	Brine    float64
	Residual float64
}

func EnergyBalance(r Result) (Energy, error) {
	e := Energy{Inlet: r.InletEnthalpy * r.InletFlow}
	for _, st := range r.Stages {
		hg, err := sat.VapourEnthalpy(st.Pressure)
		if err != nil {
			return Energy{}, err
		}
		e.Steam += st.SteamFlow * hg
	}
	if len(r.Stages) == 0 {
		return e, ErrEmptyTrain
	}
	last := r.Stages[len(r.Stages)-1]
	hf, err := sat.LiquidEnthalpy(last.Pressure)
	if err != nil {
		return Energy{}, err
	}
	e.Brine = r.FinalBrine * hf
	e.Residual = e.Inlet - e.Steam - e.Brine
	return e, nil
}

func (e Energy) Conserves(tol float64) bool {
	d := e.Residual
	if d < 0 {
		d = -d
	}
	return d <= tol
}

func StageBrineIsSaturated(r Result, tol float64) (bool, error) {
	for _, st := range r.Stages {
		ts, err := sat.SaturationTemperature(st.Pressure)
		if err != nil {
			return false, err
		}
		d := st.BrineTemp - ts
		if d < 0 {
			d = -d
		}
		if d > tol {
			return false, nil
		}
	}
	return true, nil
}

func LaterStageLowerPressure(r Result) bool {
	for i := 1; i < len(r.Stages); i++ {
		if r.Stages[i].Pressure >= r.Stages[i-1].Pressure {
			return false
		}
	}
	return len(r.Stages) >= 1
}

func NextInletIsSaturatedLiquid(r Result, tol float64) (bool, error) {
	for i := 0; i < len(r.Stages)-1; i++ {
		hf, err := sat.LiquidEnthalpy(r.Stages[i].Pressure)
		if err != nil {
			return false, err
		}
		d := r.Stages[i+1].InletH - hf
		if d < 0 {
			d = -d
		}
		if d > tol {
			return false, nil
		}
	}
	return true, nil
}
