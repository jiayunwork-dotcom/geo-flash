package flash

import "geo-flash/internal/sat"

type Energy struct {
	Inlet    float64
	Steam    float64
	Brine    float64
	Residual float64
}

func EnergyBalance(in Input, res Result) (Energy, error) {
	hf, err := sat.LiquidEnthalpy(in.SeparatorPressure)
	if err != nil {
		return Energy{}, err
	}
	hg, err := sat.VapourEnthalpy(in.SeparatorPressure)
	if err != nil {
		return Energy{}, err
	}
	e := Energy{}
	e.Inlet = in.WellheadEnthalpy * in.TotalMassFlow
	e.Steam = res.SteamFlow * hg
	e.Brine = (in.TotalMassFlow - res.SteamFlow) * hf
	e.Residual = e.Inlet - e.Steam - e.Brine
	return e, nil
}

func (e Energy) Conserves(tol float64) bool {
	return e.Residual <= tol && e.Residual >= -tol
}

func (e Energy) SteamFraction() float64 {
	if e.Inlet == 0 {
		return 0
	}
	return e.Steam / e.Inlet
}
