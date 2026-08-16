// Package abc classifies inventory items by annual usage value (ABC/Pareto).
package abc

import (
	"sort"

	"inventory-optimizer/internal/parse"
)

// Class is an ABC category.
type Class string

const (
	ClassA Class = "A"
	ClassB Class = "B"
	ClassC Class = "C"
)

// UsageValue returns the annual usage value of an item.
func UsageValue(it parse.Item) float64 {
	return it.AnnualDemand * it.UnitCost
}

// Classify assigns each item an ABC class based on its share of cumulative
// usage value: the top items up to 80% of cumulative usage are A, up to 95% are
// B, and the remainder are C. Items are ordered by usage value descending using
// a stable sort. An empty or nil input yields an empty map and a nil error.
func Classify(items []parse.Item) (map[string]Class, error) {
	if len(items) == 0 {
		return map[string]Class{}, nil
	}

	ordered := make([]parse.Item, len(items))
	copy(ordered, items)
	sort.SliceStable(ordered, func(i, j int) bool {
		return UsageValue(ordered[i]) > UsageValue(ordered[j])
	})

	var total float64
	for _, it := range ordered {
		total += UsageValue(it)
	}

	classes := make(map[string]Class, len(ordered))
	var cum float64
	for _, it := range ordered {
		cum += UsageValue(it)
		var pct float64
		if total > 0 {
			pct = cum / total * 100
		}
		switch {
		case pct <= 80:
			classes[it.SKU] = ClassA
		case pct <= 95:
			classes[it.SKU] = ClassB
		default:
			classes[it.SKU] = ClassC
		}
	}

	return classes, nil
}
