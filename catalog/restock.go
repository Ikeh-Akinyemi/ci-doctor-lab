package catalog

import "sync"

// LowStock reports the SKUs whose stock is below threshold. It checks the
// products concurrently with a small worker pool and returns the SKUs in the
// order the products were given.
func LowStock(products []Product, threshold, workers int) []string {
	if workers < 1 {
		workers = 1
	}
	low := make([]bool, len(products))
	jobs := make(chan int)

	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				low[i] = products[i].Stock < threshold
			}
		}()
	}
	for i := range products {
		jobs <- i
	}
	close(jobs)
	wg.Wait()

	var skus []string
	for i, p := range products {
		if low[i] {
			skus = append(skus, p.SKU)
		}
	}
	return skus
}
