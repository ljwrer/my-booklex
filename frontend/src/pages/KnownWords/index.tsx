import { useCallback, useEffect, useMemo, useState } from "react";
import { Link } from "wouter";
import { ArrowLeft, CheckCheck, Loader2, Plus, X } from "lucide-react";
import { AppService } from "../../../bindings/github.com/leijiawang/my-booklex/internal/app";
import { Button } from "@/components/ui/button";

function errorMessage(err: unknown): string {
  if (err instanceof Error) return err.message;
  if (typeof err === "string") return err;
  return "Something went wrong.";
}

export default function KnownWords() {
  const [lemmas, setLemmas] = useState<string[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [newLemma, setNewLemma] = useState("");
  const [adding, setAdding] = useState(false);
  const [search, setSearch] = useState("");
  const [pendingLemmas, setPendingLemmas] = useState<Set<string>>(new Set());

  const loadKnownWords = useCallback(async () => {
    try {
      const result = await AppService.ListKnownWords();
      setLemmas(result ?? []);
      setError(null);
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void loadKnownWords();
  }, [loadKnownWords]);

  const handleAdd = async (e: React.FormEvent) => {
    e.preventDefault();
    const lemma = newLemma.trim();
    if (!lemma) return;
    setAdding(true);
    setError(null);
    try {
      await AppService.MarkWordKnown(lemma);
      setNewLemma("");
      await loadKnownWords();
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setAdding(false);
    }
  };

  const handleRemove = async (lemma: string) => {
    setPendingLemmas((prev) => new Set(prev).add(lemma));
    setError(null);
    try {
      await AppService.UnmarkWordKnown(lemma);
      await loadKnownWords();
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setPendingLemmas((prev) => {
        const next = new Set(prev);
        next.delete(lemma);
        return next;
      });
    }
  };

  const filtered = useMemo(() => {
    const query = search.trim().toLowerCase();
    if (!query) return lemmas;
    return lemmas.filter((lemma) => lemma.includes(query));
  }, [lemmas, search]);

  return (
    <div className="min-h-screen bg-background text-foreground">
      <header className="border-b">
        <div className="mx-auto flex h-14 max-w-5xl items-center px-6">
          <Link
            href="/"
            className="flex items-center gap-1.5 text-sm text-muted-foreground transition-colors hover:text-foreground"
          >
            <ArrowLeft className="size-4" />
            Back to books
          </Link>
        </div>
      </header>

      <main className="mx-auto max-w-5xl px-6 py-8">
        <div className="mb-6">
          <h1 className="flex items-center gap-2 text-2xl font-semibold tracking-tight">
            <CheckCheck className="size-6" />
            Known words
          </h1>
          <p className="mt-1 text-sm text-muted-foreground">
            Words marked as known are shared across all books.
          </p>
        </div>

        {error && (
          <div
            role="alert"
            className="mb-4 rounded-lg border border-destructive/30 bg-destructive/10 px-4 py-3 text-sm text-destructive"
          >
            {error}
          </div>
        )}

        <section className="mb-5 rounded-xl border bg-card p-4">
          <form onSubmit={handleAdd} className="flex flex-wrap items-center gap-2">
            <input
              type="text"
              value={newLemma}
              onChange={(e) => setNewLemma(e.target.value)}
              placeholder="Add a word to mark as known..."
              aria-label="Add a word to mark as known"
              className="h-8 min-w-56 flex-1 rounded-lg border bg-background px-2.5 text-sm outline-none focus-visible:ring-3 focus-visible:ring-ring/50"
            />
            <Button type="submit" disabled={adding || !newLemma.trim()}>
              {adding ? (
                <Loader2 className="size-4 animate-spin" />
              ) : (
                <Plus className="size-4" />
              )}
              Mark known
            </Button>
          </form>
        </section>

        <div className="mb-3 flex items-center justify-between gap-4">
          <p className="text-sm text-muted-foreground">
            {lemmas.length.toLocaleString()} known word
            {lemmas.length === 1 ? "" : "s"}
          </p>
          <input
            type="search"
            value={search}
            onChange={(e) => setSearch(e.target.value)}
            placeholder="Filter known words..."
            aria-label="Filter known words"
            className="h-8 w-56 rounded-lg border bg-background px-2.5 text-sm outline-none focus-visible:ring-3 focus-visible:ring-ring/50"
          />
        </div>

        <div className="overflow-hidden rounded-xl border bg-card">
          {loading ? (
            <div className="flex items-center justify-center py-16 text-sm text-muted-foreground">
              <Loader2 className="mr-2 size-4 animate-spin" />
              Loading known words...
            </div>
          ) : lemmas.length === 0 ? (
            <div className="px-5 py-16 text-center text-sm text-muted-foreground">
              No known words yet. Mark words in a book or add one above.
            </div>
          ) : filtered.length === 0 ? (
            <div className="px-5 py-16 text-center text-sm text-muted-foreground">
              No known words match “{search}”.
            </div>
          ) : (
            <ul className="grid grid-cols-1 sm:grid-cols-2">
              {filtered.map((lemma) => {
                const pending = pendingLemmas.has(lemma);
                return (
                  <li
                    key={lemma}
                    className="flex items-center justify-between gap-2 border-b px-5 py-2.5 text-sm sm:border-r [&:nth-child(2n)]:sm:border-r-0"
                  >
                    <span className="font-medium">{lemma}</span>
                    <Button
                      variant="ghost"
                      size="icon-sm"
                      aria-label={`Remove ${lemma} from known words`}
                      title="Remove from known words"
                      disabled={pending}
                      onClick={() => handleRemove(lemma)}
                    >
                      {pending ? (
                        <Loader2 className="size-3.5 animate-spin" />
                      ) : (
                        <X className="size-3.5" />
                      )}
                    </Button>
                  </li>
                );
              })}
            </ul>
          )}
        </div>
      </main>
    </div>
  );
}
