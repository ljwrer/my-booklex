package services

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/ljwrer/my-booklex/internal/models"
	"github.com/ljwrer/my-booklex/internal/nlp"
)

// maxSelectionRunes bounds the text sent to the NLP process for lemmatization.
const maxSelectionRunes = 400

// LookupService resolves text selected in another application to a dictionary
// entry plus context from imported books.
type LookupService struct {
	runner *nlp.Runner
	books  *BookService
	known  *KnownWordService
}

func NewLookupService(runner *nlp.Runner, books *BookService, known *KnownWordService) *LookupService {
	return &LookupService{runner: runner, books: books, known: known}
}

// LookupSelection lemmatizes the selected text and returns the dictionary
// entry, global word status, and occurrences/examples in imported books.
func (s *LookupService) LookupSelection(text string) (*models.LookupResult, error) {
	selected := strings.TrimSpace(text)
	if selected == "" {
		return nil, fmt.Errorf("%w: no text is selected", ErrInvalidInput)
	}
	if utf8.RuneCountInString(selected) > maxSelectionRunes {
		selected = string([]rune(selected)[:maxSelectionRunes])
	}

	lookup, err := s.runner.LookupSelection(selected)
	if err != nil {
		var protoErr *nlp.ProtocolError
		if errors.As(err, &protoErr) {
			return nil, &AnalysisError{Code: protoErr.Code, Message: protoErr.Message}
		}
		return nil, &AnalysisError{Code: nlp.CodeNLPProcessingError, Message: err.Error()}
	}

	lemma := strings.ToLower(strings.TrimSpace(lookup.Lemma))
	if lemma == "" {
		return nil, &AnalysisError{Code: nlp.CodeNoWordFound, Message: "No English word found in the selected text."}
	}

	totalCount, books, examples, err := s.books.LookupLemmaInBooks(lemma)
	if err != nil {
		return nil, err
	}
	status, err := s.known.GetWordStatus(lemma)
	if err != nil {
		return nil, err
	}

	return &models.LookupResult{
		SelectedText: selected,
		Lemma:        lemma,
		Phonetic:     lookup.Phonetic,
		Translation:  lookup.Translation,
		Definition:   lookup.Definition,
		CEFRLevel:    lookup.CEFRLevel,
		Status:       status,
		TotalCount:   totalCount,
		Books:        books,
		Examples:     examples,
	}, nil
}
