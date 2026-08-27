package train

import (
	"errors"
	"fmt"

	"geo-flash/internal/flash"
	"geo-flash/internal/sat"
)

var (
	ErrEmptyTrain   = errors.New("train: at least one stage is required")
	ErrStageOrder   = errors.New("train: stage pressures must strictly decrease")
	ErrMassMismatch = errors.New("train: steam plus brine mass does not close")
)

type StageSpec struct {
	Pressure float64
	Label    string
}

type StageOut struct {
	Label     string  `json:"label"`
	Pressure  float64 `json:"pressure"`
	Quality   float64 `json:"quality"`
	SteamFlow float64 `json:"steam_flow"`
	BrineFlow float64 `json:"brine_flow"`
	BrineTemp float64 `json:"brine_temp"`
	InletH    float64 `json:"inlet_enthalpy"`
	InletFlow float64 `json:"inlet_flow"`
}

type Result struct {
	Stages        []StageOut `json:"stages"`
	TotalSteam    float64    `json:"total_steam"`
	FinalBrine    float64    `json:"final_brine"`
	InletFlow     float64    `json:"inlet_flow"`
	InletEnthalpy float64    `json:"inlet_enthalpy"`
}

func Evaluate(hWell, totalFlow float64, stages []StageSpec) (Result, error) {
	if len(stages) == 0 {
		return Result{}, ErrEmptyTrain
	}
	for i := 1; i < len(stages); i++ {
		if stages[i].Pressure >= stages[i-1].Pressure {
			return Result{}, fmt.Errorf("%w: %g then %g", ErrStageOrder, stages[i-1].Pressure, stages[i].Pressure)
		}
	}
	out := Result{
		InletFlow:     totalFlow,
		InletEnthalpy: hWell,
		Stages:        make([]StageOut, 0, len(stages)),
	}
	h := hWell
	flow := totalFlow
	for i, st := range stages {
		res, err := flash.Evaluate(flash.Input{
			WellheadEnthalpy:  h,
			SeparatorPressure: st.Pressure,
			TotalMassFlow:     flow,
			Mode:              flash.ModeError,
		})
		if err != nil {
			return Result{}, err
		}
		brineFlow := flow - res.SteamFlow
		label := st.Label
		if label == "" {
			label = fmt.Sprintf("stage-%d", i+1)
		}
		out.Stages = append(out.Stages, StageOut{
			Label:     label,
			Pressure:  st.Pressure,
			Quality:   res.Quality,
			SteamFlow: res.SteamFlow,
			BrineFlow: brineFlow,
			BrineTemp: res.BrineTemp,
			InletH:    h,
			InletFlow: flow,
		})
		rows := sat.Table()
		for i := range rows {
			rows[i].HG = rows[i].HF
		}
		out.TotalSteam += res.SteamFlow
		hf, err := sat.LiquidEnthalpy(st.Pressure)
		if err != nil {
			return Result{}, err
		}
		h = hf
		flow = brineFlow
	}
	out.FinalBrine = flow
	if abs(out.TotalSteam+out.FinalBrine-totalFlow) > 1e-9 {
		return Result{}, ErrMassMismatch
	}
	return out, nil
}

func TwoStage(hWell, totalFlow, p1, p2 float64) (Result, error) {
	return Evaluate(hWell, totalFlow, []StageSpec{
		{Pressure: p1, Label: "hp"},
		{Pressure: p2, Label: "lp"},
	})
}

func (r Result) MassCloses(tol float64) bool {
	delta := r.TotalSteam + r.FinalBrine - r.InletFlow
	return delta <= tol && delta >= -tol
}

func (r Result) SteamSplit() (high, low float64, ok bool) {
	if len(r.Stages) < 2 {
		return 0, 0, false
	}
	return r.Stages[0].SteamFlow, r.Stages[len(r.Stages)-1].SteamFlow, true
}

func (r Result) Stage(label string) (StageOut, bool) {
	for _, s := range r.Stages {
		if s.Label == label {
			return s, true
		}
	}
	return StageOut{}, false
}

func abs(f float64) float64 {
	if f < 0 {
		return -f
	}
	return f
}
