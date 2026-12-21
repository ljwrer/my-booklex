package services

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

var ErrInvalidLemma = errors.New("invalid lemma")

const (
	WordStatusUnmarked = "unmarked"
	WordStatusKnown    = "known"
	WordStatusUnknown  = "unknown"
)

// KnownWordService manages the global per-word study status.
// Unmarked is represented by the absence of a row in word_status.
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

func normalizeWordStatus(status string) (string, error) {
	normalized := strings.ToLower(strings.TrimSpace(status))
	switch normalized {
	case WordStatusKnown, WordStatusUnknown, WordStatusUnmarked:
		return normalized, nil
	default:
		return "", fmt.Errorf("%w: invalid word status %q", ErrInvalidInput, status)
	}
}

func normalizeLemmas(lemmas []string) ([]string, error) {
	normalized := make([]string, len(lemmas))
	for i, lemma := range lemmas {
		n, err := normalizeLemmaInput(lemma)
		if err != nil {
			return nil, err
		}
		normalized[i] = n
	}
	return normalized, nil
}

// GetWordStatus returns a lemma's global status: "known", "unknown", or
// "unmarked" when no status has been recorded.
func (s *KnownWordService) GetWordStatus(lemma string) (string, error) {
	normalizedLemma, err := normalizeLemmaInput(lemma)
	if err != nil {
		return "", err
	}

	var status string
	err = s.db.QueryRow(
		`SELECT status FROM word_status WHERE language = 'en' AND lemma = ?`,
		normalizedLemma,
	).Scan(&status)
	if errors.Is(err, sql.ErrNoRows) {
		return WordStatusUnmarked, nil
	}
	if err != nil {
		return "", fmt.Errorf("get word status: %w", err)
	}
	return status, nil
}

// SetWordStatus sets a lemma's global status: "known", "unknown", or "unmarked".
func (s *KnownWordService) SetWordStatus(lemma, status string) error {
	normalizedLemma, err := normalizeLemmaInput(lemma)
	if err != nil {
		return err
	}
	normalizedStatus, err := normalizeWordStatus(status)
	if err != nil {
		return err
	}

	if normalizedStatus == WordStatusUnmarked {
		if _, err := s.db.Exec(
			`DELETE FROM word_status WHERE language = 'en' AND lemma = ?`,
			normalizedLemma,
		); err != nil {
			return fmt.Errorf("clear word status: %w", err)
		}
		return nil
	}

	if _, err := s.db.Exec(
		`INSERT INTO word_status (language, lemma, status, updated_at)
		 VALUES ('en', ?, ?, ?)
		 ON CONFLICT(language, lemma) DO UPDATE SET
			status = excluded.status,
			updated_at = excluded.updated_at`,
		normalizedLemma, normalizedStatus, time.Now().UTC().Format(time.RFC3339),
	); err != nil {
		return fmt.Errorf("set word status: %w", err)
	}
	return nil
}

// SetWordsStatus sets the global status of multiple lemmas in one transaction.
func (s *KnownWordService) SetWordsStatus(lemmas []string, status string) error {
	if len(lemmas) == 0 {
		return nil
	}
	normalizedLemmas, err := normalizeLemmas(lemmas)
	if err != nil {
		return err
	}
	normalizedStatus, err := normalizeWordStatus(status)
	if err != nil {
		return err
	}

	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback()

	now := time.Now().UTC().Format(time.RFC3339)
	if normalizedStatus == WordStatusUnmarked {
		stmt, err := tx.Prepare(`DELETE FROM word_status WHERE language = 'en' AND lemma = ?`)
		if err != nil {
			return fmt.Errorf("prepare status delete: %w", err)
		}
		defer stmt.Close()
		for _, lemma := range normalizedLemmas {
			if _, err := stmt.Exec(lemma); err != nil {
				return fmt.Errorf("clear word status %q: %w", lemma, err)
			}
		}
	} else {
		stmt, err := tx.Prepare(
			`INSERT INTO word_status (language, lemma, status, updated_at)
			 VALUES ('en', ?, ?, ?)
			 ON CONFLICT(language, lemma) DO UPDATE SET
				status = excluded.status,
				updated_at = excluded.updated_at`,
		)
		if err != nil {
			return fmt.Errorf("prepare status upsert: %w", err)
		}
		defer stmt.Close()
		for _, lemma := range normalizedLemmas {
			if _, err := stmt.Exec(lemma, normalizedStatus, now); err != nil {
				return fmt.Errorf("set word status %q: %w", lemma, err)
			}
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit word statuses: %w", err)
	}
	return nil
}

// MarkWordKnown marks an English lemma as globally known (idempotent).
func (s *KnownWordService) MarkWordKnown(lemma string) error {
	return s.SetWordStatus(lemma, WordStatusKnown)
}

// UnmarkWordKnown clears the status of an English lemma (unmarked, idempotent).
func (s *KnownWordService) UnmarkWordKnown(lemma string) error {
	return s.SetWordStatus(lemma, WordStatusUnmarked)
}

// MarkWordsKnown marks multiple English lemmas as globally known (idempotent).
func (s *KnownWordService) MarkWordsKnown(lemmas []string) error {
	return s.SetWordsStatus(lemmas, WordStatusKnown)
}

// UnmarkWordsKnown clears the status of multiple English lemmas (unmarked, idempotent).
func (s *KnownWordService) UnmarkWordsKnown(lemmas []string) error {
	return s.SetWordsStatus(lemmas, WordStatusUnmarked)
}

// ListKnownWords returns all globally known English lemmas ordered by lemma.
func (s *KnownWordService) ListKnownWords() ([]string, error) {
	rows, err := s.db.Query(
		`SELECT lemma FROM word_status
		 WHERE language = 'en' AND status = 'known'
		 ORDER BY lemma ASC`,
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
