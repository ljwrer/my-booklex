from .aggregator import aggregate
from .cefr_lookup import lookup_cefr
from .lemmatizer import lemma_for_token
from .tokenizer import is_eligible_token

CHUNK_MAX_CHARS = 100_000
MAX_EXAMPLES_PER_LEMMA = 3
MAX_EXAMPLE_SENTENCE_CHARS = 400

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


def lemmatize_selection(text: str) -> str:
    """Return the normalized lemma of the first eligible token in text.

    Used for selection lookup: the selected text may contain punctuation,
    capitalization, or surrounding words; the first English token is the word
    to look up. Returns an empty string when no eligible token is found.
    """
    nlp = _get_nlp()
    doc = nlp(text)
    for token in doc:
        if not is_eligible_token(token):
            continue
        lemma = lemma_for_token(token)
        if lemma:
            return lemma
    return ""


def analyze_text(text: str) -> dict:
    """Run the NLP pipeline on extracted text and return the analysis result.

    Alongside lemma counts, up to MAX_EXAMPLES_PER_LEMMA example sentences from
    the original text are collected for each lemma.
    """
    nlp = _get_nlp()
    lemmas = []
    examples = {}

    for chunk in iter_text_chunks(text):
        doc = nlp(chunk)
        for sent in doc.sents:
            sentence = None
            seen_in_sentence = set()
            for token in sent:
                if not is_eligible_token(token):
                    continue
                lemma = lemma_for_token(token)
                if not lemma:
                    continue
                lemmas.append(lemma)

                if lemma in seen_in_sentence:
                    continue
                seen_in_sentence.add(lemma)

                bucket = examples.get(lemma)
                if bucket is not None and len(bucket) >= MAX_EXAMPLES_PER_LEMMA:
                    continue

                if sentence is None:
                    sentence = " ".join(sent.text.split())
                    if not sentence or len(sentence) > MAX_EXAMPLE_SENTENCE_CHARS:
                        sentence = ""
                if not sentence:
                    continue

                if bucket is None:
                    bucket = []
                    examples[lemma] = bucket
                if any(item["sentence"] == sentence for item in bucket):
                    continue
                bucket.append({"sentence": sentence, "match": token.text.strip()})

    return aggregate(lemmas, lookup_cefr, examples)
