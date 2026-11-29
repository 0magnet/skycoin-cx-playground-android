#!/bin/sh
# run-tests.sh builds the rig tools into build/microagents and runs every
# test with run-tests.cx, the test runner in CX.
#
# cx comes from $CX when set, else it is built from the skycoin-cx checkout
# in $SKYCOIN_CX_DIR, else installed with go install at $SKYCOIN_CX_VERSION.
# CX=microagents-cx.tools/cx-wasm.sh with CX_WASM=/path/to/cx.wasm tests
# cx.wasm, and the runner itself then runs on build/microagents/cx, since
# js/wasm cannot start a process. The harnesses of the references need a C
# compiler and libcjson. TESTS runs only the tests whose name starts with
# it, for example TESTS=zclaw/pair-.
#
# This part is shell because cx has to be built before a CX program can run,
# and a CX program cannot read the environment that CC, CX and TESTS are in.
set -eu
root=$(cd "$(dirname "$0")/.." && pwd)
build=$root/build/microagents
mkdir -p "$build"
export GOWORK=off

(cd "$root/microagents-cx.tools" && go build -o "$build/backendstore" .)
for tool in testhost testgen portlayout codingbench; do
	cp "$build/backendstore" "$build/$tool"
done
for agent in femtoclaw mimiclaw zclaw; do
	"$root/$agent-cx.tools/build-reference.sh" "$build"
done

build_cx() {
	if [ -n "${SKYCOIN_CX_DIR:-}" ]; then
		(cd "$SKYCOIN_CX_DIR" && go build -o "$build/cx" ./t11-cx-command-cx)
	else
		GOBIN="$build" go install "github.com/skycoin/skycoin-cx/t11-cx-command-cx@${SKYCOIN_CX_VERSION:-main}"
		mv "$build/t11-cx-command-cx" "$build/cx"
	fi
}
cx_wasm=0
[ -z "${CX_WASM:-}" ] || cx_wasm=1
if [ -z "${CX:-}" ]; then
	build_cx
	CX=$build/cx
fi
case $CX in /*) ;; */*) CX=$(pwd)/$CX ;; esac
runner=$CX
if [ "$cx_wasm" = 1 ]; then
	[ -x "$build/cx" ] || build_cx
	runner=$build/cx
fi

cd "$root"
status=0
"$runner" --enable=file,process microagents-cx.tools/run-tests.cx "++cx=$CX" "++cx-wasm=$cx_wasm" "++tests=${TESTS:-}" \
	2> "$build/run-tests-stderr.txt" || status=$?
[ "$status" -eq 0 ] || grep -v '^warning' "$build/run-tests-stderr.txt" >&2 || true
exit "$status"
