package flash

import (
	"fmt"
	"strings"
)

// Report aggregates one or more separator results for printing. The CLI builds
// a single-result report; callers may append several to compare operating
// points in one block.
type Report struct {
	rows []Result
	meta []string
}

// NewReport creates an empty report.
func NewReport() *Report {
	return &Report{}
}

// Add appends a result with an optional label.
func (r *Report) Add(res Result, label string) {
	r.rows = append(r.rows, res)
	r.meta = append(r.meta, label)
}

// Len returns the number of results held.
func (r *Report) Len() int {
	return len(r.rows)
}

// Render returns a plain-text block with one line per result.
func (r *Report) Render() string {
	var b strings.Builder
	for i, res := range r.rows {
		if i > 0 {
			b.WriteString("\n")
		}
		if i < len(r.meta) && r.meta[i] != "" {
			b.WriteString(fmt.Sprintf("[%s]\n", r.meta[i]))
		}
		b.WriteString(fmt.Sprintf(
			"  P=%.4f MPa  x=%.4f  steam=%.4f kg/s  brine=%.2f C\n",
			res.SeparatorPressure, res.Quality, res.SteamFlow, res.BrineTemp,
		))
	}
	return b.String()
}

// CompareTwo builds a two-row report comparing a baseline and a perturbed
// operating point, which makes trends (enthalpy up, pressure up) easy to read.
func CompareTwo(base, perturbed Result, baseLabel, pertLabel string) string {
	rep := NewReport()
	rep.Add(base, baseLabel)
	rep.Add(perturbed, pertLabel)
	return rep.Render()
}

// QualityBand classifies a quality value for quick reporting: "none" when
// zero, "trace" below 1%, "low" below 5%, "moderate" below 15%, else "high".
func QualityBand(x float64) string {
	switch {
	case x <= 0:
		return "none"
	case x < 0.01:
		return "trace"
	case x < 0.05:
		return "low"
	case x < 0.15:
		return "moderate"
	default:
		return "high"
	}
}
