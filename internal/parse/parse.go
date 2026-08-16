// Package parse reads inventory item records from CSV input.
package parse

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
)

// Item represents a single inventory record.
type Item struct {
	SKU          string
	AnnualDemand float64
	UnitCost     float64
	LeadTime     float64
}

// ParseItems reads CSV rows with header
// "sku,annual_demand,unit_cost,lead_time_days".
// The header row is skipped when its first cell equals "sku".
// A non-numeric field yields an error containing "invalid ...".
// Negative demand yields "negative demand" and negative cost yields
// "negative cost".
func ParseItems(r io.Reader) ([]Item, error) {
	cr := csv.NewReader(r)

	first := true
	var items []Item
	for {
		record, err := cr.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("read record: %w", err)
		}

		if first {
			first = false
			if len(record) > 0 && record[0] == "sku" {
				continue
			}
		}

		if len(record) < 4 {
			return nil, fmt.Errorf("invalid row: expected 4 fields, got %d", len(record))
		}

		demand, err := strconv.ParseFloat(record[1], 64)
		if err != nil {
			return nil, fmt.Errorf("invalid annual_demand %q: %w", record[1], err)
		}
		cost, err := strconv.ParseFloat(record[2], 64)
		if err != nil {
			return nil, fmt.Errorf("invalid unit_cost %q: %w", record[2], err)
		}
		lead, err := strconv.ParseFloat(record[3], 64)
		if err != nil {
			return nil, fmt.Errorf("invalid lead_time_days %q: %w", record[3], err)
		}

		if demand < 0 {
			return nil, fmt.Errorf("negative demand for sku %q", record[0])
		}
		if cost < 0 {
			return nil, fmt.Errorf("negative cost for sku %q", record[0])
		}

		items = append(items, Item{
			SKU:          record[0],
			AnnualDemand: demand,
			UnitCost:     cost,
			LeadTime:     lead,
		})
	}

	return items, nil
}
