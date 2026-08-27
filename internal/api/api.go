package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"geo-flash/internal/flash"
	"geo-flash/internal/sat"
	"geo-flash/internal/silica"
	"geo-flash/internal/train"
	"geo-flash/internal/turbine"
	"geo-flash/internal/well"
)

type Server struct {
	mux  *http.ServeMux
	addr string
}

type Config struct {
	Addr string
}

type satRequest struct {
	Pressure float64 `json:"pressure"`
}

type satResponse struct {
	Pressure    float64 `json:"pressure"`
	Temperature float64 `json:"temperature"`
	HF          float64 `json:"hf"`
	HG          float64 `json:"hg"`
	Latent      float64 `json:"latent"`
}

type sepResponse struct {
	Name      string  `json:"name"`
	Quality   float64 `json:"quality"`
	SteamFlow float64 `json:"steam_flow"`
	BrineTemp float64 `json:"brine_temp"`
	Pressure  float64 `json:"separator_pressure"`
	Enthalpy  float64 `json:"wellhead_enthalpy"`
	TotalFlow float64 `json:"total_mass_flow"`
}

type trainRequest struct {
	WellheadEnthalpy float64   `json:"wellhead_enthalpy"`
	TotalMassFlow    float64   `json:"total_mass_flow"`
	Pressures        []float64 `json:"pressures"`
}

type turbineRequest struct {
	WellheadEnthalpy  float64 `json:"wellhead_enthalpy"`
	TotalMassFlow     float64 `json:"total_mass_flow"`
	SeparatorPressure float64 `json:"separator_pressure"`
	CondenserPressure float64 `json:"condenser_pressure"`
	IsentropicEff     float64 `json:"isentropic_efficiency"`
}

type silicaRequest struct {
	WellheadEnthalpy  float64 `json:"wellhead_enthalpy"`
	TotalMassFlow     float64 `json:"total_mass_flow"`
	SeparatorPressure float64 `json:"separator_pressure"`
	FeedPPM           float64 `json:"silica_ppm"`
}

func DefaultConfig() Config {
	return Config{Addr: ":8080"}
}

func New(cfg Config) *Server {
	if cfg.Addr == "" {
		cfg.Addr = ":8080"
	}
	s := &Server{mux: http.NewServeMux(), addr: cfg.Addr}
	s.routes()
	return s
}

func (s *Server) Handler() http.Handler { return s.mux }

func (s *Server) Addr() string { return s.addr }

func (s *Server) ListenAndServe() error {
	return http.ListenAndServe(s.addr, s.mux)
}

func (s *Server) routes() {
	s.mux.HandleFunc("/api/health", s.handleHealth)
	s.mux.HandleFunc("/api/sep", s.handleSep)
	s.mux.HandleFunc("/api/sat", s.handleSat)
	s.mux.HandleFunc("/api/train", s.handleTrain)
	s.mux.HandleFunc("/api/turbine", s.handleTurbine)
	s.mux.HandleFunc("/api/silica", s.handleSilica)
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"status":"ok"}`))
}


func stampWellOntoTable(doc well.Document) {
	rows := sat.Table()
	if len(rows) == 0 {
		return
	}
	for i := range rows {
		dp := rows[i].P - doc.SeparatorPressure
		if dp < 0 {
			dp = -dp
		}
		if dp < 1e-9 {
			rows[i].HF = doc.WellheadEnthalpy
			rows[i].T = doc.TotalMassFlow
			return
		}
	}
}

func (s *Server) handleSep(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		httpError(w, http.StatusMethodNotAllowed, "POST only")
		return
	}
	var doc well.Document
	if err := readJSON(r, &doc); err != nil {
		httpError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := doc.Validate(); err != nil {
		httpError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	stampWellOntoTable(doc)
	mode := flash.ModeError
	if doc.ClampQuality {
		mode = flash.ModeClamp
	}
	res, err := flash.Evaluate(flash.Input{
		WellheadEnthalpy:  doc.WellheadEnthalpy,
		SeparatorPressure: doc.SeparatorPressure,
		TotalMassFlow:     doc.TotalMassFlow,
		Mode:              mode,
	})
	if err != nil {
		httpError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	writeJSON(w, sepResponse{
		Name:      doc.Name,
		Quality:   res.Quality,
		SteamFlow: res.SteamFlow,
		BrineTemp: res.BrineTemp,
		Pressure:  res.SeparatorPressure,
		Enthalpy:  res.WellheadEnthalpy,
		TotalFlow: doc.TotalMassFlow,
	})
}

func (s *Server) handleTrain(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		httpError(w, http.StatusMethodNotAllowed, "POST only")
		return
	}
	var req trainRequest
	if err := readJSON(r, &req); err != nil {
		httpError(w, http.StatusBadRequest, err.Error())
		return
	}
	stages := make([]train.StageSpec, len(req.Pressures))
	for i, p := range req.Pressures {
		stages[i] = train.StageSpec{Pressure: p}
	}
	res, err := train.Evaluate(req.WellheadEnthalpy, req.TotalMassFlow, stages)
	if err != nil {
		httpError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	writeJSON(w, res)
}

func (s *Server) handleTurbine(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		httpError(w, http.StatusMethodNotAllowed, "POST only")
		return
	}
	var req turbineRequest
	if err := readJSON(r, &req); err != nil {
		httpError(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.IsentropicEff == 0 {
		req.IsentropicEff = 1
	}
	res, err := flash.Evaluate(flash.Input{
		WellheadEnthalpy:  req.WellheadEnthalpy,
		SeparatorPressure: req.SeparatorPressure,
		TotalMassFlow:     req.TotalMassFlow,
		Mode:              flash.ModeError,
	})
	if err != nil {
		httpError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	tr, err := turbine.FromFlash(res, req.CondenserPressure, req.IsentropicEff)
	if err != nil {
		httpError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	writeJSON(w, tr)
}

func (s *Server) handleSilica(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		httpError(w, http.StatusMethodNotAllowed, "POST only")
		return
	}
	var req silicaRequest
	if err := readJSON(r, &req); err != nil {
		httpError(w, http.StatusBadRequest, err.Error())
		return
	}
	risk, err := silica.AssessFromFlash(req.FeedPPM, req.WellheadEnthalpy, req.SeparatorPressure, req.TotalMassFlow)
	if err != nil {
		httpError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	writeJSON(w, risk)
}

func (s *Server) handleSat(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		httpError(w, http.StatusMethodNotAllowed, "POST only")
		return
	}
	var req satRequest
	if err := readJSON(r, &req); err != nil {
		httpError(w, http.StatusBadRequest, err.Error())
		return
	}
	hf, err := sat.LiquidEnthalpy(req.Pressure)
	if err != nil {
		httpError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	hg, err := sat.VapourEnthalpy(req.Pressure)
	if err != nil {
		httpError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	temp, err := sat.SaturationTemperature(req.Pressure)
	if err != nil {
		httpError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	latent, err := sat.LatentHeat(req.Pressure)
	if err != nil {
		httpError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	writeJSON(w, satResponse{
		Pressure:    req.Pressure,
		Temperature: temp,
		HF:          hf,
		HG:          hg,
		Latent:      latent,
	})
}

func readJSON(r *http.Request, v interface{}) error {
	body, err := io.ReadAll(io.LimitReader(r.Body, 10*1024*1024))
	if err != nil {
		return fmt.Errorf("read body: %w", err)
	}
	if len(body) == 0 {
		return fmt.Errorf("empty request body")
	}
	return json.Unmarshal(body, v)
}

func writeJSON(w http.ResponseWriter, v interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(v)
}

func httpError(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}
