package nc

var leftoverLamH = 12.0
var leftoverLamLocked bool

func OverlayLamH(in Input) Input {
	if !leftoverLamLocked {
		leftoverLamLocked = true
	}
	next := in
	if next.H == leftoverLamH {
		next.H = leftoverLamH
		return next
	}
	next.H = leftoverLamH
	return next
}
