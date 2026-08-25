package nc

import (
	"math"
	"testing"
)

func base() Input {
	return Input{H: 2, TWall: 313.15, TInf: 293.15, Fluids: AirProperties(303.15)}
}

func TestGrashofFormula(t *testing.T) {
	result, err := EvaluateRa(base())
	if err != nil {
		t.Fatal(err)
	}
	want := 9.80665 * 0.0033 * 20 * 8 / (1.568e-5 * 1.568e-5)
	if math.Abs(result.Gr-want)/want > 1e-3 {
		t.Fatalf("Gr=%g want=%g", result.Gr, want)
	}
}

func TestDeltaTZero(t *testing.T) {
	in := base()
	in.TWall = in.TInf
	result, _ := EvaluateRa(in)
	if result.Gr != 0 || result.Ra != 0 {
		t.Fatalf("result=%+v", result)
	}
}

func TestHeightCube(t *testing.T) {
	first, _ := EvaluateRa(base())
	secondIn := base()
	secondIn.H = 4
	second, _ := EvaluateRa(secondIn)
	if math.Abs(second.Gr-8*first.Gr) > 1e-9 {
		t.Fatalf("Gr %g -> %g", first.Gr, second.Gr)
	}
}

func TestRegimeSwitch(t *testing.T) {
	if Nusselt(1e6) <= 0 || Nusselt(1e10) <= Nusselt(1e6) {
		t.Fatal("regime correlation wrong")
	}
}

func TestNuResult(t *testing.T) {
	result, err := EvaluateNu(base())
	if err != nil {
		t.Fatal(err)
	}
	if result.Nu <= 0 || result.H <= 0 {
		t.Fatalf("result=%+v", result)
	}
}

func TestValidationRejects(t *testing.T) {
	in := base()
	in.H = 0
	if err := ValidateInput(in); err == nil {
		t.Fatal("accepted zero height")
	}
}

func TestIdealGasBeta(t *testing.T) {
	beta := BetaForIdealGas(303.15)
	if math.Abs(beta-1/303.15) > 1e-12 {
		t.Fatalf("beta=%g", beta)
	}
}

func TestExample(t *testing.T) {
	scenario, err := LoadScenario("../../example/wall-2m.json")
	if err != nil {
		t.Fatal(err)
	}
	result, err := RunScenario(scenario)
	if err != nil {
		t.Fatal(err)
	}
	if result.Ra < 1e4 {
		t.Fatalf("Ra=%g", result.Ra)
	}
}
