package pack

import (
	"context"

	domain "github.com/azizMavlyanov/pack_order_optimizer/internal/domain/pack"
)

type UpdatePackSizesUseCase struct {
	repo domain.PackSizeRepository
}

func NewUpdatePackSizesUseCase(repo domain.PackSizeRepository) *UpdatePackSizesUseCase {
	return &UpdatePackSizesUseCase{
		repo: repo,
	}
}

func (uc *UpdatePackSizesUseCase) Execute(
	ctx context.Context,
	in UpdatePackSizesInput,
) (UpdatePackSizesOutput, error) {
	sizes := make([]domain.PackSize, 0, len(in.PackSizes))

	for _, rawSize := range in.PackSizes {
		size, err := domain.NewPackSize(rawSize)
		if err != nil {
			return UpdatePackSizesOutput{}, err
		}

		sizes = append(sizes, size)
	}

	normalized, err := domain.NormalizePackSizes(sizes)
	if err != nil {
		return UpdatePackSizesOutput{}, err
	}

	if err := uc.repo.ReplaceAll(ctx, normalized); err != nil {
		return UpdatePackSizesOutput{}, err
	}

	out := UpdatePackSizesOutput{
		PackSizes: make([]int, 0, len(normalized)),
	}

	for _, size := range normalized {
		out.PackSizes = append(out.PackSizes, size.Int())
	}

	return out, nil
}
