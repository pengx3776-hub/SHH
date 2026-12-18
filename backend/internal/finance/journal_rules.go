package finance

import (
 "errors"
 "math"
 "strings"
)

type JournalLine struct {
 AccountID string
 DebitMinor, CreditMinor int64
}

type JournalEntry struct {
 BusinessID, AssetID string
 Lines []JournalLine
}

// Validate checks a single-asset journal before persistence.
func (j JournalEntry) Validate() error {
 if strings.TrimSpace(j.BusinessID)=="" || strings.TrimSpace(j.AssetID)=="" || len(j.Lines)<2 || len(j.Lines)>1000 {
  return errors.New("invalid journal header")
 }
 var debit, credit int64
 accounts:=make(map[string]struct{})
 for _, l:=range j.Lines {
  if strings.TrimSpace(l.AccountID)=="" || l.DebitMinor<0 || l.CreditMinor<0 || (l.DebitMinor==0)==(l.CreditMinor==0) {
   return errors.New("invalid journal line")
  }
  if debit>math.MaxInt64-l.DebitMinor || credit>math.MaxInt64-l.CreditMinor { return errors.New("journal overflow") }
  debit+=l.DebitMinor
  credit+=l.CreditMinor
  accounts[l.AccountID]=struct{}{}
 }
 if debit==0 || debit!=credit || len(accounts)<2 { return errors.New("unbalanced journal") }
 return nil
}
