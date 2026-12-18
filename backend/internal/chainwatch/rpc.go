package chainwatch

import (
    "bytes"
    "context"
    "encoding/json"
    "errors"
    "fmt"
    "io"
    "net/http"
    "strings"
    "time"
)

type RPCClient struct { URL string; HTTP *http.Client }
type rpcRequest struct { JSONRPC string `json:"jsonrpc"`; ID uint64 `json:"id"`; Method string `json:"method"`; Params any `json:"params"` }
type rpcResponse struct { JSONRPC string `json:"jsonrpc"`; ID uint64 `json:"id"`; Result json.RawMessage `json:"result"`; Error *struct { Code int `json:"code"`; Message string `json:"message"` } `json:"error"` }
type LogFilter struct { FromBlock string `json:"fromBlock"`; ToBlock string `json:"toBlock"`; Address string `json:"address"`; Topics []string `json:"topics"` }
type RPCLog struct { Address string `json:"address"`; Topics []string `json:"topics"`; Data string `json:"data"`; BlockNumber string `json:"blockNumber"`; BlockHash string `json:"blockHash"`; TransactionHash string `json:"transactionHash"`; TransactionIndex string `json:"transactionIndex"`; LogIndex string `json:"logIndex"`; Removed bool `json:"removed"` }

func (c RPCClient) Call(ctx context.Context, method string, params any, out any) error {
    if strings.TrimSpace(c.URL)=="" { return errors.New("EVM RPC URL is required") }
    client:=c.HTTP
    if client==nil { client=&http.Client{Timeout:15*time.Second} }
    body,err:=json.Marshal(rpcRequest{JSONRPC:"2.0",ID:1,Method:method,Params:params})
    if err!=nil { return fmt.Errorf("encode RPC request: %w",err) }
    req,err:=http.NewRequestWithContext(ctx,http.MethodPost,c.URL,bytes.NewReader(body))
    if err!=nil { return fmt.Errorf("create RPC request: %w",err) }
    req.Header.Set("Content-Type","application/json")
    resp,err:=client.Do(req)
    if err!=nil { return fmt.Errorf("send RPC request: %w",err) }
    defer resp.Body.Close()
    if resp.StatusCode<200 || resp.StatusCode>=300 { return fmt.Errorf("EVM RPC returned HTTP %d",resp.StatusCode) }
    data,err:=io.ReadAll(io.LimitReader(resp.Body,4<<20))
    if err!=nil { return fmt.Errorf("read RPC response: %w",err) }
    var decoded rpcResponse
    if err=json.Unmarshal(data,&decoded); err!=nil { return fmt.Errorf("decode RPC response: %w",err) }
    if decoded.Error!=nil { return fmt.Errorf("EVM RPC error %d: %s",decoded.Error.Code,decoded.Error.Message) }
    if len(decoded.Result)==0 || string(decoded.Result)=="null" { return errors.New("EVM RPC returned empty result") }
    if out!=nil { if err=json.Unmarshal(decoded.Result,out); err!=nil { return fmt.Errorf("decode RPC result: %w",err) } }
    return nil
}

func (c RPCClient) ChainID(ctx context.Context) (string,error) { var id string; err:=c.Call(ctx,"eth_chainId",[]any{},&id); return id,err }
func (c RPCClient) BlockNumber(ctx context.Context) (string,error) { var n string; err:=c.Call(ctx,"eth_blockNumber",[]any{},&n); return n,err }
func (c RPCClient) GetLogs(ctx context.Context, filter LogFilter) ([]RPCLog,error) {
    if filter.Address=="" || len(filter.Topics)==0 || filter.FromBlock=="" || filter.ToBlock=="" { return nil,errors.New("log filter requires address, topic and block range") }
    var logs []RPCLog
    err:=c.Call(ctx,"eth_getLogs",[]any{filter},&logs)
    return logs,err
}
