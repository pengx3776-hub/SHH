package chainwatch

import "testing"

func TestVerifyEscrowConfirmation(t *testing.T) {
	valid := EscrowConfirmation{
		ChainID: 97, TransactionHash: [32]byte{1},
		ReceiptBlockHash: [32]byte{2}, CanonicalBlockHash: [32]byte{2},
		ReceiptBlock: 100, HeadBlock: 111,
		ReceiptSuccessful: true, LogVerified: true,
	}
	tests := []struct {
		name string
		edit func(*EscrowConfirmation)
		minimum uint64
		wantErr bool
	}{
		{"exact threshold", func(e *EscrowConfirmation) {}, 12, false},
		{"above threshold", func(e *EscrowConfirmation) {}, 11, false},
		{"below threshold", func(e *EscrowConfirmation) {}, 13, true},
		{"zero policy", func(e *EscrowConfirmation) {}, 0, true},
		{"mainnet", func(e *EscrowConfirmation) { e.ChainID = 56 }, 12, true},
		{"failed receipt", func(e *EscrowConfirmation) { e.ReceiptSuccessful = false }, 12, true},
		{"unverified log", func(e *EscrowConfirmation) { e.LogVerified = false }, 12, true},
		{"removed log", func(e *EscrowConfirmation) { e.Removed = true }, 12, true},
		{"reorg", func(e *EscrowConfirmation) { e.CanonicalBlockHash[0]++ }, 12, true},
		{"missing transaction", func(e *EscrowConfirmation) { e.TransactionHash = [32]byte{} }, 12, true},
		{"missing block", func(e *EscrowConfirmation) { e.ReceiptBlockHash = [32]byte{} }, 12, true},
		{"future receipt", func(e *EscrowConfirmation) { e.HeadBlock = 99 }, 12, true},
		{"zero block", func(e *EscrowConfirmation) { e.ReceiptBlock = 0 }, 12, true},
		{"inclusion counts once", func(e *EscrowConfirmation) { e.HeadBlock = 100 }, 1, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			e := valid
			tc.edit(&e)
			if err := VerifyEscrowConfirmation(e, tc.minimum); (err != nil) != tc.wantErr {
				t.Fatalf("VerifyEscrowConfirmation error = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}
