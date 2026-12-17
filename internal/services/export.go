package services

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"strconv"
	"strings"

	"github.com/leijiawang/my-booklex/internal/models"
)

// ListAllBookWords returns every word matching the filters, ignoring pagination.
func (s *BookService) ListAllBookWords(bookID int64, filters models.WordFilters) ([]models.BookWord, error) {
	all := make([]models.BookWord, 0)
	for page := 1; ; page++ {
		paged := filters
		paged.Page = page
		paged.PageSize = maxPageSize

		result, err := s.ListBookWords(bookID, paged)
		if err != nil {
			return nil, err
		}
		all = append(all, result.Items...)
		if len(all) >= result.Total || len(result.Items) == 0 {
			break
		}
	}
	return all, nil
}

// ExportBookWordsCSV exports all words matching the filters as CSV bytes.
func (s *BookService) ExportBookWordsCSV(bookID int64, filters models.WordFilters) ([]byte, error) {
	words, err := s.ListAllBookWords(bookID, filters)
	if err != nil {
		return nil, err
	}

	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	if err := w.Write([]string{"lemma", "cefr_level", "count", "status"}); err != nil {
		return nil, fmt.Errorf("write csv header: %w", err)
	}
	for _, word := range words {
		cefr := ""
		if word.CEFRLevel != nil {
			cefr = *word.CEFRLevel
		}
		if err := w.Write([]string{
			word.Lemma,
			cefr,
			strconv.Itoa(word.Count),
			word.Status,
		}); err != nil {
			return nil, fmt.Errorf("write csv row: %w", err)
		}
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return nil, fmt.Errorf("flush csv: %w", err)
	}
	return buf.Bytes(), nil
}

// ExportBookWordsTXT exports all words matching the filters as a compact
// comma-separated lemma list suitable for feeding to an AI.
func (s *BookService) ExportBookWordsTXT(bookID int64, filters models.WordFilters) ([]byte, error) {
	words, err := s.ListAllBookWords(bookID, filters)
	if err != nil {
		return nil, err
	}
	lemmas := make([]string, len(words))
	for i, word := range words {
		lemmas[i] = word.Lemma
	}
	return []byte(strings.Join(lemmas, ", ") + "\n"), nil
}
