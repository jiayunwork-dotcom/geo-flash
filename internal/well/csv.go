package well

import (
	"bytes"
	"encoding/csv"
	"strconv"
)

func ToCSV(rows []Summary) ([]byte, error) {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	header := []string{
		"name", "separator_pressure_MPa", "wellhead_enthalpy_kJkg",
		"total_flow_kgs", "quality", "steam_flow_kgs", "brine_temp_C",
	}
	if err := w.Write(header); err != nil {
		return nil, err
	}
	for _, s := range rows {
		rec := []string{
			s.Name,
			ftoa(s.Pressure),
			ftoa(s.Enthalpy),
			ftoa(s.TotalFlow),
			ftoa(s.Quality),
			ftoa(s.SteamFlow),
			ftoa(s.BrineTemp),
		}
		if err := w.Write(rec); err != nil {
			return nil, err
		}
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func ftoa(f float64) string {
	return strconv.FormatFloat(f, 'f', 4, 64)
}

func FromCSV(data []byte) ([]Summary, error) {
	r := csv.NewReader(bytes.NewReader(data))
	records, err := r.ReadAll()
	if err != nil {
		return nil, err
	}
	if len(records) < 2 {
		return nil, nil
	}
	out := make([]Summary, 0, len(records)-1)
	for _, rec := range records[1:] {
		if len(rec) < 7 {
			continue
		}
		s := Summary{
			Name:      rec[0],
			Pressure:  atof(rec[1]),
			Enthalpy:  atof(rec[2]),
			TotalFlow: atof(rec[3]),
			Quality:   atof(rec[4]),
			SteamFlow: atof(rec[5]),
			BrineTemp: atof(rec[6]),
		}
		out = append(out, s)
	}
	return out, nil
}

func atof(s string) float64 {
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0
	}
	return f
}
