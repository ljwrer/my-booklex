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
  if (err instanceof Error) return err.message;
  if (typeof err === "string") return err;
  return "Something went wrong.";
}

export default function Settings() {
  const [settings, setSettings] = useState<LookupSettings | null>(null);
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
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

  const toggleEnabled = async () => {
    if (!settings) return;
    setSaving(true);
    setError(null);
    try {
      await LookupController.SetEnabled(!settings.enabled);
      await loadSettings();
    } catch (err) {
      setError(errorMessage(err));
      await loadSettings();
    } finally {
      setSaving(false);
    }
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
              当前平台暂不支持自动划词查词（仅 macOS 支持）。在 macOS
              上开启后，可以在任意应用中选中英文单词，自动弹出释义浮窗。
            </p>
          ) : (
            <>
              <div className="mt-4 flex items-start justify-between gap-4 rounded-lg border bg-background px-4 py-3">
                <div>
                  <p className="text-sm font-medium">开启自动划词查词</p>
                  <p className="mt-0.5 text-xs leading-relaxed text-muted-foreground">
                    开启后无需快捷键：在 Apple Books、Kindle、浏览器、PDF
                    等任意应用中用鼠标拖选或双击选中英文单词，松开鼠标即自动在光标附近弹出释义浮窗。
                  </p>
                </div>
                <button
                  type="button"
                  role="switch"
                  aria-checked={settings.enabled}
                  aria-label="开启自动划词查词"
                  disabled={saving}
                  onClick={() => void toggleEnabled()}
                  className={
                    "relative mt-0.5 inline-flex h-6 w-11 shrink-0 items-center rounded-full border transition-colors focus-visible:outline-none focus-visible:ring-3 focus-visible:ring-ring/50 disabled:opacity-50 " +
                    (settings.enabled
                      ? "border-primary bg-primary"
                      : "border-border bg-muted")
                  }
                >
                  <span
                    className={
                      "inline-block size-4 rounded-full bg-background shadow transition-transform " +
                      (settings.enabled ? "translate-x-5" : "translate-x-1")
                    }
                  />
                </button>
              </div>

              <p className="mt-3 text-sm leading-relaxed text-muted-foreground">
                浮窗会自动把单词还原成 lemma，显示音标、中英文释义、CEFR
                等级，以及该词在已导入书籍中的出现次数和原书例句，并支持朗读与标记认识/不认识。按{" "}
                <kbd className="rounded border bg-muted px-1.5 py-0.5 font-mono text-xs">
                  Esc
                </kbd>
                、点击关闭按钮或切回其它窗口即可关闭浮窗。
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
                提示：应用重新构建后，macOS 可能会要求重新授予辅助功能权限。划词通过鼠标松开事件触发，键盘选中文本不会自动弹窗。
              </p>
            </>
          )}
        </section>
      </main>
    </div>
  );
}
