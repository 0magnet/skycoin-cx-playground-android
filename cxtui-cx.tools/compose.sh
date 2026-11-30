#!/bin/sh
# compose.sh AGENT DIR puts the cx-tui build of the micro agent AGENT in DIR:
# the agent's port, the TUI files, the TUI overrides of cxtui-cx.AGENT over
# the port's files of the same name, the empty inbound file and the example
# programs. The app bundle builds the same file set with [include] and
# [override], plus the phone overrides of AGENT-cx.app.
set -eu
root=$(cd "$(dirname "$0")/.." && pwd)
agent=${1:?usage: compose.sh femtoclaw|mimiclaw|zclaw DIR}
dir=${2:?usage: compose.sh femtoclaw|mimiclaw|zclaw DIR}
[ -d "$root/cxtui-cx.$agent" ] || { echo "compose.sh: no agent $agent" >&2; exit 2; }
mkdir -p "$dir"
rm -f "$dir"/*.cx
cp "$root/$agent-cx/"*.cx "$root/cxtui-cx/"*.cx "$dir/"
cp "$root/cxtui-cx.$agent/"*.cx "$dir/"
cp "$root/cxtui-cx/tui-inbound-none.txt" "$root/cxtui-cx.programs/"*.cx.txt "$dir/"
