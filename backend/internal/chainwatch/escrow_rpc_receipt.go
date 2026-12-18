package chainwatch

import (
 "context"
 "errors"
 "math/big"
 "bytes"

 "github.com/ethereum/go-ethereum/common"
 "github.com/ethereum/go-ethereum/core/types"
)

type EscrowReceiptRPC interface {
 ChainID(context.Context) (*big.Int, error)
 TransactionReceipt(context.Context, common.Hash) (*types.Receipt, error)
 HeaderByNumber(context.Context, *big.Int) (*types.Header, error)
}

// VerifyRPCReceiptLog binds an observed log to a successful canonical receipt.
// The caller must decode funding from the returned log, not external data.
func VerifyRPCReceiptLog(ctx context.Context, rpc EscrowReceiptRPC, observed types.Log, contract common.Address, minimum uint64) (types.Log, EscrowConfirmation, error) {
 var evidence EscrowConfirmation
 var empty types.Log
 if rpc == nil || contract == (common.Address{}) || observed.Address != contract || observed.Removed || minimum == 0 {
  return empty, evidence, errors.New("invalid escrow RPC configuration or log")
 }
 chain, err := rpc.ChainID(ctx)
 if err != nil { return empty, evidence, err }
 if chain == nil || chain.Cmp(big.NewInt(97)) != 0 { return empty, evidence, errors.New("RPC is not BSC testnet") }
 receipt, err := rpc.TransactionReceipt(ctx, observed.TxHash)
 if err != nil { return empty, evidence, err }
 if receipt == nil || receipt.TxHash != observed.TxHash || receipt.Status != types.ReceiptStatusSuccessful || receipt.BlockNumber == nil || !receipt.BlockNumber.IsUint64() || receipt.BlockHash != observed.BlockHash || receipt.BlockNumber.Uint64() != observed.BlockNumber {
  return empty, evidence, errors.New("invalid escrow receipt")
 }
 var matched *types.Log
 for _, log := range receipt.Logs {
  if log == nil || log.Index != observed.Index || log.TxHash != observed.TxHash || log.BlockHash != receipt.BlockHash || log.BlockNumber != observed.BlockNumber || log.Address != contract || log.Removed || !bytes.Equal(log.Data, observed.Data) || len(log.Topics) != len(observed.Topics) { continue }
  equal := true
  for i := range log.Topics { if log.Topics[i] != observed.Topics[i] { equal = false; break } }
  if equal { matched = log; break }
 }
 if matched == nil { return empty, evidence, errors.New("escrow log missing from receipt") }
 canonical, err := rpc.HeaderByNumber(ctx, receipt.BlockNumber)
 if err != nil { return empty, evidence, err }
 head, err := rpc.HeaderByNumber(ctx, nil)
 if err != nil { return empty, evidence, err }
 if canonical == nil || canonical.Number == nil || canonical.Number.Cmp(receipt.BlockNumber) != 0 || head == nil || head.Number == nil || !head.Number.IsUint64() { return empty, evidence, errors.New("invalid RPC block headers") }
 evidence = EscrowConfirmation{ChainID:97, TransactionHash:receipt.TxHash, ReceiptBlockHash:receipt.BlockHash, CanonicalBlockHash:canonical.Hash(), ReceiptBlock:receipt.BlockNumber.Uint64(), HeadBlock:head.Number.Uint64(), ReceiptSuccessful:true, LogVerified:true}
 if err := VerifyEscrowConfirmation(evidence, minimum); err != nil { return empty, EscrowConfirmation{}, err }
 return *matched, evidence, nil
}
