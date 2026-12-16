package httpapi

import (
	"log/slog"
	"net/http"
	"strconv"

	"lexify-api/internal/store"
)

const (
	defaultLimit = 50
	maxLimit     = 100
)

var validPartsOfSpeech = map[string]bool{"noun": true, "verb": true, "adjective": true}

type wordsResponse struct {
	Words []store.Word `json:"words"`
}

// listWords, GET /v1/words?pos=&limit=&offset= isteğini karşılar.
// Bir handler üreten fonksiyon (closure): bağımlılığı dışarıdan alır.
func listWords(words WordLister) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()

		filter := store.ListFilter{Limit: defaultLimit}

		if pos := q.Get("pos"); pos != "" {
			if !validPartsOfSpeech[pos] {
				writeError(w, http.StatusBadRequest, "pos must be one of: noun, verb, adjective")
				return
			}
			filter.PartOfSpeech = pos
		}
		if v := q.Get("limit"); v != "" {
			n, err := strconv.Atoi(v)
			if err != nil || n < 1 || n > maxLimit {
				writeError(w, http.StatusBadRequest, "limit must be between 1 and 100")
				return
			}
			filter.Limit = n
		}
		if v := q.Get("offset"); v != "" {
			n, err := strconv.Atoi(v)
			if err != nil || n < 0 {
				writeError(w, http.StatusBadRequest, "offset must be a non-negative integer")
				return
			}
			filter.Offset = n
		}

		list, err := words.ListWords(r.Context(), filter)
		if err != nil {
			slog.Error("list words", "err", err)
			writeError(w, http.StatusInternalServerError, "internal error")
			return
		}
		writeJSON(w, http.StatusOK, wordsResponse{Words: list})
	}
}
