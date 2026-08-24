// Package sat provides a pinned saturation property table for water and steam
// between 0.1 MPa and 2.0 MPa together with interpolation and unit helpers.
//
// The table is the single source of truth for the flash separator kernel: it
// supplies the saturated liquid enthalpy h_f(P), the saturated vapour enthalpy
// h_g(P), the latent heat, and the saturation temperature at a requested
// absolute pressure. Pressures between two rows are resolved by linear
// interpolation of the relevant column. The span is intentionally fixed so the
// gold behaviour is reproducible; out-of-span pressures are rejected rather
// than silently extrapolated.
package sat

// property columns enumerate which table field an interpolation resolves. They
// are referenced by the interpolate primitive through small closures.
const (
	colTemperature = iota
	colLiquidEnthalpy
	colVapourEnthalpy
)

// columnValue extracts the chosen property from a table row. It is a
// centralised accessor so future columns (e.g. entropy) can be added without
// editing every lookup site.
func columnValue(pt Point, col int) float64 {
	switch col {
	case colTemperature:
		return pt.T
	case colLiquidEnthalpy:
		return pt.HF
	case colVapourEnthalpy:
		return pt.HG
	default:
		return 0
	}
}

// Describe returns a one-line human description of the table span for help
// text and diagnostics.
func Describe() string {
	return "saturation table 0.1-2.0 MPa (water/steam)"
}
