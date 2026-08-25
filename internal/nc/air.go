package nc

func AirProperties(tFilm float64) Fluids {
	return Fluids{
		Beta:  1 / tFilm,
		Nu:    1.568e-5,
		Alpha: 2.22e-5,
		K:     0.02624,
		Pr:    0.707,
		TFilm: tFilm,
	}
}

func IdealGasFlag(in Input) bool {
	return in.Fluids.Beta == 0
}

func FilmTemperatureText(in Input) string {
	return formatK(FilmTemperature(in))
}

func BetaText(in Input) string {
	beta, explicit := ResolveBeta(in)
	if explicit {
		return formatBeta(beta) + " explicit"
	}
	return formatBeta(beta) + " ideal-gas"
}

func formatK(value float64) string {
	return trimFloat(value) + " K"
}

func formatBeta(value float64) string {
	return trimFloat(value)
}

func trimFloat(value float64) string {
	return fmtFloat(value)
}

func fmtFloat(value float64) string {
	return strconvFormat(value)
}
