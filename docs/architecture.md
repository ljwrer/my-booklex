# My BookLex — Architecture (MVP)

## 1. Overview

My BookLex is a local-first desktop application for analyzing the English vocabulary of books.

Users import EPUB or TXT files, view lemma frequency statistics with CEFR levels, and globally mark words as known.

Personal, local use only. No accounts, cloud services, or remote backend.

## 2. Technology Stack

| Layer | Technology |
|---|---|
| Desktop framework | Wails v3 |
| Frontend | React, TypeScript, Vite |
| Backend | Go |
| Database | SQLite via `modernc.org/sqlite` (`database/sql`) |
| NLP | Python, spaCy (`en_core_web_sm`), cefrpy |

## 3. Components

1. **Frontend** — UI, book library, vocabulary list, filters, known-word controls. Calls Go through Wails bindings.
2. **Go backend** — Application logic, SQLite access, file selection, temporary file cleanup, Python process management.
3. **Python NLP process** — Text extraction, tokenization, lemmatization, CEFR lookup, frequency aggregation. Returns aggregated lemma statistics only.

Go communicates with Python through a local subprocess using JSON Lines over stdin/stdout. Python never accesses SQLite. No HTTP server or REST API.

## 4. Import Flow

1. Frontend calls `SelectAndAnalyzeBook()`.
2. Go opens a native file picker. If cancelled, return `{ cancelled: true, book: null }`.
3. Go validates the format (EPUB or TXT).
4. Go creates a temporary copy if necessary.
5. Go sends an `analyze_book` request to the Python process.
6. Python extracts the text and returns `word_count`, `unique_lemma_count`, and aggregated `words` (`lemma`, `cefr_level`, `count`).
7. Temporary files are deleted after analysis, whether it succeeds or fails.
8. Go sets the book title to the filename without its extension.
9. If a book with the same title already exists (compare trimmed titles case-insensitively), Go shows a native confirmation prompt: "A book with this title already exists. Do you want to overwrite it?"
   - User cancels: return `{ cancelled: true, book: null }`, keep the existing book unchanged.
   - User confirms: in one transaction, delete the existing book (its lemma stats are removed via `ON DELETE CASCADE`) and insert the new book with its statistics. Word statuses are not affected. Statistics are replaced, not merged.
10. Go returns `{ cancelled: false, book }`.

## 5. NLP Rules

- Do not filter stop words (keep `the`, `is`, `of`, etc.).
- Proper nouns, words with accented characters, hyphenated words, and contractions are processed according to spaCy's tokenization and lemmatization.
- Exclude punctuation, pure numbers, pure symbols, and empty lemmas.
- Run spaCy on the original text, then normalize each lemma: trim, Unicode lowercase.
- Aggregate counts by normalized lemma. Store no original word forms or token-level records.
- CEFR lookup uses only the normalized lowercase lemma; if not found, store `NULL`. Do not guess.
- `word_count` equals the sum of all lemma counts; `unique_lemma_count` equals the number of distinct lemmas.

## 6. Python Process

- Long-running local subprocess, started and shut down by Go.
- One JSON request per line on stdin; one JSON response per line on stdout.
- Stdout carries protocol messages only; diagnostic logs go to stderr.
- Go validates responses (matching request ID, structure) and handles process errors; Python does not touch SQLite or the network.
- Python exits cleanly on stdin EOF.

## 7. File Parsing and Safety

- EPUB: extract in memory; avoid unbounded decompression to disk; apply basic size limits and disable external XML entities. On parsing failure, return an error and do not write anything to the database.
- TXT: read plain text.
- Book title: filename without extension, for both EPUB and TXT. No author metadata is stored.
- Original files and extracted text are never stored permanently. Temporary files are always cleaned up.

## 8. Data Rules

Store only:

- Book metadata (title, word count, unique lemma count, created time).
- Aggregated lemma statistics per book.
- Globally known English lemmas.

Do not store original files, extracted text, individual tokens, original word forms, or intermediate NLP results.

Word status is global with three states: `known` (认识), `unknown` (不认识), and `unmarked` (未标记, the default). Changing a word's status affects all books. Deleting a book never modifies `word_status`. Marking is allowed for lemmas that never appeared in any book.

CEFR lookup failures are stored as `NULL`.

## 9. Scope

- Local-first, single-user.
- Keep it simple; no unnecessary abstractions or dependencies.
- No accounts, sync, flashcards, learning plans, or multi-user features.
