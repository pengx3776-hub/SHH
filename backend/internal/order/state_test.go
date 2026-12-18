package order

import "testing"

func TestCanTransition(t *testing.T) {
	cases := []struct {
		name     string
		from, to State
		ctx      Context
		want     bool
	}{
		{"risk cleared", "created", "payment_authorized", Context{Role: Compliance, ComplianceCleared: true}, true},
		{"risk blocked", "created", "payment_authorized", Context{Role: Compliance}, false},
		{"buyer cannot authorize", "created", "payment_authorized", Context{Role: Buyer, ComplianceCleared: true}, false},
		{"verified deposit", "payment_authorized", "funded", Context{Role: Observer, FinalizedEventVerified: true}, true},
		{"unverified deposit", "payment_authorized", "funded", Context{Role: Observer}, false},
		{"seller delivers", "funded", "delivered", Context{Role: Seller, IsParticipant: true}, true},
		{"outsider denied", "funded", "delivered", Context{Role: Seller}, false},
		{"buyer disputes", "delivered", "disputed", Context{Role: Buyer, IsParticipant: true}, true},
		{"arbitration", "disputed", "resolution_pending", Context{Role: Arbitrator}, true},
		{"held settlement", "resolution_pending", "refunded", Context{Role: Observer, FinalizedEventVerified: true}, false},
		{"verified settlement", "resolution_pending", "refunded", Context{Role: Observer, FinalizedEventVerified: true, ComplianceCleared: true}, true},
		{"cancel without deposit proof", "payment_authorized", "cancelled", Context{Role: Buyer, IsParticipant: true}, false},
		{"terminal state immutable", "released", "funded", Context{Role: Observer, FinalizedEventVerified: true}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := CanTransition(c.from, c.to, c.ctx) == nil; got != c.want {
				t.Fatalf("allowed=%v want=%v", got, c.want)
			}
		})
	}
}
