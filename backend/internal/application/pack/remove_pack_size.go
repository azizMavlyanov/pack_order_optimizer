package pack

import (
	"context"

	domain "github.com/azizMavlyanov/pack_order_optimizer/internal/domain/pack"
)

type RemovePackSizeUseCase struct {
	repo domain.PackSizeRepository
}

func NewRemovePackSizeUseCase(repo domain.PackSizeRepository) *RemovePackSizeUseCase {
	return &RemovePackSizeUseCase{
		repo: repo,
	}
}

func (uc *RemovePackSizeUseCase) Execute(
	ctx context.Context,
	in RemovePackSizeInput,
) (RemovePackSizeOutput, error) {
	size, err := domain.NewPackSize(in.Size)
	if err != nil {
		return RemovePackSizeOutput{}, err
	}

	current, err := uc.repo.GetAll(ctx)
	if err != nil {
		return RemovePackSizeOutput{}, err
	}

	updated := make([]domain.PackSize, 0, len(current))
	found := false

	for _, existing := range current {
		if existing == size {
			found = true
			continue
		}
		updated = append(updated, existing)
	}

	if !found {
		return RemovePackSizeOutput{}, domain.ErrPackSizeNotFound
	}

	if err := uc.repo.ReplaceAll(ctx, updated); err != nil {
		return RemovePackSizeOutput{}, err
	}

	return RemovePackSizeOutput{
		PackSizes: toIntSlice(updated),
	}, nil
}
