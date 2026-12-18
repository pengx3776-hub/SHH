package auth

import (
 "errors"
 "strings"
 "time"
)

// ChallengeStore must atomically consume only a challenge matching every
// authenticated SIWE field. Mismatches must not burn a valid nonce.
type ChallengeStore interface {
 Save(Challenge) error
 Consume(nonce, domain, uri, address string, chainID int64, now time.Time) (Challenge, error)
}

// SIWEVerifier must parse the complete EIP-4361 message, verify its EIP-191
// signature and return the recovered Ethereum address.
type SIWEVerifier interface {
 Verify(message, signature string) (recoveredAddress string, err error)
}

type LoginRequest struct {
 Message string
 Signature string
 Domain string
 URI string
 Address string
 ChainID int64
 Nonce string
}

// VerifyLogin must succeed before any session is issued.
func VerifyLogin(store ChallengeStore, verifier SIWEVerifier, req LoginRequest, now time.Time) error {
 if store == nil || verifier == nil { return errors.New("authentication unavailable") }
 if req.Message == "" || req.Signature == "" { return errors.New("missing SIWE message or signature") }
 recovered, err := verifier.Verify(req.Message, req.Signature)
 if err != nil { return errors.New("invalid wallet signature") }
 if recovered == "" || !strings.EqualFold(recovered, req.Address) { return errors.New("signer address mismatch") }
 _, err = store.Consume(req.Nonce, req.Domain, req.URI, req.Address, req.ChainID, now)
 if err != nil { return errors.New("challenge missing, expired, mismatched, or already used") }
 return nil
}
