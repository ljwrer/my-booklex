"""Build the compact offline dictionary bundled with the NLP process.

Source: ECDICT (https://github.com/skywind3000/ECDICT, MIT License),
file ``ecdict.csv``.

Usage:
    python3 nlp/tools/build_dictionary.py /path/to/ecdict.csv nlp/data/dictionary

Output: one gzip-compressed JSON Lines file per first character
(``a.jsonl.gz`` .. ``z.jsonl.gz`` plus ``_.jsonl.gz`` for everything else).
Each line is ``[lemma, phonetic, translation, definition]``. Splitting the
dictionary into small bucket files keeps lookup memory usage low: only the
bucket for the requested word's first character is loaded.
"""

import csv
import gzip
import io
import json
import os
import re
import sys

WORD_RE = re.compile(r"[A-Za-z][A-Za-z'’\-\.]*")
MAX_WORD_LENGTH = 64


def clean_text(value: str) -> str:
    if not value:
        return ""
    value = (
        value.replace("\\r\\n", "\n")
        .replace("\\n", "\n")
        .replace("\r\n", "\n")
        .replace("\r", "\n")
    )
    return value.strip()


def bucket_for(word: str) -> str:
    first = word[0]
    if "a" <= first <= "z":
        return first
    return "_"


def build(source_path: str, output_dir: str) -> None:
    entries = {}

    with open(source_path, encoding="utf-8", newline="") as f:
        for row in csv.DictReader(f):
            word = (row.get("word") or "").strip()
            if not word or len(word) > MAX_WORD_LENGTH:
                continue
            if not WORD_RE.fullmatch(word):
                continue

            key = word.lower()
            translation = clean_text(row.get("translation") or "")
            definition = clean_text(row.get("definition") or "")
            if not translation and not definition:
                continue
            phonetic = (row.get("phonetic") or "").strip()

            # Prefer the lowercase headword, then entries with a translation,
            # then dictionary-marked (Oxford/Collins) entries.
            score = 0
            if word == key:
                score += 4
            if translation:
                score += 2
            if definition:
                score += 1
            if row.get("oxford") == "1":
                score += 1
            if row.get("collins") in ("1", "2"):
                score += 1

            previous = entries.get(key)
            if previous is None or score > previous[0]:
                entries[key] = (score, phonetic, translation, definition)

    buckets = {}
    for key in sorted(entries):
        _, phonetic, translation, definition = entries[key]
        buckets.setdefault(bucket_for(key), []).append(
            [key, phonetic, translation, definition]
        )

    os.makedirs(output_dir, exist_ok=True)
    for existing in os.listdir(output_dir):
        if existing.endswith(".jsonl.gz"):
            os.remove(os.path.join(output_dir, existing))

    for bucket, rows in sorted(buckets.items()):
        path = os.path.join(output_dir, f"{bucket}.jsonl.gz")
        with open(path, "wb") as raw:
            with gzip.GzipFile(fileobj=raw, mode="wb", mtime=0, compresslevel=9) as gz:
                with io.TextIOWrapper(gz, encoding="utf-8", newline="\n") as out:
                    for row in rows:
                        out.write(
                            json.dumps(
                                row, ensure_ascii=False, separators=(",", ":")
                            )
                            + "\n"
                        )

    print(f"dictionary entries: {len(entries)}")
    print(f"buckets: {len(buckets)} -> {output_dir}")


if __name__ == "__main__":
    if len(sys.argv) != 3:
        print(
            "Usage: build_dictionary.py <ecdict.csv> <output_dir>",
            file=sys.stderr,
        )
        raise SystemExit(2)
    build(sys.argv[1], sys.argv[2])
