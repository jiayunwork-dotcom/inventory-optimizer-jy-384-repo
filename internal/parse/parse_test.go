package parse

import (
	"strings"
	"testing"
)

func TestParseItemsValid(t *testing.T) {
	csv := "sku,annual_demand,unit_cost,lead_time_days\n" +
		"A,100,10,5\n" +
		"B,50,10,3\n" +
		"C,10,10,2\n"
	items, err := ParseItems(strings.NewReader(csv))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(items) != 3 {
		t.Fatalf("expected 3 items, got %d", len(items))
	}
	if items[0].SKU != "A" || items[0].AnnualDemand != 100 || items[0].UnitCost != 10 || items[0].LeadTime != 5 {
		t.Fatalf("unexpected first item: %+v", items[0])
	}
	if items[2].SKU != "C" {
		t.Fatalf("expected last sku C, got %s", items[2].SKU)
	}
}

func TestParseItemsNegativeDemand(t *testing.T) {
	csv := "sku,annual_demand,unit_cost,lead_time_days\n" +
		"X,-5,10,2\n"
	_, err := ParseItems(strings.NewReader(csv))
	if err == nil {
		t.Fatal("expected error for negative demand, got nil")
	}
	if !strings.Contains(err.Error(), "negative demand") {
		t.Fatalf("expected negative demand error, got %v", err)
	}
}

func TestParseItemsNegativeCost(t *testing.T) {
	csv := "sku,annual_demand,unit_cost,lead_time_days\n" +
		"X,5,-10,2\n"
	_, err := ParseItems(strings.NewReader(csv))
	if err == nil {
		t.Fatal("expected error for negative cost, got nil")
	}
	if !strings.Contains(err.Error(), "negative cost") {
		t.Fatalf("expected negative cost error, got %v", err)
	}
}

func TestParseItemsNoHeader(t *testing.T) {
	csv := "A,100,10,5\n"
	items, err := ParseItems(strings.NewReader(csv))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}
	if items[0].SKU != "A" {
		t.Fatalf("unexpected sku: %s", items[0].SKU)
	}
}
