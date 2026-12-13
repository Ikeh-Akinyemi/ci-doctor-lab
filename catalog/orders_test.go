package catalog

import "testing"

func TestUnitsSold(t *testing.T) {
	orders, err := LoadOrders("testdata/orders.json")
	if err != nil {
		t.Fatal(err)
	}
	sold := UnitsSold(orders)
	if sold["AP-100"] != 6 {
		t.Errorf("AP-100 sold %d, want 6", sold["AP-100"])
	}
	if sold["TL-400"] != 1 {
		t.Errorf("TL-400 sold %d, want 1", sold["TL-400"])
	}
}
