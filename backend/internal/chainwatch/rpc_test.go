package chainwatch

import (
    "context"
    "net/http"
    "net/http/httptest"
    "strings"
    "testing"
)

func TestRPCClientChainID(t *testing.T) {
    server:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
        if r.Method!=http.MethodPost { t.Fatalf("method=%s",r.Method) }
        w.Header().Set("Content-Type","application/json")
        _,_=w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":"0x1"}`))
    }))
    defer server.Close()
    got,err:=(RPCClient{URL:server.URL}).ChainID(context.Background())
    if err!=nil { t.Fatal(err) }
    if got!="0x1" { t.Fatalf("chain id=%s",got) }
}

func TestRPCClientRejectsRPCError(t *testing.T) {
    server:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
        _,_=w.Write([]byte(`{"jsonrpc":"2.0","id":1,"error":{"code":-1,"message":"denied"}}`))
    }))
    defer server.Close()
    err:=(RPCClient{URL:server.URL}).Call(context.Background(),"eth_blockNumber",[]any{},nil)
    if err==nil || !strings.Contains(err.Error(),"denied") { t.Fatalf("unexpected error: %v",err) }
}

func TestGetLogsRequiresExplicitFilter(t *testing.T) {
    _,err:=(RPCClient{URL:"http://localhost"}).GetLogs(context.Background(),LogFilter{})
    if err==nil { t.Fatal("expected incomplete filter error") }
}
