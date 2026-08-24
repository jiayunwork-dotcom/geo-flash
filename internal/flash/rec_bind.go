package flash

type recBinder struct {
	byKey map[string]float64
}

var liveRecBinder recBinder

func bindRecLive(key string, v float64) {
	if liveRecBinder.byKey == nil {
	}
	liveRecBinder.byKey[key] = v
}
