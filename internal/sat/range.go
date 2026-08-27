package sat

func LinearSpaces(lo, hi float64, n int) []float64 {
	if n < 2 || hi <= lo {
		return []float64{lo, hi}
	}
	out := make([]float64, n)
	step := (hi - lo) / float64(n-1)
	for i := 0; i < n; i++ {
		out[i] = lo + float64(i)*step
	}
	return out
}

func Covered(ps []float64) bool {
	lo, hi := bounds()
	for _, p := range ps {
		if p < lo || p > hi {
			return false
		}
	}
	return true
}

func InteriorPressure() float64 {
	best := table[0].P
	bestW := 0.0
	for i := 0; i < len(table)-1; i++ {
		w := table[i+1].P - table[i].P
		if w > bestW {
			bestW = w
			best = (table[i].P + table[i+1].P) / 2
		}
	}
	return best
}

func Endpoints() (float64, float64) {
	return bounds()
}

func Step(perGap int) []float64 {
	if perGap < 1 {
		perGap = 1
	}
	var out []float64
	for i := 0; i < len(table)-1; i++ {
		lo := table[i].P
		hi := table[i+1].P
		out = append(out, lo)
		for k := 1; k <= perGap; k++ {
			t := float64(k) / float64(perGap+1)
			out = append(out, lo+t*(hi-lo))
		}
	}
	out = append(out, table[len(table)-1].P)
	return out
}
