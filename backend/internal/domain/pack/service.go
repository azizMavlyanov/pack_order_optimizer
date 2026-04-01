package pack

import "sort"

type state struct {
	reachable bool
	packCount int
	prevTotal int
	usedPack  PackSize
}

type CalculationService struct{}

func NewCalculationService() *CalculationService {
	return &CalculationService{}
}

func (s *CalculationService) Calculate(orderQty int, sizes []PackSize) (CalculationResult, error) {
	if orderQty <= 0 {
		return CalculationResult{}, ErrInvalidOrderQuantity
	}

	normalized, err := NormalizePackSizes(sizes)
	if err != nil {
		return CalculationResult{}, err
	}

	result, err := solve(orderQty, normalized)
	if err != nil {
		return CalculationResult{}, err
	}

	return result, nil
}

func NormalizePackSizes(sizes []PackSize) ([]PackSize, error) {
	if len(sizes) == 0 {
		return nil, ErrNoPackSizes
	}

	seen := make(map[PackSize]struct{}, len(sizes))
	normalized := make([]PackSize, 0, len(sizes))

	for _, size := range sizes {
		if !size.IsValid() {
			return nil, ErrInvalidPackSize
		}

		if _, exists := seen[size]; exists {
			return nil, ErrDuplicatePackSize
		}

		seen[size] = struct{}{}
		normalized = append(normalized, size)
	}

	sort.Slice(normalized, func(i, j int) bool {
		return normalized[i] < normalized[j]
	})

	return normalized, nil
}

func solve(orderQty int, sizes []PackSize) (CalculationResult, error) {
	maxPack := int(sizes[len(sizes)-1])
	upperBound := orderQty + maxPack

	dp := make([]state, upperBound+1)
	dp[0] = state{
		reachable: true,
		packCount: 0,
		prevTotal: -1,
	}

	for total := 0; total <= upperBound; total++ {
		if !dp[total].reachable {
			continue
		}

		for _, packSize := range sizes {
			nextTotal := total + int(packSize)
			if nextTotal > upperBound {
				continue
			}

			nextPackCount := dp[total].packCount + 1

			if !dp[nextTotal].reachable || nextPackCount < dp[nextTotal].packCount {
				dp[nextTotal] = state{
					reachable: true,
					packCount: nextPackCount,
					prevTotal: total,
					usedPack:  packSize,
				}
			}
		}
	}

	bestTotal := -1
	for total := orderQty; total <= upperBound; total++ {
		if dp[total].reachable {
			bestTotal = total
			break
		}
	}

	if bestTotal == -1 {
		return CalculationResult{}, ErrNoSolutionFound
	}

	breakdownMap := make(map[PackSize]int)
	totalPacks := 0

	for current := bestTotal; current > 0; {
		st := dp[current]
		breakdownMap[st.usedPack]++
		totalPacks++
		current = st.prevTotal
	}

	breakdown := make([]PackBreakdownItem, 0, len(breakdownMap))
	for _, size := range sizes {
		qty := breakdownMap[size]
		if qty == 0 {
			continue
		}

		breakdown = append(breakdown, PackBreakdownItem{
			Size:     size,
			Quantity: qty,
		})
	}

	sort.Slice(breakdown, func(i, j int) bool {
		return breakdown[i].Size > breakdown[j].Size
	})

	return CalculationResult{
		RequestedItems:    orderQty,
		TotalItemsShipped: bestTotal,
		Overfill:          bestTotal - orderQty,
		TotalPacks:        totalPacks,
		Breakdown:         breakdown,
	}, nil
}
