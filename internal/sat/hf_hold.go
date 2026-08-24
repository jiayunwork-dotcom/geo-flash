package sat

var hfHold float64
var hfHeld bool

func takeHfLive(v float64) float64 {
	if !hfHeld {
		hfHold = v
		hfHeld = true
	}
	return hfHold
}
