CREATE TABLE IF NOT EXISTS books (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    title TEXT NOT NULL,
    word_count INTEGER NOT NULL DEFAULT 0,
    unique_lemma_count INTEGER NOT NULL DEFAULT 0,
    created_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS book_lemma_stats (
    book_id INTEGER NOT NULL,
    lemma TEXT NOT NULL,
    cefr_level TEXT,
    count INTEGER NOT NULL CHECK (count > 0),

    PRIMARY KEY (book_id, lemma),

    FOREIGN KEY (book_id)
        REFERENCES books(id)
        ON DELETE CASCADE,

    CHECK (
        cefr_level IS NULL OR
        cefr_level IN ('A1', 'A2', 'B1', 'B2', 'C1', 'C2')
    )
);

CREATE TABLE IF NOT EXISTS word_status (
    language TEXT NOT NULL DEFAULT 'en',
    lemma TEXT NOT NULL,
    status TEXT NOT NULL CHECK (status IN ('known', 'unknown')),
    updated_at TEXT NOT NULL,

    PRIMARY KEY (language, lemma)
);

CREATE TABLE IF NOT EXISTS book_lemma_examples (
    book_id INTEGER NOT NULL,
    lemma TEXT NOT NULL,
    position INTEGER NOT NULL CHECK (position >= 0),
    sentence TEXT NOT NULL,
    match TEXT NOT NULL,

    PRIMARY KEY (book_id, lemma, position),

    FOREIGN KEY (book_id)
        REFERENCES books(id)
        ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_book_lemma_stats_count
    ON book_lemma_stats(book_id, count);

CREATE TABLE IF NOT EXISTS app_settings (
    key TEXT PRIMARY KEY,
    value TEXT NOT NULL
);
