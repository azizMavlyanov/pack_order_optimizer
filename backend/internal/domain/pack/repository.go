package pack

import "context"

// PackSizeRepository defines the interface for managing pack size persistence.
type PackSizeRepository interface {
	// GetAll retrieves all available pack sizes from the repository.
	GetAll(ctx context.Context) ([]PackSize, error)
	// ReplaceAll replaces all existing pack sizes with the provided set.
	ReplaceAll(ctx context.Context, sizes []PackSize) error
}
