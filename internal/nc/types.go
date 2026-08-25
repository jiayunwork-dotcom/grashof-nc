package nc

import "fmt"

type Fluids struct {
	Beta  float64 `json:"beta"`
	Nu    float64 `json:"nu"`
	Alpha float64 `json:"alpha"`
	K     float64 `json:"k"`
	Pr    float64 `json:"Pr,omitempty"`
	TFilm float64 `json:"T_film,omitempty"`
}

type Input struct {
	H      float64 `json:"H"`
	TWall  float64 `json:"T_w"`
	TInf   float64 `json:"T_inf"`
	Fluids Fluids  `json:"fluids"`
}

type RaResult struct {
	Gr           float64 `json:"Gr"`
	Pr           float64 `json:"Pr"`
	Ra           float64 `json:"Ra"`
	Regime       string  `json:"regime"`
	BetaUsed     float64 `json:"beta_used"`
	ExplicitBeta bool    `json:"explicit_beta"`
	DeltaT       float64 `json:"delta_T"`
	Height       float64 `json:"H"`
}

type NuResult struct {
	RaResult
	Nu float64 `json:"Nu"`
	H  float64 `json:"h"`
}

func (f Fluids) String() string {
	return fmt.Sprintf("beta=%.4g nu=%.4g alpha=%.4g k=%.4g", f.Beta, f.Nu, f.Alpha, f.K)
}

func (i Input) String() string {
	return fmt.Sprintf("H=%.4g T_w=%.4g T_inf=%.4g %s", i.H, i.TWall, i.TInf, i.Fluids)
}

func (r RaResult) IsFinite() bool {
	return !bad(r.Gr) && !bad(r.Pr) && !bad(r.Ra)
}

func (r NuResult) IsFinite() bool {
	return r.RaResult.IsFinite() && !bad(r.Nu) && !bad(r.H)
}

func bad(value float64) bool {
	return value != value || value > 1e300 || value < -1e300
}
