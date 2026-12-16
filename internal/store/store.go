// Package store, PostgreSQL erişimini sağlar.
package store

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Word, words tablosundaki bir satırı ve API'nin JSON şeklini temsil eder.
// Alan adları mevcut TypeScript Word tipiyle birebir aynıdır.
type Word struct {
	ID           string `json:"id"`
	Word         string `json:"word"`
	PartOfSpeech string `json:"partOfSpeech"`
	Definition   string `json:"definition"`
}

// ListFilter, ListWords için isteğe bağlı filtreler.
type ListFilter struct {
	PartOfSpeech string // boşsa filtre yok
	Limit        int
	Offset       int
}

type Store struct {
	pool *pgxpool.Pool
}

func New(ctx context.Context, databaseURL string) (*Store, error) {
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, fmt.Errorf("create pool: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}
	return &Store{pool: pool}, nil
}

func (s *Store) Close() { s.pool.Close() }

// ListWords, kelimeleri id sırasıyla döner.
// Kullanıcı girdisi SQL'e asla birleştirilmez; $1, $2 parametreleri kullanılır.
func (s *Store) ListWords(ctx context.Context, f ListFilter) ([]Word, error) {
	const q = `
		SELECT id, word, part_of_speech, definition
		FROM words
		WHERE ($1 = '' OR part_of_speech = $1)
		ORDER BY id
		LIMIT $2 OFFSET $3`

	rows, err := s.pool.Query(ctx, q, f.PartOfSpeech, f.Limit, f.Offset)
	if err != nil {
		return nil, fmt.Errorf("query words: %w", err)
	}
	defer rows.Close()

	words := []Word{} // nil değil boş slice: JSON'da null yerine [] çıkar
	for rows.Next() {
		var w Word
		if err := rows.Scan(&w.ID, &w.Word, &w.PartOfSpeech, &w.Definition); err != nil {
			return nil, fmt.Errorf("scan word: %w", err)
		}
		words = append(words, w)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate words: %w", err)
	}
	return words, nil
}
