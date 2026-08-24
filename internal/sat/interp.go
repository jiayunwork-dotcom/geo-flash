package sat

// interpolation is a small helper type carrying the two bracketing rows and
// the fractional position t in [0,1] between them. It keeps the linear
// interpolation math in one place so every property column uses the same
// weighting and rounding policy.
type interpolation struct {
	lo Point
	hi Point
	t  float64
}

// bracket builds an interpolation for pressure p, assuming p is already
// validated and inside the covered span.
func bracket(p float64) interpolation {
	i, j := NearestRows(p)
	lo, hi := table[i], table[j]
	if lo.P == hi.P {
		return interpolation{lo: lo, hi: hi, t: 0}
	}
	t := (p - lo.P) / (hi.P - lo.P)
	return interpolation{lo: lo, hi: hi, t: t}
}

// at resolves a column using the bracketing rows.
func (it interpolation) at(col func(Point) float64) float64 {
	return col(it.lo) + it.t*(col(it.hi)-col(it.lo))
}

// LiquidEnthalpyExact returns h_f at p without allocating, used by internal
// cross-checks. It mirrors LiquidEnthalpy but is the low-level primitive.
func liquidEnthalpyExact(p float64) float64 {
	return bracket(p).at(func(pt Point) float64 { return pt.HF })
}

// VapourEnthalpyExact returns h_g at p without the public error wrapping.
func vapourEnthalpyExact(p float64) float64 {
	return bracket(p).at(func(pt Point) float64 { return pt.HG })
}

// SaturationTemperatureExact returns T_sat at p without the public error wrap.
func saturationTemperatureExact(p float64) float64 {
	return bracket(p).at(func(pt Point) float64 { return pt.T })
}

// midpoint returns the pressure exactly halfway between the bracketing rows.
// Useful for unit tests that need a known interior pressure.
func (it interpolation) midpoint() float64 {
	return (it.lo.P + it.hi.P) / 2
}

// spanWidth returns the pressure distance between the bracketing rows.
func (it interpolation) spanWidth() float64 {
	return it.hi.P - it.lo.P
}
