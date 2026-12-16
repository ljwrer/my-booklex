import os
import posixpath
import zipfile
import xml.etree.ElementTree as ET
from html.parser import HTMLParser

from errors import AnalysisError, FILE_READ_ERROR, TEXT_EXTRACTION_ERROR
from .txt_parser import decode_bytes

# Initial safety limits for untrusted EPUB archives.
MAX_ZIP_ENTRIES = 10_000
MAX_ENTRY_SIZE = 20 * 1024 * 1024
MAX_TOTAL_SIZE = 200 * 1024 * 1024
MAX_XML_SIZE = 20 * 1024 * 1024
MAX_PARSED_FILES = 10_000

_BLOCK_TAGS = {
    "p", "div", "br", "li", "ul", "ol", "tr", "td", "th", "table",
    "h1", "h2", "h3", "h4", "h5", "h6", "section", "article", "blockquote",
    "pre", "hr", "header", "footer", "nav", "aside", "main",
}
_SKIP_TAGS = {"script", "style"}


class _HTMLTextExtractor(HTMLParser):
    def __init__(self):
        super().__init__(convert_charrefs=True)
        self._parts = []
        self._skip_depth = 0

    def handle_starttag(self, tag, attrs):
        tag = tag.lower()
        if tag in _SKIP_TAGS:
            self._skip_depth += 1
        elif tag in _BLOCK_TAGS:
            self._parts.append("\n")

    def handle_startendtag(self, tag, attrs):
        if tag.lower() in _BLOCK_TAGS:
            self._parts.append("\n")

    def handle_endtag(self, tag):
        tag = tag.lower()
        if tag in _SKIP_TAGS and self._skip_depth > 0:
            self._skip_depth -= 1
        elif tag in _BLOCK_TAGS:
            self._parts.append("\n")

    def handle_data(self, data):
        if self._skip_depth == 0:
            self._parts.append(data)

    def get_text(self) -> str:
        return "".join(self._parts)


def _html_to_text(data: bytes) -> str:
    text = decode_bytes(data)
    parser = _HTMLTextExtractor()
    parser.feed(text)
    parser.close()
    return parser.get_text()


def _is_safe_entry_name(name: str) -> bool:
    if not name or name.startswith("/") or name.startswith("\\"):
        return False
    normalized = name.replace("\\", "/")
    return all(part not in ("..",) for part in normalized.split("/"))


def _local_name(tag: str) -> str:
    if "}" in tag:
        return tag.rsplit("}", 1)[1]
    return tag


def _read_zip_entry(zf: zipfile.ZipFile, info: zipfile.ZipInfo, remaining_total: int) -> bytes:
    if info.file_size > MAX_ENTRY_SIZE or info.file_size > remaining_total:
        raise AnalysisError(TEXT_EXTRACTION_ERROR, "EPUB archive exceeds size limits.")
    try:
        with zf.open(info) as f:
            data = f.read(MAX_ENTRY_SIZE + 1)
    except Exception as exc:
        raise AnalysisError(TEXT_EXTRACTION_ERROR, f"Could not read EPUB entry: {exc}") from exc
    if len(data) > MAX_ENTRY_SIZE or len(data) > remaining_total:
        raise AnalysisError(TEXT_EXTRACTION_ERROR, "EPUB archive exceeds size limits.")
    return data


def _parse_xml(zf: zipfile.ZipFile, info: zipfile.ZipInfo, remaining_total: int) -> ET.Element:
    if info.file_size > MAX_XML_SIZE:
        raise AnalysisError(TEXT_EXTRACTION_ERROR, "EPUB XML file exceeds size limit.")
    data = _read_zip_entry(zf, info, remaining_total)
    if len(data) > MAX_XML_SIZE:
        raise AnalysisError(TEXT_EXTRACTION_ERROR, "EPUB XML file exceeds size limit.")
    try:
        # ElementTree does not fetch external resources and rejects undefined
        # entities, so external entity resolution is disabled.
        return ET.fromstring(data)
    except ET.ParseError as exc:
        raise AnalysisError(TEXT_EXTRACTION_ERROR, f"Could not parse EPUB XML: {exc}") from exc


def _spine_documents(zf: zipfile.ZipFile, entries: dict[str, zipfile.ZipInfo], remaining_total: int) -> list[str]:
    """Return document paths in spine order using container.xml + OPF."""
    container_info = entries.get("META-INF/container.xml")
    if container_info is None:
        return []

    container = _parse_xml(zf, container_info, remaining_total)
    opf_path = None
    for elem in container.iter():
        if _local_name(elem.tag) == "rootfile":
            full_path = elem.attrib.get("full-path")
            if full_path:
                opf_path = posixpath.normpath(full_path.replace("\\", "/"))
                break
    if not opf_path or opf_path not in entries:
        return []

    opf = _parse_xml(zf, entries[opf_path], remaining_total)
    opf_dir = posixpath.dirname(opf_path)

    manifest: dict[str, str] = {}
    spine_ids: list[str] = []
    for elem in opf.iter():
        name = _local_name(elem.tag)
        if name == "item":
            item_id = elem.attrib.get("id")
            href = elem.attrib.get("href")
            if item_id and href:
                manifest[item_id] = href
        elif name == "itemref":
            idref = elem.attrib.get("idref")
            if idref:
                spine_ids.append(idref)

    docs: list[str] = []
    for idref in spine_ids:
        href = manifest.get(idref)
        if not href:
            continue
        docs.append(posixpath.normpath(posixpath.join(opf_dir, href)))

    if not docs:
        return []
    return [path for path in docs if path in entries and _is_safe_entry_name(path)]


def extract_text(file_path: str) -> str:
    try:
        archive_size = os.path.getsize(file_path)
    except OSError as exc:
        raise AnalysisError(FILE_READ_ERROR, f"Could not read file: {exc}") from exc

    if archive_size > MAX_TOTAL_SIZE:
        raise AnalysisError(TEXT_EXTRACTION_ERROR, "EPUB archive exceeds size limit.")

    try:
        with zipfile.ZipFile(file_path) as zf:
            infos = zf.infolist()
            if len(infos) > MAX_ZIP_ENTRIES:
                raise AnalysisError(TEXT_EXTRACTION_ERROR, "EPUB contains too many entries.")

            entries: dict[str, zipfile.ZipInfo] = {}
            total_size = 0
            for info in infos:
                if info.is_dir():
                    continue
                name = info.filename.replace("\\", "/")
                if not _is_safe_entry_name(name):
                    raise AnalysisError(TEXT_EXTRACTION_ERROR, "EPUB contains an unsafe entry path.")
                if info.file_size > MAX_ENTRY_SIZE:
                    raise AnalysisError(TEXT_EXTRACTION_ERROR, "EPUB entry exceeds size limit.")
                total_size += info.file_size
                if total_size > MAX_TOTAL_SIZE:
                    raise AnalysisError(TEXT_EXTRACTION_ERROR, "EPUB archive exceeds size limits.")
                entries[name] = info

            remaining_total = MAX_TOTAL_SIZE
            try:
                docs = _spine_documents(zf, entries, remaining_total)
            except AnalysisError:
                raise
            except Exception:
                docs = []

            if not docs:
                docs = sorted(
                    name for name in entries
                    if posixpath.splitext(name)[1].lower() in (".xhtml", ".html", ".htm")
                )
            if not docs:
                raise AnalysisError(TEXT_EXTRACTION_ERROR, "No readable text content found in EPUB.")
            if len(docs) > MAX_PARSED_FILES:
                raise AnalysisError(TEXT_EXTRACTION_ERROR, "EPUB contains too many content files.")

            parts: list[str] = []
            for name in docs:
                info = entries.get(name)
                if info is None:
                    continue
                remaining_total -= info.file_size
                if remaining_total < 0:
                    raise AnalysisError(TEXT_EXTRACTION_ERROR, "EPUB archive exceeds size limits.")
                data = _read_zip_entry(zf, info, remaining_total + info.file_size)
                parts.append(_html_to_text(data))

            text = "\n\n".join(parts)
            if not text.strip():
                raise AnalysisError(TEXT_EXTRACTION_ERROR, "No readable text content found in EPUB.")
            return text
    except AnalysisError:
        raise
    except zipfile.BadZipFile as exc:
        raise AnalysisError(TEXT_EXTRACTION_ERROR, "Invalid EPUB archive.") from exc
    except OSError as exc:
        raise AnalysisError(FILE_READ_ERROR, f"Could not read file: {exc}") from exc
    except Exception as exc:
        raise AnalysisError(TEXT_EXTRACTION_ERROR, f"Could not extract text from EPUB: {exc}") from exc
