package services

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

var ErrInvalidLemma = errors.New("invalid lemma")

// KnownWordService manages the global known-words list.
type KnownWordService struct {
	db *sql.DB
}

func NewKnownWordService(db *sql.DB) *KnownWordService {
	return &KnownWordService{db: db}
}

func normalizeLemmaInput(lemma string) (string, error) {
	normalized := strings.ToLower(strings.TrimSpace(lemma))
	if normalized == "" {
		return "", fmt.Errorf("%w: lemma is empty", ErrInvalidLemma)
	}
	return normalized, nil
}

// MarkWordKnown marks an English lemma as globally known (idempotent).
func (s *KnownWordService) MarkWordKnown(lemma string) error {
	normalized, err := normalizeLemmaInput(lemma)
	if err != nil {
		return err
	}
	_, err = s.db.Exec(
		`INSERT OR IGNORE INTO known_words (language, lemma, created_at) VALUES ('en', ?, ?)`,
		normalized, time.Now().UTC().Format(time.RFC3339),
	)
	if err != nil {
		return fmt.Errorf("mark word known: %w", err)
	}
	return nil
}

// UnmarkWordKnown removes an English lemma from the known-words list (idempotent).
func (s *KnownWordService) UnmarkWordKnown(lemma string) error {
	normalized, err := normalizeLemmaInput(lemma)
	if err != nil {
		return err
	}
	if _, err := s.db.Exec(
		`DELETE FROM known_words WHERE language = 'en' AND lemma = ?`,
		normalized,
	); err != nil {
		return fmt.Errorf("unmark word known: %w", err)
	}
	return nil
}

// ListKnownWords returns all globally known English lemmas ordered by lemma.
func (s *KnownWordService) ListKnownWords() ([]string, error) {
	rows, err := s.db.Query(
		`SELECT lemma FROM known_words WHERE language = 'en' ORDER BY lemma ASC`,
	)
	if err != nil {
		return nil, fmt.Errorf("list known words: %w", err)
	}
	defer rows.Close()

	lemmas := make([]string, 0)
	for rows.Next() {
		var lemma string
		if err := rows.Scan(&lemma); err != nil {
			return nil, fmt.Errorf("scan known word: %w", err)
		}
		lemmas = append(lemmas, lemma)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate known words: %w", err)
	}
	return lemmas, nil
}
