package pack

import (
	"context"

	domain "github.com/azizMavlyanov/pack_order_optimizer/internal/domain/pack"
)

type GetPackSizesUseCase struct {
	repo domain.PackSizeRepository
}

func NewGetPackSizesUseCase(repo domain.PackSizeRepository) *GetPackSizesUseCase {
	return &GetPackSizesUseCase{
		repo: repo,
	}
}

func (uc *GetPackSizesUseCase) Execute(ctx context.Context) (GetPackSizesOutput, error) {
	sizes, err := uc.repo.GetAll(ctx)
	if err != nil {
		return GetPackSizesOutput{}, err
	}

	result := GetPackSizesOutput{
		PackSizes: make([]int, 0, len(sizes)),
	}

	for _, size := range sizes {
		result.PackSizes = append(result.PackSizes, size.Int())
	}

	return result, nil
}
