package pack

import "testing"

func TestPackBreakdownItem_TotalItems(t *testing.T) {
	t.Parallel()

	item := PackBreakdownItem{
		Size:     PackSize(250),
		Quantity: 3,
	}

	got := item.TotalItems()
	want := 750

	if got != want {
		t.Fatalf("expected %d, got %d", want, got)
	}
}
