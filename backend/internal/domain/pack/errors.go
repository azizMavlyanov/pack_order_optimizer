package pack

import "errors"

var (
	ErrInvalidPackSize      = errors.New("invalid pack size")
	ErrDuplicatePackSize    = errors.New("duplicate pack size")
	ErrNoPackSizes          = errors.New("no pack sizes configured")
	ErrInvalidOrderQuantity = errors.New("invalid order quantity")
	ErrNoSolutionFound      = errors.New("no valid pack combination found")
	ErrPackSizeNotFound     = errors.New("pack size not found")
)
