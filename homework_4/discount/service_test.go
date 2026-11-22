package discount

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestValidatePercent(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		percent int
		wantErr error
	}{
		{
			name:    "zero percent",
			percent: 0,
			wantErr: nil,
		},
		{
			name:    "valid percent",
			percent: 10,
			wantErr: nil,
		},
		{
			name:    "maximum percent",
			percent: 100,
			wantErr: nil,
		},
		{
			name:    "negative percent",
			percent: -1,
			wantErr: ErrInvalidPercent,
		},
		{
			name:    "percent greater than 100",
			percent: 101,
			wantErr: ErrInvalidPercent,
		},
	}

	for _, tc := range tests {
		tc := tc

		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			err := ValidatePercent(tc.percent)

			if tc.wantErr != nil {
				require.ErrorIs(t, err, tc.wantErr)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestApply(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		price   int
		percent int
		want    int
		wantErr error
	}{
		{
			name:    "regular discount",
			price:   1000,
			percent: 10,
			want:    900,
		},
		{
			name:    "zero discount",
			price:   1000,
			percent: 0,
			want:    1000,
		},
		{
			name:    "100 percent discount",
			price:   1000,
			percent: 100,
			want:    0,
		},
		{
			name:    "negative price",
			price:   -100,
			percent: 10,
			wantErr: ErrNegativePrice,
		},
		{
			name:    "negative discount",
			price:   1000,
			percent: -1,
			wantErr: ErrInvalidPercent,
		},
		{
			name:    "discount greater than 100",
			price:   1000,
			percent: 101,
			wantErr: ErrInvalidPercent,
		},
	}

	for _, tc := range tests {
		tc := tc

		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := Apply(tc.price, tc.percent)

			if tc.wantErr != nil {
				require.ErrorIs(t, err, tc.wantErr)
				return
			}

			require.NoError(t, err)
			require.Equal(t, tc.want, got)
		})
	}
}

func TestFinalPrice(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		items   []Item
		want    int
		wantErr error
	}{
		{
			name:  "empty list",
			items: []Item{},
			want:  0,
		},
		{
			name: "multiple items",
			items: []Item{
				{Price: 1000, DiscountPercent: 10},
				{Price: 500, DiscountPercent: 20},
				{Price: 200, DiscountPercent: 0},
			},
			want: 1500,
		},
		{
			name: "item with negative price",
			items: []Item{
				{Price: 1000, DiscountPercent: 10},
				{Price: -100, DiscountPercent: 10},
			},
			wantErr: ErrNegativePrice,
		},
		{
			name: "item with invalid discount",
			items: []Item{
				{Price: 1000, DiscountPercent: 10},
				{Price: 500, DiscountPercent: 101},
			},
			wantErr: ErrInvalidPercent,
		},
	}

	for _, tc := range tests {
		tc := tc

		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := FinalPrice(tc.items)

			if tc.wantErr != nil {
				require.ErrorIs(t, err, tc.wantErr)
				return
			}

			require.NoError(t, err)
			require.Equal(t, tc.want, got)
		})
	}
}
