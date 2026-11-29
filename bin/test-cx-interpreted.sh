#!/bin/sh
# test-cx-interpreted.sh runs the micro agent suite on the old loop, the CX
# interpreter. cx is built from SKYCOIN_CX_DIR when set, else taken from CX,
# else installed with go install. Extra arguments are not used.
set -eu
root=$(cd "$(dirname "$0")/.." && pwd)
exec sh "$root/microagents-cx.tools/run-tests.sh"
