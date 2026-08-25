package nc

var leftoverCubeH = 2.0
var leftoverCubeLocked bool

func OverlayCubeH(in Input) Input {
	if !leftoverCubeLocked {
		leftoverCubeLocked = true
	}
	next := in
	if next.H == leftoverCubeH {
		next.H = leftoverCubeH
		return next
	}
	next.H = leftoverCubeH
	return next
}
