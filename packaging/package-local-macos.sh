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

# sherpa-onnx is linked against dylibs with an @rpath install name. Copy them
# next to the executable and add @executable_path so the app finds them in the
# bundle instead of the Go module cache.
sherpa_module="$(cd "$root" && go list -m -f '{{.Dir}}' github.com/k2-fsa/sherpa-onnx-go-macos/v2)"
case "$(uname -m)" in
  arm64) sherpa_arch="aarch64-apple-darwin" ;;
  *) sherpa_arch="x86_64-apple-darwin" ;;
esac
sherpa_lib="$sherpa_module/lib/$sherpa_arch"
cp "$sherpa_lib/libsherpa-onnx-c-api.dylib" "$sherpa_lib/libonnxruntime.dylib" "$app/Contents/MacOS/"
chmod 755 "$app/Contents/MacOS/libsherpa-onnx-c-api.dylib" "$app/Contents/MacOS/libonnxruntime.dylib"
if otool -l "$app/Contents/MacOS/my-booklex" | grep -q "$sherpa_lib"; then
  install_name_tool -delete_rpath "$sherpa_lib" "$app/Contents/MacOS/my-booklex"
fi
if ! otool -l "$app/Contents/MacOS/my-booklex" | grep -q '@executable_path'; then
  install_name_tool -add_rpath @executable_path "$app/Contents/MacOS/my-booklex"
fi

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
