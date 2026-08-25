package air

import (
	"testing"
)

func TestAt(t *testing.T) {
	p := At(300)
	if p.Nu <= 0 || p.K <= 0 {
		t.Fatalf("p=%+v", p)
	}
}

func TestFluids(t *testing.T) {
	f := Fluids(300)
	if f.Beta != 1.0/300 {
		t.Fatalf("beta=%g", f.Beta)
	}
}

func TestFilm(t *testing.T) {
	p := Film(310, 290)
	if p.T != 300 {
		t.Fatalf("T=%g", p.T)
	}
}

func TestSummary(t *testing.T) {
	if Summary(At(300)) == "" {
		t.Fatal("empty summary")
	}
}

func TestTable(t *testing.T) {
	if Table([]Properties{At(300), At(350)}) == "" {
		t.Fatal("empty table")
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

func TestPrandtlAt(t *testing.T) {
	if PrandtlAt(300) <= 0 {
		t.Fatal("Pr invalid")
	}
}
