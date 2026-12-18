package chainwatch

import (
	"encoding/hex"
	"errors"
	"strconv"
)

// EscrowEventIdentity identifies one log in a transaction independently of
// its inclusion block. Persist this key with a unique constraint in the same
// database transaction as the order transition. The key alone is not a credit.
type EscrowEventIdentity struct {
	ChainID uint64
	TransactionHash [32]byte
	LogIndex uint64
}

func (e EscrowEventIdentity) Key() (string, error) {
	if e.ChainID != 97 || e.TransactionHash == ([32]byte{}) {
		return "", errors.New("invalid testnet escrow event identity")
	}
	return strconv.FormatUint(e.ChainID, 10) + ":" +
		hex.EncodeToString(e.TransactionHash[:]) + ":" +
		strconv.FormatUint(e.LogIndex, 10), nil
}
