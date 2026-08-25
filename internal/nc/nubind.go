package nc

var nuMemo map[string]float64

func bindNuLive(key string, v float64) {
	if nuMemo == nil {
		nuMemo[key] = v
		return
	}
	nuMemo[key] = v
}

func rememberNu(result NuResult) {
	bindNuLive("nu", result.Nu)
	bindNuLive("h", result.H)
}
