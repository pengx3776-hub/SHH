package chainwatch

import (
 "bytes"
 "errors"
 "math/big"

 "github.com/ethereum/go-ethereum/crypto"
)

// EscrowFunding is decoded evidence only; it must not credit an order until
// receipt success, canonical block, confirmations and order terms are verified.
type EscrowFunding struct {
 OrderID [16]byte
 Token [20]byte
 Buyer [20]byte
 Amount *big.Int
}

// DecodeEscrowFunding accepts only the configured BSC testnet escrow and token.
func DecodeEscrowFunding(chainID uint64, emitter, expectedEscrow, expectedToken string, topics []string, data string, removed bool) (EscrowFunding, error) {
 var out EscrowFunding
 fail := func() (EscrowFunding, error) { return EscrowFunding{}, errors.New("invalid testnet escrow funding event") }
 if chainID != 97 || removed || len(topics) != 4 { return fail() }
 actual, err := decodeFixedHex(emitter,20)
 if err != nil { return fail() }
 escrow, err := decodeFixedHex(expectedEscrow,20)
 if err != nil || bytes.Equal(escrow,make([]byte,20)) || !bytes.Equal(actual,escrow) { return fail() }
 token, err := decodeFixedHex(expectedToken,20)
 if err != nil || bytes.Equal(token,make([]byte,20)) { return fail() }
 sig, err := decodeFixedHex(topics[0],32)
 if err != nil || !bytes.Equal(sig,crypto.Keccak256([]byte("OrderFunded(bytes16,address,address,uint256)"))) { return fail() }
 id, err := decodeFixedHex(topics[1],32)
 if err != nil || !bytes.Equal(id[16:],make([]byte,16)) || bytes.Equal(id[:16],make([]byte,16)) { return fail() }
 t, err := decodeFixedHex(topics[2],32)
 if err != nil || !bytes.Equal(t[:12],make([]byte,12)) || !bytes.Equal(t[12:],token) { return fail() }
 buyer, err := decodeFixedHex(topics[3],32)
 if err != nil || !bytes.Equal(buyer[:12],make([]byte,12)) || bytes.Equal(buyer[12:],make([]byte,20)) { return fail() }
 amount, err := decodeFixedHex(data,32)
 if err != nil { return fail() }
 out.Amount = new(big.Int).SetBytes(amount)
 if out.Amount.Sign() == 0 { return fail() }
 copy(out.OrderID[:],id[:16])
 copy(out.Token[:],t[12:])
 copy(out.Buyer[:],buyer[12:])
 return out,nil
}
