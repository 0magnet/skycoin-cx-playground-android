# Testing the micro agents

The scripts in `bin/` run the micro agent suite in each form cx can run a
program in. Each builds what it needs and prints one PASS, FAIL or SKIP
line per test. A SKIP names the reason, and no script reports a test it
did not run as passed.

| Script | Form | Needs | Expected |
|---|---|---|---|
| `bin/test-cx-interpreted.sh` | the old loop, the CX interpreter | Go, a C compiler, libcjson | every test passes, see the counts below |
| `bin/test-cx-wasm.sh` | cx built for js/wasm, under Node | Go, Node, a C compiler, libcjson | the same, with the three providers tests skipped |
| `bin/test-cx-ir.sh` | the flat vm (`--executor=vm`) and the vm image (`cx build --target image`) | Go | SKIP for every port and every cx-tui build, see below |
| `bin/test-cx-llvm.sh` | native code (`cx build --target llvm`) | Go, clang | SKIP for every port and every cx-tui build, see below |
| `bin/test-cx-tui.sh` | cx-tui on the old loop, each agent build replaying its tape through the TUI | Go | 3 PASS |
| `bin/test-android.sh` | the app on the headless Android emulator | Go, docker, a usable `/dev/kvm` | the emulator tests of `tests/`, among them `femtoclaw-replay-in-emulator` and the three `cxtui-` tests |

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
| interpreted | 66 | 54 | 173 | go-test, 3 generated-tests checks, 3 providers tests, 986 codingbench tests, one per run, agent and task | 1286 PASS |
| wasm | 66 | 54 | 173 | the same, the 3 providers tests skipped | 1283 PASS, 3 SKIP |
| ir | vm and image SKIP | vm and image SKIP | vm and image SKIP | cx-tui of each agent, vm and image SKIP | 12 SKIP |
| llvm | SKIP | SKIP | SKIP | cx-tui of each agent, SKIP | 6 SKIP |
| android | `femtoclaw-replay-in-emulator`, `cxtui-agent-live-turn-in-emulator` | `cxtui-run-program-in-emulator` | `cxtui-chat-turn-in-emulator` | the other 37 emulator tests of `tests/` | 41 PASS |
| cx-tui | replay through the TUI | the same | the same | | 3 PASS |

An agent's count holds its port-layout check and its tests in
`AGENT-cx.test/`, the generated tests included.

## Coding benchmark metrics

The codingbench tests also measure each harness, so the interpreted and
wasm runs together give the metrics of all three harnesses. Each form
writes `build/microagents/codingbench-scripted-stub-HARNESS-metrics.tsv`
with the rows of the C reference and of its CX form (`cx-old-loop` or
`cx-wasm`). A harness that writes no metrics, or other rounds than the
tape holds, fails its test. `codingbench -mode report` merges the files into
`codingbench-cx.test/scripted-stub.metrics.tsv`, the metrics section of
`scripted-stub.results.md` and `scripted-stub.chart.html`, see
[microagents-cx.tools/README.md](../microagents-cx.tools/README.md).

The same runner replays the recorded model runs. The replay of a run writes
`build/microagents/codingbench-RUN-HARNESS-metrics.tsv`, and
`codingbench -mode report -run RUN` merges it. On 2026-11-29 the runs
`haiku-5-5` and `sonnet-5-5`, 150 recordings each, replayed in both forms
with the port and the C reference agreeing on every one. `codingbench -mode
compare -run models-5-5 -compare haiku-5-5,sonnet-5-5` then writes
`codingbench-cx.test/models-5-5.compare.md` and `.compare.html`, with the
local work per round of each harness on real model traffic. The scripted
stub run is a harness check with scripted answers and stays out of it.

The runs are one-shot since T46: codingbench starts each agent with the
task as `++p=TASK`, and the replay of such a run replays it one-shot and
compares the final report and exit status too. The run
`haiku-5-5-oneshot`, recorded on 2026-11-30, has femtoclaw, mimiclaw and
pi, an external CLI agent harness, on all 31 tasks with claude-haiku-5-5,
93 recordings each, for $0.2582. Its pi runs replay without pi: the
replay applies pi's write and edit calls from the tape and judges the
files again. `codingbench -mode agents -run haiku-5-5-oneshot` writes
`haiku-5-5-oneshot.agents.md` and one PNG chart per measure: tasks solved
per category and per tier, model rounds, tokens and wall time per run.
`scripted-stub` now holds the 31 tasks for all three agents, 93 harness
checks with scripted answers.

`scripted-stub-code-tools` is the same harness check with the code tools
run_cx and check. Each solution gains a run_cx and a check call, and the
replay checks that the port and the C reference take the same tool outputs
from the tape and send byte identical requests. It adds 93 tests, see
[microagents-cx.tools/README.md](../microagents-cx.tools/README.md).

The runs `haiku-5-5-feedback-none`, `haiku-5-5-feedback-run-cx` and
`haiku-5-5-feedback-run-cx-check`, recorded on 2026-11-30 with
claude-haiku-5-5, replay the same way, 93 tests each. The two runs with
code tools replay every run_cx and check call from the tape, and the port
and the C reference agree on each. `codingbench -mode conditions` compares
them in `codingbench-cx.test/haiku-5-5-feedback.conditions.md`.

The scripted runs `scripted-stub-error-types` and
`scripted-stub-error-types-code-tools` hold the 22 tasks made for one
error type each, 66 tests each. Their replay also judges each task's
negative control, `TASK.wrong.json`, which must fail its checks.

The runs `haiku-5-5-error-types`, 53 tasks, and `sonnet-5-5-error-types`,
11 of the new tasks, recorded on 2026-12-01 with run_cx and check and two
runs per task, add 159 and 33 tests. `codingbench -mode conditions -vary
model` compares them in
`codingbench-cx.test/models-5-5-error-types.conditions.md`.

## Which test groups need the network

Every test replays, so no test needs a network to run. A model request is
answered from the tape or from a store filled from it, and the C
reference reaches that store on 127.0.0.1. The table says which groups
exercise a network tool of the agent, which matters when they are
recorded again.

| Group | Network tool in the tests | Needs a network to record |
|---|---|---|
| femtoclaw, all groups | none. `get_current_time` reads the host clock, and no test calls `web_search` | no, only the stub on 127.0.0.1:18080 |
| mimiclaw `before-after`, `replay-determinism`, `replay-detects-divergence`, `store-detects-divergence`, `tool-get_current_time`, the 9 `pair-` tests with `get_current_time`, `chain-dates`, `chain-time-from-the-date-header` | `get_current_time`, whose clock fallback sends an HTTP HEAD request (the `net-head` records) | yes, unless the message gives a `[[head ...]]` directive |
| mimiclaw, the other groups | none | no |
| zclaw, all groups | none. Its tools are memory, persona, GPIO, cron and user tools | no |
| providers tests | none, but they record against the stub on 127.0.0.1:18080 | loopback only, and they are skipped on cx.wasm |
| codingbench | none. Every task is tagged `network no` in its meta.txt | loopback only |

## Why the vm, image and llvm forms skip

The ports keep their state in slices of strings and structs, and call the
file and osproc libraries. The flat vm does not lower slices, so `cx
--executor=vm` stops with "opcode outside subset", and both `cx build
--target image` and `cx build --target llvm` need a program that runs on
the vm and, for llvm, calls no system library. The scripts try each port
for real and print what cx answers. They turn into PASS lines once cx
lowers what the ports use.

cx-tui is one CX source for the app, which interprets it, and for these
native forms, which take the same file set from
`cxtui-cx.tools/compose.sh`. Its builds hold the agent ports, so they stop
at the same place, `len` of a slice in `joinStrings`. The TUI files use
slices and string operations too (`append` of `[]ui8`, `[]str` literals,
`string.StringOfBytes`), so they need the same vm lowering. The scripts
turn these lines into PASS lines too once cx builds them.

## cx-tui and the live model on the phone

`bin/test-cx-tui.sh` replays each agent's `replay-determinism` tape
through cx-tui on the PC: the typed lines are the tape's messages, then
`/run squares.cx.txt`. `tests/cxtui-in-app-runtime` runs the bundled TUI
apps through store and cxrun as the app does, with `app.ModelRequest`
answered in Go, including a turn with a tool call, `/run`, `/cx` and two
apps one after the other.

On the emulator, `backend-stub PORT` in a test's `emulator.txt` runs
`backendstore stub` in the rig container, and the property
`debug.cxplayground.model.backend` points the terminal apps at it as
`http://10.0.2.2:PORT` instead of the saved settings. That keeps the live
model turns deterministic:

| Test | Shows |
|---|---|
| `cxtui-agent-live-turn-in-emulator` | Femtoclaw TUI, one live turn with a `get_current_time` call, two model requests through `app.ModelRequest` |
| `cxtui-run-program-in-emulator` | Mimiclaw TUI, `/programs` and `/run squares.cx.txt` with the compiler library |
| `cxtui-chat-turn-in-emulator` | Zclaw TUI, a chat turn and `/quit` ending the program |
