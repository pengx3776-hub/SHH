package order

import "errors"

type State string
type Role string

const (
	Buyer      Role = "buyer"
	Seller     Role = "seller"
	Compliance Role = "compliance"
	Observer   Role = "chain_observer"
	Arbitrator Role = "arbitrator"
)

type Context struct {
	Role Role
	// These values must be derived from authenticated server-side evidence,
	// never directly from client input.
	IsParticipant          bool
	ComplianceCleared      bool
	FinalizedEventVerified bool
	NoDepositVerified      bool
}

// CanTransition is a pure policy helper, not an authenticated API.
func CanTransition(from, to State, c Context) error {
	allowed := false
	switch {
	case from == "created" && to == "payment_authorized":
		allowed = c.Role == Compliance && c.ComplianceCleared
	case from == "payment_authorized" && to == "funded":
		allowed = c.Role == Observer && c.FinalizedEventVerified
	case from == "funded" && to == "delivered":
		allowed = c.Role == Seller && c.IsParticipant
	case (from == "funded" || from == "delivered") && to == "disputed":
		allowed = (c.Role == Buyer || c.Role == Seller) && c.IsParticipant
	case from == "disputed" && to == "resolution_pending":
		allowed = c.Role == Arbitrator
	case from == "delivered" && to == "released":
		allowed = c.Role == Observer && c.FinalizedEventVerified && c.ComplianceCleared
	case from == "resolution_pending" && (to == "released" || to == "refunded"):
		allowed = c.Role == Observer && c.FinalizedEventVerified && c.ComplianceCleared
	case (from == "created" || from == "payment_authorized") && to == "cancelled":
		allowed = c.Role == Buyer && c.IsParticipant && c.NoDepositVerified
	}
	if !allowed {
		return errors.New("order transition denied")
	}
	return nil
}
