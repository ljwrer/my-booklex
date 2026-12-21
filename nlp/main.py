import json
import logging
import os
import sys

# Embeddable Python distributions replace sys.path with a ._pth file, so make
# sure modules next to this script are importable.
_SCRIPT_DIR = os.path.dirname(os.path.abspath(__file__))
if _SCRIPT_DIR not in sys.path:
    sys.path.insert(0, _SCRIPT_DIR)

from analyzer.cefr_lookup import lookup_cefr
from analyzer.dictionary import lookup_word
from analyzer.processor import analyze_text, lemmatize_selection
from errors import (
    AnalysisError,
    INTERNAL_ERROR,
    INVALID_REQUEST,
    NLP_PROCESSING_ERROR,
    NO_WORD_FOUND,
)
from parsers import extract_text

MAX_SELECTION_CHARS = 400


def _error_response(req_id, code: str, message: str) -> dict:
    return {
        "id": req_id,
        "success": False,
        "error": {"code": code, "message": message},
    }


def handle_request(req) -> dict:
    if not isinstance(req, dict):
        raise AnalysisError(INVALID_REQUEST, "Request must be a JSON object.")

    req_id = req.get("id")
    if not isinstance(req_id, str) or not req_id:
        raise AnalysisError(INVALID_REQUEST, "Request id must be a non-empty string.")

    req_type = req.get("type")
    if req_type == "lookup_word":
        lemma = req.get("lemma")
        if not isinstance(lemma, str) or not lemma.strip():
            raise AnalysisError(INVALID_REQUEST, "lemma must be a non-empty string.")
        return {"id": req_id, "success": True, "data": lookup_word(lemma)}

    if req_type == "lookup_selection":
        text = req.get("text")
        if not isinstance(text, str) or not text.strip():
            raise AnalysisError(INVALID_REQUEST, "text must be a non-empty string.")
        if len(text) > MAX_SELECTION_CHARS:
            raise AnalysisError(
                INVALID_REQUEST,
                f"text must be at most {MAX_SELECTION_CHARS} characters.",
            )
        try:
            lemma = lemmatize_selection(text)
        except Exception as exc:
            logging.exception("Selection lemmatization failed")
            raise AnalysisError(
                NLP_PROCESSING_ERROR, f"Selection lemmatization failed: {exc}"
            ) from exc
        if not lemma:
            raise AnalysisError(NO_WORD_FOUND, "No English word found in the selected text.")
        data = lookup_word(lemma)
        data["cefr_level"] = lookup_cefr(data["lemma"])
        return {"id": req_id, "success": True, "data": data}

    if req_type != "analyze_book":
        raise AnalysisError(INVALID_REQUEST, f"Unsupported request type: {req_type!r}")

    file_path = req.get("file_path")
    if not isinstance(file_path, str) or not file_path:
        raise AnalysisError(INVALID_REQUEST, "file_path must be a non-empty string.")

    text = extract_text(file_path)
    try:
        data = analyze_text(text)
    except AnalysisError:
        raise
    except Exception as exc:
        logging.exception("NLP processing failed")
        raise AnalysisError(NLP_PROCESSING_ERROR, f"NLP processing failed: {exc}") from exc

    return {"id": req_id, "success": True, "data": data}


def process_line(line: str) -> dict:
    req_id = None
    try:
        req = json.loads(line)
        if isinstance(req, dict) and isinstance(req.get("id"), str):
            req_id = req.get("id")
        return handle_request(req)
    except json.JSONDecodeError as exc:
        return _error_response(req_id, INVALID_REQUEST, f"Invalid JSON: {exc}")
    except AnalysisError as exc:
        return _error_response(req_id, exc.code, exc.message)
    except Exception as exc:
        logging.exception("Unhandled error while processing request")
        return _error_response(req_id, INTERNAL_ERROR, f"Internal error: {exc}")


def main() -> int:
    logging.basicConfig(stream=sys.stderr, level=logging.WARNING)

    try:
        sys.stdin.reconfigure(encoding="utf-8")
        sys.stdout.reconfigure(encoding="utf-8")
    except AttributeError:
        pass

    for line in sys.stdin:
        line = line.strip()
        if not line:
            continue
        response = process_line(line)
        sys.stdout.write(json.dumps(response, ensure_ascii=False) + "\n")
        sys.stdout.flush()

    return 0


if __name__ == "__main__":
    raise SystemExit(main())
