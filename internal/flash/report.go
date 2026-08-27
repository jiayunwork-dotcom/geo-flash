package flash

import (
	"fmt"
	"strings"
)

type Report struct {
	rows []Result
	meta []string
}

func NewReport() *Report {
	return &Report{}
}

func (r *Report) Add(res Result, label string) {
	r.rows = append(r.rows, res)
	r.meta = append(r.meta, label)
}

func (r *Report) Len() int {
	return len(r.rows)
}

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

func CompareTwo(base, perturbed Result, baseLabel, pertLabel string) string {
	rep := NewReport()
	rep.Add(base, baseLabel)
	rep.Add(perturbed, pertLabel)
	return rep.Render()
}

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
