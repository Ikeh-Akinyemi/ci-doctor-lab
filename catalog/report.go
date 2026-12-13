package catalog

import (
	"fmt"
	"sort"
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

// FormatCounts renders category counts as "category=n" pairs, one per line,
// in alphabetical order so the report is stable between runs.
func FormatCounts(counts map[string]int) string {
	categories := make([]string, 0, len(counts))
	for c := range counts {
		categories = append(categories, c)
	}
	sort.Strings(categories)

	var b strings.Builder
	for _, c := range categories {
		fmt.Fprintf(&b, "%s=%d\n", c, counts[c])
	}
	return b.String()
}
