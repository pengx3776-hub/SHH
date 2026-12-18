package marketplace

import "errors"

type MerchantStatus string

const (
	MerchantPending MerchantStatus = "pending"
	MerchantApproved MerchantStatus = "approved"
	MerchantRejected MerchantStatus = "rejected"
	MerchantSuspended MerchantStatus = "suspended"
)

// ValidateMerchantTransition validates lifecycle transitions only.
// The application must separately authorize the reviewing operator and
// persist the transition and audit record in one transaction.
func ValidateMerchantTransition(from, to MerchantStatus) error {
	switch from {
	case MerchantPending:
		if to == MerchantApproved || to == MerchantRejected { return nil }
	case MerchantApproved:
		if to == MerchantSuspended { return nil }
	case MerchantRejected:
		if to == MerchantPending { return nil }
	case MerchantSuspended:
		if to == MerchantPending { return nil }
	}
	return errors.New("invalid merchant status transition")
}

// ValidatePublication requires a trusted merchant record and matching owner.
func ValidatePublication(d CatalogDraft, ownerID string, status MerchantStatus) error {
	if err := d.Validate(); err != nil { return err }
	if ownerID == "" || d.MerchantID != ownerID || status != MerchantApproved {
		return errors.New("merchant is not authorized to publish")
	}
	return nil
}
