package order

import (
	"context"
	"database/sql"
	"encoding/hex"
	"errors"
	"math/big"
	"regexp"
)

var uuidPattern = regexp.MustCompile("^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$")
var amountPattern = regexp.MustCompile("^[1-9][0-9]{0,77}$")

type CreateInput struct {
	ID, SellerID, TokenHex, Amount string
	ChainID                        int64
}

// Create persists an initially held order. authenticatedBuyerID must
// come from verified server-side authentication, not the request body.
// Production callers must enforce supported chain/token and merchant policy.
func Create(ctx context.Context, db *sql.DB, authenticatedBuyerID string, in CreateInput) error {
	if db == nil || !uuidPattern.MatchString(authenticatedBuyerID) || !uuidPattern.MatchString(in.ID) || !uuidPattern.MatchString(in.SellerID) || in.ChainID <= 0 {
		return errors.New("invalid order")
	}
	token, err := hex.DecodeString(in.TokenHex)
	if err != nil || len(token) != 20 || !amountPattern.MatchString(in.Amount) {
		return errors.New("invalid token or amount")
	}
	amount, ok := new(big.Int).SetString(in.Amount, 10)
	if !ok || amount.Sign() <= 0 || amount.BitLen() > 256 {
		return errors.New("invalid amount")
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	_, err = tx.ExecContext(ctx, `INSERT INTO orders(id,buyer_id,seller_id,chain_id,token_address,amount,state,compliance_hold) VALUES ($1,$2,$3,$4,$5,$6,'created',true)`, in.ID, authenticatedBuyerID, in.SellerID, in.ChainID, token, in.Amount)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO order_audit(order_id,actor_id,action,new_state) VALUES ($1,$2,'create','created')`, in.ID, authenticatedBuyerID)
	if err != nil {
		return err
	}
	return tx.Commit()
}
