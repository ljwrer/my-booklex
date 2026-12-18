package models

// Book represents an imported book with summary statistics.
type Book struct {
	ID               int64  `json:"id"`
	Title            string `json:"title"`
	WordCount        int    `json:"wordCount"`
	UniqueLemmaCount int    `json:"uniqueLemmaCount"`
	CreatedAt        string `json:"createdAt"`
}

// LemmaExample is a sentence from the original book showing a lemma in use.
// Match is the original token form that lemmatized to the lemma.
type LemmaExample struct {
	Sentence string `json:"sentence"`
	Match    string `json:"match"`
}

// LemmaStat is an aggregated vocabulary entry for a book.
type LemmaStat struct {
	Lemma     string         `json:"lemma"`
	CEFRLevel *string        `json:"cefrLevel"`
	Count     int            `json:"count"`
	Examples  []LemmaExample `json:"examples"`
}

// CreateBookInput is the input for creating a book with its lemma statistics.
type CreateBookInput struct {
	Title     string      `json:"title"`
	Words     []LemmaStat `json:"words"`
	Overwrite bool        `json:"overwrite"`
}
