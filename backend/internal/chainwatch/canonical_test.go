package chainwatch

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestVerifyCanonicalLog(t *testing.T) {
	hash := "0x" + strings.Repeat("ab", 32)
	for _, tc := range []struct {
		name string
		responseHash string
		wantError bool
	}{
		{"canonical", hash, false},
		{"reorganized", "0x" + strings.Repeat("cd", 32), true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				fmt.Fprintf(w, `{"jsonrpc":"2.0","id":1,"result":{"hash":%q,"number":"0xa"}}`, tc.responseHash)
			}))
			defer server.Close()
			client := RPCClient{URL: server.URL, HTTP: server.Client()}
			err := client.VerifyCanonicalLog(context.Background(), RPCLog{BlockNumber: "0xa", BlockHash: hash})
			if (err != nil) != tc.wantError {
				t.Fatalf("unexpected verification result: %v", err)
			}
		})
	}
}
