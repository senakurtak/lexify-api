package httpapi

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"lexify-api/internal/store"
)

// fakeWords, WordLister'ı karşılayan sahte bir uygulamadır.
// Aldığı filtreyi kaydeder, böylece handler'ın doğru parse ettiğini doğrularız.
type fakeWords struct {
	words   []store.Word
	err     error
	gotFilt store.ListFilter
}

func (f *fakeWords) ListWords(_ context.Context, flt store.ListFilter) ([]store.Word, error) {
	f.gotFilt = flt
	return f.words, f.err
}

func do(h http.Handler, method, target string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, target, nil))
	return rec
}

func TestHealthz(t *testing.T) {
	srv := NewRouter(&fakeWords{})

	tests := []struct {
		name       string
		method     string
		path       string
		wantStatus int
		wantBody   string
	}{
		{"GET başarılı", http.MethodGet, "/healthz", http.StatusOK, `{"status":"ok"}`},
		{"POST izinli değil", http.MethodPost, "/healthz", http.StatusMethodNotAllowed, ""},
		{"bilinmeyen yol", http.MethodGet, "/yok", http.StatusNotFound, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := do(srv, tt.method, tt.path)
			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if tt.wantBody != "" && strings.TrimSpace(rec.Body.String()) != tt.wantBody {
				t.Errorf("body = %q, want %q", rec.Body.String(), tt.wantBody)
			}
		})
	}
}

func TestListWords(t *testing.T) {
	sample := []store.Word{{ID: "adj-01", Word: "abundant", PartOfSpeech: "adjective", Definition: "plenty"}}

	tests := []struct {
		name       string
		target     string
		fake       *fakeWords
		wantStatus int
		wantFilter store.ListFilter // yalnızca 200 durumunda kontrol edilir
		wantBody   string           // içermesi gereken parça
	}{
		{
			name: "varsayılanlar", target: "/v1/words", fake: &fakeWords{words: sample},
			wantStatus: 200, wantFilter: store.ListFilter{Limit: 50},
			wantBody: `{"words":[{"id":"adj-01","word":"abundant","partOfSpeech":"adjective","definition":"plenty"}]}`,
		},
		{
			name: "filtreler parse edilir", target: "/v1/words?pos=verb&limit=5&offset=10", fake: &fakeWords{words: []store.Word{}},
			wantStatus: 200, wantFilter: store.ListFilter{PartOfSpeech: "verb", Limit: 5, Offset: 10},
			wantBody: `{"words":[]}`,
		},
		{name: "geçersiz pos", target: "/v1/words?pos=adverb", fake: &fakeWords{}, wantStatus: 400, wantBody: "pos must be"},
		{name: "limit çok büyük", target: "/v1/words?limit=101", fake: &fakeWords{}, wantStatus: 400, wantBody: "limit must be"},
		{name: "limit sayı değil", target: "/v1/words?limit=abc", fake: &fakeWords{}, wantStatus: 400, wantBody: "limit must be"},
		{name: "negatif offset", target: "/v1/words?offset=-1", fake: &fakeWords{}, wantStatus: 400, wantBody: "offset must be"},
		{name: "store hatası", target: "/v1/words", fake: &fakeWords{err: errors.New("db down")}, wantStatus: 500, wantBody: "internal error"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := do(NewRouter(tt.fake), http.MethodGet, tt.target)
			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d (body %s)", rec.Code, tt.wantStatus, rec.Body)
			}
			if !strings.Contains(rec.Body.String(), tt.wantBody) {
				t.Errorf("body = %q, want it to contain %q", rec.Body.String(), tt.wantBody)
			}
			if tt.wantStatus == 200 && tt.fake.gotFilt != tt.wantFilter {
				t.Errorf("filter = %+v, want %+v", tt.fake.gotFilt, tt.wantFilter)
			}
		})
	}
}
