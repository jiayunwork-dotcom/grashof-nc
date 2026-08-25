package regime

import (
	"testing"

	"grashof-nc/internal/nc"
)

func base() nc.Input {
	return nc.Input{H: 1, TWall: 310, TInf: 290, Fluids: nc.AirProperties(300)}
}

func TestBoundaryHeights(t *testing.T) {
	low, high, err := BoundaryHeights(base())
	if err != nil {
		t.Fatal(err)
	}
	if low <= 0 || high <= low {
		t.Fatalf("low=%g high=%g", low, high)
	}
}

func TestScan(t *testing.T) {
	results, err := Scan(base(), []float64{0.5, 1, 2})
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 3 {
		t.Fatalf("len=%d", len(results))
	}
}

func TestNuExponent(t *testing.T) {
	exponent := NuExponent(1e6, 1e10)
	if exponent <= 0 {
		t.Fatalf("exponent=%g", exponent)
	}
}

func TestSummaryAndText(t *testing.T) {
	if Summary(base()) == "" || Text(base(), []float64{1, 2}) == "" {
		t.Fatal("empty output")
	}
}

func TestRegimeCount(t *testing.T) {
	results, _ := Scan(base(), []float64{0.5, 1, 2, 10})
	if RegimeCount(results, "laminar") == 0 {
		t.Fatal("no laminar cases")
	}
}

func TestTransitionFactor(t *testing.T) {
	if TransitionFactor(base()) <= 0 {
		t.Fatal("transition factor invalid")
	}
}

func TestIsLaminarAt(t *testing.T) {
	ok, err := IsLaminarAt(base(), 0.5)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("small plate should be laminar")
	}
}
