package chainwatch

import (
 "encoding/hex"
 "strings"
 "testing"

 "github.com/ethereum/go-ethereum/crypto"
)

func TestDecodeEscrowFunding(t *testing.T) {
 escrow := "0x"+strings.Repeat("11",20)
 token := "0x"+strings.Repeat("22",20)
 topics := []string{
 "0x"+hex.EncodeToString(crypto.Keccak256([]byte("OrderFunded(bytes16,address,address,uint256)"))),
 "0x"+strings.Repeat("ab",16)+strings.Repeat("00",16),
 "0x"+strings.Repeat("00",12)+token[2:],
 "0x"+strings.Repeat("00",12)+strings.Repeat("33",20),
 }
 data := "0x"+strings.Repeat("00",31)+"64"
 got,err := DecodeEscrowFunding(97,escrow,escrow,token,topics,data,false)
 if err != nil { t.Fatal(err) }
 if got.Amount.Uint64()!=100 || hex.EncodeToString(got.OrderID[:])!=strings.Repeat("ab",16) || hex.EncodeToString(got.Buyer[:])!=strings.Repeat("33",20) || hex.EncodeToString(got.Token[:])!=token[2:] { t.Fatal("incorrect decoded terms") }
 for _,tc := range []struct{name string; chain uint64; emitter,asset,data string; removed bool; topicIndex int; replacement string}{
 {"mainnet",56,escrow,token,data,false,-1,""},
 {"wrong emitter",97,token,token,data,false,-1,""},
 {"wrong token",97,escrow,escrow,data,false,-1,""},
 {"removed",97,escrow,token,data,true,-1,""},
 {"zero amount",97,escrow,token,"0x"+strings.Repeat("00",32),false,-1,""},
 {"short amount",97,escrow,token,"0x64",false,-1,""},
 {"wrong signature",97,escrow,token,data,false,0,"0x"+strings.Repeat("00",32)},
 {"bad order padding",97,escrow,token,data,false,1,"0x"+strings.Repeat("ab",32)},
 {"bad buyer padding",97,escrow,token,data,false,3,"0x"+strings.Repeat("33",32)},
 } {
 t.Run(tc.name,func(t *testing.T){
 ts:=append([]string(nil),topics...)
 if tc.topicIndex>=0 { ts[tc.topicIndex]=tc.replacement }
 if _,err:=DecodeEscrowFunding(tc.chain,tc.emitter,escrow,tc.asset,ts,tc.data,tc.removed);err==nil {t.Fatal("invalid evidence accepted")}
 })
 }
}
