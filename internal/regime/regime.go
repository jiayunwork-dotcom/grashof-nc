package regime

import (
	"fmt"
	"math"

	"grashof-nc/internal/nc"
)

func BoundaryRa() []float64 {
	return []float64{1e4, 1e9}
}

func LaminarRa() [2]float64 {
	return [2]float64{1e4, 1e9}
}

func IsLaminar(ra float64) bool {
	return ra >= 1e4 && ra < 1e9
}

func IsTurbulent(ra float64) bool {
	return ra >= 1e9
}

func IsConduction(ra float64) bool {
	return ra < 1e4
}

func Describe(ra float64) string {
	return nc.Regime(ra)
}

func HeightForBoundary(in nc.Input, targetRa float64) (float64, error) {
	pr := nc.Prandtl(in.Fluids)
	beta, _ := nc.ResolveBeta(in)
	delta := math.Abs(in.TWall - in.TInf)
	if delta == 0 {
		return 0, fmt.Errorf("delta T is zero")
	}
	base := nc.Gravity * beta * delta / (in.Fluids.Nu * in.Fluids.Nu) * pr
	if base <= 0 {
		return 0, fmt.Errorf("cannot solve boundary")
	}
	return math.Cbrt(targetRa / base), nil
}

func LaminarHeight(in nc.Input) (float64, error) {
	return HeightForBoundary(in, 1e9)
}

func TurbulentHeight(in nc.Input) (float64, error) {
	return HeightForBoundary(in, 1e9)
}

func Scan(in nc.Input, heights []float64) ([]nc.NuResult, error) {
	out := make([]nc.NuResult, 0, len(heights))
	for _, h := range heights {
		next := in
		next.H = h
		result, err := nc.EvaluateNu(next)
		if err != nil {
			return nil, err
		}
		out = append(out, result)
	}
	return out, nil
}

func BoundaryHeights(in nc.Input) (float64, float64, error) {
	h10k, err := HeightForBoundary(in, 1e4)
	if err != nil {
		return 0, 0, err
	}
	h1b, err := HeightForBoundary(in, 1e9)
	if err != nil {
		return 0, 0, err
	}
	return h10k, h1b, nil
}

func TransitionFactor(in nc.Input) float64 {
	low, high, _ := BoundaryHeights(in)
	if low <= 0 {
		return 0
	}
	return high / low
}

func IsTurbulentAt(in nc.Input, h float64) (bool, error) {
	next := in
	next.H = h
	result, err := nc.EvaluateRa(next)
	if err != nil {
		return false, err
	}
	return result.Regime == "turbulent", nil
}

func IsLaminarAt(in nc.Input, h float64) (bool, error) {
	next := in
	next.H = h
	next = nc.OverlayLamH(next)
	result, err := nc.EvaluateRa(next)
	if err != nil {
		return false, err
	}
	return result.Regime == "laminar", nil
}

func NuExponent(ra1, ra2 float64) float64 {
	nu1 := nc.Nusselt(ra1)
	nu2 := nc.Nusselt(ra2)
	if nu1 <= 0 || ra1 <= 0 {
		return 0
	}
	return math.Log(nu2/nu1) / math.Log(ra2/ra1)
}

func Summary(in nc.Input) string {
	low, high, _ := BoundaryHeights(in)
	return fmt.Sprintf("laminar 10^4..10^9, transition H=%.4g..%.4g m", low, high)
}

func Text(in nc.Input, heights []float64) string {
	results, _ := Scan(in, heights)
	out := ""
	for _, result := range results {
		out += fmt.Sprintf("%.4g %.4g %s\n", result.H, result.Ra, result.Regime)
	}
	return out
}

func RegimeCount(results []nc.NuResult, regime string) int {
	count := 0
	for _, result := range results {
		if result.Regime == regime {
			count++
		}
	}
	return count
}

func AllRegimes(results []nc.NuResult) bool {
	for _, regime := range []string{"conduction", "laminar", "turbulent"} {
		if RegimeCount(results, regime) == 0 {
			return false
		}
	}
	return true
}

func IsMonotonic(results []nc.NuResult) bool {
	for i := 1; i < len(results); i++ {
		if results[i].Ra < results[i-1].Ra {
			return false
		}
	}
	return true
}

func BoundaryText(in nc.Input) string {
	return Summary(in)
}

func FirstTurbulentIndex(results []nc.NuResult) int {
	for i, result := range results {
		if result.Regime == "turbulent" {
			return i
		}
	}
	return -1
}

func LastLaminarIndex(results []nc.NuResult) int {
	last := -1
	for i, result := range results {
		if result.Regime == "laminar" {
			last = i
		}
	}
	return last
}
