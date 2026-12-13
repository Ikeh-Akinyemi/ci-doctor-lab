package catalog

import (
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
