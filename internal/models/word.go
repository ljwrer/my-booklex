package models

// WordFilters controls vocabulary querying for a book.
// Zero values mean "not set" for MinCount, Page, and PageSize.
type WordFilters struct {
	CEFRLevels  []string `json:"cefrLevels"`
	MinCount    int      `json:"minCount"`
	KnownStatus string   `json:"knownStatus"`
	Page        int      `json:"page"`
	PageSize    int      `json:"pageSize"`
}

// BookWord is a vocabulary entry shown for a book.
type BookWord struct {
	Lemma     string  `json:"lemma"`
	CEFRLevel *string `json:"cefrLevel"`
	Count     int     `json:"count"`
	IsKnown   bool    `json:"isKnown"`
}

// PaginatedWords is a page of vocabulary entries.
type PaginatedWords struct {
	Items    []BookWord `json:"items"`
	Total    int        `json:"total"`
	Page     int        `json:"page"`
	PageSize int        `json:"pageSize"`
}
