package catalog

import (
	"fmt"
	"strings"
)

// CountByCategory returns how many products fall in each category.
func CountByCategory(products []Product) map[string]int {
	counts := make(map[string]int)
	for _, p := range products {
		counts[p.Category]++
	}
	return counts
}

// FormatCounts renders category counts as "category=n" pairs, one per line.
func FormatCounts(counts map[string]int) string {
	var b strings.Builder
	for c, n := range counts {
		fmt.Fprintf(&b, "%s=%d\n", c, n)
	}
	return b.String()
}
