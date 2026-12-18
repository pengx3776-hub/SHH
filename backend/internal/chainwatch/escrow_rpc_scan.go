package chainwatch

import (
 "context"
 "errors"
 "math/big"
 "sort"

 "github.com/ethereum/go-ethereum"
 "github.com/ethereum/go-ethereum/common"
 "github.com/ethereum/go-ethereum/core/types"
)

type EscrowScanRPC interface {
 EscrowReceiptRPC
 FilterLogs(context.Context, ethereum.FilterQuery) ([]types.Log, error)
}

// ScanConfirmedEscrowLogs scans at most 500 blocks. The caller must persist
// next only after every returned event has been durably processed.
func ScanConfirmedEscrowLogs(ctx context.Context, rpc EscrowScanRPC, contract common.Address, topic common.Hash, start, minimum uint64) ([]types.Log, uint64, error) {
 if rpc == nil || contract == (common.Address{}) || topic == (common.Hash{}) || minimum == 0 {
  return nil, start, errors.New("invalid escrow scan configuration")
 }
 chain, err := rpc.ChainID(ctx)
 if err != nil { return nil, start, err }
 if chain == nil || chain.Cmp(big.NewInt(97)) != 0 { return nil, start, errors.New("RPC is not BSC testnet") }
 head, err := rpc.HeaderByNumber(ctx, nil)
 if err != nil { return nil, start, err }
 if head == nil || head.Number == nil || !head.Number.IsUint64() { return nil, start, errors.New("invalid head") }
 height := head.Number.Uint64()
 // Conservatively require minimum successor blocks.
 if height < minimum || start > height-minimum { return nil, start, nil }
 end := height-minimum
 if end-start > 499 { end = start+499 }
 logs, err := rpc.FilterLogs(ctx, ethereum.FilterQuery{
  FromBlock: new(big.Int).SetUint64(start), ToBlock: new(big.Int).SetUint64(end),
  Addresses: []common.Address{contract}, Topics: [][]common.Hash{{topic}},
 })
 if err != nil { return nil, start, err }
 sort.Slice(logs, func(i,j int) bool {
  if logs[i].BlockNumber != logs[j].BlockNumber { return logs[i].BlockNumber < logs[j].BlockNumber }
  return logs[i].Index < logs[j].Index
 })
 verified := make([]types.Log, 0, len(logs))
 for _, log := range logs {
  if log.BlockNumber < start || log.BlockNumber > end || len(log.Topics)==0 || log.Topics[0]!=topic { return nil, start, errors.New("unexpected escrow log") }
  canonical, _, err := VerifyRPCReceiptLog(ctx, rpc, log, contract, minimum)
  if err != nil { return nil, start, err }
  verified = append(verified, canonical)
 }
 return verified, end+1, nil
}
