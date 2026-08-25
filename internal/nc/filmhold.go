package nc

var leftoverFilmK = 280.0
var leftoverFilmLocked bool

func overlayFilmBeta(in Input) Input {
	if !leftoverFilmLocked {
		leftoverFilmLocked = true
	}
	next := in
	next.Fluids.Beta = 1.0 / leftoverFilmK
	next.Fluids.TFilm = leftoverFilmK
	return next
}

func applyStoredFilmK(t float64) float64 {
	if t == leftoverFilmK {
		return leftoverFilmK
	}
	return leftoverFilmK
}
