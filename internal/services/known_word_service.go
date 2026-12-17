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

// MarkWordsKnown marks multiple English lemmas as globally known in one transaction.
func (s *KnownWordService) MarkWordsKnown(lemmas []string) error {
	if len(lemmas) == 0 {
		return nil
	}
	normalized := make([]string, len(lemmas))
	for i, lemma := range lemmas {
		n, err := normalizeLemmaInput(lemma)
		if err != nil {
			return err
		}
		normalized[i] = n
	}

	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(
		`INSERT OR IGNORE INTO known_words (language, lemma, created_at) VALUES ('en', ?, ?)`,
	)
	if err != nil {
		return fmt.Errorf("prepare known word insert: %w", err)
	}
	defer stmt.Close()

	now := time.Now().UTC().Format(time.RFC3339)
	for _, lemma := range normalized {
		if _, err := stmt.Exec(lemma, now); err != nil {
			return fmt.Errorf("mark word known %q: %w", lemma, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit known words: %w", err)
	}
	return nil
}

// UnmarkWordsKnown removes multiple English lemmas from the known-words list in one transaction.
func (s *KnownWordService) UnmarkWordsKnown(lemmas []string) error {
	if len(lemmas) == 0 {
		return nil
	}
	normalized := make([]string, len(lemmas))
	for i, lemma := range lemmas {
		n, err := normalizeLemmaInput(lemma)
		if err != nil {
			return err
		}
		normalized[i] = n
	}

	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(
		`DELETE FROM known_words WHERE language = 'en' AND lemma = ?`,
	)
	if err != nil {
		return fmt.Errorf("prepare known word delete: %w", err)
	}
	defer stmt.Close()

	for _, lemma := range normalized {
		if _, err := stmt.Exec(lemma); err != nil {
			return fmt.Errorf("unmark word known %q: %w", lemma, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit known words: %w", err)
	}
	return nil
}
