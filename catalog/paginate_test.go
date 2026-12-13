package catalog

import "testing"

func TestPage(t *testing.T) {
	products := loadFixture(t)
	tests := []struct {
		page, size int
		first      string
		n          int
	}{
		{1, 3, "AP-100", 3},
		{2, 3, "GD-201", 3},
		{3, 3, "TL-400", 2},
		{4, 3, "", 0},
	}
	for _, tt := range tests {
		got := Page(products, tt.page, tt.size)
		if len(got) != tt.n {
			t.Errorf("Page(%d, %d) returned %d products, want %d", tt.page, tt.size, len(got), tt.n)
			continue
		}
		if tt.n > 0 && got[0].SKU != tt.first {
			t.Errorf("Page(%d, %d) starts at %s, want %s", tt.page, tt.size, got[0].SKU, tt.first)
		}
	}
	if n := PageCount(products, 3); n != 3 {
		t.Errorf("PageCount = %d, want 3", n)
	}
}
