package auth

import (
 "errors"
 "time"
)

// ChallengeStore must persist challenges and implement Consume as one atomic
// compare-and-delete operation. A plain read followed by delete is not safe.
type ChallengeStore interface {
 Save(Challenge) error
 Consume(nonce string, now time.Time) (Challenge, error)
}

// SIWEVerifier must parse the complete EIP-4361 message, recover and verify
// the EIP-191 signature, and return the recovered Ethereum address.
// Implementations must reject malformed messages and invalid signatures.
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

// VerifyLogin verifies the signature and challenge binding, then atomically
// consumes the nonce. Session creation must happen only after this succeeds.
func VerifyLogin(store ChallengeStore, verifier SIWEVerifier, req LoginRequest, now time.Time) error {
 if store == nil || verifier == nil { return errors.New("authentication unavailable") }
 if req.Message == "" || req.Signature == "" { return errors.New("missing SIWE message or signature") }
 recovered, err := verifier.Verify(req.Message, req.Signature)
 if err != nil { return errors.New("invalid wallet signature") }
 if recovered == "" || recovered != req.Address { return errors.New("signer address mismatch") }
 stored, err := store.Consume(req.Nonce, now)
 if err != nil { return errors.New("challenge missing, expired, or already used") }
 if err := ValidateBinding(stored, req.Domain, req.URI, req.Address, req.ChainID, req.Nonce, now); err != nil {
  return err
 }
 return nil
}
