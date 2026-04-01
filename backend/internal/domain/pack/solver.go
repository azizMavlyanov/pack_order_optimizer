package pack

// Solver defines the interface for calculating the optimal pack combination
// to fulfill a given order quantity using the available pack sizes.
type Solver interface {
	// Calculate determines the best combination of packs needed to fulfill
	// the specified orderQty using the provided sizes. It returns a
	// CalculationResult or an error if the calculation cannot be performed.
	Calculate(orderQty int, sizes []PackSize) (CalculationResult, error)
}
