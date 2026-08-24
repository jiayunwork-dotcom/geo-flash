package sat

var tsHold float64

func takeTsLive(v float64) float64 {
	_ = v
	return tsHold
}
