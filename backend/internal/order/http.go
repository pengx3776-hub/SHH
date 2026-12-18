package order

import (
 "context"
 "database/sql"
 "encoding/json"
 "errors"
 "io"
 "net/http"
 "strings"
)

type buyerContextKey struct{}

// WithAuthenticatedBuyer is intended for trusted authentication middleware only.
// Never populate this context value from request body or query parameters.
func WithAuthenticatedBuyer(ctx context.Context, buyerID string) context.Context {
 return context.WithValue(ctx, buyerContextKey{}, buyerID)
}

type HTTPHandler struct { DB *sql.DB }

type createOrderRequest struct {
 ID string `json:"id"`
 SellerID string `json:"seller_id"`
 TokenAddress string `json:"token_address"`
 Amount string `json:"amount"`
 ChainID int64 `json:"chain_id"`
}

func (h HTTPHandler) Create(w http.ResponseWriter, r *http.Request) {
 if r.Method != http.MethodPost {
  w.Header().Set("Allow", http.MethodPost)
  http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
  return
 }
 buyerID, ok := r.Context().Value(buyerContextKey{}).(string)
 if !ok || !uuidPattern.MatchString(buyerID) {
  http.Error(w, "unauthorized", http.StatusUnauthorized)
  return
 }
 if h.DB == nil {
  http.Error(w, "service unavailable", http.StatusServiceUnavailable)
  return
 }
 r.Body = http.MaxBytesReader(w, r.Body, 16*1024)
 defer r.Body.Close()
 dec := json.NewDecoder(r.Body)
 dec.DisallowUnknownFields()
 var req createOrderRequest
 if err := dec.Decode(&req); err != nil {
  http.Error(w, "invalid request", http.StatusBadRequest)
  return
 }
 var extra any
 if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
  http.Error(w, "invalid request", http.StatusBadRequest)
  return
 }
 if strings.HasPrefix(req.TokenAddress, "0x") {
  req.TokenAddress = req.TokenAddress[2:]
 }
 err := Create(r.Context(), h.DB, buyerID, CreateInput{
  ID: req.ID, SellerID: req.SellerID, TokenHex: req.TokenAddress, Amount: req.Amount, ChainID: req.ChainID,
 })
 if err != nil {
  http.Error(w, "invalid order", http.StatusBadRequest)
  return
 }
 w.Header().Set("Content-Type", "application/json")
 w.WriteHeader(http.StatusCreated)
 _, _ = io.WriteString(w, `{"status":"created"}`)
}
