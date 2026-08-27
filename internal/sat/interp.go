package sat

type interpolation struct {
	lo Point
	hi Point
	t  float64
}

func bracket(p float64) interpolation {
	i, j := NearestRows(p)
	lo, hi := table[i], table[j]
	if lo.P == hi.P {
		return interpolation{lo: lo, hi: hi, t: 0}
	}
	t := (p - lo.P) / (hi.P - lo.P)
	return interpolation{lo: lo, hi: hi, t: t}
}

func (it interpolation) at(col func(Point) float64) float64 {
	return col(it.lo) + it.t*(col(it.hi)-col(it.lo))
}

func liquidEnthalpyExact(p float64) float64 {
	return bracket(p).at(func(pt Point) float64 { return pt.HF })
}

func vapourEnthalpyExact(p float64) float64 {
	return bracket(p).at(func(pt Point) float64 { return pt.HG })
}

func saturationTemperatureExact(p float64) float64 {
	return bracket(p).at(func(pt Point) float64 { return pt.T })
}

func (it interpolation) midpoint() float64 {
	return (it.lo.P + it.hi.P) / 2
}

func (it interpolation) spanWidth() float64 {
	return it.hi.P - it.lo.P
}
