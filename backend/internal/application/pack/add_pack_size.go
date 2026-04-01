package pack

import (
	"context"

	domain "github.com/azizMavlyanov/pack_order_optimizer/internal/domain/pack"
)

type AddPackSizeUseCase struct {
	repo domain.PackSizeRepository
}

func NewAddPackSizeUseCase(repo domain.PackSizeRepository) *AddPackSizeUseCase {
	return &AddPackSizeUseCase{
		repo: repo,
	}
}

func (uc *AddPackSizeUseCase) Execute(
	ctx context.Context,
	in AddPackSizeInput,
) (AddPackSizeOutput, error) {
	size, err := domain.NewPackSize(in.Size)
	if err != nil {
		return AddPackSizeOutput{}, err
	}

	current, err := uc.repo.GetAll(ctx)
	if err != nil {
		return AddPackSizeOutput{}, err
	}

	updated := append(append([]domain.PackSize{}, current...), size)

	normalized, err := domain.NormalizePackSizes(updated)
	if err != nil {
		return AddPackSizeOutput{}, err
	}

	if err := uc.repo.ReplaceAll(ctx, normalized); err != nil {
		return AddPackSizeOutput{}, err
	}

	return AddPackSizeOutput{
		PackSizes: toIntSlice(normalized),
	}, nil
}
