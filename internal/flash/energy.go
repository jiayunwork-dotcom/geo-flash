package flash

import "geo-flash/internal/sat"

// Energy carries the inlet and outlet enthalpy flows for a separator, in kW
// when the mass flow is in kg/s and enthalpies in kJ/kg.
type Energy struct {
	Inlet    float64
	Steam    float64
	Brine    float64
	Residual float64
}

// EnergyBalance computes the enthalpy power split for a result. The inlet
// power is h_w * m_total. The steam carries x*m_total*h_g and the brine
// carries (1-x)*m_total*h_f. The residual is the difference and should be
// (numerically) zero when the quality relation is satisfied.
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

// Conserves reports whether the enthalpy balance closes within tol (in kW).
func (e Energy) Conserves(tol float64) bool {
	return e.Residual <= tol && e.Residual >= -tol
}

// SteamFraction returns the steam-side share of the inlet enthalpy power.
func (e Energy) SteamFraction() float64 {
	if e.Inlet == 0 {
		return 0
	}
	return e.Steam / e.Inlet
}
