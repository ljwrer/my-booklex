#!/usr/bin/env python3
"""Download offline Kokoro TTS assets for My BookLex.

Usage:
    python3 nlp/tools/download_tts.py [output_dir]

Default output directory: nlp/data/tts

Assets come from the sherpa-onnx tts-models release:
https://github.com/k2-fsa/sherpa-onnx/releases/tag/tts-models

The script removes the bundled espeak-ng-data directory from the model
archive because the application uses lexicon-en-us.txt instead.
"""

import os
import shutil
import sys
import tarfile
import urllib.request

BASE_URL = "https://github.com/k2-fsa/sherpa-onnx/releases/download/tts-models/"

MODEL_ARCHIVE = "kokoro-int8-en-v0_19.tar.bz2"
TN_ARCHIVE = "english-tn.tar.bz2"
LEXICON_FILE = "lexicon-en-us.txt"

ARCHIVES = [
    (MODEL_ARCHIVE, "kokoro-int8-en-v0_19/model.int8.onnx"),
    (TN_ARCHIVE, "english-tn/english_tn.fst"),
]


def download(url: str, destination: str) -> None:
    temp_path = destination + ".part"
    print(f"Downloading {url}")
    with urllib.request.urlopen(url) as response, open(temp_path, "wb") as out:
        shutil.copyfileobj(response, out)
    os.replace(temp_path, destination)


def main() -> int:
    default_dir = os.path.join(
        os.path.dirname(os.path.dirname(os.path.abspath(__file__))),
        "data",
        "tts",
    )
    output_dir = os.path.abspath(sys.argv[1] if len(sys.argv) > 1 else default_dir)
    os.makedirs(output_dir, exist_ok=True)

    for archive_name, marker in ARCHIVES:
        marker_path = os.path.join(output_dir, marker)
        if os.path.isfile(marker_path):
            continue
        archive_path = os.path.join(output_dir, archive_name)
        download(BASE_URL + archive_name, archive_path)
        with tarfile.open(archive_path, "r:bz2") as archive:
            archive.extractall(output_dir)
        os.remove(archive_path)

    lexicon_path = os.path.join(output_dir, LEXICON_FILE)
    if not os.path.isfile(lexicon_path):
        download(BASE_URL + LEXICON_FILE, lexicon_path)

    espeak_dir = os.path.join(output_dir, "kokoro-int8-en-v0_19", "espeak-ng-data")
    if os.path.isdir(espeak_dir):
        shutil.rmtree(espeak_dir)

    required = [
        "kokoro-int8-en-v0_19/model.int8.onnx",
        "kokoro-int8-en-v0_19/voices.bin",
        "kokoro-int8-en-v0_19/tokens.txt",
        "lexicon-en-us.txt",
        "english-tn/english_tn.fst",
    ]
    missing = [
        item for item in required if not os.path.isfile(os.path.join(output_dir, item))
    ]
    if missing:
        print("Missing TTS assets after download: " + ", ".join(missing), file=sys.stderr)
        return 1

    print(f"TTS assets ready in {output_dir}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
