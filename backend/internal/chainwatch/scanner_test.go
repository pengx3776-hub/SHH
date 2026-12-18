package chainwatch

import (
    "context"
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "strings"
    "testing"
)

func TestScanSafeLogsUsesConfirmationDepthAndBoundedRange(t *testing.T) {
    calls:=0
    server:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
        defer r.Body.Close()
        var req struct { Method string `json:"method"`; Params []json.RawMessage `json:"params"` }
        if err:=json.NewDecoder(r.Body).Decode(&req); err!=nil { t.Fatal(err) }
        w.Header().Set("Content-Type","application/json")
        switch req.Method {
        case "eth_chainId": _,_=w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":"0x1"}`))
        case "eth_blockNumber": _,_=w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":"0x64"}`))
        case "eth_getLogs":
            calls++
            var filter struct { From string `json:"fromBlock"`; To string `json:"toBlock"` }
            if err:=json.Unmarshal(req.Params[0],&filter); err!=nil { t.Fatal(err) }
            if filter.From!="0xa" || filter.To!="0x13" { t.Fatalf("unexpected range %s-%s",filter.From,filter.To) }
            _,_=w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":[]}`))
        default: t.Fatalf("unexpected method %s",req.Method)
        }
    }))
    defer server.Close()
    batch,err:=(RPCClient{URL:server.URL}).ScanSafeLogs(context.Background(),ScanConfig{ChainID:1,ContractAddress:"0x1111111111111111111111111111111111111111",EventTopic:"0xaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",Confirmations:12,MaxBlockRange:10},10)
    if err!=nil { t.Fatal(err) }
    if batch.SafeHead!=88 || batch.FromBlock!=10 || batch.ToBlock!=19 || calls!=1 { t.Fatalf("unexpected batch: %#v calls=%d",batch,calls) }
}

func TestScanSafeLogsRejectsWrongChain(t *testing.T) {
    server:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
        var req struct { Method string `json:"method"` }
        _=json.NewDecoder(r.Body).Decode(&req)
        if req.Method=="eth_chainId" { _,_=w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":"0x89"}`)); return }
        t.Fatalf("unexpected RPC method %s",req.Method)
    }))
    defer server.Close()
    _,err:=(RPCClient{URL:server.URL}).ScanSafeLogs(context.Background(),ScanConfig{ChainID:1,ContractAddress:"0x1111111111111111111111111111111111111111",EventTopic:"0xaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",Confirmations:12,MaxBlockRange:100},1)
    if err==nil || !strings.Contains(err.Error(),"chain id mismatch") { t.Fatalf("unexpected error: %v",err) }
}
