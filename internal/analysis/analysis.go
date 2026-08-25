package analysis

import (
	"context"
	"fmt"
	"math"

	"grashof-nc/internal/nc"
)

func ScanHeights(in nc.Input, heights []float64) ([]nc.NuResult, error) {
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

func ScanDeltaT(in nc.Input, deltas []float64) ([]nc.NuResult, error) {
	out := make([]nc.NuResult, 0, len(deltas))
	for _, delta := range deltas {
		next := in
		next.TWall = next.TInf + delta
		result, err := nc.EvaluateNu(next)
		if err != nil {
			return nil, err
		}
		out = append(out, result)
	}
	return out, nil
}

func UniformHeights(start, end float64, n int) []float64 {
	values := make([]float64, 0, n)
	for i := 0; i < n; i++ {
		values = append(values, start+float64(i)*(end-start)/float64(n-1))
	}
	return values
}

func UniformDeltas(start, end float64, n int) []float64 {
	return UniformHeights(start, end, n)
}

func CancellableScan(ctx context.Context, in nc.Input, heights []float64) ([]nc.NuResult, error) {
	out := make([]nc.NuResult, 0, len(heights))
	for _, h := range heights {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
		}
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

func FirstTurbulent(in nc.Input, heights []float64) (float64, bool) {
	for _, h := range heights {
		next := in
		next.H = h
		result, _ := nc.EvaluateRa(next)
		if result.Regime == "turbulent" {
			return h, true
		}
	}
	return 0, false
}

func FirstLaminar(in nc.Input, heights []float64) (float64, bool) {
	for _, h := range heights {
		next := in
		next.H = h
		result, _ := nc.EvaluateRa(next)
		if result.Regime == "laminar" {
			return h, true
		}
	}
	return 0, false
}

func HeightForRa(in nc.Input, targetRa float64) (float64, error) {
	pr := nc.Prandtl(in.Fluids)
	beta, _ := nc.ResolveBeta(in)
	delta := math.Abs(in.TWall - in.TInf)
	if delta == 0 {
		return 0, fmt.Errorf("delta T is zero")
	}
	base := nc.Gravity * beta * delta / (in.Fluids.Nu * in.Fluids.Nu) * pr
	if base <= 0 {
		return 0, fmt.Errorf("cannot solve target Ra")
	}
	return math.Cbrt(targetRa / base), nil
}

func NuAtRa(ra float64) float64 {
	return nc.Nusselt(ra)
}

func HAtRa(in nc.Input, ra float64) (float64, error) {
	h, err := HeightForRa(in, ra)
	if err != nil {
		return 0, err
	}
	next := in
	next.H = h
	result, err := nc.EvaluateNu(next)
	if err != nil {
		return 0, err
	}
	return result.H, nil
}

func Summary(results []nc.NuResult) string {
	if len(results) == 0 {
		return "empty"
	}
	first := results[0]
	last := results[len(results)-1]
	return fmt.Sprintf("Ra=%.4g..%.4g Nu=%.4g..%.4g", first.Ra, last.Ra, first.Nu, last.Nu)
}

func Text(results []nc.NuResult) string {
	out := ""
	for _, result := range results {
		out += fmt.Sprintf("%.4g %.4g %.4g %s\n", result.H, result.Ra, result.Nu, result.Regime)
	}
	return out
}

func IsMonotonicRa(results []nc.NuResult) bool {
	for i := 1; i < len(results); i++ {
		if results[i].Ra < results[i-1].Ra {
			return false
		}
	}
	return true
}

func MaxNu(results []nc.NuResult) float64 {
	max := 0.0
	for _, result := range results {
		if result.Nu > max {
			max = result.Nu
		}
	}
	return max
}

func MinNu(results []nc.NuResult) float64 {
	if len(results) == 0 {
		return 0
	}
	min := results[0].Nu
	for _, result := range results {
		if result.Nu < min {
			min = result.Nu
		}
	}
	return min
}

func RegimeShare(results []nc.NuResult, regime string) float64 {
	if len(results) == 0 {
		return 0
	}
	count := 0
	for _, result := range results {
		if result.Regime == regime {
			count++
		}
	}
	return float64(count) / float64(len(results))
}

func NuRatio(first, second nc.NuResult) float64 {
	if first.Nu == 0 {
		return 0
	}
	return second.Nu / first.Nu
}

func HeightCubeRatio(first, second nc.NuResult) float64 {
	if first.H == 0 {
		return 0
	}
	return math.Pow(second.H/first.H, 3)
}

func DisplayAll(results []nc.NuResult) string {
	return Text(results)
}

func IsBounded(results []nc.NuResult, maxRa float64) bool {
	for _, result := range results {
		if result.Ra > maxRa {
			return false
		}
	}
	return true
}

func CountRegime(results []nc.NuResult, regime string) int {
	count := 0
	for _, result := range results {
		if result.Regime == regime {
			count++
		}
	}
	return count
}

func TotalCount(results []nc.NuResult) int {
	return len(results)
}

func AverageNu(results []nc.NuResult) float64 {
	if len(results) == 0 {
		return 0
	}
	sum := 0.0
	for _, result := range results {
		sum += result.Nu
	}
	return sum / float64(len(results))
}

func AverageH(results []nc.NuResult) float64 {
	if len(results) == 0 {
		return 0
	}
	sum := 0.0
	for _, result := range results {
		sum += result.H
	}
	return sum / float64(len(results))
}

func MedianRa(results []nc.NuResult) float64 {
	if len(results) == 0 {
		return 0
	}
	values := make([]float64, 0, len(results))
	for _, result := range results {
		values = append(values, result.Ra)
	}
	for i := 1; i < len(values); i++ {
		for j := i; j > 0 && values[j] < values[j-1]; j-- {
			values[j], values[j-1] = values[j-1], values[j]
		}
	}
	n := len(values)
	if n%2 == 1 {
		return values[n/2]
	}
	return (values[n/2-1] + values[n/2]) / 2
}

func StddevNu(results []nc.NuResult) float64 {
	if len(results) < 2 {
		return 0
	}
	mean := AverageNu(results)
	variance := 0.0
	for _, result := range results {
		delta := result.Nu - mean
		variance += delta * delta
	}
	return math.Sqrt(variance / float64(len(results)-1))
}

func SummaryStats(results []nc.NuResult) string {
	return fmt.Sprintf("n=%d nu=%.4g..%.4g mean=%.4g std=%.4g",
		len(results), MinNu(results), MaxNu(results), AverageNu(results), StddevNu(results))
}

func NuPercentile(results []nc.NuResult, p float64) float64 {
	if len(results) == 0 {
		return 0
	}
	values := make([]float64, 0, len(results))
	for _, result := range results {
		values = append(values, result.Nu)
	}
	for i := 1; i < len(values); i++ {
		for j := i; j > 0 && values[j] < values[j-1]; j-- {
			values[j], values[j-1] = values[j-1], values[j]
		}
	}
	index := int(p * float64(len(values)-1))
	return values[index]
}

func FormatStats(results []nc.NuResult) string {
	return SummaryStats(results)
}

func DescribeResults(results []nc.NuResult) string {
	out := ""
	for _, result := range results {
		out += fmt.Sprintf("H=%.4g Ra=%.4g Nu=%.4g h=%.4g\n",
			result.H, result.Ra, result.Nu, result.H)
	}
	return out
}

func SummaryText(results []nc.NuResult) string {
	return SummaryStats(results)
}

func AllFinite(results []nc.NuResult) bool {
	for _, result := range results {
		if !result.IsFinite() {
			return false
		}
	}
	return true
}

func RegimeShareText(results []nc.NuResult, regime string) string {
	return fmt.Sprintf("%.3f", RegimeShare(results, regime))
}

func NuRange(results []nc.NuResult) float64 {
	return MaxNu(results) - MinNu(results)
}

func HRange(results []nc.NuResult) float64 {
	max, min := 0.0, math.Inf(1)
	for _, result := range results {
		if result.H > max {
			max = result.H
		}
		if result.H < min {
			min = result.H
		}
	}
	return max - min
}

func HasTurbulent(results []nc.NuResult) bool {
	return CountRegime(results, "turbulent") > 0
}

func HasLaminar(results []nc.NuResult) bool {
	return CountRegime(results, "laminar") > 0
}

func HasConduction(results []nc.NuResult) bool {
	return CountRegime(results, "conduction") > 0
}

func MaxRa(results []nc.NuResult) float64 {
	max := 0.0
	for _, result := range results {
		if result.Ra > max {
			max = result.Ra
		}
	}
	return max
}

func MinRa(results []nc.NuResult) float64 {
	if len(results) == 0 {
		return 0
	}
	min := results[0].Ra
	for _, result := range results {
		if result.Ra < min {
			min = result.Ra
		}
	}
	return min
}
