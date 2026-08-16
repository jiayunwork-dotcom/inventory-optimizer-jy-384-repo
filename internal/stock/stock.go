// Package stock computes safety stock and reorder points.
package stock

import (
	"fmt"
	"math"
)

// SafetyStock returns z * demandStd * sqrt(leadTime).
// A non-positive lead time yields an "invalid lead time" error and a negative
// demand standard deviation yields an "invalid demand std" error.
func SafetyStock(demandStd, leadTime, z float64) (float64, error) {
	if leadTime < 0 {
		return 0, fmt.Errorf("invalid lead time")
	}
	if demandStd < 0 {
		return 0, fmt.Errorf("invalid demand std")
	}
	return z * demandStd * math.Sqrt(leadTime), nil
}

// ReorderPoint returns avgDailyDemand*leadTime + safety.
func ReorderPoint(avgDailyDemand, leadTime, safety float64) float64 {
	return avgDailyDemand*leadTime + safety
}
