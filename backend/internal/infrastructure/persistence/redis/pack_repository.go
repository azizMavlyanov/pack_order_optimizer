package redis

import (
	"context"
	"encoding/json"
	"fmt"

	domain "github.com/azizMavlyanov/pack_order_optimizer/internal/domain/pack"
	goredis "github.com/redis/go-redis/v9"
)

const packSizesKey = "pack_sizes"

type PackSizeRepository interface {
	GetAll(ctx context.Context) ([]domain.PackSize, error)
	ReplaceAll(ctx context.Context, sizes []domain.PackSize) error
}

type PackRepository struct {
	client *goredis.Client
}

func NewPackRepository(client *goredis.Client) *PackRepository {
	return &PackRepository{
		client: client,
	}
}

func (r *PackRepository) GetAll(ctx context.Context) ([]domain.PackSize, error) {
	raw, err := r.client.Get(ctx, packSizesKey).Result()
	if err != nil {
		if err == goredis.Nil {
			return []domain.PackSize{}, nil
		}
		return nil, fmt.Errorf("get pack sizes from redis: %w", err)
	}

	var rawSizes []int
	if err := json.Unmarshal([]byte(raw), &rawSizes); err != nil {
		return nil, fmt.Errorf("unmarshal pack sizes: %w", err)
	}

	result := make([]domain.PackSize, 0, len(rawSizes))
	for _, size := range rawSizes {
		packSize, err := domain.NewPackSize(size)
		if err != nil {
			return nil, fmt.Errorf("invalid pack size from storage: %w", err)
		}
		result = append(result, packSize)
	}

	normalized, err := domain.NormalizePackSizes(result)
	if err != nil {
		return nil, fmt.Errorf("normalize pack sizes from storage: %w", err)
	}

	return normalized, nil
}

func (r *PackRepository) ReplaceAll(ctx context.Context, sizes []domain.PackSize) error {
	normalized, err := domain.NormalizePackSizes(sizes)
	if err != nil {
		return fmt.Errorf("normalize pack sizes before save: %w", err)
	}

	rawSizes := make([]int, 0, len(normalized))
	for _, size := range normalized {
		rawSizes = append(rawSizes, size.Int())
	}

	payload, err := json.Marshal(rawSizes)
	if err != nil {
		return fmt.Errorf("marshal pack sizes: %w", err)
	}

	if err := r.client.Set(ctx, packSizesKey, payload, 0).Err(); err != nil {
		return fmt.Errorf("save pack sizes to redis: %w", err)
	}

	return nil
}
