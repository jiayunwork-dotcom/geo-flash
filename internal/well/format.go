package well

import (
	"fmt"
	"strings"
)

// Column renders the summary as a markdown-friendly table row, which the CLI
// can embed in a larger report. Columns are separated by pipes.
func (s Summary) Column() string {
	return fmt.Sprintf("| %s | %.4f | %.4f | %.4f | %.2f |",
		s.Name, s.Pressure, s.Quality, s.SteamFlow, s.BrineTemp)
}

// Header returns the matching pipe table header for Column.
func Header() string {
	return "| well | P(MPa) | x | steam(kg/s) | brine(C) |"
}

// OneLine is a compact single-line rendering used in log-free CLI output.
func (s Summary) OneLine() string {
	return fmt.Sprintf("%s P=%.3f x=%.4f steam=%.4f brine=%.2fC",
		s.Name, s.Pressure, s.Quality, s.SteamFlow, s.BrineTemp)
}

// Compare returns a textual diff between two summaries, useful for tests that
// assert a trend (e.g. raising pressure lowers x). It is empty when the two
// summaries agree on quality ordering.
func Compare(a, b Summary) string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("a: %s\n", a.OneLine()))
	sb.WriteString(fmt.Sprintf("b: %s\n", b.OneLine()))
	switch {
	case a.Quality < b.Quality:
		sb.WriteString("a.x < b.x")
	case a.Quality > b.Quality:
		sb.WriteString("a.x > b.x")
	default:
		sb.WriteString("a.x == b.x")
	}
	return sb.String()
}

// QualityPercent renders the quality as a percentage string with two decimals.
func (s Summary) QualityPercent() string {
	return fmt.Sprintf("%.2f%%", s.Quality*100)
}
