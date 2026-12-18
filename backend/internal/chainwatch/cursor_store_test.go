package chainwatch

import (
 "context"
 "database/sql/driver"
 "encoding/json"
 "errors"
 "net/http"
 "net/http/httptest"
 "testing"
 sqlmock "github.com/DATA-DOG/go-sqlmock"
)

var cursorTestAddress = []byte{1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20}

func TestLoadOrCreateCursorBindsChainToContract(t *testing.T) {
 db,mock,err:=sqlmock.New(); if err!=nil { t.Fatal(err) }; defer db.Close()
 mock.ExpectExec("INSERT INTO chain_scan_cursors").WithArgs(int64(1),cursorTestAddress,int64(10)).WillReturnResult(driver.RowsAffected(0))
 mock.ExpectQuery("SELECT chain_id,contract_address,next_block FROM chain_scan_cursors WHERE chain_id=\\$1").WithArgs(int64(1)).WillReturnRows(sqlmock.NewRows([]string{"chain_id","contract_address","next_block"}).AddRow(int64(1),cursorTestAddress,int64(10)))
 c,err:=LoadOrCreateCursor(context.Background(),db,1,cursorTestAddress,10); if err!=nil { t.Fatal(err) }; if c.NextBlock!=10 || c.ChainID!=1 { t.Fatalf("unexpected cursor: %#v",c) }; if err:=mock.ExpectationsWereMet(); err!=nil { t.Fatal(err) }
}

func TestLoadOrCreateCursorRejectsContractChange(t *testing.T) {
 db,mock,err:=sqlmock.New(); if err!=nil { t.Fatal(err) }; defer db.Close()
 mock.ExpectExec("INSERT INTO chain_scan_cursors").WithArgs(int64(1),cursorTestAddress,int64(0)).WillReturnResult(driver.RowsAffected(0))
 other:=append([]byte(nil),cursorTestAddress...); other[19]++
 mock.ExpectQuery("SELECT chain_id,contract_address,next_block FROM chain_scan_cursors WHERE chain_id=\\$1").WithArgs(int64(1)).WillReturnRows(sqlmock.NewRows([]string{"chain_id","contract_address","next_block"}).AddRow(int64(1),other,int64(0)))
 if _,err:=LoadOrCreateCursor(context.Background(),db,1,cursorTestAddress,0); err==nil { t.Fatal("contract change accepted") }; if err:=mock.ExpectationsWereMet(); err!=nil { t.Fatal(err) }
}

func TestAdvanceScanCursorUsesCompareAndSwap(t *testing.T) {
 db,mock,err:=sqlmock.New(); if err!=nil { t.Fatal(err) }; defer db.Close(); c:=ScanCursor{ChainID:1,ContractAddress:cursorTestAddress,NextBlock:10}
 mock.ExpectExec("UPDATE chain_scan_cursors").WithArgs(int64(1),cursorTestAddress,int64(10),int64(20)).WillReturnResult(driver.RowsAffected(1))
 got,err:=AdvanceScanCursor(context.Background(),db,c,20); if err!=nil { t.Fatal(err) }; if got.NextBlock!=20 { t.Fatalf("got %d",got.NextBlock) }; if err:=mock.ExpectationsWereMet(); err!=nil { t.Fatal(err) }
}

func TestAdvanceScanCursorRejectsConcurrentUpdate(t *testing.T) {
 db,mock,err:=sqlmock.New(); if err!=nil { t.Fatal(err) }; defer db.Close(); c:=ScanCursor{ChainID:1,ContractAddress:cursorTestAddress,NextBlock:10}
 mock.ExpectExec("UPDATE chain_scan_cursors").WithArgs(int64(1),cursorTestAddress,int64(10),int64(20)).WillReturnResult(driver.RowsAffected(0))
 if _,err:=AdvanceScanCursor(context.Background(),db,c,20); err==nil { t.Fatal("concurrent cursor update accepted") }; if err:=mock.ExpectationsWereMet(); err!=nil { t.Fatal(err) }
}

func TestScanOnceDoesNotAdvanceWhenProcessorFails(t *testing.T) {
 db,mock,err:=sqlmock.New(); if err!=nil { t.Fatal(err) }; defer db.Close()
 mock.ExpectExec("INSERT INTO chain_scan_cursors").WithArgs(int64(1),cursorTestAddress,int64(10)).WillReturnResult(driver.RowsAffected(1))
 mock.ExpectQuery("SELECT chain_id,contract_address,next_block FROM chain_scan_cursors WHERE chain_id=\\$1").WithArgs(int64(1)).WillReturnRows(sqlmock.NewRows([]string{"chain_id","contract_address","next_block"}).AddRow(int64(1),cursorTestAddress,int64(10)))
 rpc:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request) { var req struct { Method string `json:"method"` }; if err:=json.NewDecoder(r.Body).Decode(&req); err!=nil { t.Error(err); return }; w.Header().Set("Content-Type","application/json"); switch req.Method { case "eth_chainId": _,_=w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":"0x1"}`)); case "eth_blockNumber": _,_=w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":"0x64"}`)); case "eth_getLogs": _,_=w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":[]}`)); default: t.Errorf("unexpected RPC method %s",req.Method) } })); defer rpc.Close()
 cfg:=ScanConfig{ChainID:1,ContractAddress:"0x0102030405060708090a0b0c0d0e0f1011121314",EventTopic:"0xaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",Confirmations:12,MaxBlockRange:10}; processorErr:=errors.New("processor failed")
 _,batch,err:=ScanOnce(context.Background(),db,RPCClient{URL:rpc.URL},cfg,10,func(context.Context,[]RPCLog)error{return processorErr}); if !errors.Is(err,processorErr) { t.Fatalf("got %v",err) }; if !batch.HasRange || batch.FromBlock!=10 || batch.ToBlock!=19 { t.Fatalf("unexpected batch %#v",batch) }; if err:=mock.ExpectationsWereMet(); err!=nil { t.Fatal(err) }
}

func TestScanOnceDoesNotAdvanceWithoutConfirmedBlocks(t *testing.T) {
 db,mock,err:=sqlmock.New(); if err!=nil { t.Fatal(err) }; defer db.Close()
 mock.ExpectExec("INSERT INTO chain_scan_cursors").WithArgs(int64(1),cursorTestAddress,int64(10)).WillReturnResult(driver.RowsAffected(1))
 mock.ExpectQuery("SELECT chain_id,contract_address,next_block FROM chain_scan_cursors WHERE chain_id=\\$1").WithArgs(int64(1)).WillReturnRows(sqlmock.NewRows([]string{"chain_id","contract_address","next_block"}).AddRow(int64(1),cursorTestAddress,int64(10)))
 rpc:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request) { var req struct { Method string `json:"method"` }; _=json.NewDecoder(r.Body).Decode(&req); w.Header().Set("Content-Type","application/json"); if req.Method=="eth_chainId" { _,_=w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":"0x1"}`)); return }; if req.Method=="eth_blockNumber" { _,_=w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":"0x5"}`)); return }; t.Errorf("unexpected RPC method %s",req.Method) })); defer rpc.Close()
 cfg:=ScanConfig{ChainID:1,ContractAddress:"0x0102030405060708090a0b0c0d0e0f1011121314",EventTopic:"0xaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",Confirmations:12,MaxBlockRange:10}; called:=false
 got,batch,err:=ScanOnce(context.Background(),db,RPCClient{URL:rpc.URL},cfg,10,func(context.Context,[]RPCLog)error{called=true; return nil}); if err!=nil { t.Fatal(err) }; if called || batch.HasRange || got.NextBlock!=10 { t.Fatalf("cursor advanced without safe blocks: %#v %#v",got,batch) }; if err:=mock.ExpectationsWereMet(); err!=nil { t.Fatal(err) }
}

func TestLoadOrCreateCursorRejectsInvalidIdentity(t *testing.T) {
 if _,err:=LoadOrCreateCursor(context.Background(),nil,1,cursorTestAddress,0); err==nil { t.Fatal("nil DB accepted") }; if _,err:=LoadOrCreateCursor(context.Background(),nil,0,cursorTestAddress,0); err==nil { t.Fatal("invalid chain accepted") }; if _,err:=LoadOrCreateCursor(context.Background(),nil,1,cursorTestAddress[:19],0); err==nil { t.Fatal("invalid address accepted") }
}