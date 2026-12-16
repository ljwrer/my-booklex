def normalize_lemma(value: str) -> str:
    """Normalize a lemma: trim leading/trailing whitespace and Unicode lowercase."""
    if not value:
        return ""
    return value.strip().lower()


def lemma_for_token(token) -> str:
    """Return the normalized lemma for a spaCy token, or empty string if invalid."""
    raw = token.lemma_ if token.lemma_ else token.text
    return normalize_lemma(raw)
