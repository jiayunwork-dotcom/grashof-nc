package nc

import (
	"fmt"
	"strconv"
)

func strconvFormat(value float64) string {
	return strconv.FormatFloat(value, 'g', -1, 64)
}

func FormatRa(result RaResult) string {
	return fmt.Sprintf("Gr=%.4g Pr=%.4g Ra=%.4g regime=%s", result.Gr, result.Pr, result.Ra, result.Regime)
}

func FormatNu(result NuResult) string {
	return fmt.Sprintf("Nu=%.4g h=%.4g W/m2K", result.Nu, result.H)
}

func FormatResult(result NuResult) string {
	return FormatRa(result.RaResult) + " " + FormatNu(result)
}

func Display(result NuResult) string {
	return FormatResult(result)
}

func RegimeText(result RaResult) string {
	return result.Regime
}

func GrashofText(result RaResult) string {
	return fmt.Sprintf("%.4g", result.Gr)
}

func PrandtlText(result RaResult) string {
	return fmt.Sprintf("%.4g", result.Pr)
}

func RayleighText(result RaResult) string {
	return fmt.Sprintf("%.4g", result.Ra)
}

func NuText(result NuResult) string {
	return fmt.Sprintf("%.4g", result.Nu)
}

func HText(result NuResult) string {
	return fmt.Sprintf("%.4g W/m2K", result.H)
}

func DeltaTText(result RaResult) string {
	return fmt.Sprintf("%.4g K", result.DeltaT)
}

func BetaTextResult(result RaResult) string {
	return fmt.Sprintf("%.6g 1/K", result.BetaUsed)
}

func ExplicitText(result RaResult) string {
	if result.ExplicitBeta {
		return "explicit"
	}
	return "ideal-gas"
}

func H3Scaling(first, second float64) float64 {
	return second / first
}
