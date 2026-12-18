package auth

import (
 "net/http"
 "net/http/httptest"
 "encoding/json"
 "strings"
 "testing"
 "time"
)

type testSessions struct { calls int; token string; expires time.Time; err error }
func (s *testSessions) Issue(address string, chainID int64) (string,time.Time,error) { s.calls++; return s.token,s.expires,s.err }

type messageCaptureVerifier struct { claims SIWEClaims; got string }
func (v *messageCaptureVerifier) Verify(message,signature string) (SIWEClaims,error) { v.got=message; return v.claims,nil }

func TestLoginHandlerPreservesExactSignedMessage(t *testing.T) {
 now,challenge,store,_,_:=newLoginFixture(t)
 message:="example.com wants you to sign in with your Ethereum account:\n"+challenge.Address+"\n\nSign in to SHH.\n\nURI: "+challenge.URI+"\nVersion: 1\nChain ID: 1\nNonce: "+challenge.Nonce+"\nIssued At: 2026-12-18T12:00:00Z\n"
 verifier:=&messageCaptureVerifier{claims:SIWEClaims{Domain:challenge.Domain,URI:challenge.URI,Address:challenge.Address,ChainID:challenge.ChainID,Nonce:challenge.Nonce}}
 sessions:=&testSessions{token:"session",expires:now.Add(time.Hour)}
 h:=LoginHandler{Store:store,Verifier:verifier,Sessions:sessions,Now:func()time.Time{return now}}
 // JSON encoding preserves the embedded newline characters after decoding.
 raw,_:=json.Marshal(map[string]any{"message":message,"signature":"0xsig","domain":challenge.Domain,"uri":challenge.URI,"address":challenge.Address,"chain_id":challenge.ChainID,"nonce":challenge.Nonce})
 req:=httptest.NewRequest(http.MethodPost,"/auth/login",strings.NewReader(string(raw))); rec:=httptest.NewRecorder(); h.ServeHTTP(rec,req)
 if rec.Code!=http.StatusOK { t.Fatalf("got %d: %s",rec.Code,rec.Body.String()) }
 if verifier.got!=message { t.Fatalf("verifier received normalized message; got %q want %q",verifier.got,message) }
}

func TestLoginHandlerRejectsBadSignatureWithoutIssuingSession(t *testing.T) {
 now,challenge,store,_,_:=newLoginFixture(t); verifier:=testVerifier{err:errTestSignature}; sessions:=&testSessions{token:"must-not-issue",expires:now.Add(time.Hour)}
 h:=LoginHandler{Store:store,Verifier:verifier,Sessions:sessions,Now:func()time.Time{return now}}
 body:=`{"message":"bad message","signature":"bad","domain":"`+challenge.Domain+`","uri":"`+challenge.URI+`","address":"`+challenge.Address+`","chain_id":1,"nonce":"`+challenge.Nonce+`"}`
 req:=httptest.NewRequest(http.MethodPost,"/auth/login",strings.NewReader(body)); rec:=httptest.NewRecorder(); h.ServeHTTP(rec,req)
 if rec.Code!=http.StatusUnauthorized { t.Fatalf("got %d, want 401",rec.Code) }; if sessions.calls!=0 { t.Fatal("session issued after invalid signature") }
}

func TestLoginHandlerRejectsUnknownFieldsAndOversizedBody(t *testing.T) {
 _,_,store,_,verifier:=newLoginFixture(t); sessions:=&testSessions{}; h:=LoginHandler{Store:store,Verifier:verifier,Sessions:sessions}
 req:=httptest.NewRequest(http.MethodPost,"/auth/login",strings.NewReader(`{"message":"x","signature":"y","domain":"x","uri":"x","address":"x","chain_id":1,"nonce":"x","admin":true}`)); rec:=httptest.NewRecorder(); h.ServeHTTP(rec,req)
 if rec.Code!=http.StatusBadRequest { t.Fatalf("unknown field got %d",rec.Code) }
 req=httptest.NewRequest(http.MethodPost,"/auth/login",strings.NewReader(strings.Repeat("x",17*1024))); rec=httptest.NewRecorder(); h.ServeHTTP(rec,req)
 if rec.Code!=http.StatusBadRequest { t.Fatalf("oversized body got %d",rec.Code) }
}

var errTestSignature=signatureError("invalid signature")
type signatureError string
func (e signatureError) Error() string { return string(e) }

func TestLoginHandlerSetsNoStoreHeadersOnFailure(t *testing.T) {
 h:=LoginHandler{}; req:=httptest.NewRequest(http.MethodPost,"/auth/login",strings.NewReader(`{}`)); rec:=httptest.NewRecorder(); h.ServeHTTP(rec,req); assertAuthNoStoreHeaders(t,rec)
}
