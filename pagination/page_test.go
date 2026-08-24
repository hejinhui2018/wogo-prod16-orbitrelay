package pagination

import "testing"

func TestPage(t *testing.T) {
	x, n := Page([]int{1, 2, 3}, 1, 1)
	if len(x) != 1 || n != 2 {
		t.Fatal(x, n)
	}
}
