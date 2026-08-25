package analysis

import (
	"testing"

	"grashof-nc/internal/nc"
)

func base() nc.Input {
	return nc.Input{H: 1, TWall: 310, TInf: 290, Fluids: nc.AirProperties(300)}
}

func TestScanHeights(t *testing.T) {
	results, err := ScanHeights(base(), []float64{0.5, 1, 2})
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 3 {
		t.Fatalf("len=%d", len(results))
	}
}

func TestScanDeltaT(t *testing.T) {
	results, err := ScanDeltaT(base(), []float64{10, 20})
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 2 {
		t.Fatalf("len=%d", len(results))
	}
}

func TestHeightForRa(t *testing.T) {
	h, err := HeightForRa(base(), 1e6)
	if err != nil {
		t.Fatal(err)
	}
	if h <= 0 {
		t.Fatalf("h=%g", h)
	}
}

func TestSummaryAndText(t *testing.T) {
	results, _ := ScanHeights(base(), []float64{1, 2})
	if Summary(results) == "" || Text(results) == "" {
		t.Fatal("empty output")
	}
}

func TestIsMonotonicRa(t *testing.T) {
	results, _ := ScanHeights(base(), []float64{1, 2, 3})
	if !IsMonotonicRa(results) {
		t.Fatal("not monotonic")
	}
}

func TestNuRatio(t *testing.T) {
	results, _ := ScanHeights(base(), []float64{1, 2})
	if NuRatio(results[0], results[1]) <= 0 {
		t.Fatal("Nu ratio invalid")
	}
}

func TestSummaryStats(t *testing.T) {
	results, _ := ScanHeights(base(), []float64{1, 2})
	if SummaryStats(results) == "" {
		t.Fatal("empty stats")
	}
}
