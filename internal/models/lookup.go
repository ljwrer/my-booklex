package models

// LookupBook is a book in which a looked-up lemma appears.
type LookupBook struct {
	BookID int64  `json:"bookId"`
	Title  string `json:"title"`
	Count  int    `json:"count"`
}

// LookupExample is an example sentence from an imported book for a looked-up lemma.
type LookupExample struct {
	BookTitle string `json:"bookTitle"`
	Sentence  string `json:"sentence"`
	Match     string `json:"match"`
}

// LookupResult is the complete result of a selection lookup: dictionary entry,
// global known status, and context from imported books.
type LookupResult struct {
	SelectedText string          `json:"selectedText"`
	Lemma        string          `json:"lemma"`
	Phonetic     string          `json:"phonetic"`
	Translation  string          `json:"translation"`
	Definition   string          `json:"definition"`
	CEFRLevel    *string         `json:"cefrLevel"`
	Status       string          `json:"status"`
	TotalCount   int             `json:"totalCount"`
	Books        []LookupBook    `json:"books"`
	Examples     []LookupExample `json:"examples"`
}

// LookupState is pushed to the floating lookup window. Kind is one of
// "loading", "result", "error", or "permission".
type LookupState struct {
	Kind         string        `json:"kind"`
	SelectedText string        `json:"selectedText"`
	Result       *LookupResult `json:"result"`
	ErrorCode    string        `json:"errorCode"`
	Message      string        `json:"message"`
}

// LookupSettings describes the selection lookup feature for the settings page.
type LookupSettings struct {
	Supported            bool   `json:"supported"`
	Shortcut             string `json:"shortcut"`
	ShortcutLabel        string `json:"shortcutLabel"`
	ShortcutRegistered   bool   `json:"shortcutRegistered"`
	ShortcutError        string `json:"shortcutError"`
	AccessibilityTrusted bool   `json:"accessibilityTrusted"`
}
