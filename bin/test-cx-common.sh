# test-cx-common.sh holds what the test-cx- scripts share. It is sourced,
# not run.

# cxBuild sets cx to a native cx: $CX, else one built from SKYCOIN_CX_DIR,
# else one installed with go install at SKYCOIN_CX_VERSION or main.
cxBuild() {
	build=$root/build/microagents
	mkdir -p "$build"
	if [ -n "${CX:-}" ]; then
		cx=$CX
	elif [ -n "${SKYCOIN_CX_DIR:-}" ]; then
		(cd "$SKYCOIN_CX_DIR" && go build -o "$build/cx" ./t11-cx-command-cx) || exit 1
		cx=$build/cx
	else
		GOBIN="$build" go install "github.com/skycoin/skycoin-cx/t11-cx-command-cx@${SKYCOIN_CX_VERSION:-main}" || exit 1
		mv "$build/t11-cx-command-cx" "$build/cx"
		cx=$build/cx
	fi
}

# firstError prints the first line of a cx error log that is not a warning.
firstError() {
	grep -v '^warning' "$1" | grep -m1 . || echo "no message"
}

# resultReport NAME EXIT OUT EXPECTED ERR prints PASS when the run exited 0
# with the expected bytes, SKIP when cx said the form cannot run the
# program, and FAIL otherwise, which it returns as 1.
resultReport() {
	if [ "$2" -eq 0 ] && cmp -s "$3" "$4"; then
		echo "PASS $1: $(wc -c < "$3") bytes equal to the expected output"
		return 0
	fi
	if grep -q -E 'outside subset|does not lower|not lowered|cannot lower' "$5"; then
		echo "SKIP $1: $(firstError "$5")"
		return 0
	fi
	echo "FAIL $1: exit $2, $(firstError "$5")"
	return 1
}
