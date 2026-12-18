package chainwatch

import (
    "context"
    "errors"
    "fmt"
    "math/big"
    "strings"
)

type ScanConfig struct { ChainID int64; ContractAddress string; EventTopic string; Confirmations uint64; MaxBlockRange uint64 }
type ScanBatch struct { Scanned bool; FromBlock uint64; ToBlock uint64; SafeHead uint64; Logs []RPCLog }

// ScanSafeLogs fetches only a bounded range behind the confirmation safety
// margin. It validates the RPC network and every returned log's contract and
// topic; decoding and order matching remain a separate ABI-specific step.
func (c RPCClient) ScanSafeLogs(ctx context.Context, cfg ScanConfig, from uint64) (ScanBatch,error) {
    if cfg.ChainID<=0 || cfg.ContractAddress=="" || cfg.EventTopic=="" || cfg.Confirmations==0 || cfg.MaxBlockRange==0 { return ScanBatch{},errors.New("incomplete chain scan configuration") }
    chainHex,err:=c.ChainID(ctx); if err!=nil { return ScanBatch{},err }
    actual:=new(big.Int); if _,ok:=actual.SetString(strings.TrimPrefix(chainHex,"0x"),16); !ok { return ScanBatch{},errors.New("invalid RPC chain id") }
    if !actual.IsInt64() || actual.Int64()!=cfg.ChainID { return ScanBatch{},fmt.Errorf("RPC chain id mismatch: got %s",chainHex) }
    headHex,err:=c.BlockNumber(ctx); if err!=nil { return ScanBatch{},err }
    head:=new(big.Int); if _,ok:=head.SetString(strings.TrimPrefix(headHex,"0x"),16); !ok || !head.IsUint64() { return ScanBatch{},errors.New("invalid RPC block number") }
    headNum:=head.Uint64()
    if headNum<cfg.Confirmations { return ScanBatch{},nil }
    safeHead:=headNum-cfg.Confirmations
    if from>safeHead { return ScanBatch{SafeHead:safeHead},nil }
    to:=safeHead
    if safeHead-from >= cfg.MaxBlockRange {
        to = from + cfg.MaxBlockRange - 1
    }
    filter:=LogFilter{FromBlock:fmt.Sprintf("0x%x",from),ToBlock:fmt.Sprintf("0x%x",to),Address:cfg.ContractAddress,Topics:[]string{cfg.EventTopic}}
    logs,err:=c.GetLogs(ctx,filter); if err!=nil { return ScanBatch{},err }
    for _,log:=range logs {
        if !strings.EqualFold(log.Address,cfg.ContractAddress) { return ScanBatch{},errors.New("RPC returned log from unexpected contract") }
        if len(log.Topics)==0 || !strings.EqualFold(log.Topics[0],cfg.EventTopic) { return ScanBatch{},errors.New("RPC returned log with unexpected event topic") }
        height, ok := new(big.Int).SetString(strings.TrimPrefix(log.BlockNumber, "0x"), 16)
        if !strings.HasPrefix(log.BlockNumber, "0x") || !ok || !height.IsUint64() || height.Uint64() < from || height.Uint64() > to { return ScanBatch{}, errors.New("RPC returned log outside requested block range") }
        if log.Removed { return ScanBatch{},errors.New("RPC returned removed log in safe scan range") }
    }
    return ScanBatch{Scanned:true,FromBlock:from,ToBlock:to,SafeHead:safeHead,Logs:logs},nil
}
