package nc

import (
	"encoding/json"
	"fmt"
	"os"
)

type Scenario struct {
	Name  string `json:"name"`
	Input Input  `json:"input"`
}

func LoadScenario(path string) (Scenario, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Scenario{}, err
	}
	var scenario Scenario
	if err := json.Unmarshal(data, &scenario); err != nil {
		return Scenario{}, fmt.Errorf("parse %s: %w", path, err)
	}
	if err := ValidateInput(scenario.Input); err != nil {
		return Scenario{}, err
	}
	return scenario, nil
}

func RunScenario(scenario Scenario) (NuResult, error) {
	return EvaluateNu(scenario.Input)
}

func SaveScenario(path string, scenario Scenario) error {
	data, err := json.MarshalIndent(scenario, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o644)
}

func Wall2mExample() Scenario {
	return Scenario{
		Name: "wall-2m",
		Input: Input{
			H: 2, TWall: 313.15, TInf: 293.15,
			Fluids: AirProperties(303.15),
		},
	}
}

func Examples() []Scenario {
	return []Scenario{
		Wall2mExample(),
		{
			Name:  "laminar",
			Input: Input{H: 0.3, TWall: 310, TInf: 290, Fluids: AirProperties(300)},
		},
		{
			Name:  "turbulent",
			Input: Input{H: 10, TWall: 320, TInf: 290, Fluids: AirProperties(305)},
		},
	}
}

func ScenarioPaths() []string {
	return []string{"example/wall-2m.json"}
}

func Describe(scenario Scenario) string {
	return fmt.Sprintf("%s: %s", scenario.Name, scenario.Input)
}

func ExampleText() string {
	return "2 m vertical plate, delta T=20 K, air"
}
