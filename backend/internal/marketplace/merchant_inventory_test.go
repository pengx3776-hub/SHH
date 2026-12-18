package marketplace

import (
	"context"
	"database/sql"
	"testing"
)

func TestReserveApprovedMerchantInventoryInvalidInput(t *testing.T) {
	for _, tc := range []struct {
		name string
		tx *sql.Tx
		product, merchant string
		quantity int64
	}{
		{"nil transaction", nil, "product", "merchant", 1},
		{"missing product", &sql.Tx{}, "", "merchant", 1},
		{"missing merchant", &sql.Tx{}, "product", "", 1},
		{"zero quantity", &sql.Tx{}, "product", "merchant", 0},
		{"negative quantity", &sql.Tx{}, "product", "merchant", -1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := ReserveApprovedMerchantInventory(context.Background(), tc.tx, tc.product, tc.merchant, tc.quantity)
			if err == nil || err.Error() != "invalid reservation" {
				t.Fatalf("expected invalid reservation, got %v", err)
			}
		})
	}
}
