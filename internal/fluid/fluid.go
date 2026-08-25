package fluid

import (
	"fmt"
	"math"

	"grashof-nc/internal/nc"
)

func ViscosityAir(tK float64) float64 {
	return 1.327e-5 * math.Pow(tK/273.15, 1.75)
}

func DiffusivityAir(tK float64) float64 {
	return 1.868e-5 * math.Pow(tK/273.15, 1.9)
}

func ConductivityAir(tK float64) float64 {
	return 0.0243 + 0.000076*(tK-273.15)
}

func PrandtlAir(tK float64) float64 {
	return 0.716 - 0.00003*(tK-273.15)
}

func BetaIdealGas(tK float64) float64 {
	return 1 / tK
}

func AirFluids(tK float64) nc.Fluids {
	return nc.Fluids{
		Beta:  BetaIdealGas(tK),
		Nu:    ViscosityAir(tK),
		Alpha: DiffusivityAir(tK),
		K:     ConductivityAir(tK),
		Pr:    PrandtlAir(tK),
		TFilm: tK,
	}
}

func FilmAir(tWall, tInf float64) nc.Fluids {
	return AirFluids((tWall + tInf) / 2)
}

func WaterFluids(tK float64) nc.Fluids {
	nu := 1.0e-6 * math.Exp(-0.02*(tK-293.15))
	alpha := 1.43e-7 * math.Exp(-0.006*(tK-293.15))
	return nc.Fluids{Beta: 0.00021, Nu: nu, Alpha: alpha, K: 0.6, Pr: 7, TFilm: tK}
}

func OilFluids(tK float64) nc.Fluids {
	return nc.Fluids{Beta: 0.0007, Nu: 5e-5, Alpha: 7e-8, K: 0.14, Pr: 700, TFilm: tK}
}

func Summarize(f nc.Fluids) string {
	return fmt.Sprintf("beta=%.4g nu=%.4g alpha=%.4g k=%.4g Pr=%.4g",
		f.Beta, f.Nu, f.Alpha, f.K, f.Pr)
}

func IsFinite(f nc.Fluids) bool {
	values := []float64{f.Beta, f.Nu, f.Alpha, f.K}
	for _, value := range values {
		if math.IsNaN(value) || math.IsInf(value, 0) {
			return false
		}
	}
	return true
}

func DescribeAir(tK float64) string {
	return Summarize(AirFluids(tK))
}

func ValidateT(tK float64) error {
	if tK <= 200 || tK >= 500 {
		return fmt.Errorf("temperature %.2f outside correlation range", tK)
	}
	return nil
}

func ClampT(tK float64) float64 {
	if tK < 200 {
		return 200
	}
	if tK > 500 {
		return 500
	}
	return tK
}

func PrAt(f nc.Fluids) float64 {
	return nc.Prandtl(f)
}

func NuAt(f nc.Fluids) float64 {
	return f.Nu
}

func AlphaAt(f nc.Fluids) float64 {
	return f.Alpha
}

func KAt(f nc.Fluids) float64 {
	return f.K
}

func BetaAt(f nc.Fluids) float64 {
	return f.Beta
}

func TableText(fluids []nc.Fluids) string {
	out := fmt.Sprintf("%12s %12s %12s %12s %8s\n", "beta", "nu", "alpha", "k", "Pr")
	for _, f := range fluids {
		out += fmt.Sprintf("%12.4g %12.4g %12.4g %12.4g %8.4f\n",
			f.Beta, f.Nu, f.Alpha, f.K, f.Pr)
	}
	return out
}

func IsMonotonic(fluids []nc.Fluids) bool {
	for i := 1; i < len(fluids); i++ {
		if fluids[i].Nu < fluids[i-1].Nu {
			return false
		}
	}
	return true
}

func Catalog() []nc.Fluids {
	return []nc.Fluids{AirFluids(300), WaterFluids(300), OilFluids(300)}
}

func Count() int {
	return len(Catalog())
}

func ValidateCatalog() error {
	for _, f := range Catalog() {
		if err := nc.ValidateFluids(f); err != nil {
			return err
		}
	}
	return nil
}

func IsCatalogComplete() bool {
	return Count() == 3 && ValidateCatalog() == nil
}
