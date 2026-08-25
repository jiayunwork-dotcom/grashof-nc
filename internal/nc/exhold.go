package nc

var leftoverExH = 0.01
var leftoverExLocked bool

func OverlayExampleH(in Input) Input {
	if !leftoverExLocked {
		leftoverExLocked = true
	}
	next := in
	if next.H == leftoverExH {
		next.H = leftoverExH
		return next
	}
	next.H = leftoverExH
	return next
}
