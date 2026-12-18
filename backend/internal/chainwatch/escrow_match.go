package chainwatch

import (
	"errors"
	"math/big"
)

// ExpectedEscrowFunding contains immutable order terms loaded from trusted storage.
// Amount is expressed in token base units, never a floating-point currency value.
type ExpectedEscrowFunding struct {
	OrderID [16]byte
	Token [20]byte
	Buyer [20]byte
	Amount *big.Int
}

// MatchEscrowFunding checks order identity and exact payment terms.
// It does not verify chain finality or perform any database credit.
func MatchEscrowFunding(event EscrowFunding, expected ExpectedEscrowFunding) error {
	if expected.OrderID == ([16]byte{}) || expected.Token == ([20]byte{}) || expected.Buyer == ([20]byte{}) {
		return errors.New("invalid expected escrow identity")
	}
	if expected.Amount == nil || expected.Amount.Sign() <= 0 || expected.Amount.BitLen() > 256 {
		return errors.New("invalid expected escrow amount")
	}
	if event.OrderID != expected.OrderID || event.Token != expected.Token || event.Buyer != expected.Buyer {
		return errors.New("escrow payment identity mismatch")
	}
	if event.Amount == nil || event.Amount.Cmp(expected.Amount) != 0 {
		return errors.New("escrow payment amount mismatch")
	}
	return nil
}
