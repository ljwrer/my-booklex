import logging

import cefrpy

_analyzer = None


def _get_analyzer():
    global _analyzer
    if _analyzer is None:
        _analyzer = cefrpy.CEFRAnalyzer()
    return _analyzer


def lookup_cefr(lemma: str):
    """Look up a CEFR level by normalized lowercase lemma.

    Returns one of "A1".."C2", or None if the lemma is not found.
    """
    try:
        level = _get_analyzer().get_average_word_level_CEFR(lemma)
    except Exception:
        logging.exception("CEFR lookup failed for lemma %r", lemma)
        return None
    if level is None:
        return None
    return getattr(level, "name", str(level))
