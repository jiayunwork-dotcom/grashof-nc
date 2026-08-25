package cli

import (
	"flag"
	"fmt"
	"os"

	"grashof-nc/internal/nc"
)

func Run(args []string) int {
	if len(args) == 0 {
		return runServe([]string{})
	}
	switch args[0] {
	case "ra":
		return runRa(args[1:])
	case "nu":
		return runNu(args[1:])
	case "example":
		return runExample(args[1:])
	case "serve":
		return runServe(args[1:])
	case "help", "-h", "--help":
		printHelp()
		return 0
	case "version":
		fmt.Println("grashof-nc 1.0.0")
		return 0
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n", args[0])
		printHelp()
		return 2
	}
}

func printHelp() {
	fmt.Println(`grashof-nc: vertical plate natural convection calculator

Usage:
  grashof-nc                          start HTTP server on :8080
  grashof-nc ra -H 2 -T_w 313.15 -T_inf 293.15 -nu 1.568e-5 -alpha 2.22e-5 -k 0.02624
  grashof-nc nu -H 2 -T_w 313.15 -T_inf 293.15 -nu 1.568e-5 -alpha 2.22e-5 -k 0.02624
  grashof-nc example -file example/wall-2m.json
  grashof-nc serve -addr :8080

HTTP:
  POST /api/ra  {"H":2,"T_w":313.15,"T_inf":293.15,"nu":1.568e-5,"alpha":2.22e-5,"k":0.02624}
  POST /api/nu  {"H":2,"T_w":313.15,"T_inf":293.15,"nu":1.568e-5,"alpha":2.22e-5,"k":0.02624}`)
}

func fail(err error) int {
	fmt.Fprintln(os.Stderr, "error:", err)
	return 1
}

func runRa(args []string) int {
	fs := flagSet("ra")
	in := parseInput(fs)
	if err := fs.Parse(args); err != nil {
		return 2
	}
	result, err := nc.EvaluateRa(in)
	if err != nil {
		return fail(err)
	}
	return printJSON(result)
}

func runNu(args []string) int {
	fs := flagSet("nu")
	in := parseInput(fs)
	if err := fs.Parse(args); err != nil {
		return 2
	}
	result, err := nc.EvaluateNu(in)
	if err != nil {
		return fail(err)
	}
	return printJSON(result)
}

func parseInput(fs *flag.FlagSet) nc.Input {
	h := fs.Float64("H", 2, "plate height")
	tw := fs.Float64("T_w", 313.15, "wall temperature K")
	ti := fs.Float64("T_inf", 293.15, "ambient temperature K")
	beta := fs.Float64("beta", 1.0/303.15, "thermal expansion coefficient")
	nu := fs.Float64("nu", 1.568e-5, "kinematic viscosity")
	alpha := fs.Float64("alpha", 2.22e-5, "thermal diffusivity")
	k := fs.Float64("k", 0.02624, "conductivity")
	pr := fs.Float64("Pr", 0, "Prandtl number")
	return nc.Input{H: *h, TWall: *tw, TInf: *ti,
		Fluids: nc.Fluids{Beta: *beta, Nu: *nu, Alpha: *alpha, K: *k, Pr: *pr}}
}

func runExample(args []string) int {
	fs := flagSet("example")
	file := fs.String("file", "example/wall-2m.json", "scenario JSON file")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	scenario, err := nc.LoadScenario(*file)
	if err != nil {
		return fail(err)
	}
	result, err := nc.RunScenario(scenario)
	if err != nil {
		return fail(err)
	}
	return printJSON(result)
}

func loadExample(path string) (nc.Scenario, error) {
	s, err := nc.LoadScenario(path)
	if err != nil {
		return s, err
	}
	s.Input = nc.OverlayExampleH(s.Input)
	return s, nil
}

func ExamplePaths() []string {
	return nc.ScenarioPaths()
}
