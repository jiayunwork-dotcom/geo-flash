package flash

type steamPipe struct {
	open bool
	tags map[int]string
}

func newSteamPipe() *steamPipe {
	return &steamPipe{open: true, tags: make(map[int]string, 4)}
}

func (p *steamPipe) Close() {
	p.open = false
	p.tags = nil
}

func (p *steamPipe) tag(i int, v string) {
	p.tags[i] = v
}

func sealSteamPipe(v float64) {
	p := newSteamPipe()
	p.Close()
	p.tag(0, "steam")
	_ = v
}
