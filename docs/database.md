# My BookLex — Database (MVP)

## 1. Overview

SQLite database `my-booklex.db`, stored in the per-user application data directory (not the working directory).

Managed exclusively by the Go backend through `database/sql` using the pure Go driver `modernc.org/sqlite`. Do not use `mattn/go-sqlite3`. Python never accesses the database.

## 2. Tables

- `books`
- `book_lemma_stats`
- `known_words`

No separate global `lemmas` table.

## 3. Schema

```sql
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

CREATE TABLE IF NOT EXISTS known_words (
    language TEXT NOT NULL DEFAULT 'en',
    lemma TEXT NOT NULL,
    created_at TEXT NOT NULL,

    PRIMARY KEY (language, lemma)
);

CREATE INDEX IF NOT EXISTS idx_book_lemma_stats_count
    ON book_lemma_stats(book_id, count);
```

Notes:

- `books.title` has no UNIQUE constraint. Duplicate-title handling is done in Go: compare trimmed titles case-insensitively; on user confirmation, an overwrite transaction deletes the existing book (cascade removes its stats) and inserts the new book.
- `lemma` always stores the normalized form: trimmed, Unicode lowercase, non-empty.
- `created_at` is a UTC RFC 3339 timestamp.
- The `known_words.language` column is kept with default `en`; the app currently supports English only.

## 4. SQLite Connection Setup

- Enable foreign keys on every pooled connection via connection parameters (for example `_pragma=foreign_keys(1)`).
- Use WAL journal mode and a busy timeout.

## 5. Known Word Status

Known status is global and computed at query time; never store `is_known` in `book_lemma_stats`.

```sql
SELECT
    s.lemma,
    s.cefr_level,
    s.count,
    CASE WHEN k.lemma IS NOT NULL THEN 1 ELSE 0 END AS is_known
FROM book_lemma_stats AS s
LEFT JOIN known_words AS k
    ON k.lemma = s.lemma
    AND k.language = 'en'
WHERE s.book_id = ?;
```

- Marking inserts a normalized lemma (idempotent).
- Unmarking deletes the normalized lemma (idempotent).
- `ListKnownWords` returns all known English lemmas ordered by `lemma ASC` (no pagination in MVP).

## 6. Deletion and Overwrite

- Deleting a book deletes its `books` row; stats are removed by `ON DELETE CASCADE`. `known_words` is untouched.
- Overwriting a book with the same title (after user confirmation) runs in one transaction: delete the existing matching book row(s), insert the new book and its stats. The book may receive a new `id`.

## 7. Query Rules

- Use parameterized SQL everywhere.
- Save a book and all of its stats in one transaction.
- Vocabulary filters:
  - CEFR levels: one or more of A1–C2 (empty = no restriction).
  - Minimum count: `count >= minCount` when provided.
  - Known status: `all` (default), `known`, `unknown`. `unknown` means not marked as known; it does not exclude `cefr_level IS NULL`.
- Pagination: `page` (default 1), `pageSize` (default 50). `total` counts all matching rows before pagination.
- Default ordering: `count DESC, lemma ASC`.
