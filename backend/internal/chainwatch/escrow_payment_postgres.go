package chainwatch

import (
	"context"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
)

// RecordConfirmedEscrowPayment uses the existing orders, chain_events and
// order_audit tables. Only a trusted RPC adapter may supply evidence; it must
// bind the decoded funding to the exact verified log and configured contract.
func RecordConfirmedEscrowPayment(ctx context.Context, db *sql.DB, funding EscrowFunding, identity EscrowEventIdentity, confirmation EscrowConfirmation, minimum uint64) error {
	if db == nil || identity.ChainID != confirmation.ChainID || identity.TransactionHash != confirmation.TransactionHash {
		return errors.New("invalid escrow payment identity")
	}
	if _, err := identity.Key(); err != nil {
		return err
	}
	if err := VerifyEscrowConfirmation(confirmation, minimum); err != nil {
		return err
	}
	if identity.LogIndex > 2147483647 || confirmation.ReceiptBlock > 9223372036854775807 {
		return errors.New("escrow event exceeds database range")
	}
	id := fmt.Sprintf("%x-%x-%x-%x-%x", funding.OrderID[:4], funding.OrderID[4:6], funding.OrderID[6:8], funding.OrderID[8:10], funding.OrderID[10:])
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var state, buyerID, amountText string
	var tokenBytes []byte
	if err := tx.QueryRowContext(ctx, `SELECT state,buyer_id::text,token_address,amount::text FROM orders WHERE id=$1::uuid AND chain_id=97 FOR UPDATE`, id).Scan(&state, &buyerID, &tokenBytes, &amountText); err != nil {
		return err
	}
	if state == "created" {
		return errors.New("escrow order is not payment authorized")
	}
	var wallet string
	if err := tx.QueryRowContext(ctx, `SELECT wallet_address FROM account_wallets WHERE account_id=$1::uuid AND chain_id=97 AND wallet_address=$2 FOR SHARE`, buyerID, "0x"+hex.EncodeToString(funding.Buyer[:])).Scan(&wallet); err != nil {
		return fmt.Errorf("verify buyer wallet: %w", err)
	}
	amount, ok := new(big.Int).SetString(amountText, 10)
	if !ok || amount.Sign() <= 0 || len(tokenBytes) != len(funding.Token) {
		return errors.New("invalid stored escrow order terms")
	}
	expectedToken := funding.Token
	copy(expectedToken[:], tokenBytes)
	if err := MatchEscrowFunding(funding, ExpectedEscrowFunding{OrderID: funding.OrderID, Token: expectedToken, Buyer: funding.Buyer, Amount: amount}); err != nil {
		return err
	}
	event := PaymentLog{
		ChainID: 97, TxHash: identity.TransactionHash[:], LogIndex: int(identity.LogIndex),
		BlockHash: confirmation.ReceiptBlockHash[:], BlockNumber: int64(confirmation.ReceiptBlock),
		OrderID: id, TokenAddress: funding.Token[:], Amount: funding.Amount.String(),
		Confirmations: minimum,
	}
	if err := recordFinalizedPaymentTx(ctx, tx, event, minimum); err != nil {
		return err
	}
	return tx.Commit()
}
