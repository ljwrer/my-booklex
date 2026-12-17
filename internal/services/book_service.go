package services

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/leijiawang/my-booklex/internal/models"
)

var (
	ErrBookNotFound   = errors.New("book not found")
	ErrDuplicateTitle = errors.New("a book with this title already exists")
	ErrInvalidInput   = errors.New("invalid input")
)

var validCEFRLevels = map[string]bool{
	"A1": true, "A2": true, "B1": true, "B2": true, "C1": true, "C2": true,
}

// BookService handles book persistence and queries.
type BookService struct {
	db *sql.DB
}

func NewBookService(db *sql.DB) *BookService {
	return &BookService{db: db}
}

// CreateBook saves a book and its lemma statistics in a single transaction.
// If a book with the same title (trimmed, case-insensitive) exists:
//   - Overwrite == false: returns ErrDuplicateTitle.
//   - Overwrite == true: deletes the existing book(s) (stats cascade) and inserts the new one.
func (s *BookService) CreateBook(input models.CreateBookInput) (*models.Book, error) {
	title := strings.TrimSpace(input.Title)
	if title == "" {
		return nil, fmt.Errorf("%w: title is required", ErrInvalidInput)
	}

	words, wordCount, err := validateLemmaStats(input.Words)
	if err != nil {
		return nil, err
	}

	tx, err := s.db.Begin()
	if err != nil {
		return nil, fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback()

	matchingIDs, err := findBookIDsByTitle(tx, title)
	if err != nil {
		return nil, err
	}
	if len(matchingIDs) > 0 {
		if !input.Overwrite {
			return nil, ErrDuplicateTitle
		}
		for _, id := range matchingIDs {
			if _, err := tx.Exec(`DELETE FROM books WHERE id = ?`, id); err != nil {
				return nil, fmt.Errorf("delete existing book: %w", err)
			}
		}
	}

	createdAt := time.Now().UTC().Format(time.RFC3339)
	res, err := tx.Exec(
		`INSERT INTO books (title, word_count, unique_lemma_count, created_at) VALUES (?, ?, ?, ?)`,
		title, wordCount, len(words), createdAt,
	)
	if err != nil {
		return nil, fmt.Errorf("insert book: %w", err)
	}
	bookID, err := res.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("read book id: %w", err)
	}

	stmt, err := tx.Prepare(
		`INSERT INTO book_lemma_stats (book_id, lemma, cefr_level, count) VALUES (?, ?, ?, ?)`,
	)
	if err != nil {
		return nil, fmt.Errorf("prepare lemma insert: %w", err)
	}
	defer stmt.Close()

	for _, w := range words {
		var level any
		if w.CEFRLevel != nil {
			level = *w.CEFRLevel
		}
		if _, err := stmt.Exec(bookID, w.Lemma, level, w.Count); err != nil {
			return nil, fmt.Errorf("insert lemma stat %q: %w", w.Lemma, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit transaction: %w", err)
	}

	return &models.Book{
		ID:               bookID,
		Title:            title,
		WordCount:        wordCount,
		UniqueLemmaCount: len(words),
		CreatedAt:        createdAt,
	}, nil
}

// ListBooks returns all imported books, newest first.
func (s *BookService) ListBooks() ([]models.Book, error) {
	rows, err := s.db.Query(
		`SELECT id, title, word_count, unique_lemma_count, created_at
		 FROM books
		 ORDER BY created_at DESC, id DESC`,
	)
	if err != nil {
		return nil, fmt.Errorf("list books: %w", err)
	}
	defer rows.Close()

	books := make([]models.Book, 0)
	for rows.Next() {
		var b models.Book
		if err := rows.Scan(&b.ID, &b.Title, &b.WordCount, &b.UniqueLemmaCount, &b.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan book: %w", err)
		}
		books = append(books, b)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate books: %w", err)
	}

	return books, nil
}

// GetBook returns metadata for a single book.
func (s *BookService) GetBook(bookID int64) (*models.Book, error) {
	var b models.Book
	err := s.db.QueryRow(
		`SELECT id, title, word_count, unique_lemma_count, created_at
		 FROM books
		 WHERE id = ?`,
		bookID,
	).Scan(&b.ID, &b.Title, &b.WordCount, &b.UniqueLemmaCount, &b.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrBookNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get book: %w", err)
	}
	return &b, nil
}

// DeleteBook deletes a book; its lemma statistics are removed by ON DELETE CASCADE.
// Global known words are not affected.
func (s *BookService) DeleteBook(bookID int64) error {
	res, err := s.db.Exec(`DELETE FROM books WHERE id = ?`, bookID)
	if err != nil {
		return fmt.Errorf("delete book: %w", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("check delete result: %w", err)
	}
	if affected == 0 {
		return ErrBookNotFound
	}
	return nil
}

func findBookIDsByTitle(tx *sql.Tx, title string) ([]int64, error) {
	rows, err := tx.Query(`SELECT id, title FROM books`)
	if err != nil {
		return nil, fmt.Errorf("query existing titles: %w", err)
	}
	defer rows.Close()

	var ids []int64
	for rows.Next() {
		var (
			id       int64
			existing string
		)
		if err := rows.Scan(&id, &existing); err != nil {
			return nil, fmt.Errorf("scan existing title: %w", err)
		}
		if strings.EqualFold(strings.TrimSpace(existing), title) {
			ids = append(ids, id)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate existing titles: %w", err)
	}
	return ids, nil
}

// validateLemmaStats normalizes lemmas, validates CEFR levels and counts,
// rejects duplicates, and returns the total word count.
func validateLemmaStats(words []models.LemmaStat) ([]models.LemmaStat, int, error) {
	normalized := make([]models.LemmaStat, 0, len(words))
	seen := make(map[string]bool, len(words))
	total := 0

	for _, w := range words {
		lemma := strings.ToLower(strings.TrimSpace(w.Lemma))
		if lemma == "" {
			return nil, 0, fmt.Errorf("%w: empty lemma", ErrInvalidInput)
		}
		if seen[lemma] {
			return nil, 0, fmt.Errorf("%w: duplicate lemma %q", ErrInvalidInput, lemma)
		}
		if w.Count <= 0 {
			return nil, 0, fmt.Errorf("%w: count must be positive for %q", ErrInvalidInput, lemma)
		}
		var level *string
		if w.CEFRLevel != nil {
			lv := strings.ToUpper(strings.TrimSpace(*w.CEFRLevel))
			if lv != "" {
				if !validCEFRLevels[lv] {
					return nil, 0, fmt.Errorf("%w: invalid CEFR level %q", ErrInvalidInput, lv)
				}
				level = &lv
			}
		}
		seen[lemma] = true
		total += w.Count
		normalized = append(normalized, models.LemmaStat{Lemma: lemma, CEFRLevel: level, Count: w.Count})
	}

	return normalized, total, nil
}

// HasTitle reports whether a book with the same title (trimmed, case-insensitive)
// already exists.
func (s *BookService) HasTitle(title string) (bool, error) {
	trimmed := strings.TrimSpace(title)
	if trimmed == "" {
		return false, nil
	}
	rows, err := s.db.Query(`SELECT title FROM books`)
	if err != nil {
		return false, fmt.Errorf("query titles: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var existing string
		if err := rows.Scan(&existing); err != nil {
			return false, fmt.Errorf("scan title: %w", err)
		}
		if strings.EqualFold(strings.TrimSpace(existing), trimmed) {
			return true, nil
		}
	}
	if err := rows.Err(); err != nil {
		return false, fmt.Errorf("iterate titles: %w", err)
	}
	return false, nil
}
