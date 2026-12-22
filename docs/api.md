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
  query?: string;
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
- `query` is an optional case-insensitive substring match on `lemma` (wildcard characters `%`, `_`, `\` are matched literally). Empty/whitespace = no restriction. Exports use the same filters.
- `page` defaults to 1; `pageSize` defaults to 50.
- Default sort: `count DESC, lemma ASC`.
- Invalid inputs return `INVALID_INPUT`.

#### GetWordDetails(bookID, lemma)

Returns the offline dictionary entry and stored example sentences for a lemma in a book.

```ts
interface LemmaExample {
  sentence: string;
  match: string;
}

interface WordDetails {
  lemma: string;
  phonetic: string;
  translation: string;
  definition: string;
  examples: LemmaExample[];
}
```

Behavior:

- Normalize lemma in Go: trim + Unicode lowercase. Empty → `INVALID_LEMMA`.
- Unknown `bookID` → `NOT_FOUND`.
- Dictionary lookups go through the Python process (`lookup_word`); missing dictionary entries return empty `phonetic`/`translation`/`definition`.
- `examples` contain up to 3 sentences from the book (empty array for books imported without examples).
- Python/process failures → `NLP_PROCESSING_ERROR`.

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

### 2.3 Speech

#### SynthesizeSpeech(text)

Synthesizes a word or example sentence locally with the bundled Kokoro-82M INT8 model and returns **base64-encoded WAV audio** (24 kHz mono PCM).

Behavior:

- `text` is trimmed; empty text or text longer than 1000 Unicode characters → `INVALID_INPUT`.
- The TTS engine is loaded lazily on first call; requests are serialized.
- Model files missing or engine initialization failed → `TTS_UNAVAILABLE`.
- Synthesis produced no audio or failed → `TTS_ERROR`.
- Audio is returned only; nothing is written to SQLite or disk.

### 2.4 Selection Lookup (macOS)

Exposed by the `LookupController` Wails service. Selection capture and the global shortcut are macOS-only; on other platforms `GetSettings().supported` is `false`.

#### GetState()

Returns the latest `LookupState` pushed to the floating lookup window, or `null` when no lookup has run yet. The popup calls this on mount to catch up on states emitted before it subscribed.

#### Hide()

Hides the floating lookup window.

#### GetSettings()

```ts
interface LookupSettings {
  supported: boolean;
  shortcut: string;          // e.g. "Option+A"
  shortcutLabel: string;     // e.g. "⌥A"
  shortcutRegistered: boolean;
  shortcutError: string;     // OS registration error, empty when registered
  accessibilityTrusted: boolean;
}
```

#### SetShortcut(accelerator)

Validates and normalizes a shortcut accelerator (e.g. `"Option+A"`), re-registers it with macOS, and persists it in `app_settings` (`lookup_shortcut`). Allowed keys are letters, digits, and F1–F12; at least one of Cmd, Option, or Ctrl is required. If the new shortcut cannot be registered (for example it is already owned by another app), the previous shortcut stays active and `SHORTCUT_UNAVAILABLE` is returned. Invalid input returns `INVALID_INPUT`.

#### RequestAccessibilityPermission()

Shows the macOS Accessibility permission prompt (when not yet granted) and returns whether access is granted.

#### OpenAccessibilitySettings()

Opens the macOS System Settings pane for Accessibility privacy permissions.

#### Event: `lookup:state`

Emitted by Go when the global shortcut fires and when the lookup completes. Payload:

```ts
interface LookupState {
  kind: "loading" | "result" | "error" | "permission";
  selectedText: string;
  result: LookupResult | null;
  errorCode: string;
  message: string;
}

interface LookupResult {
  selectedText: string;
  lemma: string;
  phonetic: string;
  translation: string;
  definition: string;
  cefrLevel: string | null;
  status: "known" | "unknown" | "unmarked";
  totalCount: number;
  books: LookupBook[];       // { bookId, title, count }, most frequent first
  examples: LookupExample[]; // up to 3: { bookTitle, sentence, match }
}
```

Behavior:

- Lookup is triggered by the global shortcut (default `⌥A`, customizable via `SetShortcut`). The Accessibility API is tried first; if it returns nothing, Go falls back to Cmd+C and restores the previous clipboard contents.
- `kind = "loading"` is emitted immediately after reading the selected text; `kind = "result"` follows once Python and SQLite queries finish.
- `kind = "permission"`: Accessibility permission has not been granted; the popup shows instructions and permission buttons.
- `kind = "error"`: `errorCode` is one of `NO_SELECTION`, `SELECTION_ERROR`, `NO_WORD_FOUND`, `INVALID_INPUT`, `NLP_PROCESSING_ERROR`, or `INTERNAL_ERROR`.
- Pressing the shortcut while the popup is focused hides it.
- Selected text is never persisted.

### 2.5 Error Codes

- `INVALID_INPUT`
- `INVALID_LEMMA`
- `UNSUPPORTED_FORMAT`
- `FILE_READ_ERROR`
- `TEXT_EXTRACTION_ERROR`
- `NLP_PROCESSING_ERROR`
- `NO_WORD_FOUND`
- `TTS_UNAVAILABLE`
- `TTS_ERROR`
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
      {
        "lemma": "example",
        "cefr_level": "B1",
        "count": 25,
        "examples": [
          { "sentence": "This is an example sentence.", "match": "example" }
        ]
      },
      {
        "lemma": "unlistedword",
        "cefr_level": null,
        "count": 3,
        "examples": []
      }
    ]
  }
}
```

- `words` contains aggregated lemma statistics plus up to 3 example sentences per lemma from the original text (`examples`). The sentence limit is 400 characters; `match` is the original token form for highlighting. No other text or token-level records are returned.
- Lemmas are normalized (trimmed, Unicode lowercase, non-empty).
- `unique_lemma_count` = `words.length`; `word_count` = sum of all `count`.
- `cefr_level` is A1–C2 or `null`.

#### Lookup word request

```json
{
  "id": "request-002",
  "type": "lookup_word",
  "lemma": "example"
}
```

Success response data:

```json
{
  "lemma": "example",
  "phonetic": "ɪɡˈzɑːmpl",
  "translation": "n. 例子, 范例 ...",
  "definition": "n. an item of information ..."
}
```

- `lemma` is normalized by Python (trimmed, Unicode lowercase).
- Missing dictionary entries return empty strings; this is not an error per se (only invalid requests are errors).
- Data source: bundled offline dictionary in `nlp/data/dictionary` derived from ECDICT (MIT License).

#### Lookup selection request

```json
{
  "id": "request-003",
  "type": "lookup_selection",
  "text": "children's"
}
```

Success response data:

```json
{
  "lemma": "child",
  "phonetic": "tʃaild",
  "translation": "n. 孩子, 产物, 追随者\n[医] 儿童",
  "definition": "n. a young person of either sex ...",
  "cefr_level": "A1"
}
```

- `text` must be a non-empty string of at most 400 characters; otherwise `INVALID_REQUEST`.
- Python tokenizes `text` with spaCy, takes the first eligible token, and lemmatizes it with the same rules as book analysis, so the lemma matches imported vocabulary.
- No eligible English token → `NO_WORD_FOUND`.
- `cefr_level` is A1–C2 or `null`.
- Missing dictionary entries return empty strings for `phonetic`/`translation`/`definition`.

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

Python error codes: `UNSUPPORTED_FORMAT`, `FILE_READ_ERROR`, `TEXT_EXTRACTION_ERROR`, `NLP_PROCESSING_ERROR`, `INVALID_REQUEST`, `NO_WORD_FOUND`, `INTERNAL_ERROR`.

### 3.4 Communication Rules

- One JSON object per line; every response includes the request ID.
- Python logs only to stderr; stdout is protocol only.
- Go validates response IDs and structure, and handles process errors.
- Responses may be large; Go must not assume a 64 KB line limit.
- Python exits cleanly on stdin EOF; Go shuts down the process on app exit.

## 4. Responsibilities

**Frontend:** UI, filters, calls Go bindings. No direct SQLite or Python access.

**Go:** Wails bindings, input validation, file picker, temp file cleanup, duplicate-title prompt/overwrite, Python process management, all SQLite access and transactions, error mapping, macOS selection capture (Accessibility API with Cmd+C fallback), global shortcut and floating popup window management.

**Python:** EPUB/TXT text extraction, spaCy tokenization/lemmatization (books and selected text), lemma normalization, filtering, CEFR lookup by normalized lemma (`null` if missing), aggregation, example-sentence selection, offline dictionary lookup. No SQLite, no HTTP server.
