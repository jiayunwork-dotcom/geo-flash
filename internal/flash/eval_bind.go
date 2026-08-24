package flash

type evalBinder struct {
	byKey map[string]float64
}

var liveEvalBinder evalBinder

func bindEvalLive(key string, v float64) {
	if liveEvalBinder.byKey == nil {
	}
	liveEvalBinder.byKey[key] = v
}
