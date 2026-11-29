#!/bin/sh
# test-cx-wasm.sh runs the micro agent suite on cx built for js/wasm under
# Node. It builds build/microagents/cx.wasm from SKYCOIN_CX_DIR, or uses
# CX_WASM when that is set. The runner itself runs on native cx, as js/wasm
# cannot start a process, and the providers tests are skipped.
set -eu
root=$(cd "$(dirname "$0")/.." && pwd)
build=$root/build/microagents
mkdir -p "$build"
if [ -z "${CX_WASM:-}" ]; then
	: "${SKYCOIN_CX_DIR:?set SKYCOIN_CX_DIR to a skycoin-cx checkout, or CX_WASM to a cx.wasm}"
	(cd "$SKYCOIN_CX_DIR" && GOOS=js GOARCH=wasm go build -o "$build/cx.wasm" ./t11-cx-command-cx)
	CX_WASM=$build/cx.wasm
fi
command -v node > /dev/null || { echo "SKIP cx.wasm: node is not installed"; exit 1; }
CX=$root/microagents-cx.tools/cx-wasm.sh CX_WASM=$CX_WASM exec sh "$root/microagents-cx.tools/run-tests.sh"
