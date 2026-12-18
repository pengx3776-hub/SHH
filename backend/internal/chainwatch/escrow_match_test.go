package chainwatch

import (
	"math/big"
	"testing"
)

func TestMatchEscrowFunding(t *testing.T) {
	expected := ExpectedEscrowFunding{
		OrderID: [16]byte{1},
		Token: [20]byte{2},
		Buyer: [20]byte{3},
		Amount: big.NewInt(1000000),
	}
	for _, tc := range []struct {
		name string
		change func(*EscrowFunding, *ExpectedEscrowFunding)
		wantErr bool
	}{
		{"exact", func(e *EscrowFunding, x *ExpectedEscrowFunding) {}, false},
		{"wrong order", func(e *EscrowFunding, x *ExpectedEscrowFunding) { e.OrderID[0]++ }, true},
		{"wrong token", func(e *EscrowFunding, x *ExpectedEscrowFunding) { e.Token[0]++ }, true},
		{"wrong buyer", func(e *EscrowFunding, x *ExpectedEscrowFunding) { e.Buyer[0]++ }, true},
		{"underpayment", func(e *EscrowFunding, x *ExpectedEscrowFunding) { e.Amount.Sub(e.Amount, big.NewInt(1)) }, true},
		{"overpayment", func(e *EscrowFunding, x *ExpectedEscrowFunding) { e.Amount.Add(e.Amount, big.NewInt(1)) }, true},
		{"missing amount", func(e *EscrowFunding, x *ExpectedEscrowFunding) { e.Amount = nil }, true},
		{"invalid expected amount", func(e *EscrowFunding, x *ExpectedEscrowFunding) { x.Amount = big.NewInt(0) }, true},
		{"oversized expected amount", func(e *EscrowFunding, x *ExpectedEscrowFunding) { x.Amount = new(big.Int).Lsh(big.NewInt(1), 256) }, true},
		{"empty expected buyer", func(e *EscrowFunding, x *ExpectedEscrowFunding) { x.Buyer = [20]byte{} }, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			x := expected
			e := EscrowFunding{OrderID: x.OrderID, Token: x.Token, Buyer: x.Buyer, Amount: new(big.Int).Set(x.Amount)}
			tc.change(&e, &x)
			if err := MatchEscrowFunding(e, x); (err != nil) != tc.wantErr {
				t.Fatalf("MatchEscrowFunding error = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}
