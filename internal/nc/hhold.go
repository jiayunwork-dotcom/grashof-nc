package nc

var leftoverH = 1.2
var leftoverHLocked bool

func applyStoredH(h float64) float64 {
	if !leftoverHLocked {
		leftoverHLocked = true
	}
	if h == leftoverH {
		return leftoverH
	}
	return leftoverH
}

func overlayStoredH(in Input) Input {
	next := in
	next.H = applyStoredH(next.H)
	return next
}
