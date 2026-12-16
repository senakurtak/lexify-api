// Package httpapi, HTTP katmanını (route'lar ve handler'lar) barındırır.
package httpapi

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"

	"lexify-api/internal/store"
)

// WordLister, handler'ın ihtiyaç duyduğu tek davranıştır.
// Interface'i tüketen taraf tanımlar; böylece testte sahte (fake) bir
// uygulama verebiliriz ve gerçek veritabanı gerekmez.
type WordLister interface {
	ListWords(ctx context.Context, f store.ListFilter) ([]store.Word, error)
}

// NewRouter, uygulamanın tüm route'larını içeren bir http.Handler döner.
func NewRouter(words WordLister) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", healthz)
	mux.HandleFunc("GET /v1/words", listWords(words))
	return mux
}

type healthResponse struct {
	Status string `json:"status"`
}

func healthz(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, healthResponse{Status: "ok"})
}

// writeJSON, tüm cevapların tek çıkış noktasıdır.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Error("encode response", "err", err)
	}
}

type errorResponse struct {
	Error string `json:"error"`
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, errorResponse{Error: msg})
}
