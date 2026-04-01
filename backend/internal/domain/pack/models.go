package pack

// PackBreakdownItem represents a single line in the pack breakdown,
// indicating how many packs of a given size are included.
type PackBreakdownItem struct {
	Size     PackSize
	Quantity int
}

// TotalItems returns the total number of items contained in this breakdown line
// (pack size multiplied by the quantity of packs).
func (i PackBreakdownItem) TotalItems() int {
	return int(i.Size) * i.Quantity
}

// CalculationResult holds the outcome of a pack calculation,
// including the breakdown of packs, totals, and any overfill.
type CalculationResult struct {
	// RequestedItems is the number of items originally requested by the customer.
	RequestedItems int
	// TotalItemsShipped is the actual number of items that will be shipped.
	TotalItemsShipped int
	// Overfill is the difference between TotalItemsShipped and RequestedItems.
	Overfill int
	// TotalPacks is the total number of packs used to fulfil the order.
	TotalPacks int
	// Breakdown lists each pack size and its quantity in the result.
	Breakdown []PackBreakdownItem
}
