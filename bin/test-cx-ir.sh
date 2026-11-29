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
	(cd "$run" && "$cx" --executor=vm --enable=file,net,process "$root/$agent-cx" ++mode=replay ++tape=tape.txt > out.txt 2> err.txt)
	resultReport "$agent/vm" $? "$run/out.txt" "$expected" "$run/err.txt" || failed=1
	(cd "$run" && "$cx" build --target image --enable=file,net,process "$root/$agent-cx" -o "$run/$agent.cximage" > build.txt 2>&1)
	if [ $? -eq 0 ]; then
		echo "FAIL $agent/image: the image was built, but this script has no image runner to replay it with"
		failed=1
	else
		echo "SKIP $agent/image: $(firstError "$run/build.txt")"
	fi
done
exit $failed
