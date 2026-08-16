package abc

import (
	"testing"

	"inventory-optimizer/internal/parse"
)

func TestClassifyPareto(t *testing.T) {
	items := []parse.Item{
		{SKU: "A", AnnualDemand: 100, UnitCost: 10},
		{SKU: "B", AnnualDemand: 50, UnitCost: 10},
		{SKU: "C", AnnualDemand: 10, UnitCost: 10},
	}
	classes, err := Classify(items)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if classes["A"] != ClassA {
		t.Fatalf("expected A to be class A, got %s", classes["A"])
	}
	if classes["B"] != ClassB {
		t.Fatalf("expected B to be class B, got %s", classes["B"])
	}
	if classes["C"] != ClassC {
		t.Fatalf("expected C to be class C, got %s", classes["C"])
	}
}

func TestClassifyEmpty(t *testing.T) {
	classes, err := Classify(nil)
	if err != nil {
		t.Fatalf("expected nil error for empty input, got %v", err)
	}
	if len(classes) != 0 {
		t.Fatalf("expected empty map, got %d entries", len(classes))
	}

	classes2, err := Classify([]parse.Item{})
	if err != nil {
		t.Fatalf("expected nil error for empty slice, got %v", err)
	}
	if len(classes2) != 0 {
		t.Fatalf("expected empty map for empty slice, got %d entries", len(classes2))
	}
}
