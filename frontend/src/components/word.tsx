import type { LemmaExample } from "../../bindings/github.com/ljwrer/my-booklex/internal/models";

export const CEFR_BADGE: Record<string, string> = {
  A1: "bg-emerald-100 text-emerald-800",
  A2: "bg-teal-100 text-teal-800",
  B1: "bg-sky-100 text-sky-800",
  B2: "bg-indigo-100 text-indigo-800",
  C1: "bg-purple-100 text-purple-800",
  C2: "bg-rose-100 text-rose-800",
};

export function CefrBadge({ level }: { level: string | null | undefined }) {
  if (!level) return null;
  return (
    <span
      className={
        "inline-flex rounded-md px-2 py-0.5 text-xs font-medium " +
        (CEFR_BADGE[level] ?? "bg-muted text-muted-foreground")
      }
    >
      {level}
    </span>
  );
}

export function findWordMatchIndex(sentence: string, match: string): number {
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

export function HighlightedSentence({
  example,
}: {
  example: Pick<LemmaExample, "sentence" | "match">;
}) {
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

function splitLines(value: string | null | undefined): string[] {
  return (value ?? "")
    .split("\n")
    .map((line) => line.trim())
    .filter(Boolean);
}

export function MeaningContent({
  translation,
  definition,
}: {
  translation: string | null | undefined;
  definition: string | null | undefined;
}) {
  const translationLines = splitLines(translation);
  const definitionLines = splitLines(definition);
  if (translationLines.length === 0 && definitionLines.length === 0) {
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
}
