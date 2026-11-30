#!/bin/sh
# test-cx-tui.sh runs cx-tui on the PC with the CX interpreter, for each
# micro agent. The TUI replays the agent's replay-determinism tape, typed
# one line per recorded message on its terminal input, then runs the
# squares example with /run. Its output must equal
# cxtui-cx.test/AGENT-replay.expected-output.txt. UPDATE=1 rewrites those.
set -u
root=$(cd "$(dirname "$0")/.." && pwd)
. "$root/bin/test-cx-common.sh"
cxBuild
work=$build/cxtui-test
failed=0
for agent in femtoclaw mimiclaw zclaw; do
	run=$work/$agent
	rm -rf "$run"
	sh "$root/cxtui-cx.tools/compose.sh" "$agent" "$run" || exit 1
	cp "$root/$agent-cx.test/replay-determinism.tape.txt" "$run/tape.txt"
	awk -F'\t' '$1 == "inbound" { print $NF }' "$run/tape.txt" > "$run/typed.txt"
	echo "/run squares.cx.txt" >> "$run/typed.txt"
	expected=$root/cxtui-cx.test/$agent-replay.expected-output.txt
	(cd "$run" && "$cx" --enable=file,net,osproc,compiler,cxir . ++mode=replay ++tape=tape.txt < typed.txt > out.txt 2> err.txt)
	code=$?
	if [ "${UPDATE:-}" = 1 ] && [ $code -eq 0 ]; then
		cp "$run/out.txt" "$expected"
	fi
	resultReport "cxtui/$agent" $code "$run/out.txt" "$expected" "$run/err.txt" || failed=1
done
exit $failed
