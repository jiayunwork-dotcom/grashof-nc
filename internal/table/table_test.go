package table

import (
	"testing"

	"grashof-nc/internal/nc"
)

func TestFromResults(t *testing.T) {
	result := nc.NuResult{RaResult: nc.RaResult{Gr: 1, Ra: 1, Regime: "laminar", Height: 2}, Nu: 10, H: 5}
	table := FromResults([]nc.NuResult{result})
	if Rows(table) != 1 || Columns(table) != 6 {
		t.Fatalf("table=%+v", table)
	}
}

func TestMaxColumn(t *testing.T) {
	table := Table{Header: []string{"H", "Gr", "Ra", "regime", "Nu", "h"},
		Rows: [][]string{{"1", "2", "3", "laminar", "4", "5"}, {"2", "3", "4", "turbulent", "6", "7"}}}
	max, err := MaxColumn(table, 4)
	if err != nil {
		t.Fatal(err)
	}
	if max != 6 {
		t.Fatalf("max=%g", max)
	}
}

func TestValidate(t *testing.T) {
	table := Table{Header: []string{"a"}, Rows: [][]string{{"1"}}}
	if err := Validate(table); err != nil {
		t.Fatal(err)
	}
}

func TestTextAndSummary(t *testing.T) {
	table := Table{Header: []string{"a"}, Rows: [][]string{{"1"}}}
	if Text(table) == "" || Summary(table) == "" {
		t.Fatal("empty output")
	}
}

func TestRegimeCounts(t *testing.T) {
	table := Table{Header: []string{"H", "Gr", "Ra", "regime", "Nu", "h"},
		Rows: [][]string{{"1", "2", "3", "laminar", "4", "5"}, {"2", "3", "4", "laminar", "6", "7"}}}
	if RegimeCounts(table)["laminar"] != 2 {
		t.Fatalf("counts=%v", RegimeCounts(table))
	}
}
