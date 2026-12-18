package models

// WordFilters controls vocabulary querying for a book.
// Zero values mean "not set" for MinCount, Query, Page, and PageSize.
// KnownStatus accepts "all", "known", "unknown", or "unmarked".
// Query is an optional case-insensitive substring match on the lemma.
type WordFilters struct {
	CEFRLevels  []string `json:"cefrLevels"`
	MinCount    int      `json:"minCount"`
	KnownStatus string   `json:"knownStatus"`
	Query       string   `json:"query"`
	Page        int      `json:"page"`
	PageSize    int      `json:"pageSize"`
}

// BookWord is a vocabulary entry shown for a book.
// Status is "known", "unknown", or "unmarked".
type BookWord struct {
	Lemma     string  `json:"lemma"`
	CEFRLevel *string `json:"cefrLevel"`
	Count     int     `json:"count"`
	Status    string  `json:"status"`
}

// WordDetails is the dictionary entry and original-book examples for a word.
type WordDetails struct {
	Lemma       string         `json:"lemma"`
	Phonetic    string         `json:"phonetic"`
	Translation string         `json:"translation"`
	Definition  string         `json:"definition"`
	Examples    []LemmaExample `json:"examples"`
}

// PaginatedWords is a page of vocabulary entries.
type PaginatedWords struct {
	Items    []BookWord `json:"items"`
	Total    int        `json:"total"`
	Page     int        `json:"page"`
	PageSize int        `json:"pageSize"`
}
