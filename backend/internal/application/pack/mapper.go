package pack

import domain "github.com/azizMavlyanov/pack_order_optimizer/internal/domain/pack"

func toIntSlice(sizes []domain.PackSize) []int {
	result := make([]int, 0, len(sizes))
	for _, size := range sizes {
		result = append(result, size.Int())
	}
	return result
}
