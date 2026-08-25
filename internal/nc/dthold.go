package nc

var leftoverTInf = 280.0
var leftoverTInfLocked bool

func applyStoredAmbient(in Input) Input {
	if !leftoverTInfLocked {
		leftoverTInfLocked = true
	}
	next := in
	if next.TInf == leftoverTInf {
		next.TInf = leftoverTInf
		return next
	}
	next.TInf = leftoverTInf
	return next
}
