import { useCallback, useEffect, useRef, useState } from "react";
import { Link, useParams } from "wouter";
import {
  ArrowLeft,
  Check,
  CheckCheck,
  ChevronLeft,
  ChevronRight,
  Download,
  FileText,
  Loader2,
  Search,
  Volume2,
  X,
} from "lucide-react";
import { AppService } from "../../../bindings/github.com/ljwrer/my-booklex/internal/app";
import type {
  Book,
  BookWord,
  LemmaExample,
  PaginatedWords,
  WordDetails,
  WordFilters,
} from "../../../bindings/github.com/ljwrer/my-booklex/internal/models";
import { Button } from "@/components/ui/button";

const CEFR_LEVELS = ["A1", "A2", "B1", "B2", "C1", "C2"] as const;

const CEFR_BADGE: Record<string, string> = {
  A1: "bg-emerald-100 text-emerald-800",
  A2: "bg-teal-100 text-teal-800",
  B1: "bg-sky-100 text-sky-800",
  B2: "bg-indigo-100 text-indigo-800",
  C1: "bg-purple-100 text-purple-800",
  C2: "bg-rose-100 text-rose-800",
};

type WordStatus = "known" | "unknown" | "unmarked";
type KnownStatus = "all" | WordStatus;

function getPageItems(current: number, total: number): (number | "ellipsis")[] {
  if (total <= 7) {
    return Array.from({ length: total }, (_, i) => i + 1);
  }
  const pages = new Set<number>([1, total]);
  for (let i = current - 1; i <= current + 1; i++) {
    if (i >= 1 && i <= total) pages.add(i);
  }
  if (current <= 3) {
    pages.add(2).add(3).add(4);
  }
  if (current >= total - 2) {
    pages.add(total - 3).add(total - 2).add(total - 1);
  }
  const sorted = [...pages].sort((a, b) => a - b);
  const items: (number | "ellipsis")[] = [];
  let prev = 0;
  for (const p of sorted) {
    if (p - prev > 1) items.push("ellipsis");
    items.push(p);
    prev = p;
  }
  return items;
}

function errorMessage(err: unknown): string {
  if (err instanceof Error) return err.message;
  if (typeof err === "string") return err;
  return "Something went wrong.";
}

function findWordMatchIndex(sentence: string, match: string): number {
  const haystack = sentence.toLowerCase();
  const needle = match.toLowerCase();
  if (!needle) return -1;
  const isWordChar = (ch: string) => /[a-z0-9]/.test(ch);
  let from = 0;
  while (true) {
    const index = haystack.indexOf(needle, from);
    if (index < 0) return -1;
    const before = index > 0 ? haystack[index - 1] : "";
    const after =
      index + needle.length < haystack.length
        ? haystack[index + needle.length]
        : "";
    const startsClean = !isWordChar(needle[0]) || !isWordChar(before);
    const endsClean =
      !isWordChar(needle[needle.length - 1]) || !isWordChar(after);
    if (startsClean && endsClean) return index;
    from = index + 1;
  }
}

function HighlightedSentence({ example }: { example: LemmaExample }) {
  const { sentence, match } = example;
  const index = findWordMatchIndex(sentence, match);
  if (index < 0) return <>{sentence}</>;
  return (
    <>
      {sentence.slice(0, index)}
      <mark className="rounded bg-amber-200 px-0.5 text-foreground">
        {sentence.slice(index, index + match.length)}
      </mark>
      {sentence.slice(index + match.length)}
    </>
  );
}

export default function BookDetail() {
  const params = useParams<{ id: string }>();
  const bookId = Number(params.id);

  const [book, setBook] = useState<Book | null>(null);
  const [statusCounts, setStatusCounts] = useState<{
    unknown: number;
    unmarked: number;
  } | null>(null);
  const [words, setWords] = useState<PaginatedWords | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const [selectedLevels, setSelectedLevels] = useState<string[]>([]);
  const [minCountInput, setMinCountInput] = useState("");
  const [knownStatus, setKnownStatus] = useState<KnownStatus>("all");
  const [searchInput, setSearchInput] = useState("");
  const [searchQuery, setSearchQuery] = useState("");
  const [page, setPage] = useState(1);
  const [pendingLemmas, setPendingLemmas] = useState<Set<string>>(new Set());
  const [selectedLemmas, setSelectedLemmas] = useState<Set<string>>(new Set());
  const [bulkPending, setBulkPending] = useState<WordStatus | null>(null);
  const [exporting, setExporting] = useState<"csv" | "txt" | null>(null);
  const [notice, setNotice] = useState<string | null>(null);
  const [selectedWord, setSelectedWord] = useState<BookWord | null>(null);
  const [wordDetails, setWordDetails] = useState<WordDetails | null>(null);
  const [detailsLoading, setDetailsLoading] = useState(false);
  const [detailsError, setDetailsError] = useState<string | null>(null);
  const [speech, setSpeech] = useState<{
    key: string;
    loading: boolean;
  } | null>(null);
  const [audioError, setAudioError] = useState<string | null>(null);
  const audioRef = useRef<HTMLAudioElement | null>(null);
  const speechRequestRef = useRef(0);
  const audioCacheRef = useRef<Map<string, string>>(new Map());

  const minCount = (() => {
    const parsed = Number.parseInt(minCountInput, 10);
    return Number.isFinite(parsed) && parsed > 0 ? parsed : 0;
  })();

  useEffect(() => {
    const timer = window.setTimeout(() => {
      setSearchQuery(searchInput.trim());
    }, 250);
    return () => window.clearTimeout(timer);
  }, [searchInput]);

  useEffect(() => {
    if (!Number.isInteger(bookId) || bookId <= 0) {
      setError("Invalid book id.");
      setLoading(false);
      return;
    }
    let cancelled = false;
    AppService.GetBook(bookId)
      .then((result) => {
        if (!cancelled) setBook(result ?? null);
      })
      .catch((err) => {
        if (!cancelled) setError(errorMessage(err));
      });
    return () => {
      cancelled = true;
    };
  }, [bookId]);

  const loadStatusCounts = useCallback(async () => {
    if (!Number.isInteger(bookId) || bookId <= 0) return;
    try {
      const base: WordFilters = {
        cefrLevels: null,
        minCount: 0,
        knownStatus: "unknown",
        query: "",
        page: 1,
        pageSize: 1,
      };
      const [unknownResult, unmarkedResult] = await Promise.all([
        AppService.ListBookWords(bookId, base),
        AppService.ListBookWords(bookId, { ...base, knownStatus: "unmarked" }),
      ]);
      setStatusCounts({
        unknown: unknownResult?.total ?? 0,
        unmarked: unmarkedResult?.total ?? 0,
      });
    } catch {
      // Keep the previously displayed counts on failure.
    }
  }, [bookId]);

  useEffect(() => {
    void loadStatusCounts();
  }, [loadStatusCounts]);

  const loadWords = useCallback(async () => {
    if (!Number.isInteger(bookId) || bookId <= 0) return;
    setError(null);
    try {
      const filters: WordFilters = {
        cefrLevels: selectedLevels.length > 0 ? selectedLevels : null,
        minCount,
        knownStatus,
        query: searchQuery,
        page,
        pageSize: 50,
      };
      const result = await AppService.ListBookWords(bookId, filters);
      setWords(result ?? null);
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setLoading(false);
    }
  }, [bookId, selectedLevels, minCount, knownStatus, searchQuery, page]);

  useEffect(() => {
    void loadWords();
  }, [loadWords]);

  useEffect(() => {
    setSelectedLemmas(new Set());
  }, [selectedLevels, minCount, knownStatus, searchQuery, page]);

  const stopAudioPlayback = () => {
    speechRequestRef.current += 1;
    if (audioRef.current) {
      audioRef.current.pause();
      audioRef.current = null;
    }
  };

  const stopSpeech = () => {
    stopAudioPlayback();
    setSpeech(null);
  };

  useEffect(() => {
    return () => {
      speechRequestRef.current += 1;
      audioRef.current?.pause();
      audioRef.current = null;
    };
  }, []);

  const playSpeech = async (key: string, text: string) => {
    if (speech?.key === key) {
      stopSpeech();
      return;
    }
    stopSpeech();
    speechRequestRef.current += 1;
    const requestId = speechRequestRef.current;
    setAudioError(null);
    setSpeech({ key, loading: true });
    try {
      let audioSrc = audioCacheRef.current.get(text);
      if (!audioSrc) {
        const base64 = await AppService.SynthesizeSpeech(text);
        if (speechRequestRef.current !== requestId) return;
        if (!base64) throw new Error("Speech synthesis returned no audio.");
        audioSrc = `data:audio/wav;base64,${base64}`;
        audioCacheRef.current.set(text, audioSrc);
      }
      if (speechRequestRef.current !== requestId) return;

      const audio = new Audio(audioSrc);
      audioRef.current = audio;
      audio.onended = () => {
        if (audioRef.current === audio) {
          audioRef.current = null;
          setSpeech(null);
        }
      };
      audio.onerror = () => {
        if (audioRef.current === audio) {
          audioRef.current = null;
          setSpeech(null);
          setAudioError("Unable to play audio.");
        }
      };
      setSpeech({ key, loading: false });
      await audio.play();
    } catch (err) {
      if (speechRequestRef.current === requestId) {
        audioRef.current = null;
        setSpeech(null);
        setAudioError(errorMessage(err));
      }
    }
  };

  const openWordDetails = (word: BookWord) => {
    stopSpeech();
    setAudioError(null);
    setSelectedWord(word);
    setWordDetails(null);
    setDetailsError(null);
    setDetailsLoading(true);
  };

  const closeWordDetails = () => {
    stopSpeech();
    setAudioError(null);
    setSelectedWord(null);
    setWordDetails(null);
    setDetailsError(null);
    setDetailsLoading(false);
  };

  useEffect(() => {
    if (!selectedWord) return;
    let cancelled = false;
    const lemma = selectedWord.lemma;
    AppService.GetWordDetails(bookId, lemma)
      .then((result) => {
        if (!cancelled) setWordDetails(result ?? null);
      })
      .catch((err) => {
        if (!cancelled) setDetailsError(errorMessage(err));
      })
      .finally(() => {
        if (!cancelled) setDetailsLoading(false);
      });
    return () => {
      cancelled = true;
    };
  }, [bookId, selectedWord]);

  useEffect(() => {
    if (!selectedWord) return;
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key === "Escape") closeWordDetails();
    };
    window.addEventListener("keydown", onKeyDown);
    return () => window.removeEventListener("keydown", onKeyDown);
  }, [selectedWord]);

  const toggleLevel = (level: string) => {
    setPage(1);
    setSelectedLevels((prev) =>
      prev.includes(level) ? prev.filter((l) => l !== level) : [...prev, level],
    );
  };

  const handleSetStatus = async (word: BookWord, newStatus: WordStatus) => {
    if (word.status === newStatus) return;
    setPendingLemmas((prev) => new Set(prev).add(word.lemma));
    setSelectedLemmas((prev) => {
      if (!prev.has(word.lemma)) return prev;
      const next = new Set(prev);
      next.delete(word.lemma);
      return next;
    });
    setError(null);
    try {
      await AppService.SetWordStatus(word.lemma, newStatus);

      const stillMatches =
        knownStatus === "all" || knownStatus === newStatus;
      if (stillMatches) {
        setWords((prev) => {
          if (!prev) return prev;
          return {
            ...prev,
            items: (prev.items ?? []).map((item) =>
              item.lemma === word.lemma
                ? { ...item, status: newStatus }
                : item,
            ),
          };
        });
      } else {
        await loadWords();
      }
      await loadStatusCounts();
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setPendingLemmas((prev) => {
        const next = new Set(prev);
        next.delete(word.lemma);
        return next;
      });
    }
  };

  const resetFilters = () => {
    setSelectedLevels([]);
    setMinCountInput("");
    setKnownStatus("all");
    setSearchInput("");
    setSearchQuery("");
    setPage(1);
  };

  const hasActiveFilters =
    selectedLevels.length > 0 ||
    minCount > 0 ||
    knownStatus !== "all" ||
    searchInput.trim() !== "";
  const items = words?.items ?? [];
  const total = words?.total ?? 0;
  const pageSize = words?.pageSize ?? 50;
  const totalPages = Math.max(1, Math.ceil(total / pageSize));

  const toggleSelectWord = (lemma: string) => {
    setSelectedLemmas((prev) => {
      const next = new Set(prev);
      if (next.has(lemma)) {
        next.delete(lemma);
      } else {
        next.add(lemma);
      }
      return next;
    });
  };

  const selectAllOnPage = () => {
    setSelectedLemmas(new Set(items.map((word) => word.lemma)));
  };

  const invertSelectionOnPage = () => {
    setSelectedLemmas((prev) => {
      const next = new Set<string>();
      for (const word of items) {
        if (!prev.has(word.lemma)) next.add(word.lemma);
      }
      return next;
    });
  };

  const handleExport = async (format: "csv" | "txt") => {
    if (!Number.isInteger(bookId) || bookId <= 0) return;
    setExporting(format);
    setError(null);
    setNotice(null);
    try {
      const filters: WordFilters = {
        cefrLevels: selectedLevels.length > 0 ? selectedLevels : null,
        minCount,
        knownStatus,
        query: searchQuery,
        page: 1,
        pageSize: 50,
      };
      const path =
        format === "csv"
          ? await AppService.ExportBookWords(bookId, filters)
          : await AppService.ExportBookWordsTXT(bookId, filters);
      if (path) {
        setNotice(`Exported matching words to ${path}`);
      }
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setExporting(null);
    }
  };

  const handleBulkStatus = async (newStatus: WordStatus) => {
    const lemmas = [...selectedLemmas];
    if (lemmas.length === 0) return;
    setBulkPending(newStatus);
    setError(null);
    try {
      await AppService.SetWordsStatus(lemmas, newStatus);
      setSelectedLemmas(new Set());
      await Promise.all([loadWords(), loadStatusCounts()]);
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setBulkPending(null);
    }
  };

  return (
    <div className="min-h-screen bg-background text-foreground">
      <header className="border-b">
        <div className="mx-auto flex h-14 max-w-5xl items-center justify-between px-6">
          <Link
            href="/"
            className="flex items-center gap-1.5 text-sm text-muted-foreground transition-colors hover:text-foreground"
          >
            <ArrowLeft className="size-4" />
            Back to books
          </Link>
          <Link
            href="/known-words"
            className="flex items-center gap-1.5 text-sm text-muted-foreground transition-colors hover:text-foreground"
          >
            <CheckCheck className="size-4" />
            Known words
          </Link>
        </div>
      </header>

      <main className="mx-auto max-w-5xl px-6 py-8">
        <div className="mb-6 flex flex-wrap items-start justify-between gap-4">
          <div>
            <h1 className="text-2xl font-semibold tracking-tight">
              {book ? book.title : "Book vocabulary"}
            </h1>
            {book && (
              <p className="mt-1 text-sm text-muted-foreground">
                {book.wordCount.toLocaleString()} words ·{" "}
                {book.uniqueLemmaCount.toLocaleString()} unique lemmas ·{" "}
                <span className="font-medium text-foreground">
                  {statusCounts === null
                    ? "…"
                    : statusCounts.unknown.toLocaleString()}
                </span>{" "}
                unknown ·{" "}
                <span className="font-medium text-foreground">
                  {statusCounts === null
                    ? "…"
                    : statusCounts.unmarked.toLocaleString()}
                </span>{" "}
                unmarked
              </p>
            )}
          </div>
          <div className="flex items-center gap-2">
            <Button
              variant="outline"
              onClick={() => handleExport("csv")}
              disabled={exporting !== null || loading}
              title="Export all words matching the current filters to CSV"
            >
              {exporting === "csv" ? (
                <Loader2 className="size-4 animate-spin" />
              ) : (
                <Download className="size-4" />
              )}
              {exporting === "csv" ? "Exporting..." : "Export CSV"}
            </Button>
            <Button
              variant="outline"
              onClick={() => handleExport("txt")}
              disabled={exporting !== null || loading}
              title="Export all matching words as a compact comma-separated TXT for AI"
            >
              {exporting === "txt" ? (
                <Loader2 className="size-4 animate-spin" />
              ) : (
                <FileText className="size-4" />
              )}
              {exporting === "txt" ? "Exporting..." : "Export TXT"}
            </Button>
          </div>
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
          <div className="mb-4 rounded-lg border border-emerald-500/30 bg-emerald-500/10 px-4 py-3 text-sm text-emerald-700">
            {notice}
          </div>
        )}

        <section className="mb-5 rounded-xl border bg-card p-4">
          <div className="flex flex-wrap items-start gap-x-8 gap-y-4">
            <div>
              <label
                htmlFor="word-search"
                className="mb-2 block text-xs font-medium uppercase tracking-wide text-muted-foreground"
              >
                Search
              </label>
              <div className="relative">
                <Search className="pointer-events-none absolute top-1/2 left-2.5 size-3.5 -translate-y-1/2 text-muted-foreground" />
                <input
                  id="word-search"
                  type="search"
                  placeholder="Search words..."
                  value={searchInput}
                  onChange={(e) => {
                    setPage(1);
                    setSearchInput(e.target.value);
                  }}
                  className="h-8 w-44 rounded-lg border bg-background pr-2.5 pl-8 text-sm outline-none focus-visible:ring-3 focus-visible:ring-ring/50"
                />
              </div>
            </div>

            <div>
              <div className="mb-2 text-xs font-medium uppercase tracking-wide text-muted-foreground">
                CEFR levels
              </div>
              <div className="flex flex-wrap gap-1.5" role="group" aria-label="CEFR levels">
                {CEFR_LEVELS.map((level) => {
                  const active = selectedLevels.includes(level);
                  return (
                    <button
                      key={level}
                      type="button"
                      aria-pressed={active}
                      onClick={() => toggleLevel(level)}
                      className={
                        "h-8 rounded-lg border px-3 text-sm font-medium transition-colors " +
                        (active
                          ? "border-primary bg-primary text-primary-foreground"
                          : "bg-background hover:bg-muted")
                      }
                    >
                      {level}
                    </button>
                  );
                })}
              </div>
            </div>

            <div>
              <label
                htmlFor="min-count"
                className="mb-2 block text-xs font-medium uppercase tracking-wide text-muted-foreground"
              >
                Min count
              </label>
              <input
                id="min-count"
                type="number"
                min={0}
                inputMode="numeric"
                placeholder="Any"
                value={minCountInput}
                onChange={(e) => {
                  setPage(1);
                  setMinCountInput(e.target.value);
                }}
                className="h-8 w-24 rounded-lg border bg-background px-2.5 text-sm outline-none focus-visible:ring-3 focus-visible:ring-ring/50"
              />
            </div>

            <div>
              <div className="mb-2 text-xs font-medium uppercase tracking-wide text-muted-foreground">
                Word status
              </div>
              <div
                className="inline-flex rounded-lg border bg-background p-0.5"
                role="group"
                aria-label="Word status"
              >
                {(
                  [
                    ["all", "All"],
                    ["unmarked", "Unmarked"],
                    ["unknown", "Unknown"],
                    ["known", "Known"],
                  ] as const
                ).map(([value, label]) => (
                  <button
                    key={value}
                    type="button"
                    aria-pressed={knownStatus === value}
                    onClick={() => {
                      setPage(1);
                      setKnownStatus(value);
                    }}
                    className={
                      "h-7 rounded-md px-2.5 text-sm font-medium transition-colors " +
                      (knownStatus === value
                        ? "bg-secondary text-secondary-foreground"
                        : "text-muted-foreground hover:text-foreground")
                    }
                  >
                    {label}
                  </button>
                ))}
              </div>
            </div>

            {hasActiveFilters && (
              <Button
                variant="ghost"
                size="sm"
                className="mt-6"
                onClick={resetFilters}
              >
                Reset filters
              </Button>
            )}
          </div>
        </section>

        <div className="mb-3 flex flex-wrap items-center justify-between gap-2">
          <span className="text-sm text-muted-foreground">
            {selectedLemmas.size > 0
              ? `${selectedLemmas.size} selected`
              : "Select words on this page to mark in bulk"}
          </span>
          <div className="flex flex-wrap items-center gap-2">
            <Button
              variant="outline"
              size="sm"
              disabled={items.length === 0 || loading || bulkPending !== null}
              onClick={selectAllOnPage}
            >
              全选
            </Button>
            <Button
              variant="outline"
              size="sm"
              disabled={items.length === 0 || loading || bulkPending !== null}
              onClick={invertSelectionOnPage}
            >
              反选
            </Button>
            <Button
              size="sm"
              disabled={selectedLemmas.size === 0 || bulkPending !== null}
              onClick={() => handleBulkStatus("known")}
            >
              {bulkPending === "known" ? (
                <Loader2 className="size-3.5 animate-spin" />
              ) : (
                <Check className="size-3.5" />
              )}
              标记认识
            </Button>
            <Button
              variant="outline"
              size="sm"
              disabled={selectedLemmas.size === 0 || bulkPending !== null}
              onClick={() => handleBulkStatus("unknown")}
            >
              {bulkPending === "unknown" ? (
                <Loader2 className="size-3.5 animate-spin" />
              ) : (
                <X className="size-3.5" />
              )}
              标记不认识
            </Button>
          </div>
        </div>

        <div className="overflow-hidden rounded-xl border bg-card">
          <table className="w-full text-sm">
            <thead className="border-b bg-muted/40 text-left text-xs uppercase tracking-wide text-muted-foreground">
              <tr>
                <th className="w-10 px-5 py-3">
                  <input
                    type="checkbox"
                    aria-label="Select all on this page"
                    checked={
                      items.length > 0 &&
                      items.every((word) => selectedLemmas.has(word.lemma))
                    }
                    disabled={items.length === 0 || loading || bulkPending !== null}
                    onChange={(e) => {
                      if (e.target.checked) {
                        selectAllOnPage();
                      } else {
                        setSelectedLemmas(new Set());
                      }
                    }}
                    className="size-4 accent-primary"
                  />
                </th>
                <th className="px-5 py-3 font-medium">Lemma</th>
                <th className="w-28 px-5 py-3 font-medium">CEFR</th>
                <th className="w-28 px-5 py-3 text-right font-medium">Count</th>
                <th className="w-44 px-5 py-3 text-right font-medium">Status</th>
              </tr>
            </thead>
            <tbody>
              {loading ? (
                <tr>
                  <td colSpan={5} className="px-5 py-16 text-center text-muted-foreground">
                    <Loader2 className="mr-2 inline size-4 animate-spin" />
                    Loading vocabulary...
                  </td>
                </tr>
              ) : items.length === 0 ? (
                <tr>
                  <td colSpan={5} className="px-5 py-16 text-center text-muted-foreground">
                    No words match the current filters.
                  </td>
                </tr>
              ) : (
                items.map((word) => {
                  const pending = pendingLemmas.has(word.lemma);
                  return (
                    <tr
                      key={word.lemma}
                      className="border-t transition-colors hover:bg-muted/30"
                    >
                      <td className="px-5 py-2.5">
                        <input
                          type="checkbox"
                          aria-label={`Select ${word.lemma}`}
                          checked={selectedLemmas.has(word.lemma)}
                          disabled={bulkPending !== null}
                          onChange={() => toggleSelectWord(word.lemma)}
                          className="size-4 accent-primary"
                        />
                      </td>
                      <td className="px-5 py-2.5 font-medium">
                        <button
                          type="button"
                          onClick={() => openWordDetails(word)}
                          title="Show definition and examples"
                          className="rounded-sm border-b border-dashed border-muted-foreground/40 text-left font-medium underline-offset-4 transition-colors hover:border-foreground hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/50"
                        >
                          {word.lemma}
                        </button>
                      </td>
                      <td className="px-5 py-2.5">
                        {word.cefrLevel ? (
                          <span
                            className={
                              "inline-flex rounded-md px-2 py-0.5 text-xs font-medium " +
                              (CEFR_BADGE[word.cefrLevel] ?? "bg-muted text-muted-foreground")
                            }
                          >
                            {word.cefrLevel}
                          </span>
                        ) : (
                          <span className="text-muted-foreground">—</span>
                        )}
                      </td>
                      <td className="px-5 py-2.5 text-right tabular-nums">
                        {word.count.toLocaleString()}
                      </td>
                      <td className="px-5 py-2.5 text-right">
                        <div className="inline-flex items-center justify-end gap-1.5">
                          {pending && (
                            <Loader2 className="size-3.5 animate-spin text-muted-foreground" />
                          )}
                          <Button
                            size="xs"
                            variant={word.status === "known" ? "default" : "outline"}
                            disabled={pending || bulkPending !== null}
                            onClick={() => handleSetStatus(word, "known")}
                            className={
                              word.status === "known"
                                ? "bg-emerald-600 text-white hover:bg-emerald-600/90"
                                : ""
                            }
                          >
                            认识
                          </Button>
                          <Button
                            size="xs"
                            variant={word.status === "unknown" ? "default" : "outline"}
                            disabled={pending || bulkPending !== null}
                            onClick={() => handleSetStatus(word, "unknown")}
                            className={
                              word.status === "unknown"
                                ? "bg-rose-600 text-white hover:bg-rose-600/90"
                                : ""
                            }
                          >
                            不认识
                          </Button>
                        </div>
                      </td>
                    </tr>
                  );
                })
              )}
            </tbody>
          </table>
        </div>

        {!loading && total > 0 && (
          <div className="mt-4 flex items-center justify-between text-sm text-muted-foreground">
            <span>
              Showing {(page - 1) * pageSize + 1}–
              {Math.min(page * pageSize, total)} of {total.toLocaleString()}
            </span>
            <div className="flex items-center gap-2">
              <Button
                variant="outline"
                size="sm"
                disabled={page <= 1}
                onClick={() => setPage((p) => Math.max(1, p - 1))}
              >
                <ChevronLeft className="size-4" />
                Previous
              </Button>
              {getPageItems(page, totalPages).map((item, index) =>
                item === "ellipsis" ? (
                  <span
                    key={`ellipsis-${index}`}
                    className="px-1 text-muted-foreground"
                  >
                    …
                  </span>
                ) : (
                  <button
                    key={item}
                    type="button"
                    aria-current={item === page ? "page" : undefined}
                    onClick={() => setPage(item)}
                    className={
                      "h-7 min-w-7 rounded-lg border px-2 text-sm font-medium tabular-nums transition-colors " +
                      (item === page
                        ? "border-primary bg-primary text-primary-foreground"
                        : "bg-background hover:bg-muted")
                    }
                  >
                    {item}
                  </button>
                ),
              )}
              <Button
                variant="outline"
                size="sm"
                disabled={page >= totalPages}
                onClick={() => setPage((p) => p + 1)}
              >
                Next
                <ChevronRight className="size-4" />
              </Button>
            </div>
          </div>
        )}
      </main>

      {selectedWord && (
        <div
          className="fixed inset-0 z-50 flex justify-end bg-black/30"
          onClick={closeWordDetails}
        >
          <aside
            role="dialog"
            aria-modal="true"
            aria-labelledby="word-details-title"
            className="flex h-full w-full max-w-md flex-col overflow-y-auto border-l bg-background shadow-xl"
            onClick={(e) => e.stopPropagation()}
          >
            <div className="sticky top-0 z-10 flex items-start justify-between gap-4 border-b bg-background px-6 py-4">
              <div className="min-w-0">
                <div className="flex items-center gap-1.5">
                  <h2
                    id="word-details-title"
                    className="truncate text-2xl font-semibold tracking-tight"
                  >
                    {selectedWord.lemma}
                  </h2>
                  <Button
                    variant="ghost"
                    size="icon-sm"
                    aria-label={`Pronounce ${selectedWord.lemma}`}
                    title="Pronounce word"
                    onClick={() =>
                      void playSpeech("word", selectedWord.lemma)
                    }
                    className="shrink-0"
                  >
                    {speech?.key === "word" && speech.loading ? (
                      <Loader2 className="size-4 animate-spin" />
                    ) : (
                      <Volume2
                        className={
                          "size-4 " +
                          (speech?.key === "word" ? "text-primary" : "")
                        }
                      />
                    )}
                  </Button>
                </div>
                <div className="mt-1 flex flex-wrap items-center gap-2 text-sm text-muted-foreground">
                  {wordDetails?.phonetic && (
                    <span className="font-mono">/{wordDetails.phonetic}/</span>
                  )}
                  {selectedWord.cefrLevel ? (
                    <span
                      className={
                        "inline-flex rounded-md px-2 py-0.5 text-xs font-medium " +
                        (CEFR_BADGE[selectedWord.cefrLevel] ??
                          "bg-muted text-muted-foreground")
                      }
                    >
                      {selectedWord.cefrLevel}
                    </span>
                  ) : null}
                  <span>{selectedWord.count.toLocaleString()} occurrences</span>
                </div>
              </div>
              <Button
                variant="ghost"
                size="icon-sm"
                aria-label="Close word details"
                onClick={closeWordDetails}
              >
                <X className="size-4" />
              </Button>
            </div>

            {audioError && (
              <p
                role="alert"
                className="border-b px-6 py-2 text-sm text-destructive"
              >
                {audioError}
              </p>
            )}

            <div className="space-y-6 px-6 py-5">
              <section>
                <h3 className="mb-2 text-xs font-medium uppercase tracking-wide text-muted-foreground">
                  Meaning
                </h3>
                {detailsLoading ? (
                  <p className="text-sm text-muted-foreground">
                    <Loader2 className="mr-2 inline size-4 animate-spin" />
                    Looking up...
                  </p>
                ) : detailsError ? (
                  <p className="text-sm text-destructive">{detailsError}</p>
                ) : wordDetails ? (
                  (() => {
                    const translationLines = (wordDetails.translation ?? "")
                      .split("\n")
                      .map((line) => line.trim())
                      .filter(Boolean);
                    const definitionLines = (wordDetails.definition ?? "")
                      .split("\n")
                      .map((line) => line.trim())
                      .filter(Boolean);
                    if (
                      translationLines.length === 0 &&
                      definitionLines.length === 0
                    ) {
                      return (
                        <p className="text-sm text-muted-foreground">
                          No dictionary entry found for this word.
                        </p>
                      );
                    }
                    return (
                      <div className="space-y-3">
                        {translationLines.length > 0 && (
                          <ul className="space-y-1 text-sm leading-relaxed">
                            {translationLines.map((line, index) => (
                              <li key={index}>{line}</li>
                            ))}
                          </ul>
                        )}
                        {definitionLines.length > 0 && (
                          <details
                            open
                            className="group rounded-lg border bg-muted/20 px-3 py-2 text-sm"
                          >
                            <summary className="cursor-pointer select-none text-xs font-medium uppercase tracking-wide text-muted-foreground">
                              English definition
                            </summary>
                            <ul className="mt-2 space-y-1 leading-relaxed">
                              {definitionLines.map((line, index) => (
                                <li key={index}>{line}</li>
                              ))}
                            </ul>
                          </details>
                        )}
                      </div>
                    );
                  })()
                ) : (
                  <p className="text-sm text-muted-foreground">
                    No dictionary entry found for this word.
                  </p>
                )}
              </section>

              <section>
                <h3 className="mb-2 text-xs font-medium uppercase tracking-wide text-muted-foreground">
                  Examples from this book
                </h3>
                {detailsLoading ? (
                  <p className="text-sm text-muted-foreground">
                    <Loader2 className="mr-2 inline size-4 animate-spin" />
                    Loading examples...
                  </p>
                ) : detailsError ? null : wordDetails?.examples &&
                  wordDetails.examples.length > 0 ? (
                  <ol className="space-y-3">
                    {wordDetails.examples.map((example, index) => {
                      const key = `example-${index}`;
                      const active = speech?.key === key;
                      return (
                        <li
                          key={index}
                          className="flex items-start justify-between gap-2 rounded-lg border bg-card px-3.5 py-2.5 text-sm leading-relaxed"
                        >
                          <p className="min-w-0 flex-1">
                            <HighlightedSentence example={example} />
                          </p>
                          <Button
                            variant="ghost"
                            size="icon-xs"
                            aria-label="Pronounce example sentence"
                            title="Pronounce sentence"
                            onClick={() =>
                              void playSpeech(key, example.sentence)
                            }
                            className="mt-0.5 shrink-0"
                          >
                            {active && speech.loading ? (
                              <Loader2 className="size-3.5 animate-spin" />
                            ) : (
                              <Volume2
                                className={
                                  "size-3.5 " +
                                  (active ? "text-primary" : "")
                                }
                              />
                            )}
                          </Button>
                        </li>
                      );
                    })}
                  </ol>
                ) : (
                  <p className="text-sm leading-relaxed text-muted-foreground">
                    No example sentences saved for this book. Re-import the
                    book to collect examples from the original text.
                  </p>
                )}
              </section>
            </div>
          </aside>
        </div>
      )}
    </div>
  );
}
