# Audit of the failed runs of qwen3-8-27b-error-types and qwen3-6-27b-error-types

This page sorts every failed run of the two Qwen runs by cause. Each failed
run was read from its tape: the stop reason and usage of each reply, and
the judge's note. 40 of 318 qwen3.8-27b runs and 21 of 159 qwen3.6-27b
runs failed.

| Cause | Kind | qwen3.8-27b runs | qwen3.6-27b runs |
|---|---|---|---|
| reply cut at max_tokens 4096 with no text and no tool call, which ended the run, mostly before the program was written | model, under the agents' 4096 token reply limit | 31 | 0 |
| reply cut at max_tokens 4096 after some text or a partial tool call | model, the same limit | 3 | 0 |
| task input data overwritten with test data | model, error type overwrote-input-data | 3 | 7 |
| program wrong: wrong output, or a CX compile or run error | model | 3 | 13 |
| reply with no content and stop reason end_turn, so the agent stopped | model | 0 | 1 |

The 31 empty cut replies each billed 4096 output tokens while their
content was empty. The OpenAI translation keeps only the text and the tool
calls of a reply, so the tokens most likely went to the model's reasoning,
which OpenRouter returns in a separate field. This is an inference from
the usage, not something the tapes show. All 31 are write-script and
write-program tasks. qwen3.6-27b had no cut reply.

No run failed from a harness error after one fix. pi's first smoke run
failed every request with a 502, because serve's OpenAI translation read
the system prompt only as a string and pi sends a list of text blocks.
serve now takes both. The smoke run was recorded again after the fix, and
the full runs came after it.

Replay of every tape gives the recorded verdict, for all 106 port pairs
and 53 pi pairs of each run. One pi run wrote a scratch file to its
private /tmp, which replay used to refuse. Replay now leaves writes to
/tmp out, as the sandbox does.
