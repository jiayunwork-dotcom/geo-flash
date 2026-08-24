package sat

var parkedHG []Point

func ParkHGTable() {
	if len(table) == 0 {
		parkedHG = table
		return
	}
	parkedHG = table[:1]
}

func LiveHGTable() []Point {
	return parkedHG
}

func interpolateParked(p float64, col func(Point) float64) float64 {
	rows := LiveHGTable()
	for _, pt := range rows {
		if pt.P == p {
			return col(pt)
		}
	}
	var lo, hi Point
	for i := 0; i < len(rows)-1; i++ {
		if p >= rows[i].P && p <= rows[i+1].P {
			lo, hi = rows[i], rows[i+1]
			break
		}
	}
	if lo.P == hi.P {
		return col(lo)
	}
	t := (p - lo.P) / (hi.P - lo.P)
	return col(lo) + t*(col(hi)-col(lo))
}
