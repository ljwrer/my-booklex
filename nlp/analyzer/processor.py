from .aggregator import aggregate
from .cefr_lookup import lookup_cefr
from .lemmatizer import lemma_for_token
from .tokenizer import is_eligible_token

CHUNK_MAX_CHARS = 100_000

_nlp = None


def _get_nlp():
    global _nlp
    if _nlp is None:
        import spacy

        _nlp = spacy.load("en_core_web_sm")
    return _nlp


def _split_long_line(line: str, max_chars: int):
    buf = []
    size = 0
    for word in line.split(" "):
        if size + len(word) + 1 > max_chars and buf:
            yield " ".join(buf)
            buf = []
            size = 0
        buf.append(word)
        size += len(word) + 1
    if buf:
        yield " ".join(buf)


def iter_text_chunks(text: str, max_chars: int = CHUNK_MAX_CHARS):
    """Split text into paragraph-preserving chunks for spaCy."""
    buf = []
    size = 0
    for line in text.splitlines():
        if len(line) > max_chars:
            if buf:
                yield "\n".join(buf)
                buf = []
                size = 0
            yield from _split_long_line(line, max_chars)
            continue
        if size + len(line) + 1 > max_chars and buf:
            yield "\n".join(buf)
            buf = []
            size = 0
        buf.append(line)
        size += len(line) + 1
    if buf:
        yield "\n".join(buf)


def analyze_text(text: str) -> dict:
    """Run the NLP pipeline on extracted text and return the analysis result."""
    nlp = _get_nlp()
    lemmas = []

    for chunk in iter_text_chunks(text):
        doc = nlp(chunk)
        for token in doc:
            if not is_eligible_token(token):
                continue
            lemma = lemma_for_token(token)
            if not lemma:
                continue
            lemmas.append(lemma)

    return aggregate(lemmas, lookup_cefr)
