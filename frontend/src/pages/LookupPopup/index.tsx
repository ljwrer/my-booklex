import { useEffect, useState } from "react";
import { Events } from "@wailsio/runtime";
import {
  AlertCircle,
  Check,
  KeyRound,
  Loader2,
  Settings,
  Volume2,
  X,
} from "lucide-react";
import {
  AppService,
  LookupController,
} from "../../../bindings/github.com/ljwrer/my-booklex/internal/app";
import type { LookupState } from "../../../bindings/github.com/ljwrer/my-booklex/internal/models";
import { Button } from "@/components/ui/button";
import {
  CefrBadge,
  HighlightedSentence,
  MeaningContent,
} from "@/components/word";
import { useSpeech } from "@/lib/useSpeech";

function errorText(state: LookupState): string {
  switch (state.errorCode) {
    case "NO_WORD_FOUND":
      return "选中的内容里没有找到英文单词。";
    case "NO_SELECTION":
      return "没有检测到选中的文本。请先在阅读器中选中英文单词，再按快捷键。";
    case "SELECTION_ERROR":
      return `无法读取选中的文本：${state.message}`;
    case "INVALID_INPUT":
      return "选中的文本无法查词。";
    case "NLP_PROCESSING_ERROR":
      return "词形还原失败，请稍后重试。";
    default:
      return state.message || "查词失败，请重试。";
  }
}

export default function LookupPopup() {
  const [state, setState] = useState<LookupState | null>(null);
  const [statusPending, setStatusPending] = useState<string | null>(null);
  const [actionError, setActionError] = useState<string | null>(null);
  const { speech, audioError, playSpeech, stopSpeech } = useSpeech();

  useEffect(() => {
    const off = Events.On("lookup:state", (event) => {
      stopSpeech();
      setActionError(null);
      setStatusPending(null);
      setState(event.data as LookupState);
    });
    LookupController.GetState()
      .then((initial) => {
        if (initial) setState((current) => current ?? initial);
      })
      .catch(() => {
        // Keep waiting for the next pushed state.
      });
    return () => {
      off();
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  useEffect(() => {
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key === "Escape") {
        event.preventDefault();
        void LookupController.Hide();
      }
    };
    window.addEventListener("keydown", onKeyDown);
    return () => {
      window.removeEventListener("keydown", onKeyDown);
    };
  }, []);

  const result = state?.kind === "result" ? state.result : null;

  const toggleStatus = async (target: "known" | "unknown") => {
    if (!result) return;
    const next = result.status === target ? "unmarked" : target;
    setStatusPending(target);
    setActionError(null);
    try {
      await AppService.SetWordStatus(result.lemma, next);
      setState((current) => {
        if (!current?.result || current.result.lemma !== result.lemma) {
          return current;
        }
        return {
          ...current,
          result: { ...current.result, status: next },
        };
      });
    } catch (err) {
      setActionError(err instanceof Error ? err.message : String(err));
    } finally {
      setStatusPending(null);
    }
  };

  return (
    <div className="flex h-screen flex-col bg-background text-foreground">
      {!state || state.kind === "loading" ? (
        <div className="flex flex-1 flex-col items-center justify-center gap-3 px-6 text-center">
          {state?.selectedText ? (
            <p className="max-w-full truncate text-lg font-medium">
              {state.selectedText}
            </p>
          ) : null}
          <p className="flex items-center gap-2 text-sm text-muted-foreground">
            <Loader2 className="size-4 animate-spin" />
            正在查词…
          </p>
          <p className="text-xs text-muted-foreground">按 Esc 关闭</p>
        </div>
      ) : state.kind === "permission" ? (
        <div className="flex flex-1 flex-col items-center justify-center gap-4 px-6 text-center">
          <div className="flex size-11 items-center justify-center rounded-full bg-amber-500/10 text-amber-600">
            <KeyRound className="size-5" />
          </div>
          <div className="space-y-2">
            <h1 className="text-base font-semibold">需要辅助功能权限</h1>
            <p className="text-sm leading-relaxed text-muted-foreground">
              为了读取其它应用里选中的单词，请在“系统设置 → 隐私与安全性 →
              辅助功能”中允许 My BookLex，然后回到阅读器选中单词并再次按快捷键。
            </p>
          </div>
          <div className="flex flex-wrap items-center justify-center gap-2">
            <Button
              size="sm"
              onClick={() => void LookupController.RequestAccessibilityPermission()}
            >
              请求权限
            </Button>
            <Button
              variant="outline"
              size="sm"
              onClick={() => void LookupController.OpenAccessibilitySettings()}
            >
              <Settings className="size-3.5" />
              打开系统设置
            </Button>
          </div>
        </div>
      ) : state.kind === "error" ? (
        <div className="flex flex-1 flex-col">
          <header className="flex items-center justify-between gap-2 border-b px-4 py-2.5">
            <span className="text-sm font-medium text-muted-foreground">
              划词查词
            </span>
            <Button
              variant="ghost"
              size="icon-sm"
              aria-label="关闭"
              title="关闭 (Esc)"
              onClick={() => void LookupController.Hide()}
            >
              <X className="size-4" />
            </Button>
          </header>
          <div className="flex flex-1 flex-col items-center justify-center gap-3 px-6 text-center">
            <AlertCircle className="size-8 text-muted-foreground" />
            {state.selectedText && (
              <p className="max-w-full truncate text-sm text-muted-foreground">
                “{state.selectedText}”
              </p>
            )}
            <p className="text-sm leading-relaxed">{errorText(state)}</p>
          </div>
        </div>
      ) : result ? (
        <>
          <header className="flex items-start justify-between gap-3 border-b px-4 py-3">
            <div className="min-w-0">
              <div className="flex items-center gap-1.5">
                <h1 className="truncate text-xl font-semibold tracking-tight">
                  {result.lemma}
                </h1>
                <Button
                  variant="ghost"
                  size="icon-xs"
                  aria-label={`Pronounce ${result.lemma}`}
                  title="朗读"
                  onClick={() => void playSpeech("word", result.lemma)}
                  className="shrink-0"
                >
                  {speech?.key === "word" && speech.loading ? (
                    <Loader2 className="size-3.5 animate-spin" />
                  ) : (
                    <Volume2
                      className={
                        "size-3.5 " +
                        (speech?.key === "word" ? "text-primary" : "")
                      }
                    />
                  )}
                </Button>
              </div>
              <div className="mt-1 flex flex-wrap items-center gap-2 text-xs text-muted-foreground">
                {result.phonetic && (
                  <span className="font-mono">/{result.phonetic}/</span>
                )}
                <CefrBadge level={result.cefrLevel} />
                {result.selectedText &&
                  result.selectedText.toLowerCase() !== result.lemma && (
                    <span className="max-w-44 truncate">
                      原文：{result.selectedText}
                    </span>
                  )}
              </div>
            </div>
            <Button
              variant="ghost"
              size="icon-sm"
              aria-label="关闭"
              title="关闭 (Esc)"
              onClick={() => void LookupController.Hide()}
            >
              <X className="size-4" />
            </Button>
          </header>

          {audioError && (
            <p
              role="alert"
              className="border-b px-4 py-1.5 text-xs text-destructive"
            >
              {audioError}
            </p>
          )}
          {actionError && (
            <p
              role="alert"
              className="border-b px-4 py-1.5 text-xs text-destructive"
            >
              {actionError}
            </p>
          )}

          <div className="flex-1 space-y-4 overflow-y-auto px-4 py-3">
            <div className="flex flex-wrap items-center gap-2">
              <Button
                size="sm"
                variant={result.status === "known" ? "default" : "outline"}
                disabled={statusPending !== null}
                onClick={() => void toggleStatus("known")}
                className={
                  result.status === "known"
                    ? "bg-emerald-600 text-white hover:bg-emerald-600/90"
                    : ""
                }
              >
                {statusPending === "known" ? (
                  <Loader2 className="size-3.5 animate-spin" />
                ) : (
                  <Check className="size-3.5" />
                )}
                认识
              </Button>
              <Button
                size="sm"
                variant={result.status === "unknown" ? "default" : "outline"}
                disabled={statusPending !== null}
                onClick={() => void toggleStatus("unknown")}
                className={
                  result.status === "unknown"
                    ? "bg-rose-600 text-white hover:bg-rose-600/90"
                    : ""
                }
              >
                {statusPending === "unknown" ? (
                  <Loader2 className="size-3.5 animate-spin" />
                ) : (
                  <X className="size-3.5" />
                )}
                不认识
              </Button>
            </div>

            <section>
              <h2 className="mb-1.5 text-xs font-medium uppercase tracking-wide text-muted-foreground">
                Meaning
              </h2>
              <MeaningContent
                translation={result.translation}
                definition={result.definition}
              />
            </section>

            <section>
              <h2 className="mb-1.5 text-xs font-medium uppercase tracking-wide text-muted-foreground">
                In imported books
              </h2>
              {result.totalCount > 0 ? (
                <div className="space-y-2.5">
                  <p className="text-sm text-muted-foreground">
                    共出现{" "}
                    <span className="font-medium text-foreground">
                      {result.totalCount.toLocaleString()}
                    </span>{" "}
                    次
                    {result.books && result.books.length > 0
                      ? `，涉及 ${result.books.length} 本书`
                      : ""}
                  </p>
                  {result.books && result.books.length > 0 && (
                    <ul className="space-y-1">
                      {result.books.map((book) => (
                        <li
                          key={book.bookId}
                          className="flex items-center justify-between gap-3 text-sm"
                        >
                          <span className="truncate">{book.title}</span>
                          <span className="shrink-0 tabular-nums text-muted-foreground">
                            ×{book.count.toLocaleString()}
                          </span>
                        </li>
                      ))}
                    </ul>
                  )}
                  {result.examples && result.examples.length > 0 && (
                    <ol className="space-y-2">
                      {result.examples.map((example, index) => {
                        const key = `example-${index}`;
                        const active = speech?.key === key;
                        return (
                          <li
                            key={index}
                            className="flex items-start justify-between gap-2 rounded-lg border bg-card px-3 py-2 text-sm leading-relaxed"
                          >
                            <div className="min-w-0 flex-1">
                              <p>
                                <HighlightedSentence example={example} />
                              </p>
                              {example.bookTitle && (
                                <p className="mt-1 text-xs text-muted-foreground">
                                  {example.bookTitle}
                                </p>
                              )}
                            </div>
                            <Button
                              variant="ghost"
                              size="icon-xs"
                              aria-label="Pronounce example sentence"
                              title="朗读例句"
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
                  )}
                </div>
              ) : (
                <p className="text-sm text-muted-foreground">
                  在已导入的书籍中没有出现。
                </p>
              )}
            </section>
          </div>
        </>
      ) : null}
    </div>
  );
}
