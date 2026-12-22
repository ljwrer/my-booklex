# CLAUDE.md

## Project Overview

My BookLex is a personal desktop application for analyzing English vocabulary in books.

Users can import EPUB or TXT files, analyze their vocabulary by CEFR level (A1–C2), view word frequencies, and mark words as known.

The application is designed for local use. Book files are processed temporarily and are not permanently stored.

## Tech Stack

- Desktop Framework: Wails v3
- Frontend: React, TypeScript, Vite
- Backend: Go
- Database: SQLite
- NLP: Python, spaCy, cefrpy
- Speech synthesis: Go, sherpa-onnx (CGO), Kokoro-82M INT8 (offline)
- Selection lookup (macOS): Go global shortcut + Accessibility API with Cmd+C fallback (CGO), floating Wails popup window

## Architecture

The application consists of three main parts:

- **Frontend (React):** User interface, book library, vocabulary lists, filters, and known-word controls.
- **Backend (Go):** Application logic, database access, file management, and communication with the NLP process.
- **NLP (Python):** EPUB/TXT text extraction, tokenization, lemmatization, CEFR lookup, and word frequency aggregation.

The frontend communicates with Go through Wails bindings.

Go manages SQLite and invokes the Python NLP process locally. Python does not access the database directly.

No HTTP server is required for communication between Go and Python.

## Core Features

- Import EPUB and TXT books.
- Pronounce words and example sentences offline with the bundled Kokoro model.
- macOS selection lookup: select a word in any app and press the global shortcut (default `⌥A`, customizable in Settings) to show a floating popup with its lemma, definition, CEFR level, occurrences/examples in imported books, pronunciation, and known/unknown controls.
- Extract and analyze English vocabulary.
- Group word occurrences by lemma.
- Assign CEFR levels (A1–C2).
- Display vocabulary frequency statistics.
- Filter words by CEFR level, minimum occurrence count, and known status.
- Mark or unmark words as known globally across all books.
- View and manage analyzed books.
- Delete books and their associated vocabulary statistics.

## Data Rules

- Store book metadata, aggregated lemma statistics, and a bounded set of up to 3 short example sentences per book/lemma (sentence plus matched surface form for highlighting).
- Do not permanently store original book files or full extracted text.
- Do not store individual token records or original word forms beyond the matched surface form inside stored example sentences.
- Store known-word status globally by language and lemma, not per book.
- Dictionary definitions are served from the bundled offline dictionary (ECDICT, MIT) via Python; they are not stored in SQLite.
- TTS model files (`nlp/data/tts/`, Kokoro-82M INT8 + lexicon/text normalization) are static app assets downloaded at build time, not stored in SQLite and not committed to git.
- Use `NULL` when a CEFR level cannot be determined.
- Text selected for 划词查词 is processed transiently and never stored.
- Clean up temporary files after processing, including when errors occur.
- Store application data locally in SQLite.

## Development Rules

- Keep the architecture simple and avoid unnecessary abstractions.
- Use Go for application logic and database operations.
- Use React and TypeScript for the frontend.
- Use Python only for NLP-related processing.
- Use Wails bindings instead of introducing a REST API between the frontend and Go.
- Use a local Python subprocess for NLP communication; do not introduce FastAPI or an HTTP server unless there is a concrete requirement.
- Use Go + sherpa-onnx + Kokoro-82M INT8 for offline speech synthesis (words and example sentences); do not call remote TTS/audio services.
- Use parameterized SQL queries.
- Validate inputs and handle errors explicitly.
- Keep frontend, Go, and Python responsibilities clearly separated.
- Avoid unnecessary dependencies and infrastructure.

## Documentation

Consult the following documents before implementing related features. They describe the current MVP design; keep them in sync when the design changes.

- `docs/architecture.md`: Application architecture and component responsibilities.
- `docs/database.md`: SQLite schema and data relationships.
- `docs/api.md`: Frontend-to-Go binding contracts and Python subprocess communication contracts.

## Scope

This is a personal, local-first desktop application.

Do not introduce user accounts, cloud synchronization, multi-user support, flashcards, learning plans, or other features unless explicitly requested.