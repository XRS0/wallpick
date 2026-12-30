#!/bin/sh
set -eu
cd "$(dirname "$0")"
mkdir -p site
GOROOT=$(go env GOROOT)
cp "$GOROOT/LICENSE" site/GO-LICENSE.txt
runtime="$GOROOT/lib/wasm/wasm_exec.js"
if [ ! -f "$runtime" ]; then runtime="$GOROOT/misc/wasm/wasm_exec.js"; fi
cp "$runtime" site/
cp index.html app.js style.css *.woff2 FONTS.txt site/
GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o site/engine.wasm .
