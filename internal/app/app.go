package app

import (
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"

	"github.com/ljwrer/my-booklex/internal/models"
	"github.com/ljwrer/my-booklex/internal/services"
	"github.com/ljwrer/my-booklex/internal/tts"
	"github.com/wailsapp/wails/v3/pkg/application"
)

// AnalyzeBookResult is returned by SelectAndAnalyzeBook.
type AnalyzeBookResult struct {
	Cancelled bool         `json:"cancelled"`
	Book      *models.Book `json:"book"`
}

// AppService exposes book management operations to the frontend.
type AppService struct {
	books    *services.BookService
	analyzer *services.AnalyzerService
	known    *services.KnownWordService
	speech   *tts.Synthesizer
	mu       sync.Mutex
}

func NewAppService(books *services.BookService, analyzer *services.AnalyzerService, known *services.KnownWordService, speech *tts.Synthesizer) *AppService {
	return &AppService{books: books, analyzer: analyzer, known: known, speech: speech}
}

// SelectAndAnalyzeBook opens a file picker, asks for overwrite confirmation
// when a book with the same title exists, analyzes the file, and saves it.
func (s *AppService) SelectAndAnalyzeBook() (*AnalyzeBookResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	wailsApp := application.Get()
	if wailsApp == nil {
		return nil, errors.New("application is not initialized")
	}

	path, err := wailsApp.Dialog.OpenFile().
		SetTitle("Select a book").
		AddFilter("Books (*.epub, *.txt)", "*.epub;*.txt").
		PromptForSingleSelection()
	if err != nil {
		return nil, fmt.Errorf("open file dialog: %w", err)
	}
	if path == "" {
		return &AnalyzeBookResult{Cancelled: true}, nil
	}

	title := services.TitleFromPath(path)
	exists, err := s.books.HasTitle(title)
	if err != nil {
		return nil, fmt.Errorf("check existing book: %w", err)
	}

	overwrite := false
	if exists {
		if !confirmOverwrite(title) {
			return &AnalyzeBookResult{Cancelled: true}, nil
		}
		overwrite = true
	}

	book, err := s.analyzer.AnalyzeFile(path, overwrite)
	if err != nil {
		return nil, formatServiceError(err)
	}

	return &AnalyzeBookResult{Cancelled: false, Book: book}, nil
}

func (s *AppService) ListBooks() ([]models.Book, error) {
	books, err := s.books.ListBooks()
	if err != nil {
		return nil, formatServiceError(err)
	}
	return books, nil
}

func (s *AppService) GetBook(bookID int64) (*models.Book, error) {
	book, err := s.books.GetBook(bookID)
	if err != nil {
		return nil, formatServiceError(err)
	}
	return book, nil
}

func (s *AppService) DeleteBook(bookID int64) error {
	if err := s.books.DeleteBook(bookID); err != nil {
		return formatServiceError(err)
	}
	return nil
}

func (s *AppService) ListBookWords(bookID int64, filters models.WordFilters) (*models.PaginatedWords, error) {
	words, err := s.books.ListBookWords(bookID, filters)
	if err != nil {
		return nil, formatServiceError(err)
	}
	return words, nil
}

// GetWordDetails returns the offline dictionary entry and original-book
// example sentences for a lemma in the given book.
func (s *AppService) GetWordDetails(bookID int64, lemma string) (*models.WordDetails, error) {
	details, err := s.analyzer.GetWordDetails(bookID, lemma)
	if err != nil {
		return nil, formatServiceError(err)
	}
	return details, nil
}

// SynthesizeSpeech synthesizes text (a word or an example sentence) with the
// offline Kokoro voice and returns base64-encoded WAV audio.
func (s *AppService) SynthesizeSpeech(text string) (string, error) {
	if s.speech == nil {
		return "", errors.New("TTS_UNAVAILABLE: speech synthesizer is not configured")
	}
	wav, err := s.speech.SynthesizeWAV(text)
	if err != nil {
		switch {
		case errors.Is(err, tts.ErrUnavailable):
			return "", fmt.Errorf("TTS_UNAVAILABLE: %v", err)
		case errors.Is(err, tts.ErrInvalidInput):
			return "", fmt.Errorf("INVALID_INPUT: %v", err)
		default:
			return "", fmt.Errorf("TTS_ERROR: %v", err)
		}
	}
	return base64.StdEncoding.EncodeToString(wav), nil
}

func (s *AppService) SetWordStatus(lemma, status string) error {
	if err := s.known.SetWordStatus(lemma, status); err != nil {
		return formatServiceError(err)
	}
	return nil
}

func (s *AppService) SetWordsStatus(lemmas []string, status string) error {
	if err := s.known.SetWordsStatus(lemmas, status); err != nil {
		return formatServiceError(err)
	}
	return nil
}

func (s *AppService) MarkWordKnown(lemma string) error {
	if err := s.known.MarkWordKnown(lemma); err != nil {
		return formatServiceError(err)
	}
	return nil
}

func (s *AppService) UnmarkWordKnown(lemma string) error {
	if err := s.known.UnmarkWordKnown(lemma); err != nil {
		return formatServiceError(err)
	}
	return nil
}

func (s *AppService) MarkWordsKnown(lemmas []string) error {
	if err := s.known.MarkWordsKnown(lemmas); err != nil {
		return formatServiceError(err)
	}
	return nil
}

func (s *AppService) UnmarkWordsKnown(lemmas []string) error {
	if err := s.known.UnmarkWordsKnown(lemmas); err != nil {
		return formatServiceError(err)
	}
	return nil
}

// ExportBookWords exports all words matching the current filters to a CSV file.
// Returns the chosen file path, or an empty string if the user cancelled.
func (s *AppService) ExportBookWords(bookID int64, filters models.WordFilters) (string, error) {
	return s.saveExport(bookID, filters, "-words.csv", "CSV files (*.csv)", "*.csv")
}

// ExportBookWordsTXT exports all words matching the current filters to a
// compact comma-separated TXT file.
// Returns the chosen file path, or an empty string if the user cancelled.
func (s *AppService) ExportBookWordsTXT(bookID int64, filters models.WordFilters) (string, error) {
	return s.saveExport(bookID, filters, "-words.txt", "Text files (*.txt)", "*.txt")
}

func (s *AppService) saveExport(bookID int64, filters models.WordFilters, suffix, filterLabel, pattern string) (string, error) {
	book, err := s.books.GetBook(bookID)
	if err != nil {
		return "", formatServiceError(err)
	}

	wailsApp := application.Get()
	if wailsApp == nil {
		return "", errors.New("application is not initialized")
	}

	filename := exportFilename(book.Title, suffix)
	path, err := wailsApp.Dialog.SaveFile().
		SetFilename(filename).
		AddFilter(filterLabel, pattern).
		PromptForSingleSelection()
	if err != nil {
		return "", fmt.Errorf("open save dialog: %w", err)
	}
	if path == "" {
		return "", nil
	}
	ext := suffix[strings.LastIndex(suffix, "."):]
	if !strings.HasSuffix(strings.ToLower(path), strings.ToLower(ext)) {
		path += ext
	}

	var data []byte
	if strings.HasSuffix(suffix, ".csv") {
		data, err = s.books.ExportBookWordsCSV(bookID, filters)
	} else {
		data, err = s.books.ExportBookWordsTXT(bookID, filters)
	}
	if err != nil {
		return "", formatServiceError(err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return "", fmt.Errorf("write export file: %w", err)
	}
	return path, nil
}

func exportFilename(title, suffix string) string {
	cleaned := strings.Map(func(r rune) rune {
		switch r {
		case '/', '\\', ':', '*', '?', '"', '<', '>', '|':
			return '-'
		}
		return r
	}, strings.TrimSpace(title))
	cleaned = strings.Trim(cleaned, ". ")
	if cleaned == "" {
		cleaned = "book"
	}
	return cleaned + suffix
}

func (s *AppService) ListKnownWords() ([]string, error) {
	lemmas, err := s.known.ListKnownWords()
	if err != nil {
		return nil, formatServiceError(err)
	}
	return lemmas, nil
}

func confirmOverwrite(title string) bool {
	chosen := make(chan bool, 1)

	dialog := application.Get().Dialog.Question().
		SetTitle("Book already exists").
		SetMessage(fmt.Sprintf("A book with this title already exists. Do you want to overwrite it?\n\n%s", title))

	cancelBtn := dialog.AddButton("Cancel")
	cancelBtn.OnClick(func() { chosen <- false })
	overwriteBtn := dialog.AddButton("Overwrite")
	overwriteBtn.OnClick(func() { chosen <- true })

	dialog.SetDefaultButton(overwriteBtn).SetCancelButton(cancelBtn)
	dialog.Show()

	return <-chosen
}

func formatServiceError(err error) error {
	var analysisErr *services.AnalysisError
	switch {
	case errors.As(err, &analysisErr):
		return fmt.Errorf("%s", analysisErr.Error())
	case errors.Is(err, services.ErrDuplicateTitle):
		return errors.New("DUPLICATE_TITLE: " + err.Error())
	case errors.Is(err, services.ErrBookNotFound):
		return errors.New("NOT_FOUND: " + err.Error())
	case errors.Is(err, services.ErrInvalidLemma):
		return errors.New("INVALID_LEMMA: " + err.Error())
	case errors.Is(err, services.ErrInvalidInput), errors.Is(err, services.ErrInvalidAnalysis):
		return errors.New("INVALID_INPUT: " + err.Error())
	default:
		return err
	}
}
