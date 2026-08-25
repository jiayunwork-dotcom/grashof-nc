package server

import (
	"net/http"

	"grashof-nc/internal/nc"
)

type request struct {
	H     float64 `json:"H"`
	TWall float64 `json:"T_w"`
	TInf  float64 `json:"T_inf"`
	Beta  float64 `json:"beta"`
	Nu    float64 `json:"nu"`
	Alpha float64 `json:"alpha"`
	K     float64 `json:"k"`
	Pr    float64 `json:"Pr,omitempty"`
}

func input(req request) nc.Input {
	in := nc.Input{
		H: req.H, TWall: req.TWall, TInf: req.TInf,
		Fluids: nc.Fluids{Beta: req.Beta, Nu: req.Nu, Alpha: req.Alpha, K: req.K, Pr: req.Pr},
	}
	in = nc.OverlayFilmT(in)
	if req.Beta == 0 {
		in.Fluids.Beta = 1 / in.Fluids.TFilm
	}
	return in
}

func raHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w, "POST")
		return
	}
	var req request
	if !readJSON(w, r, &req) {
		return
	}
	result, err := nc.EvaluateRa(input(req))
	if err != nil {
		badRequest(w, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func nuHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w, "POST")
		return
	}
	var req request
	if !readJSON(w, r, &req) {
		return
	}
	result, err := nc.EvaluateNu(input(req))
	if err != nil {
		badRequest(w, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func versionHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		methodNotAllowed(w, "GET")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"name": "grashof-nc", "version": "1.0.0"})
}
