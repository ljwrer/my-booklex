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
| Speech synthesis | Go, sherpa-onnx (CGO), Kokoro-82M INT8 English model, offline |

## 3. Components

1. **Frontend** — UI, book library, vocabulary list, filters, known-word controls, the word-details panel (definition and example sentences), the settings page, and the floating selection-lookup popup. Calls Go through Wails bindings.
2. **Go backend** — Application logic, SQLite access, file selection, temporary file cleanup, Python process management, offline speech synthesis via sherpa-onnx/Kokoro, and macOS selection capture / global shortcut handling.
3. **Python NLP process** — Text extraction, tokenization, lemmatization, CEFR lookup, frequency aggregation, example-sentence selection, and offline dictionary lookup. Python never accesses SQLite.

Go communicates with Python through a local subprocess using JSON Lines over stdin/stdout. Python never accesses SQLite. No HTTP server or REST API.

## 4. Import Flow

1. Frontend calls `SelectAndAnalyzeBook()`.
2. Go opens a native file picker. If cancelled, return `{ cancelled: true, book: null }`.
3. Go validates the format (EPUB or TXT).
4. Go creates a temporary copy if necessary.
5. Go sends an `analyze_book` request to the Python process.
6. Python extracts the text and returns `word_count`, `unique_lemma_count`, and aggregated `words` (`lemma`, `cefr_level`, `count`, and up to three `examples` per lemma: `{sentence, match}` selected from the original text during the same analysis pass).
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
- Aggregate counts by normalized lemma. No token-level records are stored.
- While counting, collect up to 3 example sentences per lemma from the same spaCy document. A sentence is eligible when it is non-empty and at most 400 characters after whitespace normalization; each example stores the sentence and the first matching original token form (`match`) used for highlighting. Duplicate sentences for the same lemma are skipped. Sentences longer than 400 characters are ignored.
- CEFR lookup uses only the normalized lowercase lemma; if not found, store `NULL`. Do not guess.
- `word_count` equals the sum of all lemma counts; `unique_lemma_count` equals the number of distinct lemmas.
- Word details are looked up on demand: Go asks Python for the dictionary entry (`lookup_word`) and reads stored examples from SQLite. The bundled offline dictionary lives in `nlp/data/dictionary` (derived from ECDICT, MIT License) and is split into per-first-letter gzip JSON Lines buckets so only the needed bucket is loaded into memory.

## 6. Python Process

- Long-running local subprocess, started and shut down by Go.
- Supports `analyze_book` (EPUB/TXT analysis with examples), `lookup_word` (offline dictionary lookup), and `lookup_selection` (lemmatize selected text and look up the resulting lemma, including CEFR) requests.
- One JSON request per line on stdin; one JSON response per line on stdout.
- Stdout carries protocol messages only; diagnostic logs go to stderr.
- Go validates responses (matching request ID, structure) and handles process errors; Python does not touch SQLite or the network.
- Python exits cleanly on stdin EOF.

## 6.5 Speech Synthesis

- Go embeds the sherpa-onnx C library through `github.com/k2-fsa/sherpa-onnx-go/v2` (CGO) and runs the bundled Kokoro-82M INT8 English model locally.
- Model assets live in `nlp/data/tts/` (`kokoro-int8-en-v0_19/model.int8.onnx`, `voices.bin`, `tokens.txt`, `lexicon-en-us.txt`, `english-tn/english_tn.fst`). They are downloaded by `nlp/tools/download_tts.py`, are not stored in git, and are bundled next to the NLP files in packaged builds. `espeak-ng-data` is not used.
- The engine is initialized lazily on the first synthesis request and reused for the lifetime of the app. Requests are serialized.
- Frontend calls `SynthesizeSpeech(text)` for a word or an example sentence; Go returns base64-encoded WAV audio, which the frontend plays with `Audio`. Requests are capped at 1000 Unicode characters. Generated audio is not written to disk or SQLite.
- macOS builds ship `libsherpa-onnx-c-api.dylib` and `libonnxruntime.dylib` next to the executable with an `@executable_path` rpath; Windows builds ship the corresponding DLLs next to `my-booklex.exe`.

## 6.6 Selection Lookup (macOS)

- Selection lookup is macOS-only and triggered by a global shortcut registered with Wails `GlobalShortcut`. The default is `Option+A` (`⌥A`), easy to press and chosen to avoid Apple Books' default shortcuts; it can be changed in Settings and is persisted in SQLite (`app_settings`, key `lookup_shortcut`). On other platforms the feature is reported as unsupported and no shortcut is registered.
- The shortcut is registered after the application starts (`ApplicationStarted`) so OS-level conflicts (another app already owns the combo) are reported synchronously; conflicts are shown in Settings, and changing the shortcut keeps the previous binding active if the new one fails.
- When the shortcut fires, Go reads the selected text of the frontmost application through the macOS Accessibility API (`kAXSelectedTextAttribute`). When the app does not expose its selection through Accessibility (for example Apple Books), Go falls back to synthesizing Cmd+C, reading the general pasteboard, and restoring the previous clipboard contents.
- Reading the selection requires Accessibility permission. When permission is not granted, pressing the shortcut shows a permission state in the popup and asks macOS to display its permission prompt; the Settings page also shows permission status with buttons to request permission or open System Settings.
- Go sends the selected text (trimmed, capped at 400 characters) to Python as `lookup_selection`. Python tokenizes it with spaCy, takes the lemma of the first eligible token, looks up the bundled offline dictionary and CEFR level, and returns the entry. No English word found returns `NO_WORD_FOUND`.
- Go enriches the result with the global known-word status and with occurrences and up to 3 stored example sentences from imported books (SQLite). Words that never appeared in an imported book still resolve from the dictionary.
- The result is pushed as a `lookup:state` event to a hidden, always-on-top Wails window at route `/#/lookup`, which is positioned near the cursor and shown/focused. The popup supports pronunciation (existing TTS binding), marking known/unknown, and closes on Esc, the close button, or when it loses focus (`HideOnFocusLost`, i.e. clicking outside the popup). Pressing the shortcut while the popup is focused hides it.
- Selected text is processed transiently and is never stored in SQLite or on disk. Closing the main window still quits the application even though the hidden lookup window exists.

## 7. File Parsing and Safety

- EPUB: extract in memory; avoid unbounded decompression to disk; apply basic size limits and disable external XML entities. On parsing failure, return an error and do not write anything to the database.
- TXT: read plain text.
- Book title: filename without extension, for both EPUB and TXT. No author metadata is stored.
- Original files and extracted text are never stored permanently. Temporary files are always cleaned up.

## 8. Data Rules

Store only:

- Book metadata (title, word count, unique lemma count, created time).
- Aggregated lemma statistics per book.
- A bounded set of example sentences per book/lemma (at most 3 short sentences, each with the matched surface form for highlighting).
- Globally known English lemmas.

Do not store original files, full extracted text, individual token records, vocabulary beyond the bounded example sentences, intermediate NLP results, or text selected for 划词查词. Books imported before example sentences were introduced have no stored examples until they are re-imported.

Word status is global with three states: `known` (认识), `unknown` (不认识), and `unmarked` (未标记, the default). Changing a word's status affects all books. Deleting a book never modifies `word_status`. Marking is allowed for lemmas that never appeared in any book.

CEFR lookup failures are stored as `NULL`.

## 9. Scope

- Local-first, single-user.
- Keep it simple; no unnecessary abstractions or dependencies.
- No accounts, sync, flashcards, learning plans, or multi-user features.
