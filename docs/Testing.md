# Testing the micro agents

The scripts in `bin/` run the micro agent suite in each form cx can run a
program in. Each builds what it needs and prints one PASS, FAIL or SKIP
line per test. A SKIP names the reason, and no script reports a test it
did not run as passed.

| Script | Form | Needs | Expected |
|---|---|---|---|
| `bin/test-cx-interpreted.sh` | the old loop, the CX interpreter | Go, a C compiler, libcjson | every test passes, see the counts below |
| `bin/test-cx-wasm.sh` | cx built for js/wasm, under Node | Go, Node, a C compiler, libcjson | the same, with the three providers tests skipped |
| `bin/test-cx-ir.sh` | the flat vm (`--executor=vm`) and the vm image (`cx build --target image`) | Go | SKIP for every port, see below |
| `bin/test-cx-llvm.sh` | native code (`cx build --target llvm`) | Go, clang | SKIP for every port, see below |
| `bin/test-android.sh` | the app on the headless Android emulator | Go, docker, a usable `/dev/kvm` | the emulator tests of `tests/`, among them `femtoclaw-replay-in-emulator` |

cx comes from `CX`, or is built from the skycoin-cx checkout in
`SKYCOIN_CX_DIR`, or is installed with `go install` at
`SKYCOIN_CX_VERSION` (main by default):

```
SKYCOIN_CX_DIR=~/skycoin-cx bin/test-cx-interpreted.sh
SKYCOIN_CX_DIR=~/skycoin-cx bin/test-cx-wasm.sh
SKYCOIN_CX_DIR=~/skycoin-cx bin/test-cx-ir.sh
SKYCOIN_CX_DIR=~/skycoin-cx bin/test-cx-llvm.sh
bin/test-android.sh
```

`TESTS=zclaw/pair-` runs only the tests whose name starts with it, in the
interpreted and wasm forms. The runner of those two forms is
`microagents-cx.tools/run-tests.cx` (and its two helper files), a CX
program that reads no environment, so `run-tests.sh` hands it `CX`,
`CX_WASM`, `CC` and `TESTS` as arguments. Go tools run beside it
(`backendstore`, `testgen`), see
[microagents-cx.tools/README.md](../microagents-cx.tools/README.md).

## Expected counts

| Form | femtoclaw | mimiclaw | zclaw | Other | All |
|---|---|---|---|---|---|
| interpreted | 66 | 54 | 173 | go-test, 3 generated-tests checks, 3 providers tests, 50 codingbench tests, one per agent and task | 350 PASS |
| wasm | 66 | 54 | 173 | the same, the 3 providers tests skipped | 347 PASS, 3 SKIP |
| ir | vm and image SKIP | vm and image SKIP | vm and image SKIP | | 6 SKIP |
| llvm | SKIP | SKIP | SKIP | | 3 SKIP |
| android | `femtoclaw-replay-in-emulator` | not on the phone | not on the phone | the other 37 emulator tests of `tests/` | 38 PASS |

An agent's count holds its port-layout check and its tests in
`AGENT-cx.test/`, the generated tests included.

## Why the vm, image and llvm forms skip

The ports keep their state in slices of strings and structs, and call the
file and osproc libraries. The flat vm does not lower slices, so `cx
--executor=vm` stops with "opcode outside subset", and both `cx build
--target image` and `cx build --target llvm` need a program that runs on
the vm and, for llvm, calls no system library. The scripts try each port
for real and print what cx answers. They turn into PASS lines once cx
lowers what the ports use.
