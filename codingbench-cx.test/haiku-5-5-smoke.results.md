# Coding benchmark run

Model: anthropic at https://api.anthropic.com/v1/messages, model claude-haiku-5-5
Recorded: 2026-11-29 18:11 UTC
Runs per task: 1, a task counts as solved when 1 of them solve it
Cost: $0.0013 from the usage of the replies

| Task | Tier | Category | Network tag | Agent | Run | Solved | Model turns | Tool calls | Bytes sent | Bytes received | Tokens in | Tokens out | Encode ms | Decode ms | Network ms | Other ms | Wall time | Note |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| write-program-hello | easy | write-program | no | femtoclaw | 1 | yes | 2 | 1 | 17695 | 2847 | 373 | 313 | 20.701 | 12.827 | 2712.294 | 334.420 | 3.3 s |  |
| write-program-hello | easy | write-program | no | mimiclaw | 1 | yes | 2 | 1 | 14861 | 3311 | 373 | 434 | 14.523 | 14.650 | 2965.421 | 306.867 | 3.5 s |  |

| Agent | all | easy | medium | hard | write-program | fix-bug | run-and-debug | organize-files | follow-instructions |
|---|---|---|---|---|---|---|---|---|---|
| femtoclaw | 1 of 1 | 1 of 1 | 0 of 0 | 0 of 0 | 1 of 1 | 0 of 0 | 0 of 0 | 0 of 0 | 0 of 0 |
| mimiclaw | 1 of 1 | 1 of 1 | 0 of 0 | 0 of 0 | 1 of 1 | 0 of 0 | 0 of 0 | 0 of 0 | 0 of 0 |

zclaw is not run: it has no file tools.

summary femtoclaw: solved 1 of 1 tasks; easy 1 of 1, medium 0 of 0, hard 0 of 0; write-program 1 of 1, fix-bug 0 of 0, run-and-debug 0 of 0, organize-files 0 of 0, follow-instructions 0 of 0
summary mimiclaw: solved 1 of 1 tasks; easy 1 of 1, medium 0 of 0, hard 0 of 0; write-program 1 of 1, fix-bug 0 of 0, run-and-debug 0 of 0, organize-files 0 of 0, follow-instructions 0 of 0
