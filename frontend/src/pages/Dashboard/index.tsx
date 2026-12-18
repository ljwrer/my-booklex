import { useCallback, useEffect, useState } from "react";
import { Link } from "wouter";
import {
  BookOpen,
  CheckCheck,
  Library,
  Loader2,
  Plus,
  Settings,
  Trash2,
} from "lucide-react";
import { AppService } from "../../../bindings/github.com/ljwrer/my-booklex/internal/app";
import type { Book } from "../../../bindings/github.com/ljwrer/my-booklex/internal/models";
import { Button } from "@/components/ui/button";

function errorMessage(err: unknown): string {
  if (err instanceof Error) return err.message;
  if (typeof err === "string") return err;
  return "Something went wrong.";
}

function formatDate(value: string): string {
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return value;
  return date.toLocaleDateString(undefined, {
    year: "numeric",
    month: "short",
    day: "numeric",
  });
}

export default function Dashboard() {
  const [books, setBooks] = useState<Book[]>([]);
  const [loading, setLoading] = useState(true);
  const [importing, setImporting] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [notice, setNotice] = useState<string | null>(null);
  const [deleteTarget, setDeleteTarget] = useState<Book | null>(null);
  const [deleting, setDeleting] = useState(false);

  const loadBooks = useCallback(async () => {
    try {
      const result = await AppService.ListBooks();
      setBooks(result ?? []);
      setError(null);
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void loadBooks();
  }, [loadBooks]);

  const handleImport = async () => {
    setImporting(true);
    setError(null);
    setNotice(null);
    try {
      const result = await AppService.SelectAndAnalyzeBook();
      if (result && !result.cancelled) {
        await loadBooks();
        if (result.book) {
          setNotice(
            `Import complete: “${result.book.title}” — ${result.book.wordCount.toLocaleString()} words, ${result.book.uniqueLemmaCount.toLocaleString()} unique lemmas.`,
          );
        }
      }
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setImporting(false);
    }
  };

  const handleDelete = async () => {
    if (!deleteTarget) return;
    setDeleting(true);
    setError(null);
    try {
      await AppService.DeleteBook(deleteTarget.id);
      setDeleteTarget(null);
      await loadBooks();
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setDeleting(false);
    }
  };

  return (
    <div className="min-h-screen bg-background text-foreground">
      <header className="border-b">
        <div className="mx-auto flex h-14 max-w-5xl items-center justify-between px-6">
          <Link href="/" className="flex items-center gap-2 font-semibold">
            <Library className="size-5" />
            My BookLex
          </Link>
          <nav className="flex items-center gap-4">
            <Link
              href="/known-words"
              className="flex items-center gap-1.5 text-sm text-muted-foreground transition-colors hover:text-foreground"
            >
              <CheckCheck className="size-4" />
              Known words
            </Link>
            <Link
              href="/settings"
              className="flex items-center gap-1.5 text-sm text-muted-foreground transition-colors hover:text-foreground"
            >
              <Settings className="size-4" />
              Settings
            </Link>
          </nav>
        </div>
      </header>

      <main className="mx-auto max-w-5xl px-6 py-8">
        <div className="mb-6 flex items-center justify-between gap-4">
          <div>
            <h1 className="text-2xl font-semibold tracking-tight">Books</h1>
            <p className="text-sm text-muted-foreground">
              Import EPUB or TXT files to analyze their vocabulary.
            </p>
          </div>
          <Button onClick={handleImport} disabled={importing}>
            {importing ? (
              <Loader2 className="size-4 animate-spin" />
            ) : (
              <Plus className="size-4" />
            )}
            {importing ? "Analyzing..." : "Import book"}
          </Button>
        </div>

        {error && (
          <div
            role="alert"
            className="mb-4 rounded-lg border border-destructive/30 bg-destructive/10 px-4 py-3 text-sm text-destructive"
          >
            {error}
          </div>
        )}

        {notice && (
          <div
            role="status"
            className="mb-4 flex items-start justify-between gap-3 rounded-lg border border-emerald-500/30 bg-emerald-500/10 px-4 py-3 text-sm text-emerald-700"
          >
            <span>{notice}</span>
            <button
              type="button"
              aria-label="Dismiss notification"
              onClick={() => setNotice(null)}
              className="shrink-0 font-medium underline-offset-2 hover:underline"
            >
              Dismiss
            </button>
          </div>
        )}

        {loading ? (
          <div className="flex items-center justify-center py-24 text-muted-foreground">
            <Loader2 className="mr-2 size-5 animate-spin" />
            Loading books...
          </div>
        ) : books.length === 0 ? (
          <div className="flex flex-col items-center justify-center rounded-xl border border-dashed px-6 py-20 text-center">
            <div className="mb-4 flex size-12 items-center justify-center rounded-full bg-muted">
              <BookOpen className="size-6 text-muted-foreground" />
            </div>
            <h2 className="text-lg font-medium">No books yet</h2>
            <p className="mt-1 max-w-sm text-sm text-muted-foreground">
              Import an EPUB or TXT file to build your vocabulary analysis.
            </p>
            <Button className="mt-5" onClick={handleImport} disabled={importing}>
              {importing ? (
                <Loader2 className="size-4 animate-spin" />
              ) : (
                <Plus className="size-4" />
              )}
              {importing ? "Analyzing..." : "Import book"}
            </Button>
          </div>
        ) : (
          <ul className="space-y-3">
            {books.map((book) => (
              <li
                key={book.id}
                className="flex items-center justify-between gap-4 rounded-xl border bg-card px-5 py-4 transition-colors hover:bg-muted/40"
              >
                <div className="min-w-0 flex-1">
                  <Link
                    href={`/books/${book.id}`}
                    className="truncate font-medium hover:underline"
                  >
                    {book.title}
                  </Link>
                  <div className="mt-1.5 flex flex-wrap items-center gap-x-4 gap-y-1 text-sm text-muted-foreground">
                    <span>{book.wordCount.toLocaleString()} words</span>
                    <span>
                      {book.uniqueLemmaCount.toLocaleString()} unique lemmas
                    </span>
                    <span>Imported {formatDate(book.createdAt)}</span>
                  </div>
                </div>
                <Button
                  variant="ghost"
                  size="icon"
                  aria-label={`Delete ${book.title}`}
                  title="Delete book"
                  onClick={() => setDeleteTarget(book)}
                >
                  <Trash2 className="size-4 text-muted-foreground" />
                </Button>
              </li>
            ))}
          </ul>
        )}
      </main>

      {deleteTarget && (
        <div
          className="fixed inset-0 z-50 flex items-center justify-center bg-black/40 p-4"
          role="presentation"
          onClick={() => !deleting && setDeleteTarget(null)}
        >
          <div
            role="dialog"
            aria-modal="true"
            aria-labelledby="delete-dialog-title"
            className="w-full max-w-md rounded-xl border bg-background p-6 shadow-lg"
            onClick={(e) => e.stopPropagation()}
          >
            <h2 id="delete-dialog-title" className="text-lg font-semibold">
              Delete book?
            </h2>
            <p className="mt-2 text-sm text-muted-foreground">
              “{deleteTarget.title}” and its vocabulary statistics will be
              permanently deleted. Known words are kept.
            </p>
            <div className="mt-6 flex justify-end gap-2">
              <Button
                variant="outline"
                onClick={() => setDeleteTarget(null)}
                disabled={deleting}
              >
                Cancel
              </Button>
              <Button
                variant="destructive"
                onClick={handleDelete}
                disabled={deleting}
              >
                {deleting && <Loader2 className="size-4 animate-spin" />}
                Delete
              </Button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
