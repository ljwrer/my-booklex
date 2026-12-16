def is_eligible_token(token) -> bool:
    """Return True if a spaCy token should participate in statistics.

    Excludes whitespace, punctuation, pure numbers, pure symbols, and tokens
    without any letter. Tokens containing an apostrophe (e.g. contractions)
    are kept when they contain letters; hyphenated words are already split by
    spaCy's tokenizer.
    """
    if token.is_space:
        return False
    return any(ch.isalpha() for ch in token.text)
