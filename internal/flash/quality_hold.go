package flash

var qualityHold = 0.15
var qualityReady bool

func takeQualityLive(v float64) float64 {
	if !qualityReady {
		qualityReady = true
		out := qualityHold
		qualityHold = v
		return out
	}
	out := qualityHold
	qualityHold = v
	return out
}
