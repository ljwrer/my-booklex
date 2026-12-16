from pathlib import Path

from errors import AnalysisError, UNSUPPORTED_FORMAT

from .epub_parser import extract_text as extract_epub_text
from .txt_parser import extract_text as extract_txt_text


def extract_text(file_path: str) -> str:
    """Extract plain text from a supported file (EPUB or TXT)."""
    suffix = Path(file_path).suffix.lower()
    if suffix == ".txt":
        return extract_txt_text(file_path)
    if suffix == ".epub":
        return extract_epub_text(file_path)
    raise AnalysisError(
        UNSUPPORTED_FORMAT,
        f"Unsupported file format: {suffix or '(none)'}",
    )
