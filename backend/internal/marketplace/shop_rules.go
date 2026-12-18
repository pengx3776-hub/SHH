package marketplace

import (
	"errors"
	"strings"
	"unicode/utf8"
)

type ShopProfile struct {
	MerchantID string
	Name string
	Description string
}

func (s ShopProfile) Validate(ownerID string, status MerchantStatus) error {
	if ownerID == "" || s.MerchantID != ownerID || status != MerchantApproved {
		return errors.New("merchant is not authorized to manage shop")
	}
	name := strings.TrimSpace(s.Name)
	if name == "" || !utf8.ValidString(name) || utf8.RuneCountInString(name) > 80 {
		return errors.New("invalid shop name")
	}
	if !utf8.ValidString(s.Description) || utf8.RuneCountInString(s.Description) > 2000 {
		return errors.New("invalid shop description")
	}
	return nil
}

type CatalogSearch struct {
	Keyword string
	CategoryID string
	Limit int
	Offset int
}

// Validate bounds query inputs. Storage must use parameterized SQL and
// restrict public results to published listings from approved merchants.
func (q CatalogSearch) Validate() error {
	if !utf8.ValidString(q.Keyword) || utf8.RuneCountInString(q.Keyword) > 120 ||
		!utf8.ValidString(q.CategoryID) || len(q.CategoryID) > 128 ||
		q.Limit < 1 || q.Limit > 100 || q.Offset < 0 || q.Offset > 10000 {
		return errors.New("invalid catalog search filters")
	}
	return nil
}
