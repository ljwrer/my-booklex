package services

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/ljwrer/my-booklex/internal/models"
	"github.com/ljwrer/my-booklex/internal/nlp"
)

var ErrInvalidAnalysis = errors.New("invalid analysis result")

// AnalyzerService runs Python analysis, validates the result, and saves it.
type AnalyzerService struct {
	runner *nlp.Runner
	books  *BookService
}

func NewAnalyzerService(runner *nlp.Runner, books *BookService) *AnalyzerService {
	return &AnalyzerService{runner: runner, books: books}
}

// AnalyzeFile analyzes filePath, validates the returned statistics, and saves
// the book. Title is the filename without extension. Overwrite controls
// duplicate-title handling in BookService.
func (s *AnalyzerService) AnalyzeFile(filePath string, overwrite bool) (*models.Book, error) {
	title := TitleFromPath(filePath)
	if title == "" {
		return nil, fmt.Errorf("%w: cannot derive book title from file name", ErrInvalidInput)
	}

	data, err := s.runner.Analyze(filePath)
	if err != nil {
		var protoErr *nlp.ProtocolError
		if errors.As(err, &protoErr) {
			return nil, &AnalysisError{Code: protoErr.Code, Message: protoErr.Message}
		}
		return nil, &AnalysisError{Code: nlp.CodeNLPProcessingError, Message: err.Error()}
	}

	stats, err := validateAnalysisData(data)
	if err != nil {
		return nil, err
	}

	return s.books.CreateBook(models.CreateBookInput{
		Title:     title,
		Words:     stats,
		Overwrite: overwrite,
	})
}

// AnalysisError carries a protocol/binding error code for the frontend.
type AnalysisError struct {
	Code    string
	Message string
}

func (e *AnalysisError) Error() string {
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

// TitleFromPath derives a book title from the filename without extension.
func TitleFromPath(filePath string) string {
	base := filepath.Base(filePath)
	ext := filepath.Ext(base)
	return strings.TrimSpace(strings.TrimSuffix(base, ext))
}

func validateAnalysisData(data *nlp.AnalyzeData) ([]models.LemmaStat, error) {
	if data == nil {
		return nil, fmt.Errorf("%w: missing data", ErrInvalidAnalysis)
	}

	seen := make(map[string]bool, len(data.Words))
	stats := make([]models.LemmaStat, 0, len(data.Words))
	total := 0

	for _, w := range data.Words {
		lemma := w.Lemma
		if lemma == "" || lemma != strings.TrimSpace(strings.ToLower(lemma)) {
			return nil, fmt.Errorf("%w: lemma %q is not normalized", ErrInvalidAnalysis, lemma)
		}
		if seen[lemma] {
			return nil, fmt.Errorf("%w: duplicate lemma %q", ErrInvalidAnalysis, lemma)
		}
		if w.Count <= 0 {
			return nil, fmt.Errorf("%w: count must be positive for %q", ErrInvalidAnalysis, lemma)
		}
		if w.CEFRLevel != nil && !validCEFRLevels[*w.CEFRLevel] {
			return nil, fmt.Errorf("%w: invalid CEFR level %q for %q", ErrInvalidAnalysis, *w.CEFRLevel, lemma)
		}
		examples := make([]models.LemmaExample, 0, len(w.Examples))
		for _, ex := range w.Examples {
			examples = append(examples, models.LemmaExample{
				Sentence: ex.Sentence,
				Match:    ex.Match,
			})
		}
		if _, err := validateLemmaExamples(examples); err != nil {
			return nil, fmt.Errorf("%w: lemma %q: %v", ErrInvalidAnalysis, lemma, err)
		}
		seen[lemma] = true
		total += w.Count
		stats = append(stats, models.LemmaStat{
			Lemma:     lemma,
			CEFRLevel: w.CEFRLevel,
			Count:     w.Count,
			Examples:  examples,
		})
	}

	if data.UniqueLemmaCount != len(data.Words) {
		return nil, fmt.Errorf(
			"%w: unique_lemma_count %d does not match %d words",
			ErrInvalidAnalysis, data.UniqueLemmaCount, len(data.Words),
		)
	}
	if data.WordCount != total {
		return nil, fmt.Errorf(
			"%w: word_count %d does not match sum of counts %d",
			ErrInvalidAnalysis, data.WordCount, total,
		)
	}

	return stats, nil
}

// GetWordDetails returns the dictionary entry and original-book examples for
// a lemma in the given book.
func (s *AnalyzerService) GetWordDetails(bookID int64, lemma string) (*models.WordDetails, error) {
	normalized := strings.ToLower(strings.TrimSpace(lemma))
	if normalized == "" {
		return nil, fmt.Errorf("%w: lemma is empty", ErrInvalidLemma)
	}

	examples, err := s.books.GetWordExamples(bookID, normalized)
	if err != nil {
		return nil, err
	}

	lookup, err := s.runner.LookupWord(normalized)
	if err != nil {
		var protoErr *nlp.ProtocolError
		if errors.As(err, &protoErr) {
			return nil, &AnalysisError{Code: protoErr.Code, Message: protoErr.Message}
		}
		return nil, &AnalysisError{Code: nlp.CodeNLPProcessingError, Message: err.Error()}
	}

	return &models.WordDetails{
		Lemma:       normalized,
		Phonetic:    lookup.Phonetic,
		Translation: lookup.Translation,
		Definition:  lookup.Definition,
		Examples:    examples,
	}, nil
}
