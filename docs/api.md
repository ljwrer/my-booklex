# My BookLex — API Contracts (MVP)

## 1. Overview

- Frontend ↔ Go: Wails v3 bindings.
- Go ↔ Python: local subprocess, JSON Lines over stdin/stdout.

No REST API. Go is the only component that accesses SQLite.

## 2. Wails Bindings

### 2.1 Book Management

#### SelectAndAnalyzeBook()

Opens a native file picker, analyzes the selected EPUB/TXT file, and saves it.

Returns:

```ts
interface AnalyzeBookResult {
  cancelled: boolean;
  book: Book | null;
}
```

Behavior:

- User cancels file picker: `{ cancelled: true, book: null }`. Not an error.
- Unsupported format: `UNSUPPORTED_FORMAT` error.
- Title is the filename without extension.
- If a book with the same title exists (trimmed, case-insensitive comparison), Go prompts the user for confirmation:
  - User cancels: `{ cancelled: true, book: null }`, nothing changes.
  - User confirms: overwrite the existing book in a transaction (delete old book + stats, insert new book + stats). Known words are not affected.
- On success: `{ cancelled: false, book }`.
- Analysis failure returns an error; no partial book is saved. Temporary files are always cleaned up.

#### ListBooks()

Returns all imported books.

```ts
interface Book {
  id: number;
  title: string;
  wordCount: number;
  uniqueLemmaCount: number;
  createdAt: string;
}
```

#### GetBook(bookID)

Returns `Book` or a `NOT_FOUND` error.

#### DeleteBook(bookID)

Deletes a book and its statistics. Global known words remain unchanged.

### 2.2 Vocabulary

#### ListBookWords(bookID, filters)

```ts
interface WordFilters {
  cefrLevels?: string[];
  minCount?: number;
  knownStatus?: "all" | "known" | "unknown" | "unmarked";
  page?: number;
  pageSize?: number;
}

interface BookWord {
  lemma: string;
  cefrLevel: string | null;
  count: number;
  status: "known" | "unknown" | "unmarked";
}

interface PaginatedWords {
  items: BookWord[];
  total: number;
  page: number;
  pageSize: number;
}
```

Rules:

- `cefrLevels` empty/omitted = no restriction.
- `minCount` omitted = no restriction.
- `knownStatus` defaults to `"all"`. `known` means marked 认识, `unknown` means marked 不认识, and `unmarked` means not marked. `unmarked`/`unknown` do not exclude words with `cefrLevel = null`.
- `page` defaults to 1; `pageSize` defaults to 50.
- Default sort: `count DESC, lemma ASC`.
- Invalid inputs return `INVALID_INPUT`.

#### SetWordStatus(lemma, status)

Sets the global status of an English lemma. `status` is `"known"`, `"unknown"`, or `"unmarked"`.

- Normalize lemma in Go: trim + Unicode lowercase. Empty after normalization → `INVALID_LEMMA`.
- Invalid status → `INVALID_INPUT`.
- `"unmarked"` clears the marked state (deletes the `word_status` row).
- Idempotent. Allowed for lemmas not present in any imported book.

#### SetWordsStatus(lemmas, status)

Applies `SetWordStatus` to multiple lemmas in one transaction. Same validation and idempotency.

#### MarkWordKnown(lemma) / UnmarkWordKnown(lemma)

Convenience wrappers: mark as `"known"` and clear to `"unmarked"` respectively. Idempotent.

#### ListKnownWords()

Returns all globally known English lemmas, ordered by `lemma ASC`. No pagination in MVP.

### 2.3 Error Codes

- `INVALID_INPUT`
- `INVALID_LEMMA`
- `UNSUPPORTED_FORMAT`
- `FILE_READ_ERROR`
- `TEXT_EXTRACTION_ERROR`
- `NLP_PROCESSING_ERROR`
- `NOT_FOUND`
- `DATABASE_ERROR`
- `INTERNAL_ERROR`

User cancellation is not an error.

## 3. Go ↔ Python: JSON Lines Protocol

Persistent Python subprocess. One JSON object per line.

### 3.1 Request

```json
{
  "id": "request-001",
  "type": "analyze_book",
  "file_path": "/tmp/book.epub"
}
```

### 3.2 Success Response

```json
{
  "id": "request-001",
  "success": true,
  "data": {
    "word_count": 12500,
    "unique_lemma_count": 1800,
    "words": [
      { "lemma": "example", "cefr_level": "B1", "count": 25 },
      { "lemma": "unlistedword", "cefr_level": null, "count": 3 }
    ]
  }
}
```

- `words` contains aggregated lemma statistics only; no text, original word forms, or tokens.
- Lemmas are normalized (trimmed, Unicode lowercase, non-empty).
- `unique_lemma_count` = `words.length`; `word_count` = sum of all `count`.
- `cefr_level` is A1–C2 or `null`.

### 3.3 Error Response

```json
{
  "id": "request-001",
  "success": false,
  "error": {
    "code": "UNSUPPORTED_FORMAT",
    "message": "The selected file format is not supported."
  }
}
```

Python error codes: `UNSUPPORTED_FORMAT`, `FILE_READ_ERROR`, `TEXT_EXTRACTION_ERROR`, `NLP_PROCESSING_ERROR`, `INVALID_REQUEST`, `INTERNAL_ERROR`.

### 3.4 Communication Rules

- One JSON object per line; every response includes the request ID.
- Python logs only to stderr; stdout is protocol only.
- Go validates response IDs and structure, and handles process errors.
- Responses may be large; Go must not assume a 64 KB line limit.
- Python exits cleanly on stdin EOF; Go shuts down the process on app exit.

## 4. Responsibilities

**Frontend:** UI, filters, calls Go bindings. No direct SQLite or Python access.

**Go:** Wails bindings, input validation, file picker, temp file cleanup, duplicate-title prompt/overwrite, Python process management, all SQLite access and transactions, error mapping.

**Python:** EPUB/TXT text extraction, spaCy tokenization/lemmatization, lemma normalization, filtering, CEFR lookup by normalized lemma (`null` if missing), aggregation. No SQLite, no HTTP server.
