package nlp

import "fmt"

const (
	CodeUnsupportedFormat   = "UNSUPPORTED_FORMAT"
	CodeFileReadError       = "FILE_READ_ERROR"
	CodeTextExtractionError = "TEXT_EXTRACTION_ERROR"
	CodeNLPProcessingError  = "NLP_PROCESSING_ERROR"
	CodeInvalidRequest      = "INVALID_REQUEST"
	CodeInternalError       = "INTERNAL_ERROR"
	requestTypeAnalyzeBook  = "analyze_book"
)

// AnalyzeRequest is sent to the Python process as one JSON line.
type AnalyzeRequest struct {
	ID       string `json:"id"`
	Type     string `json:"type"`
	FilePath string `json:"file_path"`
}

// AnalyzeResponse is received from the Python process as one JSON line.
type AnalyzeResponse struct {
	ID      string         `json:"id"`
	Success bool           `json:"success"`
	Data    *AnalyzeData   `json:"data,omitempty"`
	Error   *ProtocolError `json:"error,omitempty"`
}

// AnalyzeData is the result payload of a successful analysis.
type AnalyzeData struct {
	WordCount        int        `json:"word_count"`
	UniqueLemmaCount int        `json:"unique_lemma_count"`
	Words            []WordStat `json:"words"`
}

// WordStat is an aggregated lemma entry returned by Python.
type WordStat struct {
	Lemma     string  `json:"lemma"`
	CEFRLevel *string `json:"cefr_level"`
	Count     int     `json:"count"`
}

// ProtocolError is an error returned by the Python process.
type ProtocolError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (e *ProtocolError) Error() string {
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}
