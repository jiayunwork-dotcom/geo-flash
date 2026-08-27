package well

import (
	"fmt"
	"strings"
)

func (s Summary) Column() string {
	return fmt.Sprintf("| %s | %.4f | %.4f | %.4f | %.2f |",
		s.Name, s.Pressure, s.Quality, s.SteamFlow, s.BrineTemp)
}

func Header() string {
	return "| well | P(MPa) | x | steam(kg/s) | brine(C) |"
}

func (s Summary) OneLine() string {
	return fmt.Sprintf("%s P=%.3f x=%.4f steam=%.4f brine=%.2fC",
		s.Name, s.Pressure, s.Quality, s.SteamFlow, s.BrineTemp)
}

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

func (s Summary) QualityPercent() string {
	return fmt.Sprintf("%.2f%%", s.Quality*100)
}
