# Third-Party Notices

My BookLex is licensed under the MIT License (see `LICENSE`). It redistributes
the following third-party components. Their licenses are included in the
`licenses/` directory and/or in the files referenced below.

## Runtime and libraries

| Component | License | Notes |
|---|---|---|
| Wails v3 | MIT | Desktop framework |
| React, React DOM, Vite, Tailwind CSS, wouter, lucide-react, base-ui | MIT / ISC | Frontend dependencies (see their package licenses) |
| Python 3.11 runtime | PSF-2.0 | Bundled in release packages on Windows/macOS |
| spaCy | MIT | https://github.com/explosion/spaCy |
| en_core_web_sm | MIT | https://github.com/explosion/spacy-models |
| cefrpy | MIT | https://pypi.org/project/cefrpy/ |
| sherpa-onnx (C API, Go bindings, prebuilt libraries) | Apache-2.0 | https://github.com/k2-fsa/sherpa-onnx |
| ONNX Runtime | MIT | https://github.com/microsoft/onnxruntime (see `licenses/onnxruntime-LICENSE.txt`) |

## Models and data

| Component | License | Notes |
|---|---|---|
| Kokoro-82M INT8 English model (`kokoro-int8-en-v0_19`) | Apache-2.0 | https://huggingface.co/hexgrad/Kokoro-82M ; ONNX conversion from https://github.com/thewh1teagle/kokoro-onnx (MIT). A copy of the Apache License is in `licenses/Apache-2.0.txt` and in the model directory (`nlp/data/tts/kokoro-int8-en-v0_19/LICENSE`). |
| `lexicon-en-us.txt` | Apache-2.0 | Generated from misaki (https://github.com/hexgrad/misaki) G2P data and distributed with sherpa-onnx. |
| `english-tn` text normalization rules | Apache-2.0 | Distributed in sherpa-onnx's `tts-models` release; license included at `nlp/data/tts/english-tn/LICENSE`. |
| ECDICT offline dictionary | MIT | https://github.com/skywind3000/ECDICT ; license at `nlp/data/dictionary/LICENSE.txt`. |

Note: `espeak-ng` (GPL-3.0) data is intentionally not used or bundled; English
phonemization uses `lexicon-en-us.txt` instead.
