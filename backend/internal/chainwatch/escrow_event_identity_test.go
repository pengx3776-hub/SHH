package chainwatch

import "testing"

func TestEscrowEventIdentityKey(t *testing.T) {
	var hash [32]byte
	hash[0] = 0xab
	e := EscrowEventIdentity{ChainID: 97, TransactionHash: hash, LogIndex: 2}
	key, err := e.Key()
	if err != nil {
		t.Fatal(err)
	}
	const want = "97:ab00000000000000000000000000000000000000000000000000000000000000:2"
	if key != want {
		t.Fatalf("key = %q, want %q", key, want)
	}
	again, err := e.Key()
	if err != nil || again != key {
		t.Fatal("identity must be deterministic")
	}
	e.LogIndex++
	other, err := e.Key()
	if err != nil || other == key {
		t.Fatal("distinct logs must have distinct keys")
	}
	e.TransactionHash[1] = 1
	changed, err := e.Key()
	if err != nil || changed == other {
		t.Fatal("distinct transactions must have distinct keys")
	}
}

func TestEscrowEventIdentityRejectsInvalid(t *testing.T) {
	var hash [32]byte
	hash[0] = 1
	for _, e := range []EscrowEventIdentity{
		{ChainID: 56, TransactionHash: hash},
		{ChainID: 0, TransactionHash: hash},
		{ChainID: 97},
	} {
		if key, err := e.Key(); err == nil || key != "" {
			t.Fatalf("accepted invalid identity: %+v", e)
		}
	}
}
