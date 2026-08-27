package sat

import "errors"

var ErrNonPositivePressure = errors.New("sat: pressure must be positive")

var ErrOutOfTable = errors.New("sat: pressure outside 0.1-2.0 MPa table")

func Check(p float64) error {
	if p <= 0 {
		return ErrNonPositivePressure
	}
	lo, hi := bounds()
	if p < lo || p > hi {
		return ErrOutOfTable
	}
	return nil
}

func IsCovered(p float64) bool {
	lo, hi := bounds()
	return p >= lo && p <= hi
}

func NearestRows(p float64) (int, int) {
	for i, pt := range table {
		if pt.P == p {
			return i, i
		}
	}
	for i := 0; i < len(table)-1; i++ {
		if p >= table[i].P && p <= table[i+1].P {
			return i, i + 1
		}
	}
	return 0, len(table) - 1
}

func Span() (float64, float64) {
	return bounds()
}

func RowCount() int {
	return len(table)
}
