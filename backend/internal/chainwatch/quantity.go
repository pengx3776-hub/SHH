package chainwatch

import (
	"encoding/hex"
	"errors"
	"math/big"
	"strings"
)

// parseQuantity decodes a canonical JSON-RPC unsigned quantity.
func parseQuantity(value string, bits int) (*big.Int, error) {
	if !strings.HasPrefix(value, "0x") || len(value) < 3 || bits <= 0 {
		return nil, errors.New("invalid EVM quantity")
	}
	digits := value[2:]
	if len(digits) > (bits+3)/4 || (len(digits) > 1 && digits[0] == '0') {
		return nil, errors.New("noncanonical EVM quantity")
	}
	for _, c := range digits {
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F') {
			return nil, errors.New("invalid EVM quantity digit")
		}
	}
	n, ok := new(big.Int).SetString(digits, 16)
	if !ok || n.BitLen() > bits {
		return nil, errors.New("EVM quantity overflow")
	}
	return n, nil
}

func decodeFixedHex(value string, size int) ([]byte, error) {
	if size <= 0 || !strings.HasPrefix(value, "0x") || len(value[2:])%2 != 0 || len(value[2:])/2 != size {
		return nil, errors.New("invalid EVM hex data length")
	}
	return hex.DecodeString(value[2:])
}
