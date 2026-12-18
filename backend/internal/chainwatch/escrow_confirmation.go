package chainwatch

import "errors"

// EscrowConfirmation is evidence obtained from a trusted BSC testnet RPC.
// Receipt and log identity must be checked by the RPC adapter before use.
type EscrowConfirmation struct {
	ChainID            uint64
	TransactionHash    [32]byte
	ReceiptBlockHash   [32]byte
	CanonicalBlockHash [32]byte
	ReceiptBlock       uint64
	HeadBlock          uint64
	ReceiptSuccessful  bool
	LogVerified        bool
	Removed            bool
}

// VerifyEscrowConfirmation is a pure validation gate, not a database credit.
// Confirmations count the inclusion block as one.
func VerifyEscrowConfirmation(e EscrowConfirmation, minimum uint64) error {
	if e.ChainID != 97 || minimum == 0 {
		return errors.New("invalid testnet confirmation policy")
	}
	if e.TransactionHash == ([32]byte{}) || e.ReceiptBlockHash == ([32]byte{}) {
		return errors.New("missing transaction or block identity")
	}
	if !e.ReceiptSuccessful || !e.LogVerified || e.Removed {
		return errors.New("unverified escrow receipt or log")
	}
	if e.ReceiptBlockHash != e.CanonicalBlockHash {
		return errors.New("escrow receipt is not canonical")
	}
	if e.ReceiptBlock == 0 || e.HeadBlock < e.ReceiptBlock {
		return errors.New("invalid receipt block height")
	}
	if e.HeadBlock-e.ReceiptBlock < minimum-1 {
		return errors.New("insufficient escrow confirmations")
	}
	return nil
}
