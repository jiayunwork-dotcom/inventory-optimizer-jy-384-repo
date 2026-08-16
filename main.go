package main

import (
	"fmt"
	"os"

	"inventory-optimizer/internal/abc"
	"inventory-optimizer/internal/parse"
	"inventory-optimizer/internal/stock"
)

func usage() {
	fmt.Fprintln(os.Stderr, "usage: go run . -input items.csv [-z 1.65]")
}

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	var input string
	var z float64 = 1.65

	i := 0
	for i < len(args) {
		a := args[i]
		switch a {
		case "-input":
			if i+1 >= len(args) {
				usage()
				return 2
			}
			input = args[i+1]
			i += 2
		case "-z":
			if i+1 >= len(args) {
				usage()
				return 2
			}
			var err error
			z, err = parseFloat(args[i+1])
			if err != nil {
				usage()
				return 2
			}
			i += 2
		default:
			usage()
			return 2
		}
	}

	if input == "" {
		usage()
		return 2
	}

	f, err := os.Open(input)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: cannot open input file: %v\n", err)
		return 1
	}
	defer f.Close()

	items, err := parse.ParseItems(f)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 1
	}

	classes, err := abc.Classify(items)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 1
	}

	fmt.Printf("ABC classification (%d items):\n", len(items))
	for _, it := range items {
		c := classes[it.SKU]
		fmt.Printf("  %s: class %s, usage value %.2f\n", it.SKU, c, abc.UsageValue(it))
	}

	fmt.Println("\nSafety stock & reorder point:")
	for _, it := range items {
		daily := it.AnnualDemand / 365.0
		// Assume demand std is 10% of average daily demand (heuristic).
		demandStd := daily * 0.1
		ss, err := stock.SafetyStock(demandStd, it.LeadTime, z)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error computing safety stock for %s: %v\n", it.SKU, err)
			return 1
		}
		rp := stock.ReorderPoint(daily, it.LeadTime, ss)
		fmt.Printf("  %s: safety stock %.2f, reorder point %.2f\n", it.SKU, ss, rp)
	}

	return 0
}

func parseFloat(s string) (float64, error) {
	var v float64
	_, err := fmt.Sscanf(s, "%g", &v)
	if err != nil {
		return 0, err
	}
	return v, nil
}
