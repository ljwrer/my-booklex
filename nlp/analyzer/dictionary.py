import gzip
import json
import logging
import os
from collections import OrderedDict

MAX_CACHED_BUCKETS = 4
_buckets = OrderedDict()


def _dictionary_dir() -> str:
    # nlp/analyzer/dictionary.py -> nlp/data/dictionary
    nlp_dir = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
    return os.path.join(nlp_dir, "data", "dictionary")


def _bucket_name(lemma: str) -> str:
    first = lemma[0]
    if "a" <= first <= "z":
        return first
    return "_"


def _load_bucket(bucket: str) -> dict:
    cached = _buckets.get(bucket)
    if cached is not None:
        _buckets.move_to_end(bucket)
        return cached

    entries = {}
    path = os.path.join(_dictionary_dir(), f"{bucket}.jsonl.gz")
    try:
        with gzip.open(path, "rt", encoding="utf-8") as f:
            for line in f:
                line = line.strip()
                if not line:
                    continue
                key, phonetic, translation, definition = json.loads(line)
                entries[key] = (phonetic, translation, definition)
    except FileNotFoundError:
        logging.warning("Dictionary bucket not found: %s", path)
    except Exception:
        logging.exception("Failed to load dictionary bucket %s", path)
        entries = {}

    _buckets[bucket] = entries
    while len(_buckets) > MAX_CACHED_BUCKETS:
        _buckets.popitem(last=False)
    return entries


def lookup_word(lemma: str) -> dict:
    """Look up a normalized lemma in the bundled offline dictionary.

    Missing entries return empty strings rather than an error.
    """
    normalized = lemma.strip().lower()
    phonetic = ""
    translation = ""
    definition = ""

    if normalized:
        entries = _load_bucket(_bucket_name(normalized))
        entry = entries.get(normalized)
        if entry is not None:
            phonetic, translation, definition = entry

    return {
        "lemma": normalized,
        "phonetic": phonetic,
        "translation": translation,
        "definition": definition,
    }
