package fluid

import (
	"testing"
)

func TestAirCorrelations(t *testing.T) {
	if ViscosityAir(300) <= 0 || ConductivityAir(300) <= 0 {
		t.Fatal("air correlation invalid")
	}
}

func TestAirFluids(t *testing.T) {
	f := AirFluids(300)
	if !IsFinite(f) || f.Pr <= 0 {
		t.Fatalf("f=%+v", f)
	}
}

func TestCatalog(t *testing.T) {
	if !IsCatalogComplete() {
		t.Fatal("catalog incomplete")
	}
}

func TestSummarize(t *testing.T) {
	if Summarize(AirFluids(300)) == "" {
		t.Fatal("empty summary")
	}
}

func TestValidateT(t *testing.T) {
	if err := ValidateT(300); err != nil {
		t.Fatal(err)
	}
	if err := ValidateT(100); err == nil {
		t.Fatal("accepted invalid temperature")
	}
}

func TestTableText(t *testing.T) {
	if TableText(Catalog()) == "" {
		t.Fatal("empty table")
	}
}

func TestWaterFluids(t *testing.T) {
	f := WaterFluids(300)
	if f.Nu <= 0 {
		t.Fatalf("water fluids=%+v", f)
	}
}
