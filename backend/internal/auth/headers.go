package auth

import "net/http"

// setAuthNoStoreHeaders prevents browsers and intermediary caches from
// persisting one-time challenges or authentication responses.
func setAuthNoStoreHeaders(w http.ResponseWriter) {
	w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate, private")
	w.Header().Set("Pragma", "no-cache")
	w.Header().Set("Expires", "0")
}
