package cli

import (
	"testing"

	"grashof-nc/internal/nc"
)

func TestValidateInput(t *testing.T) {
	in := nc.Input{H: 2, TWall: 313.15, TInf: 293.15, Fluids: nc.AirProperties(303.15)}
	if err := validateInput(in); err != nil {
		t.Fatal(err)
	}
	bad := in
	bad.H = 0
	if err := validateInput(bad); err == nil {
		t.Fatal("accepted zero height")
	}
}

func TestValidateFluids(t *testing.T) {
	if err := validateFluids(nc.AirProperties(303.15)); err != nil {
		t.Fatal(err)
	}
}

func TestLoadExample(t *testing.T) {
	scenario, err := loadExample("../../example/wall-2m.json")
	if err != nil {
		t.Fatal(err)
	}
	if scenario.Input.H != 2 {
		t.Fatalf("scenario=%+v", scenario)
	}
}

func TestExamplePaths(t *testing.T) {
	if len(ExamplePaths()) != 1 {
		t.Fatal("expected one example path")
	}
}

func TestEvaluateExample(t *testing.T) {
	scenario, _ := loadExample("../../example/wall-2m.json")
	result, err := nc.RunScenario(scenario)
	if err != nil {
		t.Fatal(err)
	}
	if result.Ra < 1e4 {
		t.Fatalf("Ra=%g", result.Ra)
	}
}
