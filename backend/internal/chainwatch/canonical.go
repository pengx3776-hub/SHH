package chainwatch

import (
	"context"
	"encoding/hex"
	"errors"
	"strings"
)

// VerifyCanonicalLog checks the log against the RPC node's canonical block.
// Confirmation depth and contract identity must also be checked by the scanner.
func (c RPCClient) VerifyCanonicalLog(ctx context.Context, log RPCLog) error {
	if log.Removed || !strings.HasPrefix(log.BlockNumber, "0x") || !strings.HasPrefix(log.BlockHash, "0x") {
		return errors.New("invalid log block identity")
	}
	hash, err := hex.DecodeString(log.BlockHash[2:])
	if err != nil || len(hash) != 32 {
		return errors.New("invalid log block hash")
	}
	var block struct {
		Hash string `json:"hash"`
		Number string `json:"number"`
	}
	if err := c.Call(ctx, "eth_getBlockByNumber", []any{log.BlockNumber, false}, &block); err != nil {
		return err
	}
	if !strings.EqualFold(block.Hash, log.BlockHash) || !strings.EqualFold(block.Number, log.BlockNumber) {
		return errors.New("log block is not canonical")
	}
	return nil
}
