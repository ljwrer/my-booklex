import { useCallback, useEffect, useState } from "react";
import { Link } from "wouter";
import {
  ArrowLeft,
  CheckCircle2,
  KeyRound,
  Loader2,
  XCircle,
} from "lucide-react";
import { LookupController } from "../../../bindings/github.com/ljwrer/my-booklex/internal/app";
import type { LookupSettings } from "../../../bindings/github.com/ljwrer/my-booklex/internal/models";
import { Button } from "@/components/ui/button";

function errorMessage(err: unknown): string {
  const raw =
    err instanceof Error
      ? err.message
      : typeof err === "string"
        ? err
        : "Something went wrong.";
  return raw.replace(/^[A-Z_]+:\s*/, "");
}

function keyFromCode(code: string): string | null {
  if (/^Key[A-Z]$/.test(code)) return code.slice(3);
  if (/^Digit[0-9]$/.test(code)) return code.slice(5);
  if (/^F([1-9]|1[0-2])$/.test(code)) return code;
  return null;
}

export default function Settings() {
  const [settings, setSettings] = useState<LookupSettings | null>(null);
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [recording, setRecording] = useState(false);
  const [recordHint, setRecordHint] = useState<string | null>(null);
  const [requesting, setRequesting] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const loadSettings = useCallback(async () => {
    try {
      const result = await LookupController.GetSettings();
      setSettings(result ?? null);
      setError(null);
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void loadSettings();
  }, [loadSettings]);

  const saveShortcut = useCallback(
    async (accelerator: string) => {
      setSaving(true);
      setError(null);
      setRecordHint(null);
      try {
        await LookupController.SetShortcut(accelerator);
        await loadSettings();
      } catch (err) {
        setError(errorMessage(err));
        await loadSettings();
      } finally {
        setSaving(false);
      }
    },
    [loadSettings],
  );

  useEffect(() => {
    if (!recording) return;
    const onKeyDown = (event: KeyboardEvent) => {
      event.preventDefault();
      event.stopPropagation();
      if (event.repeat) return;
      if (event.key === "Escape") {
        setRecording(false);
        setRecordHint(null);
        return;
      }
      if (["Meta", "Control", "Alt", "Shift", "CapsLock"].includes(event.key)) {
        return;
      }
      const key = keyFromCode(event.code);
      if (!key) {
        setRecordHint("仅支持字母、数字和 F1–F12");
        return;
      }
      if (!event.metaKey && !event.altKey && !event.ctrlKey) {
        setRecordHint("快捷键至少需要包含 ⌘、⌥ 或 ⌃ 之一");
        return;
      }
      const parts: string[] = [];
      if (event.ctrlKey) parts.push("Ctrl");
      if (event.altKey) parts.push("Option");
      if (event.shiftKey) parts.push("Shift");
      if (event.metaKey) parts.push("Cmd");
      parts.push(key);
      setRecording(false);
      void saveShortcut(parts.join("+"));
    };
    window.addEventListener("keydown", onKeyDown, true);
    return () => window.removeEventListener("keydown", onKeyDown, true);
  }, [recording, saveShortcut]);

  const startRecording = () => {
    setError(null);
    setRecordHint(null);
    setRecording(true);
  };

  const cancelRecording = () => {
    setRecording(false);
    setRecordHint(null);
  };

  const requestPermission = async () => {
    setRequesting(true);
    setError(null);
    try {
      await LookupController.RequestAccessibilityPermission();
      await loadSettings();
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setRequesting(false);
    }
  };

  const openSystemSettings = async () => {
    try {
      await LookupController.OpenAccessibilitySettings();
    } catch (err) {
      setError(errorMessage(err));
    }
  };

  return (
    <div className="min-h-screen bg-background text-foreground">
      <header className="border-b">
        <div className="mx-auto flex h-14 max-w-3xl items-center justify-between px-6">
          <Link
            href="/"
            className="flex items-center gap-1.5 text-sm text-muted-foreground transition-colors hover:text-foreground"
          >
            <ArrowLeft className="size-4" />
            Back to books
          </Link>
        </div>
      </header>

      <main className="mx-auto max-w-3xl px-6 py-8">
        <h1 className="text-2xl font-semibold tracking-tight">Settings</h1>

        {error && (
          <div
            role="alert"
            className="mt-4 rounded-lg border border-destructive/30 bg-destructive/10 px-4 py-3 text-sm text-destructive"
          >
            {error}
          </div>
        )}

        <section className="mt-6 rounded-xl border bg-card p-5">
          <h2 className="text-base font-semibold">划词查词</h2>

          {loading ? (
            <p className="mt-3 text-sm text-muted-foreground">
              <Loader2 className="mr-2 inline size-4 animate-spin" />
              Loading...
            </p>
          ) : !settings?.supported ? (
            <p className="mt-3 text-sm leading-relaxed text-muted-foreground">
              当前平台暂不支持划词查词（仅 macOS 支持）。在 macOS
              上，可以在任意应用中选中英文单词后按快捷键弹出释义浮窗。
            </p>
          ) : (
            <>
              <div className="mt-4 flex flex-wrap items-center justify-between gap-3 rounded-lg border bg-background px-4 py-3">
                <div className="min-w-0 flex-1">
                  <p className="text-sm font-medium">划词快捷键</p>
                  <p className="mt-0.5 text-xs leading-relaxed text-muted-foreground">
                    在 Apple Books、Kindle、浏览器、PDF
                    等任意应用中选中英文单词后，按快捷键即可在光标附近弹出释义浮窗。默认快捷键不与
                    Apple Books 默认快捷键冲突，可按需自定义。
                  </p>
                </div>
                <div className="flex shrink-0 items-center gap-2">
                  <kbd className="rounded-lg border bg-muted px-3 py-1.5 font-mono text-sm font-medium">
                    {recording ? "…" : settings.shortcutLabel}
                  </kbd>
                  {recording ? (
                    <Button variant="outline" size="sm" onClick={cancelRecording}>
                      取消
                    </Button>
                  ) : (
                    <Button
                      variant="outline"
                      size="sm"
                      onClick={startRecording}
                      disabled={saving}
                    >
                      {saving ? (
                        <Loader2 className="size-3.5 animate-spin" />
                      ) : null}
                      修改
                    </Button>
                  )}
                </div>
              </div>

              {recording && (
                <div className="mt-2 rounded-lg border border-primary/40 bg-primary/5 px-4 py-3 text-sm">
                  <p className="font-medium">请按下新的快捷键…</p>
                  <p className="mt-0.5 text-xs text-muted-foreground">
                    支持字母、数字和 F1–F12，至少包含 ⌘、⌥ 或 ⌃ 之一。按 Esc 取消。
                  </p>
                  {recordHint && (
                    <p className="mt-1.5 text-xs text-destructive">{recordHint}</p>
                  )}
                </div>
              )}

              {!recording && settings.shortcutError && (
                <div
                  role="alert"
                  className="mt-2 rounded-lg border border-amber-500/40 bg-amber-500/10 px-4 py-3 text-sm text-amber-700"
                >
                  当前快捷键 {settings.shortcutLabel}{" "}
                  未能注册（可能被其它应用占用），请点击「修改」换一个快捷键。
                </div>
              )}

              <p className="mt-3 text-sm leading-relaxed text-muted-foreground">
                浮窗会自动把单词还原成 lemma，显示音标、中英文释义、CEFR
                等级，以及该词在已导入书籍中的出现次数和原书例句，并支持朗读与标记认识/不认识。按{" "}
                <kbd className="rounded border bg-muted px-1.5 py-0.5 font-mono text-xs">
                  Esc
                </kbd>
                、点击关闭按钮或点击浮窗外其它位置即可关闭浮窗。
              </p>

              <div className="mt-4 flex flex-wrap items-center justify-between gap-3 rounded-lg border bg-background px-4 py-3">
                <div className="flex items-center gap-2.5">
                  {settings.accessibilityTrusted ? (
                    <CheckCircle2 className="size-5 text-emerald-600" />
                  ) : (
                    <XCircle className="size-5 text-amber-600" />
                  )}
                  <div>
                    <p className="text-sm font-medium">辅助功能权限</p>
                    <p className="text-xs text-muted-foreground">
                      {settings.accessibilityTrusted
                        ? "已授权，可以读取其它应用中选中的文字。"
                        : "未授权时无法读取选中的文字，请先授予权限。"}
                    </p>
                  </div>
                </div>
                <div className="flex flex-wrap items-center gap-2">
                  {!settings.accessibilityTrusted && (
                    <>
                      <Button
                        size="sm"
                        onClick={() => void requestPermission()}
                        disabled={requesting}
                      >
                        {requesting ? (
                          <Loader2 className="size-3.5 animate-spin" />
                        ) : (
                          <KeyRound className="size-3.5" />
                        )}
                        请求权限
                      </Button>
                      <Button
                        variant="outline"
                        size="sm"
                        onClick={() => void openSystemSettings()}
                      >
                        打开系统设置
                      </Button>
                    </>
                  )}
                  <Button
                    variant="outline"
                    size="sm"
                    onClick={() => void loadSettings()}
                  >
                    刷新状态
                  </Button>
                </div>
              </div>

              <p className="mt-3 text-xs leading-relaxed text-muted-foreground">
                提示：应用重新构建后，macOS 可能会要求重新授予辅助功能权限。在 Apple Books
                中如果通过辅助功能读不到选中文本，会自动回退为复制读取并恢复你的剪贴板。
              </p>
            </>
          )}
        </section>
      </main>
    </div>
  );
}
