package pack

// PackSize represents the size of a pack as a positive integer.
type PackSize int

// NewPackSize creates a new PackSize from the given integer value.
// Returns ErrInvalidPackSize if the value is less than or equal to zero.
func NewPackSize(v int) (PackSize, error) {
	if v <= 0 {
		return 0, ErrInvalidPackSize
	}

	return PackSize(v), nil
}

// MustPackSize creates a new PackSize from the given integer value.
// It panics if the value is invalid.
func MustPackSize(v int) PackSize {
	p, err := NewPackSize(v)
	if err != nil {
		panic(err)
	}

	return p
}

// Int returns the underlying integer value of the PackSize.
func (p PackSize) Int() int {
	return int(p)
}

// IsValid reports whether the PackSize is a positive integer.
func (p PackSize) IsValid() bool {
	return p > 0
}
