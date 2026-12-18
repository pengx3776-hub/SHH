package marketplace

import (
	"context"
	"errors"
	"testing"
)

type testMerchantReviewAuthorizer struct {
	id string
	err error
}

func (a testMerchantReviewAuthorizer) AuthorizedMerchantReviewer(context.Context) (string, error) {
	return a.id, a.err
}

func TestSubmitMerchantReviewDeniesUnauthorized(t *testing.T) {
	for _, tc := range []struct {
		name string
		auth MerchantReviewAuthorizer
	}{
		{"missing authorizer", nil},
		{"permission denied", testMerchantReviewAuthorizer{"reviewer", errors.New("denied")}},
		{"empty identity", testMerchantReviewAuthorizer{"", nil}},
		{"blank identity", testMerchantReviewAuthorizer{"  ", nil}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := SubmitMerchantReview(context.Background(), nil, tc.auth, "merchant", "pending", "approved", "review")
			if err == nil || err.Error() != "merchant review access denied" {
				t.Fatalf("expected access denied, got %v", err)
			}
		})
	}
}
