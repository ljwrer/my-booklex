from collections import Counter
from typing import Callable, Iterable, Optional


def aggregate(
    lemmas: Iterable[str],
    cefr_lookup: Callable[[str], Optional[str]],
    examples: Optional[dict] = None,
) -> dict:
    """Aggregate normalized lemmas into the analysis result structure."""
    counts = Counter(lemmas)
    examples = examples or {}
    words = [
        {
            "lemma": lemma,
            "cefr_level": cefr_lookup(lemma),
            "count": count,
            "examples": examples.get(lemma, []),
        }
        for lemma, count in counts.items()
    ]
    # Deterministic order: most frequent first, then alphabetical.
    words.sort(key=lambda w: (-w["count"], w["lemma"]))

    return {
        "word_count": sum(counts.values()),
        "unique_lemma_count": len(counts),
        "words": words,
    }
