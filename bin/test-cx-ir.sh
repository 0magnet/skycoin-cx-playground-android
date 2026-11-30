#!/bin/sh
# test-cx-ir.sh runs the micro agent ports in the vm forms of cx: the flat
# vm (cx --executor=vm) and the image the vm runs on a microcontroller (cx
# build --target image). Each port replays its replay-determinism tape, and
# a form that cannot take a port prints SKIP with the reason cx gives. Only
# a replay that prints the expected bytes is a PASS.
set -u
root=$(cd "$(dirname "$0")/.." && pwd)
. "$root/bin/test-cx-common.sh"
cxBuild
work=$build/ir
failed=0
for agent in femtoclaw mimiclaw zclaw; do
	run=$work/$agent
	rm -rf "$run"; mkdir -p "$run"
	cp "$root/$agent-cx.test/replay-determinism.tape.txt" "$run/tape.txt"
	expected=$root/$agent-cx.test/replay-determinism.expected-output.txt
	(cd "$run" && "$cx" --executor=vm --enable=file,net,osproc "$root/$agent-cx" ++mode=replay ++tape=tape.txt > out.txt 2> err.txt)
	resultReport "$agent/vm" $? "$run/out.txt" "$expected" "$run/err.txt" || failed=1
	(cd "$run" && "$cx" build --target image --enable=file,net,osproc "$root/$agent-cx" -o "$run/$agent.cximage" > build.txt 2>&1)
	if [ $? -eq 0 ]; then
		echo "FAIL $agent/image: the image was built, but this script has no image runner to replay it with"
		failed=1
	else
		echo "SKIP $agent/image: $(firstError "$run/build.txt")"
	fi
done
# cx-tui, the TUI of the CX Playground app, is one CX source for the app and
# for these native forms. Each agent build replays as bin/test-cx-tui.sh does.
for agent in femtoclaw mimiclaw zclaw; do
	run=$work/cxtui-$agent
	rm -rf "$run"
	sh "$root/cxtui-cx.tools/compose.sh" "$agent" "$run" || exit 1
	cp "$root/$agent-cx.test/replay-determinism.tape.txt" "$run/tape.txt"
	awk -F'\t' '$1 == "inbound" { print $NF }' "$run/tape.txt" > "$run/typed.txt"
	echo "/run squares.cx.txt" >> "$run/typed.txt"
	expected=$root/cxtui-cx.test/$agent-replay.expected-output.txt
	(cd "$run" && "$cx" --executor=vm --enable=file,net,osproc,compiler,cxir . ++mode=replay ++tape=tape.txt < typed.txt > out.txt 2> err.txt)
	resultReport "cxtui/$agent/vm" $? "$run/out.txt" "$expected" "$run/err.txt" || failed=1
	(cd "$run" && "$cx" build --target image --enable=file,net,osproc,compiler,cxir . -o "$run/cxtui.cximage" > build.txt 2>&1)
	if [ $? -eq 0 ]; then
		echo "FAIL cxtui/$agent/image: the image was built, but this script has no image runner to replay it with"
		failed=1
	else
		echo "SKIP cxtui/$agent/image: $(firstError "$run/build.txt")"
	fi
done
exit $failed
