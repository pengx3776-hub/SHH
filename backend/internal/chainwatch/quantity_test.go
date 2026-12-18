package chainwatch

import (
	"strings"
	"testing"
)

func TestParseQuantity(t *testing.T) {
	for _, v := range []string{"0x0", "0xff", "0x100"} {
		if _, err := parseQuantity(v, 16); err != nil {
			t.Errorf("%s: %v", v, err)
		}
	}
	for _, v := range []string{"0x", "0x00", "0x-1", "0x+1", "0xgg", "0x10000", "123"} {
		if _, err := parseQuantity(v, 16); err == nil {
			t.Errorf("accepted invalid quantity %s", v)
		}
	}
}

func TestDecodeFixedHex(t *testing.T) {
	if b, err := decodeFixedHex("0x"+strings.Repeat("ab", 32), 32); err != nil || len(b) != 32 {
		t.Fatalf("valid hash rejected: %v", err)
	}
	for _, v := range []string{"0x", "0xabc", "0x"+strings.Repeat("zz", 32), strings.Repeat("ab", 32)} {
		if _, err := decodeFixedHex(v, 32); err == nil {
			t.Errorf("accepted invalid hash %s", v)
		}
	}
}
