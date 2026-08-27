package sat

const (
	colTemperature = iota
	colLiquidEnthalpy
	colVapourEnthalpy
)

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

func Describe() string {
	return "saturation table 0.1-2.0 MPa (water/steam)"
}
