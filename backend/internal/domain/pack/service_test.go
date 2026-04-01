package pack

import "testing"

func TestNormalizePackSizes(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		input   []PackSize
		want    []PackSize
		wantErr error
	}{
		{
			name:  "valid sorted",
			input: []PackSize{500, 250, 1000},
			want:  []PackSize{250, 500, 1000},
		},
		{
			name:    "empty",
			input:   nil,
			wantErr: ErrNoPackSizes,
		},
		{
			name:    "invalid",
			input:   []PackSize{250, 0},
			wantErr: ErrInvalidPackSize,
		},
		{
			name:    "duplicate",
			input:   []PackSize{250, 250},
			wantErr: ErrDuplicatePackSize,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := NormalizePackSizes(tt.input)

			if err != tt.wantErr {
				t.Fatalf("expected err %v, got %v", tt.wantErr, err)
			}

			if len(got) != len(tt.want) {
				t.Fatalf("expected len %d, got %d", len(tt.want), len(got))
			}

			for i := range got {
				if got[i] != tt.want[i] {
					t.Fatalf("expected %v, got %v", tt.want[i], got[i])
				}
			}
		})
	}
}

func TestCalculationService_Calculate(t *testing.T) {
	t.Parallel()

	svc := NewCalculationService()

	tests := []struct {
		name     string
		orderQty int
		sizes    []PackSize
		want     CalculationResult
		wantErr  error
	}{
		{
			name:     "exact match",
			orderQty: 10,
			sizes:    []PackSize{3, 5, 6},
			want: CalculationResult{
				RequestedItems:    10,
				TotalItemsShipped: 10,
				Overfill:          0,
				TotalPacks:        2,
				Breakdown: []PackBreakdownItem{
					{Size: 5, Quantity: 2},
				},
			},
		},
		{
			name:     "overfill",
			orderQty: 1,
			sizes:    []PackSize{3, 5},
			want: CalculationResult{
				RequestedItems:    1,
				TotalItemsShipped: 3,
				Overfill:          2,
				TotalPacks:        1,
				Breakdown: []PackBreakdownItem{
					{Size: 3, Quantity: 1},
				},
			},
		},
		{
			name:     "invalid qty",
			orderQty: 0,
			sizes:    []PackSize{3},
			wantErr:  ErrInvalidOrderQuantity,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := svc.Calculate(tt.orderQty, tt.sizes)

			if err != tt.wantErr {
				t.Fatalf("expected err %v, got %v", tt.wantErr, err)
			}

			if err != nil {
				return
			}

			assertResult(t, got, tt.want)
		})
	}
}

func assertResult(t *testing.T, got, want CalculationResult) {
	t.Helper()

	if got.TotalItemsShipped != want.TotalItemsShipped {
		t.Fatalf("expected shipped %d, got %d", want.TotalItemsShipped, got.TotalItemsShipped)
	}

	if got.Overfill != want.Overfill {
		t.Fatalf("expected overfill %d, got %d", want.Overfill, got.Overfill)
	}

	if got.TotalPacks != want.TotalPacks {
		t.Fatalf("expected packs %d, got %d", want.TotalPacks, got.TotalPacks)
	}

	if len(got.Breakdown) != len(want.Breakdown) {
		t.Fatalf("expected breakdown len %d, got %d", len(want.Breakdown), len(got.Breakdown))
	}
}
