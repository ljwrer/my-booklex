from errors import AnalysisError, FILE_READ_ERROR, TEXT_EXTRACTION_ERROR


def decode_bytes(data: bytes) -> str:
    """Decode text bytes, preferring UTF-8 with sensible fallbacks."""
    if data.startswith(b"\xff\xfe") or data.startswith(b"\xfe\xff"):
        try:
            return data.decode("utf-16")
        except UnicodeDecodeError:
            pass
    for encoding in ("utf-8-sig", "utf-8"):
        try:
            return data.decode(encoding)
        except UnicodeDecodeError:
            continue
    return data.decode("latin-1", errors="replace")


def extract_text(file_path: str) -> str:
    try:
        with open(file_path, "rb") as f:
            data = f.read()
    except OSError as exc:
        raise AnalysisError(FILE_READ_ERROR, f"Could not read file: {exc}") from exc

    try:
        return decode_bytes(data)
    except Exception as exc:
        raise AnalysisError(TEXT_EXTRACTION_ERROR, "Could not extract text from TXT file.") from exc
