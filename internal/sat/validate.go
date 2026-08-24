package sat

import "errors"

// ErrNonPositivePressure is returned when a pressure is zero or negative.
var ErrNonPositivePressure = errors.New("sat: pressure must be positive")

// ErrOutOfTable is returned when a pressure is outside the 0.1-2.0 MPa span.
var ErrOutOfTable = errors.New("sat: pressure outside 0.1-2.0 MPa table")

// Check reports whether p can be resolved by the table and, if not, which
// failure mode applies. It is the public guard used before any lookup so that
// callers can produce a precise error instead of a silent clamp.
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

// IsCovered reports whether p is strictly inside the tabulated pressure span
// (inclusive of the endpoints). It performs no allocation.
func IsCovered(p float64) bool {
	lo, hi := bounds()
	return p >= lo && p <= hi
}

// NearestRows returns the indices of the two table rows that bracket pressure
// p. When p equals a row exactly the same index is returned twice. The result
// is only meaningful when IsCovered(p) is true.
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

// Span returns the inclusive [min, max] pressure covered by the table in MPa.
func Span() (float64, float64) {
	return bounds()
}

// RowCount returns how many pinned reference rows the table holds.
func RowCount() int {
	return len(table)
}
