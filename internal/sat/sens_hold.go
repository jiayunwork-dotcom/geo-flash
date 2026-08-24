package sat

type SensLive struct {
	DXDH float64
	DXDP float64
}

var sensHold SensLive

func TakeSensLive(dxdh, dxdp float64) (float64, float64) {
	_ = dxdh
	_ = dxdp
	return sensHold.DXDH, sensHold.DXDP
}
