#!/bin/sh
# run.sh AGENT [++arguments] runs cx-tui with the micro agent AGENT
# (femtoclaw, mimiclaw or zclaw) in this terminal. It puts the agent's port,
# the TUI files and the TUI overrides of cxtui-cx.AGENT in one folder under
# build/cxtui and runs cx there. Live by default, the model requests go
# through backendstore post to BACKEND (http://127.0.0.1:18080). Later
# arguments override the default ones, e.g. ++mode=replay ++tape=FILE.
set -eu
root=$(cd "$(dirname "$0")/.." && pwd)
agent=${1:?usage: run.sh femtoclaw|mimiclaw|zclaw [++arguments]}
shift
[ -d "$root/cxtui-cx.$agent" ] || { echo "run.sh: no agent $agent" >&2; exit 2; }
build=$root/build/microagents
dir=$root/build/cxtui/$agent
export GOWORK=off
[ -x "$build/backendstore" ] || (cd "$root/microagents-cx.tools" && go build -o "$build/backendstore" .)
cx=${CX:-$build/cx}
[ -x "$cx" ] || { GOBIN="$build" go install "github.com/skycoin/skycoin-cx/t11-cx-command-cx@${SKYCOIN_CX_VERSION:-main}" && mv "$build/t11-cx-command-cx" "$build/cx"; }
sh "$root/cxtui-cx.tools/compose.sh" "$agent" "$dir"
cd "$dir"
exec "$cx" --enable=file,net,osproc,compiler,cxir . ++mode=live ++inbound=tui-inbound-none.txt "++client=$build/backendstore" "++backend=${BACKEND:-http://127.0.0.1:18080}" "$@"
