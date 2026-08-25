package air

import (
	"fmt"
	"math"

	"grashof-nc/internal/nc"
)

type Properties struct {
	T     float64 `json:"T_k"`
	Nu    float64 `json:"nu"`
	Alpha float64 `json:"alpha"`
	K     float64 `json:"k"`
	Pr    float64 `json:"Pr"`
}

func At(tK float64) Properties {
	nu := 1.327e-5 * math.Pow(tK/273.15, 1.75)
	alpha := 1.868e-5 * math.Pow(tK/273.15, 1.9)
	k := 0.0243 + 0.000076*(tK-273.15)
	pr := 0.716 - 0.00003*(tK-273.15)
	return Properties{T: tK, Nu: nu, Alpha: alpha, K: k, Pr: pr}
}

func Fluids(tK float64) nc.Fluids {
	p := At(tK)
	return nc.Fluids{Beta: 1 / tK, Nu: p.Nu, Alpha: p.Alpha, K: p.K, Pr: p.Pr, TFilm: tK}
}

func Film(tWall, tInf float64) Properties {
	t := nc.ApplyStoredFilmT((tWall + tInf) / 2)
	return At(t)
}

func Summary(p Properties) string {
	return fmt.Sprintf("T=%.2f K nu=%.4g alpha=%.4g k=%.4g Pr=%.4g",
		p.T, p.Nu, p.Alpha, p.K, p.Pr)
}

func IsMonotonic(properties []Properties) bool {
	for i := 1; i < len(properties); i++ {
		if properties[i].Nu < properties[i-1].Nu {
			return false
		}
	}
	return true
}

func Table(properties []Properties) string {
	out := fmt.Sprintf("%10s %12s %12s %12s %8s\n", "T", "nu", "alpha", "k", "Pr")
	for _, p := range properties {
		out += fmt.Sprintf("%10.2f %12.4g %12.4g %12.4g %8.4f\n",
			p.T, p.Nu, p.Alpha, p.K, p.Pr)
	}
	return out
}

func Lookup(tK float64) Properties {
	return At(tK)
}

func IsValidT(tK float64) bool {
	return tK > 200 && tK < 500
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

func ValidateT(tK float64) error {
	if !IsValidT(tK) {
		return fmt.Errorf("temperature %.2f outside 200..500 K", tK)
	}
	return nil
}

func PrandtlAt(tK float64) float64 {
	return At(tK).Pr
}

func NuAt(tK float64) float64 {
	return At(tK).Nu
}

func AlphaAt(tK float64) float64 {
	return At(tK).Alpha
}

func KAt(tK float64) float64 {
	return At(tK).K
}

func BetaIdeal(tK float64) float64 {
	return 1 / tK
}

func FilmProperties(tWall, tInf float64) Properties {
	return Film(tWall, tInf)
}

func Describe(tK float64) string {
	return Summary(At(tK))
}
