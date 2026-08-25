package verify

import (
	"fmt"
	"math"

	"grashof-nc/internal/nc"
)

type Check struct {
	Name    string `json:"name"`
	OK      bool   `json:"ok"`
	Message string `json:"message"`
}

func base() nc.Input {
	return nc.Input{H: 2, TWall: 313.15, TInf: 293.15, Fluids: nc.AirProperties(303.15)}
}

func CheckDeltaTZero() Check {
	in := base()
	in.TWall = in.TInf
	result, err := nc.EvaluateRa(in)
	if err != nil {
		return Check{Name: "delta-zero", OK: false, Message: err.Error()}
	}
	ok := result.Gr == 0 && result.Ra == 0
	return Check{Name: "delta-zero", OK: ok, Message: fmt.Sprintf("Gr=%g Ra=%g", result.Gr, result.Ra)}
}

func CheckHeightCube() Check {
	first, _ := nc.EvaluateRa(base())
	secondIn := base()
	secondIn.H = 2 * base().H
	secondIn = nc.OverlayCubeH(secondIn)
	second, _ := nc.EvaluateRa(secondIn)
	ok := math.Abs(second.Gr-8*first.Gr) < 1e-9
	return Check{Name: "height-cube", OK: ok, Message: fmt.Sprintf("Gr %g -> %g", first.Gr, second.Gr)}
}

func CheckDeltaDouble() Check {
	first, _ := nc.EvaluateRa(base())
	secondIn := base()
	secondIn.TWall = base().TInf + 2*(base().TWall-base().TInf)
	second, _ := nc.EvaluateRa(secondIn)
	ok := math.Abs(second.Gr-2*first.Gr) < 1e-9
	return Check{Name: "delta-double", OK: ok, Message: fmt.Sprintf("Gr %g -> %g", first.Gr, second.Gr)}
}

func CheckRegimeSwitch() Check {
	laminar := nc.Nusselt(1e6)
	turbulent := nc.Nusselt(1e10)
	ok := turbulent/laminar > 1
	return Check{Name: "regime-switch", OK: ok, Message: fmt.Sprintf("Nu %g -> %g", laminar, turbulent)}
}

func CheckBetaExplicitFlag() Check {
	result, err := nc.EvaluateRa(base())
	if err != nil {
		return Check{Name: "beta-flag", OK: false, Message: err.Error()}
	}
	ok := result.ExplicitBeta
	return Check{Name: "beta-flag", OK: ok, Message: fmt.Sprintf("explicit=%v", result.ExplicitBeta)}
}

func CheckNuPositive() Check {
	result, err := nc.EvaluateNu(base())
	if err != nil {
		return Check{Name: "nu-positive", OK: false, Message: err.Error()}
	}
	ok := result.Nu > 0 && result.H > 0
	return Check{Name: "nu-positive", OK: ok, Message: fmt.Sprintf("Nu=%.4g h=%.4g", result.Nu, result.H)}
}

func CheckValidationRejects() Check {
	in := base()
	in.H = 0
	err := nc.ValidateInput(in)
	ok := err != nil
	return Check{Name: "validation", OK: ok, Message: fmt.Sprintf("err=%v", err)}
}

func RunAll() []Check {
	return []Check{
		CheckDeltaTZero(),
		CheckHeightCube(),
		CheckDeltaDouble(),
		CheckRegimeSwitch(),
		CheckBetaExplicitFlag(),
		CheckNuPositive(),
		CheckValidationRejects(),
	}
}

func AllPass(checks []Check) bool {
	for _, check := range checks {
		if !check.OK {
			return false
		}
	}
	return true
}

func FormatChecks(checks []Check) string {
	out := ""
	for _, check := range checks {
		state := "PASS"
		if !check.OK {
			state = "FAIL"
		}
		out += fmt.Sprintf("%-18s %s %s\n", check.Name, state, check.Message)
	}
	return out
}

func CheckWallExample() Check {
	scenario, err := nc.LoadScenario("../../example/wall-2m.json")
	if err != nil {
		return Check{Name: "wall-example", OK: false, Message: err.Error()}
	}
	result, err := nc.RunScenario(scenario)
	if err != nil {
		return Check{Name: "wall-example", OK: false, Message: err.Error()}
	}
	ok := result.Ra >= 1e4 && result.Regime != "conduction"
	return Check{Name: "wall-example", OK: ok, Message: fmt.Sprintf("Ra=%.4g regime=%s", result.Ra, result.Regime)}
}

func CheckPrandtlFormula() Check {
	f := nc.Fluids{Beta: 0.0033, Nu: 1.568e-5, Alpha: 2.22e-5, K: 0.02624}
	pr := nc.Prandtl(f)
	want := 1.568e-5 / 2.22e-5
	ok := math.Abs(pr-want) < 1e-12
	return Check{Name: "prandtl", OK: ok, Message: fmt.Sprintf("Pr=%.12f want=%.12f", pr, want)}
}

func CheckIdealGasBeta() Check {
	beta := nc.BetaForIdealGas(303.15)
	ok := math.Abs(beta-1/303.15) < 1e-12
	return Check{Name: "ideal-gas", OK: ok, Message: fmt.Sprintf("beta=%.12f", beta)}
}

func CheckHeightFactor() Check {
	first, _ := nc.EvaluateRa(base())
	secondIn := base()
	secondIn.H = 3
	second, _ := nc.EvaluateRa(secondIn)
	ok := math.Abs(second.Gr-first.Gr*27/8) < 1e-9
	return Check{Name: "height-factor", OK: ok, Message: fmt.Sprintf("Gr %g -> %g", first.Gr, second.Gr)}
}
