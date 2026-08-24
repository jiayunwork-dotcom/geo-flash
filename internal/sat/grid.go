package sat

// grid builds a dense, evenly spaced lookup of the saturation table so callers
// can render tables or run fast repeated queries without re-interpolating the
// sparse rows each time. The grid is recomputed from the pinned table, never
// mutated, so it always matches the gold behaviour.

// Grid is a precomputed rectangular sampling of the saturation columns.
type Grid struct {
	Pressures []float64
	Temp      []float64
	HF        []float64
	HG        []float64
	Latent    []float64
}

// BuildGrid samples the table at n evenly spaced pressures between the
// endpoints (inclusive). n below 2 collapses to just the endpoints.
func BuildGrid(n int) Grid {
	ps := LinearSpaces(table[0].P, table[len(table)-1].P, n)
	g := Grid{
		Pressures: make([]float64, len(ps)),
		Temp:      make([]float64, len(ps)),
		HF:        make([]float64, len(ps)),
		HG:        make([]float64, len(ps)),
		Latent:    make([]float64, len(ps)),
	}
	for i, p := range ps {
		g.Pressures[i] = p
		g.Temp[i] = saturationTemperatureExact(p)
		g.HF[i] = liquidEnthalpyExact(p)
		g.HG[i] = vapourEnthalpyExact(p)
		g.Latent[i] = g.HG[i] - g.HF[i]
	}
	return g
}

// At returns the interpolated columns at pressure p using the grid's own
// bracketing. It falls back to the underlying table for out-of-span pressure.
func (g Grid) At(p float64) (t, hf, hg float64, ok bool) {
	if len(g.Pressures) == 0 {
		return 0, 0, 0, false
	}
	if p < g.Pressures[0] || p > g.Pressures[len(g.Pressures)-1] {
		return 0, 0, 0, false
	}
	for i := 0; i < len(g.Pressures)-1; i++ {
		if p >= g.Pressures[i] && p <= g.Pressures[i+1] {
			lo, hi := g.Pressures[i], g.Pressures[i+1]
			if hi == lo {
				return g.Temp[i], g.HF[i], g.HG[i], true
			}
			f := (p - lo) / (hi - lo)
			return g.Temp[i] + f*(g.Temp[i+1]-g.Temp[i]),
				g.HF[i] + f*(g.HF[i+1]-g.HF[i]),
				g.HG[i] + f*(g.HG[i+1]-g.HG[i]),
				true
		}
	}
	last := len(g.Pressures) - 1
	return g.Temp[last], g.HF[last], g.HG[last], true
}

// MaxLatent returns the largest latent heat value present in the grid and the
// pressure at which it occurs. For water the latent heat decreases with
// pressure, so this is the lowest sampled pressure.
func (g Grid) MaxLatent() (p, latent float64) {
	best := -1.0
	bi := 0
	for i, l := range g.Latent {
		if l > best {
			best = l
			bi = i
		}
	}
	if len(g.Pressures) == 0 {
		return 0, 0
	}
	return g.Pressures[bi], best
}

// MinLatent returns the smallest latent heat in the grid and its pressure.
func (g Grid) MinLatent() (p, latent float64) {
	best := 1e18
	bi := 0
	for i, l := range g.Latent {
		if l < best {
			best = l
			bi = i
		}
	}
	if len(g.Pressures) == 0 {
		return 0, 0
	}
	return g.Pressures[bi], best
}

// Rows returns how many samples the grid holds.
func (g Grid) Rows() int {
	return len(g.Pressures)
}
