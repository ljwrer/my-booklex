package nlp

import (
	"encoding/json"
	"fmt"
)

const (
	CodeUnsupportedFormat      = "UNSUPPORTED_FORMAT"
	CodeFileReadError          = "FILE_READ_ERROR"
	CodeTextExtractionError    = "TEXT_EXTRACTION_ERROR"
	CodeNLPProcessingError     = "NLP_PROCESSING_ERROR"
	CodeInvalidRequest         = "INVALID_REQUEST"
	CodeNoWordFound            = "NO_WORD_FOUND"
	CodeInternalError          = "INTERNAL_ERROR"
	requestTypeAnalyzeBook     = "analyze_book"
	requestTypeLookupWord      = "lookup_word"
	requestTypeLookupSelection = "lookup_selection"
)

// AnalyzeRequest is sent to the Python process as one JSON line.
type AnalyzeRequest struct {
	ID       string `json:"id"`
	Type     string `json:"type"`
	FilePath string `json:"file_path"`
}

// LookupRequest asks the Python process for a dictionary entry.
type LookupRequest struct {
	ID    string `json:"id"`
	Type  string `json:"type"`
	Lemma string `json:"lemma"`
}

// LookupSelectionRequest asks the Python process to lemmatize selected text
// and return the dictionary entry for the resulting lemma.
type LookupSelectionRequest struct {
	ID   string `json:"id"`
	Type string `json:"type"`
	Text string `json:"text"`
}

// responseEnvelope is the common shape of every Python response line.
type responseEnvelope struct {
	ID      string          `json:"id"`
	Success bool            `json:"success"`
	Data    json.RawMessage `json:"data,omitempty"`
	Error   *ProtocolError  `json:"error,omitempty"`
}

// AnalyzeData is the result payload of a successful analysis.
type AnalyzeData struct {
	WordCount        int        `json:"word_count"`
	UniqueLemmaCount int        `json:"unique_lemma_count"`
	Words            []WordStat `json:"words"`
}

// WordExample is an example sentence returned by Python.
type WordExample struct {
	Sentence string `json:"sentence"`
	Match    string `json:"match"`
}

// WordStat is an aggregated lemma entry returned by Python.
type WordStat struct {
	Lemma     string        `json:"lemma"`
	CEFRLevel *string       `json:"cefr_level"`
	Count     int           `json:"count"`
	Examples  []WordExample `json:"examples"`
}

// LookupData is the result payload of a successful word lookup.
type LookupData struct {
	Lemma       string `json:"lemma"`
	Phonetic    string `json:"phonetic"`
	Translation string `json:"translation"`
	Definition  string `json:"definition"`
}

// SelectionLookupData is the result payload of a successful selection lookup.
type SelectionLookupData struct {
	Lemma       string  `json:"lemma"`
	Phonetic    string  `json:"phonetic"`
	Translation string  `json:"translation"`
	Definition  string  `json:"definition"`
	CEFRLevel   *string `json:"cefr_level"`
}

// ProtocolError is an error returned by the Python process.
type ProtocolError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (e *ProtocolError) Error() string {
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}
