package models

// Book represents an imported book with summary statistics.
type Book struct {
	ID               int64  `json:"id"`
	Title            string `json:"title"`
	WordCount        int    `json:"wordCount"`
	UniqueLemmaCount int    `json:"uniqueLemmaCount"`
	CreatedAt        string `json:"createdAt"`
}

// LemmaStat is an aggregated vocabulary entry for a book.
type LemmaStat struct {
	Lemma     string  `json:"lemma"`
	CEFRLevel *string `json:"cefrLevel"`
	Count     int     `json:"count"`
}

// CreateBookInput is the input for creating a book with its lemma statistics.
type CreateBookInput struct {
	Title     string      `json:"title"`
	Words     []LemmaStat `json:"words"`
	Overwrite bool        `json:"overwrite"`
}
