# My BookLex — Database (MVP)

## 1. Overview

SQLite database `my-booklex.db`, stored in the per-user application data directory (not the working directory).

Managed exclusively by the Go backend through `database/sql` using the pure Go driver `modernc.org/sqlite`. Do not use `mattn/go-sqlite3`. Python never accesses the database.

## 2. Tables

- `books`
- `book_lemma_stats`
- `book_lemma_examples`
- `word_status`
- `app_settings`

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

CREATE TABLE IF NOT EXISTS word_status (
    language TEXT NOT NULL DEFAULT 'en',
    lemma TEXT NOT NULL,
    status TEXT NOT NULL CHECK (status IN ('known', 'unknown')),
    updated_at TEXT NOT NULL,

    PRIMARY KEY (language, lemma)
);

CREATE INDEX IF NOT EXISTS idx_book_lemma_stats_count
    ON book_lemma_stats(book_id, count);

CREATE TABLE IF NOT EXISTS app_settings (
    key TEXT PRIMARY KEY,
    value TEXT NOT NULL
);
```

Notes:

- `books.title` has no UNIQUE constraint. Duplicate-title handling is done in Go: compare trimmed titles case-insensitively; on user confirmation, an overwrite transaction deletes the existing book (cascade removes its stats) and inserts the new book.
- `lemma` always stores the normalized form: trimmed, Unicode lowercase, non-empty.
- `created_at` is a UTC RFC 3339 timestamp.
- `book_lemma_examples` stores at most 3 rows per `(book_id, lemma)` (positions 0..2), each with the sentence text (<= 400 characters) and the original token `match` for highlighting. Rows are removed with the book via `ON DELETE CASCADE`; overwriting a book replaces its examples. Books imported before this table existed have no rows until re-imported.
- The `word_status.language` column is kept with default `en`; the app currently supports English only.
- `word_status.status` is `known` (认识) or `unknown` (不认识). A lemma with no row is `unmarked` (未标记), which is the default state.
- On startup, legacy `known_words` rows (if present) are migrated into `word_status` with status `known` and the old table is dropped.
- `app_settings` stores simple key/value preferences. Currently it holds `lookup_shortcut` (canonical accelerator such as `Option+A`; absent means the default `Option+A`) for the macOS selection-lookup shortcut. It never stores selected text.

## 4. SQLite Connection Setup

- Enable foreign keys on every pooled connection via connection parameters (for example `_pragma=foreign_keys(1)`).
- Use WAL journal mode and a busy timeout.

## 5. Word Status

Word status is global and computed at query time; never store status columns in `book_lemma_stats`.

- `known`: the row exists in `word_status` with status `known`.
- `unknown`: the row exists in `word_status` with status `unknown`.
- `unmarked`: no row exists in `word_status` for `(language, lemma)`.

```sql
SELECT
    s.lemma,
    s.cefr_level,
    s.count,
    COALESCE(ws.status, 'unmarked') AS status
FROM book_lemma_stats AS s
LEFT JOIN word_status AS ws
    ON ws.lemma = s.lemma
    AND ws.language = 'en'
WHERE s.book_id = ?;
```

- `SetWordStatus(lemma, status)` upserts `known`/`unknown` or deletes the row for `unmarked`.
- `SetWordsStatus(lemmas, status)` applies the same in one transaction.
- `ListKnownWords` returns lemmas with status `known` ordered by `lemma ASC` (no pagination in MVP).

## 6. Deletion and Overwrite

- Deleting a book deletes its `books` row; stats are removed by `ON DELETE CASCADE`. `word_status` is untouched.
- Overwriting a book with the same title (after user confirmation) runs in one transaction: delete the existing matching book row(s), insert the new book and its stats. The book may receive a new `id`.

## 7. Query Rules

- Use parameterized SQL everywhere.
- Save a book and all of its stats in one transaction.
- Vocabulary filters:
  - CEFR levels: one or more of A1–C2 (empty = no restriction).
  - Minimum count: `count >= minCount` when provided.
  - Word status: `all` (default), `known`, `unknown`, `unmarked`. `unknown` is the explicitly marked 不认识 state; `unmarked` has no row. Neither excludes `cefr_level IS NULL`.
  - Search query: optional case-insensitive substring match on `lemma` via `LIKE ? ESCAPE '\'` with wildcards escaped so user input matches literally (empty/whitespace = no restriction).
- Pagination: `page` (default 1), `pageSize` (default 50). `total` counts all matching rows before pagination.
- Default ordering: `count DESC, lemma ASC`.
