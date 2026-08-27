package cli

import (
	"fmt"
	"io"
	"strings"

	"geo-flash/internal/flash"
)

func RenderScanTable(results []flash.ScanResult, w io.Writer) error {
	var b strings.Builder
	b.WriteString("| label | P(MPa) | h_w(kJ/kg) | x | steam(kg/s) | brine(C) | note |\n")
	b.WriteString("|-------|--------|------------|---|------------|----------|------|\n")
	for _, r := range results {
		if r.Err != nil {
			b.WriteString(fmt.Sprintf("| %s | %.4f | %.3f | - | - | - | %s |\n",
				r.Scenario.Label, r.Scenario.SeparatorPressure,
				r.Scenario.WellheadEnthalpy, r.Err.Error()))
			continue
		}
		b.WriteString(fmt.Sprintf("| %s | %.4f | %.3f | %.4f | %.4f | %.2f | |\n",
			r.Scenario.Label, r.Scenario.SeparatorPressure,
			r.Scenario.WellheadEnthalpy, r.Result.Quality,
			r.Result.SteamFlow, r.Result.BrineTemp))
	}
	if _, err := fmt.Fprint(w, b.String()); err != nil {
		return err
	}
	return nil
}

func Scan(req flash.ScanRequest, w io.Writer) error {
	results := flash.Scan(req)
	return RenderScanTable(results, w)
}
