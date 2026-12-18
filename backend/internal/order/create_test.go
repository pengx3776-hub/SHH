package order

import (
	"context"
	"testing"
)

func TestCreateRejectsInvalidInputBeforeDatabase(t *testing.T) {
	valid := CreateInput{
		ID:       "123e4567-e89b-12d3-a456-426614174000",
		SellerID: "123e4567-e89b-12d3-a456-426614174001",
		TokenHex: "1111111111111111111111111111111111111111",
		Amount:   "1000000",
		ChainID:  97,
	}
	tests := []struct {
		name  string
		buyer string
		input CreateInput
	}{
		{"nil db", "123e4567-e89b-12d3-a456-426614174002", valid},
		{"bad buyer", "not-a-uuid", valid},
		{"bad order id", "123e4567-e89b-12d3-a456-426614174002", func() CreateInput { x := valid; x.ID = "bad"; return x }()},
		{"bad seller", "123e4567-e89b-12d3-a456-426614174002", func() CreateInput { x := valid; x.SellerID = "bad"; return x }()},
		{"bad token", "123e4567-e89b-12d3-a456-426614174002", func() CreateInput { x := valid; x.TokenHex = "xyz"; return x }()},
		{"bad amount", "123e4567-e89b-12d3-a456-426614174002", func() CreateInput { x := valid; x.Amount = "0"; return x }()},
		{"bad chain", "123e4567-e89b-12d3-a456-426614174002", func() CreateInput { x := valid; x.ChainID = 0; return x }()},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := Create(context.Background(), nil, tc.buyer, tc.input)
			if err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}
