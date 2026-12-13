package catalog

// Page returns the products on a 1-based page of the given size.
// Pages past the end are empty.
func Page(products []Product, page, size int) []Product {
	if page < 1 || size < 1 {
		return nil
	}
	start := (page - 1) * size
	if start >= len(products) {
		return nil
	}
	end := start + size
	if end > len(products) {
		end = len(products)
	}
	return products[start:end]
}

// PageCount returns how many pages of the given size the products fill.
func PageCount(products []Product, size int) int {
	if size < 1 {
		return 0
	}
	return (len(products) + size - 1) / size
}
