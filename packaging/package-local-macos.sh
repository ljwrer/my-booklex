#!/bin/sh
# Turns the freshly built bin/my-booklex.app into a local-only bundle for this
# dev machine: instead of embedding a full Python runtime, it delegates to the
# project's nlp/.venv. The distributed builds (CI) still embed Python.
set -eu

app="$1"
root="$(cd "$(dirname "$0")/.." && pwd)"
nlp_dir="$app/Contents/Resources/nlp"

rm -rf "$nlp_dir"
mkdir -p "$nlp_dir/python/bin"

cp "$root/nlp/main.py" "$root/nlp/errors.py" "$nlp_dir/"
cp -R "$root/nlp/analyzer" "$root/nlp/parsers" "$root/nlp/data" "$nlp_dir/"
find "$nlp_dir" -type d -name '__pycache__' -exec rm -rf {} +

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
