package auth

import (
 "errors"
 "testing"
 "time"
)

type memoryStore struct { challenge Challenge; used bool }
func (m *memoryStore) Save(c Challenge) error { m.challenge=c; m.used=false; return nil }
func (m *memoryStore) Consume(nonce string, now time.Time) (Challenge,error) {
 if m.used || nonce != m.challenge.Nonce || !now.Before(m.challenge.ExpiresAt) { return Challenge{},errors.New("not available") }
 m.used=true
 return m.challenge,nil
}
type testVerifier struct { address string; err error }
func (v testVerifier) Verify(message,signature string)(string,error) { return v.address,v.err }

func TestVerifyLoginConsumesNonceOnce(t *testing.T) {
 now:=time.Date(2026,12,18,12,0,0,0,time.UTC)
 c,err:=NewChallenge("example.com","https://example.com/login","0x1111111111111111111111111111111111111111",1,now)
 if err!=nil { t.Fatal(err) }
 store:=&memoryStore{challenge:c}
 req:=LoginRequest{Message:"siwe",Signature:"sig",Domain:c.Domain,URI:c.URI,Address:c.Address,ChainID:c.ChainID,Nonce:c.Nonce}
 verifier:=testVerifier{address:c.Address}
 if err:=VerifyLogin(store,verifier,req,now); err!=nil { t.Fatalf("valid login rejected: %v",err) }
 if err:=VerifyLogin(store,verifier,req,now); err==nil { t.Fatal("replayed nonce accepted") }
}

func TestVerifyLoginRejectsWrongSigner(t *testing.T) {
 now:=time.Date(2026,12,18,12,0,0,0,time.UTC)
 c,_:=NewChallenge("example.com","https://example.com/login","0x1111111111111111111111111111111111111111",1,now)
 store:=&memoryStore{challenge:c}
 req:=LoginRequest{Message:"siwe",Signature:"sig",Domain:c.Domain,URI:c.URI,Address:c.Address,ChainID:c.ChainID,Nonce:c.Nonce}
 verifier:=testVerifier{address:"0x2222222222222222222222222222222222222222"}
 if err:=VerifyLogin(store,verifier,req,now); err==nil { t.Fatal("wrong signer accepted") }
}

func TestVerifyLoginRejectsVerifierError(t *testing.T) {
 now:=time.Date(2026,12,18,12,0,0,0,time.UTC)
 c,_:=NewChallenge("example.com","https://example.com/login","0x1111111111111111111111111111111111111111",1,now)
 store:=&memoryStore{challenge:c}
 req:=LoginRequest{Message:"siwe",Signature:"bad",Domain:c.Domain,URI:c.URI,Address:c.Address,ChainID:c.ChainID,Nonce:c.Nonce}
 verifier:=testVerifier{err:errors.New("invalid signature")}
 if err:=VerifyLogin(store,verifier,req,now); err==nil { t.Fatal("invalid signature accepted") }
}
