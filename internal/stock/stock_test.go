package stock

import (
	"math"
	"testing"
)

func TestSafetyStockCompute(t *testing.T) {
	got, err := SafetyStock(10, 4, 1.65)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := 1.65 * 10 * math.Sqrt(4) // = 33.0
	if math.Abs(got-want) > 0.01 {
		t.Fatalf("expected %.2f, got %.2f", want, got)
	}
}

func TestSafetyStockBadLeadTime(t *testing.T) {
	_, err := SafetyStock(10, 0, 1.65)
	if err == nil {
		t.Fatal("expected error for zero lead time, got nil")
	}
	if err.Error() != "invalid lead time" {
		t.Fatalf("expected 'invalid lead time', got %v", err)
	}
}

func TestSafetyStockBadDemandStd(t *testing.T) {
	_, err := SafetyStock(-1, 4, 1.65)
	if err == nil {
		t.Fatal("expected error for negative demand std, got nil")
	}
	if err.Error() != "invalid demand std" {
		t.Fatalf("expected 'invalid demand std', got %v", err)
	}
}

func TestReorderPoint(t *testing.T) {
	got := ReorderPoint(10, 5, 20)
	if got != 70 {
		t.Fatalf("expected 70, got %v", got)
	}
}
