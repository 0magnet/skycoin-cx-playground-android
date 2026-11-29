#!/bin/sh
# test-cx-llvm.sh builds each micro agent port to a native executable with
# cx build --target llvm and replays its replay-determinism tape with it. A
# port cx cannot build prints SKIP with the reason cx gives. Only a replay
# that prints the expected bytes is a PASS. clang comes from CX_CLANG or PATH.
set -u
root=$(cd "$(dirname "$0")/.." && pwd)
. "$root/bin/test-cx-common.sh"
cxBuild
work=$build/llvm
failed=0
for agent in femtoclaw mimiclaw zclaw; do
	run=$work/$agent
	rm -rf "$run"; mkdir -p "$run"
	cp "$root/$agent-cx.test/replay-determinism.tape.txt" "$run/tape.txt"
	expected=$root/$agent-cx.test/replay-determinism.expected-output.txt
	(cd "$run" && "$cx" build --target llvm --enable=file,net,process "$root/$agent-cx" -o "$run/$agent" > build.txt 2>&1)
	if [ $? -ne 0 ]; then
		echo "SKIP $agent/llvm: $(firstError "$run/build.txt")"
		continue
	fi
	(cd "$run" && "./$agent" ++mode=replay ++tape=tape.txt > out.txt 2> err.txt)
	resultReport "$agent/llvm" $? "$run/out.txt" "$expected" "$run/err.txt" || failed=1
done
exit $failed
