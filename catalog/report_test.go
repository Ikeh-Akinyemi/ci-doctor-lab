package catalog

import "testing"

func TestFormatCounts(t *testing.T) {
	counts := CountByCategory(loadFixture(t))
	got := FormatCounts(counts)
	want := "books=1\ngarden=2\nkitchen=2\noffice=2\ntools=1\n"
	if got != want {
		t.Errorf("FormatCounts() =\n%s\nwant\n%s", got, want)
	}
}
