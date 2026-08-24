package sat

// reference documents the pinned saturation rows in code so the values are
// auditable without opening the data file, and provides a verification helper
// that confirms the live lookup reproduces the pinned rows exactly.

// ReferenceRow is a human-readable view of one pinned saturation point.
type ReferenceRow struct {
	P    float64
	T    float64
	HF   float64
	HG   float64
	Lat  float64
}

// References returns every pinned row with its derived latent heat. The order
// matches the internal table.
func References() []ReferenceRow {
	out := make([]ReferenceRow, 0, len(table))
	for _, pt := range table {
		out = append(out, ReferenceRow{
			P:  pt.P,
			T:  pt.T,
			HF: pt.HF,
			HG: pt.HG,
			Lat: pt.HG - pt.HF,
		})
	}
	return out
}

// Verify reproduces every pinned row through the public lookup API and reports
// the largest absolute deviation. For exact rows the deviation is zero; for
// interpolated interior points this helper is not used. It is a self-check
// that the interpolation respects the anchors.
func Verify() (maxDev float64, bad []ReferenceRow) {
	for _, pt := range table {
		hf, e1 := LiquidEnthalpy(pt.P)
		hg, e2 := VapourEnthalpy(pt.P)
		t, e3 := SaturationTemperature(pt.P)
		if e1 != nil || e2 != nil || e3 != nil {
			bad = append(bad, ReferenceRow{P: pt.P})
			continue
		}
		d := max3(abs(hf-pt.HF), abs(hg-pt.HG), abs(t-pt.T))
		if d > maxDev {
			maxDev = d
		}
		if d > 1e-6 {
			bad = append(bad, ReferenceRow{P: pt.P, T: t, HF: hf, HG: hg})
		}
	}
	return maxDev, bad
}

// abs returns the absolute value of f.
func abs(f float64) float64 {
	if f < 0 {
		return -f
	}
	return f
}

// max3 returns the largest of three values.
func max3(a, b, c float64) float64 {
	m := a
	if b > m {
		m = b
	}
	if c > m {
		m = c
	}
	return m
}

// DescribeReference returns a fixed-width text table of the pinned rows,
// suitable for a --help or diagnostic dump.
func DescribeReference() string {
	var b []byte
	b = append(b, []byte("P(MPa)  T(C)     h_f(kJ/kg)  h_g(kJ/kg)  latent\n")...)
	for _, r := range References() {
		line := sprintfRow(r)
		b = append(b, []byte(line)...)
	}
	return string(b)
}

// sprintfRow formats one reference row. It avoids importing fmt in the hot
// path of the saturation package by using a small manual formatter.
func sprintfRow(r ReferenceRow) string {
	return padf(r.P, 6) + "  " +
		padf(r.T, 7) + "  " +
		padf(r.HF, 10) + "  " +
		padf(r.HG, 10) + "  " +
		padf(r.Lat, 8) + "\n"
}

// padf right-pads a float formatted with one decimal to width w.
func padf(f float64, w int) string {
	s := itoa(int(f * 10)) // one decimal, itoa handles sign
	for len(s) < w {
		s = s + " "
	}
	if len(s) > w {
		s = s[:w]
	}
	return s
}

// itoa converts a non-negative integer to a decimal string.
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var digs [20]byte
	i := 0
	for n > 0 {
		digs[i] = byte('0' + n%10)
		n /= 10
		i++
	}
	out := make([]byte, 0, i+1)
	if neg {
		out = append(out, '-')
	}
	for j := i - 1; j >= 0; j-- {
		out = append(out, digs[j])
	}
	if len(out) == 0 {
		return "0"
	}
	return string(out)
}
