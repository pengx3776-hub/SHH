package marketplace

import (
	"errors"
	"strings"
	"unicode/utf8"
)

// CatalogDraft describes a merchant's unpublished listing.
// PriceMinor is expressed in the configured token's smallest unit.
type CatalogDraft struct {
	MerchantID string
	CategoryID string
	Title string
	PriceMinor int64
	Stock int64
}

func (d CatalogDraft) Validate() error {
	if strings.TrimSpace(d.MerchantID) == "" || strings.TrimSpace(d.CategoryID) == "" {
		return errors.New("merchant and category are required")
	}
	title := strings.TrimSpace(d.Title)
	if title == "" || !utf8.ValidString(title) || utf8.RuneCountInString(title) > 120 {
		return errors.New("invalid product title")
	}
	if d.PriceMinor <= 0 || d.Stock < 0 {
		return errors.New("invalid price or stock")
	}
	return nil
}

// ReserveStock calculates remaining stock; persistence must use an atomic
// conditional update in the same transaction as order creation.
func ReserveStock(available, quantity int64) (int64, error) {
	if available < 0 || quantity <= 0 || quantity > available {
		return available, errors.New("invalid quantity or insufficient stock")
	}
	return available - quantity, nil
}
