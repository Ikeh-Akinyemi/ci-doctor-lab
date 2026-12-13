package catalog

import (
	"fmt"
	"reflect"
	"testing"
	"time"
)

func TestLowStock(t *testing.T) {
	got := LowStock(loadFixture(t), 5, 4)
	want := []string{"AP-101", "GD-201", "TL-400"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("LowStock = %v, want %v", got, want)
	}
}

func TestLowStockIsFast(t *testing.T) {
	products := make([]Product, 20000)
	for i := range products {
		products[i] = Product{SKU: fmt.Sprintf("SKU-%05d", i), Stock: i % 10}
	}
	start := time.Now()
	LowStock(products, 5, 4)
	if elapsed := time.Since(start); elapsed > 8*time.Millisecond {
		t.Fatalf("LowStock took %v for %d products, budget is 8ms", elapsed, len(products))
	}
}
