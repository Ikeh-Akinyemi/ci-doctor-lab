package catalog

import (
	"fmt"
	"reflect"
	"testing"
)

func TestLowStock(t *testing.T) {
	got := LowStock(loadFixture(t), 5, 4)
	want := []string{"AP-101", "GD-201", "TL-400"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("LowStock = %v, want %v", got, want)
	}
}

func BenchmarkLowStock(b *testing.B) {
	products := make([]Product, 20000)
	for i := range products {
		products[i] = Product{SKU: fmt.Sprintf("SKU-%05d", i), Stock: i % 10}
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		LowStock(products, 5, 4)
	}
}
