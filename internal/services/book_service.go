package services

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/ljwrer/my-booklex/internal/models"
)

const (
	maxExamplesPerLemma     = 3
	maxExampleSentenceRunes = 400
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

	exampleStmt, err := tx.Prepare(
		`INSERT INTO book_lemma_examples (book_id, lemma, position, sentence, match) VALUES (?, ?, ?, ?, ?)`,
	)
	if err != nil {
		return nil, fmt.Errorf("prepare lemma example insert: %w", err)
	}
	defer exampleStmt.Close()

	for _, w := range words {
		var level any
		if w.CEFRLevel != nil {
			level = *w.CEFRLevel
		}
		if _, err := stmt.Exec(bookID, w.Lemma, level, w.Count); err != nil {
			return nil, fmt.Errorf("insert lemma stat %q: %w", w.Lemma, err)
		}
		for i, ex := range w.Examples {
			if _, err := exampleStmt.Exec(bookID, w.Lemma, i, ex.Sentence, ex.Match); err != nil {
				return nil, fmt.Errorf("insert lemma example %q: %w", w.Lemma, err)
			}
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
		examples, err := validateLemmaExamples(w.Examples)
		if err != nil {
			return nil, 0, fmt.Errorf("%w: lemma %q: %v", ErrInvalidInput, lemma, err)
		}
		seen[lemma] = true
		total += w.Count
		normalized = append(normalized, models.LemmaStat{
			Lemma:     lemma,
			CEFRLevel: level,
			Count:     w.Count,
			Examples:  examples,
		})
	}

	return normalized, total, nil
}

func validateLemmaExamples(input []models.LemmaExample) ([]models.LemmaExample, error) {
	if len(input) > maxExamplesPerLemma {
		return nil, fmt.Errorf("too many examples (max %d)", maxExamplesPerLemma)
	}
	examples := make([]models.LemmaExample, 0, len(input))
	seen := make(map[string]bool, len(input))
	for _, ex := range input {
		sentence := strings.TrimSpace(ex.Sentence)
		match := strings.TrimSpace(ex.Match)
		if sentence == "" || match == "" {
			return nil, fmt.Errorf("example sentence and match must be non-empty")
		}
		if utf8.RuneCountInString(sentence) > maxExampleSentenceRunes {
			return nil, fmt.Errorf("example sentence is too long (max %d characters)", maxExampleSentenceRunes)
		}
		if seen[sentence] {
			return nil, fmt.Errorf("duplicate example sentence")
		}
		seen[sentence] = true
		examples = append(examples, models.LemmaExample{Sentence: sentence, Match: match})
	}
	return examples, nil
}

// GetWordExamples returns the stored example sentences for a lemma in a book.
func (s *BookService) GetWordExamples(bookID int64, lemma string) ([]models.LemmaExample, error) {
	if _, err := s.GetBook(bookID); err != nil {
		return nil, err
	}

	rows, err := s.db.Query(
		`SELECT sentence, match
		 FROM book_lemma_examples
		 WHERE book_id = ? AND lemma = ?
		 ORDER BY position ASC`,
		bookID, lemma,
	)
	if err != nil {
		return nil, fmt.Errorf("query word examples: %w", err)
	}
	defer rows.Close()

	examples := make([]models.LemmaExample, 0)
	for rows.Next() {
		var ex models.LemmaExample
		if err := rows.Scan(&ex.Sentence, &ex.Match); err != nil {
			return nil, fmt.Errorf("scan word example: %w", err)
		}
		examples = append(examples, ex)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate word examples: %w", err)
	}
	return examples, nil
}

// LookupLemmaInBooks returns how often a lemma occurs across all imported
// books, per-book counts (most frequent first), and up to 3 stored example
// sentences from the books where the lemma occurs most.
func (s *BookService) LookupLemmaInBooks(lemma string) (int, []models.LookupBook, []models.LookupExample, error) {
	rows, err := s.db.Query(
		`SELECT b.id, b.title, s.count
		 FROM book_lemma_stats AS s
		 JOIN books AS b ON b.id = s.book_id
		 WHERE s.lemma = ?
		 ORDER BY s.count DESC, b.title ASC`,
		lemma,
	)
	if err != nil {
		return 0, nil, nil, fmt.Errorf("query lemma books: %w", err)
	}
	defer rows.Close()

	books := make([]models.LookupBook, 0)
	total := 0
	for rows.Next() {
		var item models.LookupBook
		if err := rows.Scan(&item.BookID, &item.Title, &item.Count); err != nil {
			return 0, nil, nil, fmt.Errorf("scan lemma book: %w", err)
		}
		total += item.Count
		books = append(books, item)
	}
	if err := rows.Err(); err != nil {
		return 0, nil, nil, fmt.Errorf("iterate lemma books: %w", err)
	}

	exampleRows, err := s.db.Query(
		`SELECT b.title, e.sentence, e.match
		 FROM book_lemma_examples AS e
		 JOIN books AS b ON b.id = e.book_id
		 JOIN book_lemma_stats AS s
			ON s.book_id = e.book_id AND s.lemma = e.lemma
		 WHERE e.lemma = ?
		 ORDER BY s.count DESC, b.title ASC, e.position ASC
		 LIMIT 3`,
		lemma,
	)
	if err != nil {
		return 0, nil, nil, fmt.Errorf("query lemma examples: %w", err)
	}
	defer exampleRows.Close()

	examples := make([]models.LookupExample, 0)
	for exampleRows.Next() {
		var ex models.LookupExample
		if err := exampleRows.Scan(&ex.BookTitle, &ex.Sentence, &ex.Match); err != nil {
			return 0, nil, nil, fmt.Errorf("scan lemma example: %w", err)
		}
		examples = append(examples, ex)
	}
	if err := exampleRows.Err(); err != nil {
		return 0, nil, nil, fmt.Errorf("iterate lemma examples: %w", err)
	}

	return total, books, examples, nil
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

const (
	defaultPageSize = 50
	maxPageSize     = 200
)

// escapeLikePattern escapes LIKE wildcards so user input is matched literally.
// Use together with ESCAPE '\'.
func escapeLikePattern(value string) string {
	replacer := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return replacer.Replace(value)
}

// ListBookWords returns filtered, paginated vocabulary entries for a book.
func (s *BookService) ListBookWords(bookID int64, filters models.WordFilters) (*models.PaginatedWords, error) {
	if _, err := s.GetBook(bookID); err != nil {
		return nil, err
	}

	page := filters.Page
	if page < 0 {
		return nil, fmt.Errorf("%w: page must be >= 1", ErrInvalidInput)
	}
	if page == 0 {
		page = 1
	}
	pageSize := filters.PageSize
	if pageSize < 0 {
		return nil, fmt.Errorf("%w: pageSize must be >= 1", ErrInvalidInput)
	}
	if pageSize == 0 {
		pageSize = defaultPageSize
	}
	if pageSize > maxPageSize {
		return nil, fmt.Errorf("%w: pageSize must be <= %d", ErrInvalidInput, maxPageSize)
	}
	if filters.MinCount < 0 {
		return nil, fmt.Errorf("%w: minCount must be >= 0", ErrInvalidInput)
	}

	knownStatus := strings.ToLower(strings.TrimSpace(filters.KnownStatus))
	if knownStatus == "" {
		knownStatus = "all"
	}
	if knownStatus != "all" && knownStatus != "known" && knownStatus != "unknown" && knownStatus != "unmarked" {
		return nil, fmt.Errorf("%w: invalid knownStatus %q", ErrInvalidInput, filters.KnownStatus)
	}

	levels := make([]string, 0, len(filters.CEFRLevels))
	seenLevels := make(map[string]bool, len(filters.CEFRLevels))
	for _, raw := range filters.CEFRLevels {
		level := strings.ToUpper(strings.TrimSpace(raw))
		if !validCEFRLevels[level] {
			return nil, fmt.Errorf("%w: invalid CEFR level %q", ErrInvalidInput, raw)
		}
		if !seenLevels[level] {
			seenLevels[level] = true
			levels = append(levels, level)
		}
	}

	where := ` FROM book_lemma_stats AS s
		LEFT JOIN word_status AS ws
			ON ws.lemma = s.lemma AND ws.language = 'en'
		WHERE s.book_id = ?`
	args := []any{bookID}

	if len(levels) > 0 {
		placeholders := strings.TrimSuffix(strings.Repeat("?,", len(levels)), ",")
		where += ` AND s.cefr_level IN (` + placeholders + `)`
		for _, level := range levels {
			args = append(args, level)
		}
	}
	if filters.MinCount > 0 {
		where += ` AND s.count >= ?`
		args = append(args, filters.MinCount)
	}
	switch knownStatus {
	case "known":
		where += ` AND ws.status = 'known'`
	case "unknown":
		where += ` AND ws.status = 'unknown'`
	case "unmarked":
		where += ` AND ws.status IS NULL`
	}
	if query := strings.ToLower(strings.TrimSpace(filters.Query)); query != "" {
		where += ` AND s.lemma LIKE ? ESCAPE '\'`
		args = append(args, "%"+escapeLikePattern(query)+"%")
	}

	var total int
	if err := s.db.QueryRow(`SELECT COUNT(*)`+where, args...).Scan(&total); err != nil {
		return nil, fmt.Errorf("count book words: %w", err)
	}

	query := `SELECT s.lemma, s.cefr_level, s.count,
		COALESCE(ws.status, 'unmarked')` + where + `
		ORDER BY s.count DESC, s.lemma ASC
		LIMIT ? OFFSET ?`
	queryArgs := append(append([]any{}, args...), pageSize, (page-1)*pageSize)

	rows, err := s.db.Query(query, queryArgs...)
	if err != nil {
		return nil, fmt.Errorf("list book words: %w", err)
	}
	defer rows.Close()

	items := make([]models.BookWord, 0)
	for rows.Next() {
		var (
			item      models.BookWord
			cefrLevel sql.NullString
		)
		if err := rows.Scan(&item.Lemma, &cefrLevel, &item.Count, &item.Status); err != nil {
			return nil, fmt.Errorf("scan book word: %w", err)
		}
		if cefrLevel.Valid {
			level := cefrLevel.String
			item.CEFRLevel = &level
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate book words: %w", err)
	}

	return &models.PaginatedWords{
		Items:    items,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}
