package catalog

import "testing"

func loadFixture(t *testing.T) []Product {
	t.Helper()
	products, err := Load("testdata/products.json")
	if err != nil {
		t.Fatal(err)
	}
	return products
}

func TestLoad(t *testing.T) {
	products := loadFixture(t)
	if len(products) != 8 {
		t.Fatalf("got %d products, want 8", len(products))
	}
	if products[0].SKU != "AP-100" {
		t.Errorf("first SKU = %q, want AP-100", products[0].SKU)
	}
}
