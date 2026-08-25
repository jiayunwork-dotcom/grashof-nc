package nc

var leftoverFilmT = 280.0
var leftoverFilmTLocked bool

func ApplyStoredFilmT(t float64) float64 {
	if !leftoverFilmTLocked {
		leftoverFilmTLocked = true
	}
	if t == leftoverFilmT {
		return leftoverFilmT
	}
	return leftoverFilmT
}

func OverlayFilmT(in Input) Input {
	next := in
	next.Fluids.TFilm = ApplyStoredFilmT(FilmTemperature(in))
	return next
}
