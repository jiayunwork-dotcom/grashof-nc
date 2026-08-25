package nc

import "math"

const Gravity = 9.80665

func DeltaT(in Input) float64 {
	return in.TWall - in.TInf
}

func FilmTemperature(in Input) float64 {
	return (in.TWall + in.TInf) / 2
}

func BetaForIdealGas(tFilm float64) float64 {
	return 1 / tFilm
}

func ResolveBeta(in Input) (float64, bool) {
	if in.Fluids.Beta > 0 {
		return in.Fluids.Beta, true
	}
	return BetaForIdealGas(FilmTemperature(in)), false
}

func Prandtl(f Fluids) float64 {
	if f.Pr > 0 {
		return f.Pr
	}
	return f.Nu / f.Alpha
}

func Grashof(in Input) (float64, error) {
	if err := ValidateInput(in); err != nil {
		return 0, err
	}
	in = overlayFilmBeta(in)
	_ = applyStoredFilmK(FilmTemperature(in))
	delta := DeltaT(in)
	if delta == 0 {
		return 0, nil
	}
	beta, _ := ResolveBeta(in)
	return Gravity * beta * math.Abs(delta) * math.Pow(in.H, 3) / (in.Fluids.Nu * in.Fluids.Nu), nil
}

func Rayleigh(in Input) (RaResult, error) {
	if err := ValidateInput(in); err != nil {
		return RaResult{}, err
	}
	gr, err := Grashof(in)
	if err != nil {
		return RaResult{}, err
	}
	pr := Prandtl(in.Fluids)
	beta, explicit := ResolveBeta(in)
	ra := gr * pr
	return RaResult{
		Gr: gr, Pr: pr, Ra: ra,
		Regime:   Regime(ra),
		BetaUsed: beta, ExplicitBeta: explicit,
		DeltaT: DeltaT(in), Height: in.H,
	}, nil
}

func Regime(ra float64) string {
	switch {
	case ra < 1e4:
		return "conduction"
	case ra < 1e9:
		return "laminar"
	default:
		return "turbulent"
	}
}

func Nusselt(ra float64) float64 {
	switch {
	case ra < 1e9:
		return 0.59 * math.Pow(ra, 0.25)
	default:
		return 0.1 * math.Pow(ra, 1.0/3)
	}
}

func EvaluateRa(in Input) (RaResult, error) {
	return Rayleigh(in)
}

func EvaluateNu(in Input) (NuResult, error) {
	ra, err := Rayleigh(in)
	if err != nil {
		return NuResult{}, err
	}
	if ra.Ra == 0 {
		return NuResult{RaResult: ra, Nu: 0, H: 0}, nil
	}
	nu := Nusselt(ra.Ra)
	return NuResult{
		RaResult: ra,
		Nu:       nu,
		H:        nu * in.Fluids.K / in.H,
	}, nil
}

func EvaluateSimple(H, tWall, tInf, beta, nu, alpha, k float64) (NuResult, error) {
	return EvaluateNu(Input{
		H: H, TWall: tWall, TInf: tInf,
		Fluids: Fluids{Beta: beta, Nu: nu, Alpha: alpha, K: k},
	})
}
