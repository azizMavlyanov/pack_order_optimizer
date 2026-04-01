package pack

import "testing"

func TestNewPackSize(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		input   int
		want    PackSize
		wantErr error
	}{
		{"valid", 250, PackSize(250), nil},
		{"zero", 0, 0, ErrInvalidPackSize},
		{"negative", -1, 0, ErrInvalidPackSize},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := NewPackSize(tt.input)

			if err != tt.wantErr {
				t.Fatalf("expected err %v, got %v", tt.wantErr, err)
			}

			if got != tt.want {
				t.Fatalf("expected %v, got %v", tt.want, got)
			}
		})
	}
}

func TestMustPackSize(t *testing.T) {
	t.Parallel()

	t.Run("valid", func(t *testing.T) {
		t.Parallel()

		got := MustPackSize(100)
		if got != 100 {
			t.Fatalf("expected 100, got %d", got)
		}
	})

	t.Run("panic", func(t *testing.T) {
		t.Parallel()

		defer func() {
			if r := recover(); r == nil {
				t.Fatal("expected panic")
			}
		}()

		_ = MustPackSize(0)
	})
}

func TestPackSize_IsValid(t *testing.T) {
	t.Parallel()

	if !PackSize(10).IsValid() {
		t.Fatal("expected valid pack size")
	}

	if PackSize(0).IsValid() {
		t.Fatal("expected invalid pack size")
	}
}
