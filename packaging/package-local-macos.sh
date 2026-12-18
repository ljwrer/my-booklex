#!/bin/sh
# Turns the freshly built bin/my-booklex.app into a local-only bundle for this
# dev machine: instead of embedding a full Python runtime, it delegates to the
# project's nlp/.venv; instead of copying the TTS model and sherpa-onnx
# libraries, it links to the project's nlp/data/tts and the Go module cache.
# The distributed builds (CI) still embed everything.
set -eu

app="$1"
root="$(cd "$(dirname "$0")/.." && pwd)"
nlp_dir="$app/Contents/Resources/nlp"

rm -rf "$nlp_dir"
mkdir -p "$nlp_dir/python/bin"

cp "$root/nlp/main.py" "$root/nlp/errors.py" "$nlp_dir/"
cp -R "$root/nlp/analyzer" "$root/nlp/parsers" "$nlp_dir/"
mkdir -p "$nlp_dir/data"
cp -R "$root/nlp/data/dictionary" "$nlp_dir/data/"
find "$nlp_dir" -type d -name '__pycache__' -exec rm -rf {} +

# Point the app at the project's TTS assets instead of copying them. A symlink
# is rejected by codesign inside an app bundle, so use a path file instead.
printf '%s\n' "$root/nlp/data/tts" > "$nlp_dir/data/tts-path"

# The binary built by Go already carries an rpath into the Go module cache for
# the sherpa-onnx dylibs, so no copies are needed in this local bundle.

license_dir="$app/Contents/Resources/licenses"
mkdir -p "$license_dir"
cp "$root/LICENSE" "$root/THIRD_PARTY_NOTICES.md" "$license_dir/"
cp "$root"/licenses/* "$license_dir/"

# Wrapper that runs the project's virtualenv Python. PYTHONDONTWRITEBYTECODE
# keeps __pycache__ out of the bundle so the ad-hoc signature stays valid.
cat > "$nlp_dir/python/bin/python3" <<EOF
#!/bin/sh
PYTHONDONTWRITEBYTECODE=1 exec "$root/nlp/.venv/bin/python" "\$@"
EOF
chmod +x "$nlp_dir/python/bin/python3"

xattr -cr "$app"
codesign --force --deep --sign - "$app"
codesign --verify --deep --strict "$app"
du -sh "$app"
