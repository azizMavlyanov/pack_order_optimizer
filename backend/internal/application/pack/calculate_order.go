package pack

import (
	"context"

	domain "github.com/azizMavlyanov/pack_order_optimizer/internal/domain/pack"
)

type CalculateOrderUseCase struct {
	repo   domain.PackSizeRepository
	solver domain.Solver
}

func NewCalculateOrderUseCase(
	repo domain.PackSizeRepository,
	solver domain.Solver,
) *CalculateOrderUseCase {
	return &CalculateOrderUseCase{
		repo:   repo,
		solver: solver,
	}
}

func (uc *CalculateOrderUseCase) Execute(
	ctx context.Context,
	in CalculateOrderInput,
) (CalculateOrderOutput, error) {
	sizes, err := uc.repo.GetAll(ctx)
	if err != nil {
		return CalculateOrderOutput{}, err
	}

	result, err := uc.solver.Calculate(in.Items, sizes)
	if err != nil {
		return CalculateOrderOutput{}, err
	}

	output := CalculateOrderOutput{
		RequestedItems:    result.RequestedItems,
		TotalItemsShipped: result.TotalItemsShipped,
		Overfill:          result.Overfill,
		TotalPacks:        result.TotalPacks,
		Breakdown:         make([]PackBreakdownItemDTO, 0, len(result.Breakdown)),
	}

	for _, item := range result.Breakdown {
		output.Breakdown = append(output.Breakdown, PackBreakdownItemDTO{
			Size:     item.Size.Int(),
			Quantity: item.Quantity,
		})
	}

	return output, nil
}
