# Coding benchmark run

Model: the scripted stub (solution.json of each task) in the anthropic format
Recorded: 2026-11-29 14:03 UTC
Runs per task: 1, a task counts as solved when 1 of them solve it

| Task | Tier | Category | Network tag | Agent | Run | Solved | Model turns | Tool calls | Bytes sent | Bytes received | Tokens in (estimated) | Tokens out (estimated) | Encode ms | Decode ms | Network ms | Other ms | Wall time | Note |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| fix-bug-compile-error-in-three-files | medium | fix-bug | no | femtoclaw | 1 | yes | 4 | 5 | 39093 | 1520 | 9775 | 204 | 32.205 | 10.290 | 729.900 | 646.422 | 1.6 s |  |
| fix-bug-compile-error-in-three-files | medium | fix-bug | no | mimiclaw | 1 | yes | 4 | 5 | 33425 | 1520 | 8358 | 204 | 30.103 | 11.286 | 661.802 | 588.176 | 1.4 s |  |
| fix-bug-greeting-typo | easy | fix-bug | no | femtoclaw | 1 | yes | 2 | 1 | 17814 | 676 | 4454 | 81 | 16.008 | 4.324 | 326.812 | 294.873 | 0.8 s |  |
| fix-bug-greeting-typo | easy | fix-bug | no | mimiclaw | 1 | yes | 2 | 1 | 14980 | 676 | 3746 | 81 | 14.089 | 4.318 | 287.108 | 267.520 | 0.7 s |  |
| fix-bug-max-of-negatives | medium | fix-bug | no | femtoclaw | 1 | yes | 3 | 2 | 28261 | 1009 | 7067 | 121 | 24.465 | 6.737 | 548.758 | 477.559 | 1.2 s |  |
| fix-bug-max-of-negatives | medium | fix-bug | no | mimiclaw | 1 | yes | 3 | 2 | 24010 | 1009 | 6004 | 121 | 22.060 | 6.586 | 467.137 | 432.027 | 1.1 s |  |
| fix-bug-remove-debug-print | easy | fix-bug | no | femtoclaw | 1 | yes | 2 | 1 | 17924 | 706 | 4482 | 89 | 18.913 | 4.271 | 327.153 | 308.820 | 0.8 s |  |
| fix-bug-remove-debug-print | easy | fix-bug | no | mimiclaw | 1 | yes | 2 | 1 | 15090 | 706 | 3773 | 89 | 14.578 | 4.428 | 288.550 | 274.532 | 0.7 s |  |
| fix-bug-sum-off-by-one | easy | fix-bug | no | femtoclaw | 1 | yes | 3 | 2 | 27648 | 999 | 6913 | 118 | 25.202 | 6.620 | 522.773 | 467.955 | 1.2 s |  |
| fix-bug-sum-off-by-one | easy | fix-bug | no | mimiclaw | 1 | yes | 3 | 2 | 23397 | 999 | 5850 | 118 | 22.504 | 6.915 | 437.689 | 393.782 | 1.0 s |  |
| fix-bug-three-bugs-two-files | hard | fix-bug | no | femtoclaw | 1 | yes | 3 | 5 | 32001 | 1820 | 8001 | 323 | 25.353 | 10.998 | 592.673 | 652.318 | 1.4 s |  |
| fix-bug-three-bugs-two-files | hard | fix-bug | no | mimiclaw | 1 | yes | 3 | 5 | 27750 | 1820 | 6939 | 323 | 22.571 | 11.095 | 527.458 | 601.820 | 1.3 s |  |
| follow-instructions-aligned-table | medium | follow-instructions | no | femtoclaw | 1 | yes | 2 | 1 | 19436 | 1031 | 4860 | 170 | 16.890 | 5.863 | 365.255 | 387.548 | 0.9 s |  |
| follow-instructions-aligned-table | medium | follow-instructions | no | mimiclaw | 1 | yes | 2 | 1 | 16602 | 1031 | 4152 | 170 | 14.193 | 6.093 | 303.930 | 340.139 | 0.8 s |  |
| follow-instructions-change-version-only | easy | follow-instructions | no | femtoclaw | 1 | yes | 2 | 1 | 17913 | 677 | 4479 | 81 | 16.862 | 4.270 | 344.091 | 314.782 | 0.8 s |  |
| follow-instructions-change-version-only | easy | follow-instructions | no | mimiclaw | 1 | yes | 2 | 1 | 15079 | 677 | 3770 | 81 | 14.308 | 4.422 | 284.006 | 273.724 | 0.7 s |  |
| follow-instructions-clamp-signature | medium | follow-instructions | no | femtoclaw | 1 | yes | 3 | 2 | 28772 | 1155 | 7194 | 157 | 24.532 | 7.249 | 519.680 | 503.557 | 1.2 s |  |
| follow-instructions-clamp-signature | medium | follow-instructions | no | mimiclaw | 1 | yes | 3 | 2 | 24521 | 1155 | 6132 | 157 | 23.099 | 7.490 | 457.731 | 464.361 | 1.1 s |  |
| follow-instructions-report-from-spec | hard | follow-instructions | no | femtoclaw | 1 | yes | 3 | 3 | 31046 | 1662 | 7763 | 284 | 24.633 | 11.295 | 582.506 | 581.206 | 1.3 s |  |
| follow-instructions-report-from-spec | hard | follow-instructions | no | mimiclaw | 1 | yes | 3 | 3 | 26795 | 1662 | 6700 | 284 | 22.708 | 9.941 | 491.502 | 526.160 | 1.2 s |  |
| follow-instructions-squares-csv | easy | follow-instructions | no | femtoclaw | 1 | yes | 2 | 1 | 18933 | 912 | 4734 | 140 | 16.006 | 5.428 | 366.587 | 362.793 | 0.9 s |  |
| follow-instructions-squares-csv | easy | follow-instructions | no | mimiclaw | 1 | yes | 2 | 1 | 16099 | 912 | 4026 | 140 | 14.775 | 5.844 | 306.851 | 320.712 | 0.8 s |  |
| organize-files-change-setting-in-config | easy | organize-files | no | femtoclaw | 1 | yes | 2 | 1 | 17981 | 697 | 4496 | 87 | 16.119 | 4.399 | 335.884 | 313.368 | 0.8 s |  |
| organize-files-change-setting-in-config | easy | organize-files | no | mimiclaw | 1 | yes | 2 | 1 | 15147 | 697 | 3787 | 87 | 14.793 | 4.539 | 288.188 | 268.236 | 0.7 s |  |
| organize-files-copy-template | easy | organize-files | no | femtoclaw | 1 | yes | 4 | 3 | 38021 | 1422 | 9507 | 180 | 33.073 | 9.259 | 696.378 | 621.296 | 1.5 s |  |
| organize-files-copy-template | easy | organize-files | no | mimiclaw | 1 | yes | 4 | 3 | 32353 | 1422 | 8089 | 180 | 29.768 | 9.507 | 614.273 | 556.344 | 1.4 s |  |
| organize-files-move-function | medium | organize-files | no | femtoclaw | 1 | yes | 5 | 4 | 50513 | 1807 | 12630 | 233 | 42.638 | 11.716 | 965.145 | 827.736 | 2.0 s |  |
| organize-files-move-function | medium | organize-files | no | mimiclaw | 1 | yes | 5 | 4 | 43428 | 1807 | 10860 | 233 | 37.533 | 12.122 | 828.883 | 718.515 | 1.7 s |  |
| organize-files-rename-global | medium | organize-files | no | femtoclaw | 1 | yes | 3 | 3 | 29194 | 1247 | 7300 | 181 | 25.000 | 8.025 | 543.679 | 508.335 | 1.2 s |  |
| organize-files-rename-global | medium | organize-files | no | mimiclaw | 1 | yes | 3 | 3 | 24943 | 1247 | 6236 | 181 | 21.985 | 8.587 | 485.536 | 440.946 | 1.1 s |  |
| organize-files-split-into-library | hard | organize-files | no | femtoclaw | 1 | yes | 4 | 6 | 46403 | 2242 | 11603 | 385 | 32.389 | 13.519 | 847.884 | 855.837 | 1.9 s |  |
| organize-files-split-into-library | hard | organize-files | no | mimiclaw | 1 | yes | 4 | 6 | 40735 | 2242 | 10186 | 385 | 28.590 | 13.835 | 776.715 | 772.007 | 1.7 s |  |
| run-and-debug-calendar-tests | hard | run-and-debug | no | femtoclaw | 1 | yes | 3 | 4 | 30395 | 1462 | 7600 | 233 | 25.932 | 9.263 | 560.503 | 572.050 | 1.3 s |  |
| run-and-debug-calendar-tests | hard | run-and-debug | no | mimiclaw | 1 | yes | 3 | 4 | 26144 | 1462 | 6537 | 233 | 21.955 | 8.984 | 492.142 | 517.091 | 1.2 s |  |
| run-and-debug-compile-error | easy | run-and-debug | no | femtoclaw | 1 | yes | 3 | 3 | 28896 | 1095 | 7225 | 142 | 31.303 | 8.799 | 547.126 | 522.441 | 1.3 s |  |
| run-and-debug-compile-error | easy | run-and-debug | no | mimiclaw | 1 | yes | 3 | 3 | 24645 | 1095 | 6162 | 142 | 25.744 | 8.479 | 463.545 | 432.779 | 1.1 s |  |
| run-and-debug-failing-self-test | medium | run-and-debug | no | femtoclaw | 1 | yes | 3 | 3 | 29759 | 1134 | 7441 | 152 | 23.991 | 7.350 | 557.307 | 547.630 | 1.3 s |  |
| run-and-debug-failing-self-test | medium | run-and-debug | no | mimiclaw | 1 | yes | 3 | 3 | 25508 | 1134 | 6378 | 152 | 21.121 | 7.414 | 480.467 | 472.151 | 1.1 s |  |
| run-and-debug-index-out-of-range | medium | run-and-debug | no | femtoclaw | 1 | yes | 4 | 3 | 39271 | 1341 | 9819 | 159 | 32.072 | 8.990 | 716.581 | 654.005 | 1.6 s |  |
| run-and-debug-index-out-of-range | medium | run-and-debug | no | mimiclaw | 1 | yes | 4 | 3 | 33603 | 1341 | 8402 | 159 | 30.149 | 9.121 | 639.709 | 561.675 | 1.4 s |  |
| write-program-fizzbuzz | easy | write-program | no | femtoclaw | 1 | yes | 2 | 1 | 18968 | 976 | 4743 | 156 | 16.292 | 5.855 | 351.225 | 372.208 | 0.9 s |  |
| write-program-fizzbuzz | easy | write-program | no | mimiclaw | 1 | yes | 2 | 1 | 16134 | 976 | 4034 | 156 | 14.798 | 5.843 | 321.454 | 313.633 | 0.8 s |  |
| write-program-hello | easy | write-program | no | femtoclaw | 1 | yes | 2 | 1 | 18062 | 718 | 4516 | 92 | 17.953 | 4.681 | 348.665 | 324.985 | 0.8 s |  |
| write-program-hello | easy | write-program | no | mimiclaw | 1 | yes | 2 | 1 | 15228 | 718 | 3808 | 92 | 15.730 | 4.651 | 288.284 | 268.720 | 0.7 s |  |
| write-program-primes-below-30 | medium | write-program | no | femtoclaw | 1 | yes | 2 | 1 | 19414 | 1088 | 4855 | 184 | 18.083 | 6.505 | 365.604 | 393.945 | 0.9 s |  |
| write-program-primes-below-30 | medium | write-program | no | mimiclaw | 1 | yes | 2 | 1 | 16580 | 1088 | 4145 | 184 | 14.169 | 6.989 | 330.803 | 341.815 | 0.8 s |  |
| write-program-sort-ints | hard | write-program | no | femtoclaw | 1 | yes | 2 | 1 | 20855 | 1465 | 5215 | 279 | 17.243 | 8.149 | 384.526 | 469.916 | 1.0 s |  |
| write-program-sort-ints | hard | write-program | no | mimiclaw | 1 | yes | 2 | 1 | 18021 | 1465 | 4506 | 279 | 14.776 | 8.869 | 364.838 | 414.928 | 0.9 s |  |
| write-program-square-function | medium | write-program | no | femtoclaw | 1 | yes | 3 | 4 | 29691 | 1484 | 7424 | 239 | 25.405 | 9.721 | 542.728 | 532.421 | 1.2 s |  |
| write-program-square-function | medium | write-program | no | mimiclaw | 1 | yes | 3 | 4 | 25440 | 1484 | 6361 | 239 | 21.444 | 9.186 | 477.231 | 465.420 | 1.1 s |  |

| Agent | all | easy | medium | hard | write-program | fix-bug | run-and-debug | organize-files | follow-instructions |
|---|---|---|---|---|---|---|---|---|---|
| femtoclaw | 25 of 25 | 10 of 10 | 10 of 10 | 5 of 5 | 5 of 5 | 6 of 6 | 4 of 4 | 5 of 5 | 5 of 5 |
| mimiclaw | 25 of 25 | 10 of 10 | 10 of 10 | 5 of 5 | 5 of 5 | 6 of 6 | 4 of 4 | 5 of 5 | 5 of 5 |

zclaw is not run: it has no file tools.

summary femtoclaw: solved 25 of 25 tasks; easy 10 of 10, medium 10 of 10, hard 5 of 5; write-program 5 of 5, fix-bug 6 of 6, run-and-debug 4 of 4, organize-files 5 of 5, follow-instructions 5 of 5
summary mimiclaw: solved 25 of 25 tasks; easy 10 of 10, medium 10 of 10, hard 5 of 5; write-program 5 of 5, fix-bug 6 of 6, run-and-debug 4 of 4, organize-files 5 of 5, follow-instructions 5 of 5

## Metrics per harness

This section shows what each harness measured on each task. It is written by `codingbench -mode report`, and every row of it, per round as well, is in [scripted-stub.metrics.tsv](scripted-stub.metrics.tsv). The charts are in [scripted-stub.chart.html](scripted-stub.chart.html).

- Encode, decode and network times are measured inside each harness, with clock_gettime in the C references and time.UnixNano in the CX ports. They differ from run to run, so nothing that replay compares holds them.
- Other time is the harness total minus encode, decode and network: tools, files and agent logic. Non-network time is encode, decode and other together. The total starts when the harness starts its agent, so it leaves out the start of cx; wall time in the TSV includes it.
- On cx-wasm the times have a resolution of 1 ms, since time.UnixNano on js/wasm reads the wall clock of Date. A short encode or decode there shows 0 or 1 ms per round.
- Network time of the C reference and of the recording is a real HTTP request through `backendstore post` to a server on the same host, with the start of that process. The CX ports replay their tapes, so their network time is the time to take the reply from the tape. No network is used there.
- The scripted stub has no model. Its token counts are estimates, ceil(bytes / 4) of the request body for input and of the reply's content array for output. They are not real token counts.
- A task is tagged network yes when it needs a network tool such as web_search. 0 of the 25 tasks are.

### Pass rate per model, agent and harness

| Model | Agent | Harness | Solved | Rate | easy | medium | hard |
|---|---|---|---|---|---|---|---|
| scripted-stub | femtoclaw | c-reference | 25 of 25 | 100% | 10 of 10 | 10 of 10 | 5 of 5 |
| scripted-stub | femtoclaw | cx-old-loop | 25 of 25 | 100% | 10 of 10 | 10 of 10 | 5 of 5 |
| scripted-stub | femtoclaw | cx-wasm | 25 of 25 | 100% | 10 of 10 | 10 of 10 | 5 of 5 |
| scripted-stub | femtoclaw | cx-old-loop (record) | 25 of 25 | 100% | 10 of 10 | 10 of 10 | 5 of 5 |
| scripted-stub | mimiclaw | c-reference | 25 of 25 | 100% | 10 of 10 | 10 of 10 | 5 of 5 |
| scripted-stub | mimiclaw | cx-old-loop | 25 of 25 | 100% | 10 of 10 | 10 of 10 | 5 of 5 |
| scripted-stub | mimiclaw | cx-wasm | 25 of 25 | 100% | 10 of 10 | 10 of 10 | 5 of 5 |
| scripted-stub | mimiclaw | cx-old-loop (record) | 25 of 25 | 100% | 10 of 10 | 10 of 10 | 5 of 5 |

### Totals per agent, harness and network tag

| Agent | Harness | Network tag | Runs | Rounds | Tokens in (estimated) | Tokens out (estimated) | Encode ms | Decode ms | Network ms | Non-network ms | Other ms | Total ms |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| femtoclaw | c-reference | yes | 0 | | | | | | | | | |
| femtoclaw | c-reference | no | 25 | 71 | 174096 | 4470 | 7.873 | 1.695 | 365.706 | 154.911 | 145.343 | 520.617 |
| femtoclaw | cx-old-loop | yes | 0 | | | | | | | | | |
| femtoclaw | cx-old-loop | no | 25 | 71 | 174096 | 4470 | 619.448 | 206.699 | 99.378 | 1783.366 | 957.219 | 1882.744 |
| femtoclaw | cx-wasm | yes | 0 | | | | | | | | | |
| femtoclaw | cx-wasm | no | 25 | 71 | 174096 | 4470 | 4011.000 | 1398.000 | 420.000 | 12660.000 | 7251.000 | 13080.000 |
| femtoclaw | cx-old-loop (record) | yes | 0 | | | | | | | | | |
| femtoclaw | cx-old-loop (record) | no | 25 | 71 | 174096 | 4470 | 598.562 | 193.576 | 12989.423 | 13306.144 | 12514.006 | 26295.567 |
| mimiclaw | c-reference | yes | 0 | | | | | | | | | |
| mimiclaw | c-reference | no | 25 | 71 | 148941 | 4470 | 7.536 | 1.694 | 374.425 | 149.494 | 140.264 | 523.919 |
| mimiclaw | cx-old-loop | yes | 0 | | | | | | | | | |
| mimiclaw | cx-old-loop | no | 25 | 71 | 148941 | 4470 | 540.456 | 201.257 | 94.709 | 1675.590 | 933.877 | 1770.299 |
| mimiclaw | cx-wasm | yes | 0 | | | | | | | | | |
| mimiclaw | cx-wasm | no | 25 | 71 | 148941 | 4470 | 3682.000 | 1452.000 | 397.000 | 12521.000 | 7387.000 | 12918.000 |
| mimiclaw | cx-old-loop (record) | yes | 0 | | | | | | | | | |
| mimiclaw | cx-old-loop (record) | no | 25 | 71 | 148941 | 4470 | 527.543 | 196.544 | 11365.832 | 11751.300 | 11027.213 | 23117.132 |

### Per task, agent, run and harness

| Task | Network tag | Agent | Run | Harness | Solved | Rounds | Tokens in (estimated) | Tokens out (estimated) | Encode ms | Decode ms | Network ms | Non-network ms | Other ms | Total ms |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| fix-bug-compile-error-in-three-files | no | femtoclaw | 1 | c-reference | yes | 4 | 9775 | 204 | 0.402 | 0.087 | 17.957 | 8.737 | 8.248 | 26.694 |
| fix-bug-compile-error-in-three-files | no | femtoclaw | 1 | cx-old-loop | yes | 4 | 9775 | 204 | 33.064 | 9.830 | 4.568 | 73.764 | 30.870 | 78.332 |
| fix-bug-compile-error-in-three-files | no | femtoclaw | 1 | cx-wasm | yes | 4 | 9775 | 204 | 268.000 | 88.000 | 20.000 | 623.000 | 267.000 | 643.000 |
| fix-bug-compile-error-in-three-files | no | femtoclaw | 1 | cx-old-loop (record) | yes | 4 | 9775 | 204 | 32.205 | 10.290 | 729.900 | 688.917 | 646.422 | 1418.817 |
| fix-bug-compile-error-in-three-files | no | mimiclaw | 1 | c-reference | yes | 4 | 8358 | 204 | 0.444 | 0.093 | 19.130 | 9.238 | 8.701 | 28.368 |
| fix-bug-compile-error-in-three-files | no | mimiclaw | 1 | cx-old-loop | yes | 4 | 8358 | 204 | 28.429 | 9.602 | 3.120 | 66.329 | 28.298 | 69.449 |
| fix-bug-compile-error-in-three-files | no | mimiclaw | 1 | cx-wasm | yes | 4 | 8358 | 204 | 181.000 | 68.000 | 12.000 | 475.000 | 226.000 | 487.000 |
| fix-bug-compile-error-in-three-files | no | mimiclaw | 1 | cx-old-loop (record) | yes | 4 | 8358 | 204 | 30.103 | 11.286 | 661.802 | 629.565 | 588.176 | 1291.367 |
| fix-bug-greeting-typo | no | femtoclaw | 1 | c-reference | yes | 2 | 4454 | 81 | 0.252 | 0.043 | 9.278 | 6.115 | 5.820 | 15.393 |
| fix-bug-greeting-typo | no | femtoclaw | 1 | cx-old-loop | yes | 2 | 4454 | 81 | 16.935 | 4.188 | 1.719 | 38.229 | 17.106 | 39.948 |
| fix-bug-greeting-typo | no | femtoclaw | 1 | cx-wasm | yes | 2 | 4454 | 81 | 111.000 | 28.000 | 8.000 | 295.000 | 156.000 | 303.000 |
| fix-bug-greeting-typo | no | femtoclaw | 1 | cx-old-loop (record) | yes | 2 | 4454 | 81 | 16.008 | 4.324 | 326.812 | 315.205 | 294.873 | 642.017 |
| fix-bug-greeting-typo | no | mimiclaw | 1 | c-reference | yes | 2 | 3746 | 81 | 0.188 | 0.048 | 11.152 | 5.985 | 5.749 | 17.137 |
| fix-bug-greeting-typo | no | mimiclaw | 1 | cx-old-loop | yes | 2 | 3746 | 81 | 15.488 | 5.529 | 1.668 | 38.855 | 17.838 | 40.523 |
| fix-bug-greeting-typo | no | mimiclaw | 1 | cx-wasm | yes | 2 | 3746 | 81 | 98.000 | 31.000 | 9.000 | 266.000 | 137.000 | 275.000 |
| fix-bug-greeting-typo | no | mimiclaw | 1 | cx-old-loop (record) | yes | 2 | 3746 | 81 | 14.089 | 4.318 | 287.108 | 285.927 | 267.520 | 573.035 |
| fix-bug-max-of-negatives | no | femtoclaw | 1 | c-reference | yes | 3 | 7067 | 121 | 0.327 | 0.077 | 15.093 | 5.878 | 5.474 | 20.971 |
| fix-bug-max-of-negatives | no | femtoclaw | 1 | cx-old-loop | yes | 3 | 7067 | 121 | 25.216 | 7.170 | 1.675 | 64.167 | 31.781 | 65.842 |
| fix-bug-max-of-negatives | no | femtoclaw | 1 | cx-wasm | yes | 3 | 7067 | 121 | 152.000 | 48.000 | 9.000 | 406.000 | 206.000 | 415.000 |
| fix-bug-max-of-negatives | no | femtoclaw | 1 | cx-old-loop (record) | yes | 3 | 7067 | 121 | 24.465 | 6.737 | 548.758 | 508.761 | 477.559 | 1057.519 |
| fix-bug-max-of-negatives | no | mimiclaw | 1 | c-reference | yes | 3 | 6004 | 121 | 0.319 | 0.079 | 14.700 | 5.472 | 5.074 | 20.172 |
| fix-bug-max-of-negatives | no | mimiclaw | 1 | cx-old-loop | yes | 3 | 6004 | 121 | 22.009 | 9.778 | 3.303 | 68.962 | 37.175 | 72.265 |
| fix-bug-max-of-negatives | no | mimiclaw | 1 | cx-wasm | yes | 3 | 6004 | 121 | 138.000 | 42.000 | 10.000 | 375.000 | 195.000 | 385.000 |
| fix-bug-max-of-negatives | no | mimiclaw | 1 | cx-old-loop (record) | yes | 3 | 6004 | 121 | 22.060 | 6.586 | 467.137 | 460.673 | 432.027 | 927.810 |
| fix-bug-remove-debug-print | no | femtoclaw | 1 | c-reference | yes | 2 | 4482 | 89 | 0.290 | 0.050 | 9.481 | 4.873 | 4.533 | 14.354 |
| fix-bug-remove-debug-print | no | femtoclaw | 1 | cx-old-loop | yes | 2 | 4482 | 89 | 15.696 | 4.458 | 1.708 | 38.994 | 18.840 | 40.702 |
| fix-bug-remove-debug-print | no | femtoclaw | 1 | cx-wasm | yes | 2 | 4482 | 89 | 113.000 | 35.000 | 11.000 | 307.000 | 159.000 | 318.000 |
| fix-bug-remove-debug-print | no | femtoclaw | 1 | cx-old-loop (record) | yes | 2 | 4482 | 89 | 18.913 | 4.271 | 327.153 | 332.004 | 308.820 | 659.157 |
| fix-bug-remove-debug-print | no | mimiclaw | 1 | c-reference | yes | 2 | 3773 | 89 | 0.263 | 0.054 | 11.470 | 5.509 | 5.192 | 16.979 |
| fix-bug-remove-debug-print | no | mimiclaw | 1 | cx-old-loop | yes | 2 | 3773 | 89 | 15.021 | 4.285 | 1.707 | 37.739 | 18.433 | 39.446 |
| fix-bug-remove-debug-print | no | mimiclaw | 1 | cx-wasm | yes | 2 | 3773 | 89 | 140.000 | 64.000 | 11.000 | 431.000 | 227.000 | 442.000 |
| fix-bug-remove-debug-print | no | mimiclaw | 1 | cx-old-loop (record) | yes | 2 | 3773 | 89 | 14.578 | 4.428 | 288.550 | 293.538 | 274.532 | 582.088 |
| fix-bug-sum-off-by-one | no | femtoclaw | 1 | c-reference | yes | 3 | 6913 | 118 | 0.319 | 0.082 | 15.152 | 5.083 | 4.682 | 20.235 |
| fix-bug-sum-off-by-one | no | femtoclaw | 1 | cx-old-loop | yes | 3 | 6913 | 118 | 27.083 | 6.613 | 2.612 | 56.092 | 22.396 | 58.704 |
| fix-bug-sum-off-by-one | no | femtoclaw | 1 | cx-wasm | yes | 3 | 6913 | 118 | 165.000 | 43.000 | 12.000 | 409.000 | 201.000 | 421.000 |
| fix-bug-sum-off-by-one | no | femtoclaw | 1 | cx-old-loop (record) | yes | 3 | 6913 | 118 | 25.202 | 6.620 | 522.773 | 499.777 | 467.955 | 1022.550 |
| fix-bug-sum-off-by-one | no | mimiclaw | 1 | c-reference | yes | 3 | 5850 | 118 | 0.380 | 0.094 | 16.823 | 5.456 | 4.982 | 22.279 |
| fix-bug-sum-off-by-one | no | mimiclaw | 1 | cx-old-loop | yes | 3 | 5850 | 118 | 21.833 | 6.413 | 2.199 | 49.127 | 20.881 | 51.326 |
| fix-bug-sum-off-by-one | no | mimiclaw | 1 | cx-wasm | yes | 3 | 5850 | 118 | 216.000 | 60.000 | 11.000 | 487.000 | 211.000 | 498.000 |
| fix-bug-sum-off-by-one | no | mimiclaw | 1 | cx-old-loop (record) | yes | 3 | 5850 | 118 | 22.504 | 6.915 | 437.689 | 423.201 | 393.782 | 860.890 |
| fix-bug-three-bugs-two-files | no | femtoclaw | 1 | c-reference | yes | 3 | 8001 | 323 | 0.324 | 0.071 | 15.703 | 6.501 | 6.106 | 22.204 |
| fix-bug-three-bugs-two-files | no | femtoclaw | 1 | cx-old-loop | yes | 3 | 8001 | 323 | 23.897 | 11.184 | 5.962 | 101.232 | 66.151 | 107.194 |
| fix-bug-three-bugs-two-files | no | femtoclaw | 1 | cx-wasm | yes | 3 | 8001 | 323 | 153.000 | 78.000 | 24.000 | 688.000 | 457.000 | 712.000 |
| fix-bug-three-bugs-two-files | no | femtoclaw | 1 | cx-old-loop (record) | yes | 3 | 8001 | 323 | 25.353 | 10.998 | 592.673 | 688.669 | 652.318 | 1281.342 |
| fix-bug-three-bugs-two-files | no | mimiclaw | 1 | c-reference | yes | 3 | 6939 | 323 | 0.305 | 0.090 | 14.256 | 5.662 | 5.267 | 19.918 |
| fix-bug-three-bugs-two-files | no | mimiclaw | 1 | cx-old-loop | yes | 3 | 6939 | 323 | 21.157 | 10.809 | 5.210 | 97.305 | 65.339 | 102.515 |
| fix-bug-three-bugs-two-files | no | mimiclaw | 1 | cx-wasm | yes | 3 | 6939 | 323 | 148.000 | 79.000 | 23.000 | 704.000 | 477.000 | 727.000 |
| fix-bug-three-bugs-two-files | no | mimiclaw | 1 | cx-old-loop (record) | yes | 3 | 6939 | 323 | 22.571 | 11.095 | 527.458 | 635.486 | 601.820 | 1162.944 |
| follow-instructions-aligned-table | no | femtoclaw | 1 | c-reference | yes | 2 | 4860 | 170 | 0.246 | 0.117 | 13.664 | 4.799 | 4.436 | 18.463 |
| follow-instructions-aligned-table | no | femtoclaw | 1 | cx-old-loop | yes | 2 | 4860 | 170 | 18.784 | 6.639 | 2.701 | 74.897 | 49.474 | 77.598 |
| follow-instructions-aligned-table | no | femtoclaw | 1 | cx-wasm | yes | 2 | 4860 | 170 | 109.000 | 43.000 | 13.000 | 478.000 | 326.000 | 491.000 |
| follow-instructions-aligned-table | no | femtoclaw | 1 | cx-old-loop (record) | yes | 2 | 4860 | 170 | 16.890 | 5.863 | 365.255 | 410.301 | 387.548 | 775.556 |
| follow-instructions-aligned-table | no | mimiclaw | 1 | c-reference | yes | 2 | 4152 | 170 | 0.220 | 0.051 | 10.041 | 6.464 | 6.193 | 16.505 |
| follow-instructions-aligned-table | no | mimiclaw | 1 | cx-old-loop | yes | 2 | 4152 | 170 | 14.380 | 5.910 | 2.562 | 60.941 | 40.651 | 63.503 |
| follow-instructions-aligned-table | no | mimiclaw | 1 | cx-wasm | yes | 2 | 4152 | 170 | 101.000 | 38.000 | 13.000 | 473.000 | 334.000 | 486.000 |
| follow-instructions-aligned-table | no | mimiclaw | 1 | cx-old-loop (record) | yes | 2 | 4152 | 170 | 14.193 | 6.093 | 303.930 | 360.425 | 340.139 | 664.355 |
| follow-instructions-change-version-only | no | femtoclaw | 1 | c-reference | yes | 2 | 4479 | 81 | 0.260 | 0.061 | 9.921 | 5.638 | 5.317 | 15.559 |
| follow-instructions-change-version-only | no | femtoclaw | 1 | cx-old-loop | yes | 2 | 4479 | 81 | 16.096 | 4.896 | 2.042 | 41.689 | 20.697 | 43.731 |
| follow-instructions-change-version-only | no | femtoclaw | 1 | cx-wasm | yes | 2 | 4479 | 81 | 103.000 | 32.000 | 9.000 | 318.000 | 183.000 | 327.000 |
| follow-instructions-change-version-only | no | femtoclaw | 1 | cx-old-loop (record) | yes | 2 | 4479 | 81 | 16.862 | 4.270 | 344.091 | 335.914 | 314.782 | 680.005 |
| follow-instructions-change-version-only | no | mimiclaw | 1 | c-reference | yes | 2 | 3770 | 81 | 0.188 | 0.038 | 9.876 | 4.639 | 4.413 | 14.515 |
| follow-instructions-change-version-only | no | mimiclaw | 1 | cx-old-loop | yes | 2 | 3770 | 81 | 14.132 | 4.133 | 1.752 | 39.247 | 20.982 | 40.999 |
| follow-instructions-change-version-only | no | mimiclaw | 1 | cx-wasm | yes | 2 | 3770 | 81 | 97.000 | 34.000 | 9.000 | 341.000 | 210.000 | 350.000 |
| follow-instructions-change-version-only | no | mimiclaw | 1 | cx-old-loop (record) | yes | 2 | 3770 | 81 | 14.308 | 4.422 | 284.006 | 292.454 | 273.724 | 576.460 |
| follow-instructions-clamp-signature | no | femtoclaw | 1 | c-reference | yes | 3 | 7194 | 157 | 0.361 | 0.070 | 15.670 | 5.852 | 5.421 | 21.522 |
| follow-instructions-clamp-signature | no | femtoclaw | 1 | cx-old-loop | yes | 3 | 7194 | 157 | 25.247 | 8.607 | 4.765 | 71.247 | 37.393 | 76.012 |
| follow-instructions-clamp-signature | no | femtoclaw | 1 | cx-wasm | yes | 3 | 7194 | 157 | 215.000 | 67.000 | 24.000 | 594.000 | 312.000 | 618.000 |
| follow-instructions-clamp-signature | no | femtoclaw | 1 | cx-old-loop (record) | yes | 3 | 7194 | 157 | 24.532 | 7.249 | 519.680 | 535.338 | 503.557 | 1055.018 |
| follow-instructions-clamp-signature | no | mimiclaw | 1 | c-reference | yes | 3 | 6132 | 157 | 0.281 | 0.071 | 15.112 | 5.791 | 5.439 | 20.903 |
| follow-instructions-clamp-signature | no | mimiclaw | 1 | cx-old-loop | yes | 3 | 6132 | 157 | 22.254 | 7.219 | 4.276 | 63.732 | 34.259 | 68.008 |
| follow-instructions-clamp-signature | no | mimiclaw | 1 | cx-wasm | yes | 3 | 6132 | 157 | 172.000 | 64.000 | 20.000 | 571.000 | 335.000 | 591.000 |
| follow-instructions-clamp-signature | no | mimiclaw | 1 | cx-old-loop (record) | yes | 3 | 6132 | 157 | 23.099 | 7.490 | 457.731 | 494.950 | 464.361 | 952.681 |
| follow-instructions-report-from-spec | no | femtoclaw | 1 | c-reference | yes | 3 | 7763 | 284 | 0.316 | 0.062 | 17.587 | 6.869 | 6.491 | 24.456 |
| follow-instructions-report-from-spec | no | femtoclaw | 1 | cx-old-loop | yes | 3 | 7763 | 284 | 25.895 | 9.960 | 5.456 | 89.771 | 53.916 | 95.227 |
| follow-instructions-report-from-spec | no | femtoclaw | 1 | cx-wasm | yes | 3 | 7763 | 284 | 179.000 | 63.000 | 19.000 | 624.000 | 382.000 | 643.000 |
| follow-instructions-report-from-spec | no | femtoclaw | 1 | cx-old-loop (record) | yes | 3 | 7763 | 284 | 24.633 | 11.295 | 582.506 | 617.134 | 581.206 | 1199.640 |
| follow-instructions-report-from-spec | no | mimiclaw | 1 | c-reference | yes | 3 | 6700 | 284 | 0.302 | 0.062 | 16.064 | 6.523 | 6.159 | 22.587 |
| follow-instructions-report-from-spec | no | mimiclaw | 1 | cx-old-loop | yes | 3 | 6700 | 284 | 26.988 | 9.863 | 4.159 | 91.395 | 54.544 | 95.554 |
| follow-instructions-report-from-spec | no | mimiclaw | 1 | cx-wasm | yes | 3 | 6700 | 284 | 135.000 | 67.000 | 18.000 | 569.000 | 367.000 | 587.000 |
| follow-instructions-report-from-spec | no | mimiclaw | 1 | cx-old-loop (record) | yes | 3 | 6700 | 284 | 22.708 | 9.941 | 491.502 | 558.809 | 526.160 | 1050.311 |
| follow-instructions-squares-csv | no | femtoclaw | 1 | c-reference | yes | 2 | 4734 | 140 | 0.214 | 0.058 | 9.217 | 4.904 | 4.632 | 14.121 |
| follow-instructions-squares-csv | no | femtoclaw | 1 | cx-old-loop | yes | 2 | 4734 | 140 | 21.102 | 8.756 | 3.745 | 74.023 | 44.165 | 77.768 |
| follow-instructions-squares-csv | no | femtoclaw | 1 | cx-wasm | yes | 2 | 4734 | 140 | 100.000 | 46.000 | 12.000 | 393.000 | 247.000 | 405.000 |
| follow-instructions-squares-csv | no | femtoclaw | 1 | cx-old-loop (record) | yes | 2 | 4734 | 140 | 16.006 | 5.428 | 366.587 | 384.227 | 362.793 | 750.814 |
| follow-instructions-squares-csv | no | mimiclaw | 1 | c-reference | yes | 2 | 4026 | 140 | 0.192 | 0.046 | 9.134 | 4.319 | 4.081 | 13.453 |
| follow-instructions-squares-csv | no | mimiclaw | 1 | cx-old-loop | yes | 2 | 4026 | 140 | 14.336 | 5.486 | 2.539 | 53.246 | 33.424 | 55.785 |
| follow-instructions-squares-csv | no | mimiclaw | 1 | cx-wasm | yes | 2 | 4026 | 140 | 92.000 | 37.000 | 12.000 | 377.000 | 248.000 | 389.000 |
| follow-instructions-squares-csv | no | mimiclaw | 1 | cx-old-loop (record) | yes | 2 | 4026 | 140 | 14.775 | 5.844 | 306.851 | 341.331 | 320.712 | 648.182 |
| organize-files-change-setting-in-config | no | femtoclaw | 1 | c-reference | yes | 2 | 4496 | 87 | 0.204 | 0.042 | 11.288 | 5.495 | 5.249 | 16.783 |
| organize-files-change-setting-in-config | no | femtoclaw | 1 | cx-old-loop | yes | 2 | 4496 | 87 | 17.297 | 4.673 | 1.688 | 40.689 | 18.719 | 42.377 |
| organize-files-change-setting-in-config | no | femtoclaw | 1 | cx-wasm | yes | 2 | 4496 | 87 | 113.000 | 36.000 | 6.000 | 303.000 | 154.000 | 309.000 |
| organize-files-change-setting-in-config | no | femtoclaw | 1 | cx-old-loop (record) | yes | 2 | 4496 | 87 | 16.119 | 4.399 | 335.884 | 333.886 | 313.368 | 669.770 |
| organize-files-change-setting-in-config | no | mimiclaw | 1 | c-reference | yes | 2 | 3787 | 87 | 0.229 | 0.040 | 9.920 | 6.265 | 5.996 | 16.185 |
| organize-files-change-setting-in-config | no | mimiclaw | 1 | cx-old-loop | yes | 2 | 3787 | 87 | 15.004 | 4.446 | 1.617 | 37.160 | 17.710 | 38.777 |
| organize-files-change-setting-in-config | no | mimiclaw | 1 | cx-wasm | yes | 2 | 3787 | 87 | 99.000 | 31.000 | 6.000 | 290.000 | 160.000 | 296.000 |
| organize-files-change-setting-in-config | no | mimiclaw | 1 | cx-old-loop (record) | yes | 2 | 3787 | 87 | 14.793 | 4.539 | 288.188 | 287.568 | 268.236 | 575.756 |
| organize-files-copy-template | no | femtoclaw | 1 | c-reference | yes | 4 | 9507 | 180 | 0.384 | 0.075 | 26.968 | 6.180 | 5.721 | 33.148 |
| organize-files-copy-template | no | femtoclaw | 1 | cx-old-loop | yes | 4 | 9507 | 180 | 34.846 | 9.641 | 3.662 | 71.330 | 26.843 | 74.992 |
| organize-files-copy-template | no | femtoclaw | 1 | cx-wasm | yes | 4 | 9507 | 180 | 199.000 | 64.000 | 14.000 | 468.000 | 205.000 | 482.000 |
| organize-files-copy-template | no | femtoclaw | 1 | cx-old-loop (record) | yes | 4 | 9507 | 180 | 33.073 | 9.259 | 696.378 | 663.628 | 621.296 | 1360.006 |
| organize-files-copy-template | no | mimiclaw | 1 | c-reference | yes | 4 | 8089 | 180 | 0.346 | 0.086 | 18.316 | 4.967 | 4.535 | 23.283 |
| organize-files-copy-template | no | mimiclaw | 1 | cx-old-loop | yes | 4 | 8089 | 180 | 28.051 | 8.642 | 3.997 | 62.777 | 26.084 | 66.774 |
| organize-files-copy-template | no | mimiclaw | 1 | cx-wasm | yes | 4 | 8089 | 180 | 262.000 | 94.000 | 21.000 | 640.000 | 284.000 | 661.000 |
| organize-files-copy-template | no | mimiclaw | 1 | cx-old-loop (record) | yes | 4 | 8089 | 180 | 29.768 | 9.507 | 614.273 | 595.619 | 556.344 | 1209.892 |
| organize-files-move-function | no | femtoclaw | 1 | c-reference | yes | 5 | 12630 | 233 | 0.512 | 0.085 | 22.710 | 9.521 | 8.924 | 32.231 |
| organize-files-move-function | no | femtoclaw | 1 | cx-old-loop | yes | 5 | 12630 | 233 | 41.608 | 11.698 | 7.057 | 92.529 | 39.223 | 99.586 |
| organize-files-move-function | no | femtoclaw | 1 | cx-wasm | yes | 5 | 12630 | 233 | 294.000 | 80.000 | 33.000 | 685.000 | 311.000 | 718.000 |
| organize-files-move-function | no | femtoclaw | 1 | cx-old-loop (record) | yes | 5 | 12630 | 233 | 42.638 | 11.716 | 965.145 | 882.090 | 827.736 | 1847.235 |
| organize-files-move-function | no | mimiclaw | 1 | c-reference | yes | 5 | 10860 | 233 | 0.481 | 0.081 | 23.272 | 11.155 | 10.593 | 34.427 |
| organize-files-move-function | no | mimiclaw | 1 | cx-old-loop | yes | 5 | 10860 | 233 | 37.776 | 11.909 | 8.700 | 87.174 | 37.489 | 95.874 |
| organize-files-move-function | no | mimiclaw | 1 | cx-wasm | yes | 5 | 10860 | 233 | 231.000 | 75.000 | 25.000 | 577.000 | 271.000 | 602.000 |
| organize-files-move-function | no | mimiclaw | 1 | cx-old-loop (record) | yes | 5 | 10860 | 233 | 37.533 | 12.122 | 828.883 | 768.170 | 718.515 | 1597.053 |
| organize-files-rename-global | no | femtoclaw | 1 | c-reference | yes | 3 | 7300 | 181 | 0.390 | 0.079 | 14.800 | 7.931 | 7.462 | 22.731 |
| organize-files-rename-global | no | femtoclaw | 1 | cx-old-loop | yes | 3 | 7300 | 181 | 24.366 | 8.200 | 3.954 | 71.211 | 38.645 | 75.165 |
| organize-files-rename-global | no | femtoclaw | 1 | cx-wasm | yes | 3 | 7300 | 181 | 183.000 | 61.000 | 17.000 | 524.000 | 280.000 | 541.000 |
| organize-files-rename-global | no | femtoclaw | 1 | cx-old-loop (record) | yes | 3 | 7300 | 181 | 25.000 | 8.025 | 543.679 | 541.360 | 508.335 | 1085.039 |
| organize-files-rename-global | no | mimiclaw | 1 | c-reference | yes | 3 | 6236 | 181 | 0.335 | 0.087 | 14.808 | 4.901 | 4.479 | 19.709 |
| organize-files-rename-global | no | mimiclaw | 1 | cx-old-loop | yes | 3 | 6236 | 181 | 27.613 | 7.987 | 3.208 | 72.487 | 36.887 | 75.695 |
| organize-files-rename-global | no | mimiclaw | 1 | cx-wasm | yes | 3 | 6236 | 181 | 140.000 | 55.000 | 12.000 | 451.000 | 256.000 | 463.000 |
| organize-files-rename-global | no | mimiclaw | 1 | cx-old-loop (record) | yes | 3 | 6236 | 181 | 21.985 | 8.587 | 485.536 | 471.518 | 440.946 | 957.054 |
| organize-files-split-into-library | no | femtoclaw | 1 | c-reference | yes | 4 | 11603 | 385 | 0.485 | 0.078 | 19.426 | 9.360 | 8.797 | 28.786 |
| organize-files-split-into-library | no | femtoclaw | 1 | cx-old-loop | yes | 4 | 11603 | 385 | 35.140 | 14.810 | 11.363 | 124.018 | 74.068 | 135.381 |
| organize-files-split-into-library | no | femtoclaw | 1 | cx-wasm | yes | 4 | 11603 | 385 | 232.000 | 88.000 | 41.000 | 919.000 | 599.000 | 960.000 |
| organize-files-split-into-library | no | femtoclaw | 1 | cx-old-loop (record) | yes | 4 | 11603 | 385 | 32.389 | 13.519 | 847.884 | 901.745 | 855.837 | 1749.629 |
| organize-files-split-into-library | no | mimiclaw | 1 | c-reference | yes | 4 | 10186 | 385 | 0.409 | 0.087 | 19.139 | 8.858 | 8.362 | 27.997 |
| organize-files-split-into-library | no | mimiclaw | 1 | cx-old-loop | yes | 4 | 10186 | 385 | 28.835 | 14.074 | 9.660 | 122.311 | 79.402 | 131.971 |
| organize-files-split-into-library | no | mimiclaw | 1 | cx-wasm | yes | 4 | 10186 | 385 | 176.000 | 83.000 | 32.000 | 762.000 | 503.000 | 794.000 |
| organize-files-split-into-library | no | mimiclaw | 1 | cx-old-loop (record) | yes | 4 | 10186 | 385 | 28.590 | 13.835 | 776.715 | 814.432 | 772.007 | 1591.147 |
| run-and-debug-calendar-tests | no | femtoclaw | 1 | c-reference | yes | 3 | 7600 | 233 | 0.333 | 0.073 | 14.824 | 6.086 | 5.680 | 20.910 |
| run-and-debug-calendar-tests | no | femtoclaw | 1 | cx-old-loop | yes | 3 | 7600 | 233 | 24.263 | 9.117 | 3.953 | 82.217 | 48.837 | 86.170 |
| run-and-debug-calendar-tests | no | femtoclaw | 1 | cx-wasm | yes | 3 | 7600 | 233 | 149.000 | 66.000 | 17.000 | 608.000 | 393.000 | 625.000 |
| run-and-debug-calendar-tests | no | femtoclaw | 1 | cx-old-loop (record) | yes | 3 | 7600 | 233 | 25.932 | 9.263 | 560.503 | 607.245 | 572.050 | 1167.748 |
| run-and-debug-calendar-tests | no | mimiclaw | 1 | c-reference | yes | 3 | 6537 | 233 | 0.330 | 0.080 | 13.763 | 5.537 | 5.127 | 19.300 |
| run-and-debug-calendar-tests | no | mimiclaw | 1 | cx-old-loop | yes | 3 | 6537 | 233 | 21.695 | 9.246 | 2.937 | 77.611 | 46.670 | 80.548 |
| run-and-debug-calendar-tests | no | mimiclaw | 1 | cx-wasm | yes | 3 | 6537 | 233 | 197.000 | 95.000 | 17.000 | 874.000 | 582.000 | 891.000 |
| run-and-debug-calendar-tests | no | mimiclaw | 1 | cx-old-loop (record) | yes | 3 | 6537 | 233 | 21.955 | 8.984 | 492.142 | 548.030 | 517.091 | 1040.172 |
| run-and-debug-compile-error | no | femtoclaw | 1 | c-reference | yes | 3 | 7225 | 142 | 0.324 | 0.071 | 14.668 | 5.678 | 5.283 | 20.346 |
| run-and-debug-compile-error | no | femtoclaw | 1 | cx-old-loop | yes | 3 | 7225 | 142 | 27.245 | 9.240 | 1.685 | 65.419 | 28.934 | 67.104 |
| run-and-debug-compile-error | no | femtoclaw | 1 | cx-wasm | yes | 3 | 7225 | 142 | 185.000 | 52.000 | 12.000 | 559.000 | 322.000 | 571.000 |
| run-and-debug-compile-error | no | femtoclaw | 1 | cx-old-loop (record) | yes | 3 | 7225 | 142 | 31.303 | 8.799 | 547.126 | 562.543 | 522.441 | 1109.669 |
| run-and-debug-compile-error | no | mimiclaw | 1 | c-reference | yes | 3 | 6162 | 142 | 0.300 | 0.058 | 14.934 | 4.949 | 4.591 | 19.883 |
| run-and-debug-compile-error | no | mimiclaw | 1 | cx-old-loop | yes | 3 | 6162 | 142 | 22.230 | 7.152 | 2.513 | 56.464 | 27.082 | 58.977 |
| run-and-debug-compile-error | no | mimiclaw | 1 | cx-wasm | yes | 3 | 6162 | 142 | 139.000 | 49.000 | 11.000 | 445.000 | 257.000 | 456.000 |
| run-and-debug-compile-error | no | mimiclaw | 1 | cx-old-loop (record) | yes | 3 | 6162 | 142 | 25.744 | 8.479 | 463.545 | 467.002 | 432.779 | 930.547 |
| run-and-debug-failing-self-test | no | femtoclaw | 1 | c-reference | yes | 3 | 7441 | 152 | 0.385 | 0.074 | 14.683 | 6.031 | 5.572 | 20.714 |
| run-and-debug-failing-self-test | no | femtoclaw | 1 | cx-old-loop | yes | 3 | 7441 | 152 | 25.037 | 7.565 | 3.504 | 69.892 | 37.290 | 73.396 |
| run-and-debug-failing-self-test | no | femtoclaw | 1 | cx-wasm | yes | 3 | 7441 | 152 | 161.000 | 61.000 | 17.000 | 513.000 | 291.000 | 530.000 |
| run-and-debug-failing-self-test | no | femtoclaw | 1 | cx-old-loop (record) | yes | 3 | 7441 | 152 | 23.991 | 7.350 | 557.307 | 578.971 | 547.630 | 1136.278 |
| run-and-debug-failing-self-test | no | mimiclaw | 1 | c-reference | yes | 3 | 6378 | 152 | 0.391 | 0.079 | 24.734 | 4.803 | 4.333 | 29.537 |
| run-and-debug-failing-self-test | no | mimiclaw | 1 | cx-old-loop | yes | 3 | 6378 | 152 | 21.449 | 7.386 | 2.633 | 63.730 | 34.895 | 66.363 |
| run-and-debug-failing-self-test | no | mimiclaw | 1 | cx-wasm | yes | 3 | 6378 | 152 | 131.000 | 50.000 | 14.000 | 445.000 | 264.000 | 459.000 |
| run-and-debug-failing-self-test | no | mimiclaw | 1 | cx-old-loop (record) | yes | 3 | 6378 | 152 | 21.121 | 7.414 | 480.467 | 500.686 | 472.151 | 981.153 |
| run-and-debug-index-out-of-range | no | femtoclaw | 1 | c-reference | yes | 4 | 9819 | 159 | 0.381 | 0.063 | 20.589 | 4.948 | 4.504 | 25.537 |
| run-and-debug-index-out-of-range | no | femtoclaw | 1 | cx-old-loop | yes | 4 | 9819 | 159 | 35.189 | 9.082 | 2.898 | 81.562 | 37.291 | 84.460 |
| run-and-debug-index-out-of-range | no | femtoclaw | 1 | cx-wasm | yes | 4 | 9819 | 159 | 201.000 | 57.000 | 13.000 | 499.000 | 241.000 | 512.000 |
| run-and-debug-index-out-of-range | no | femtoclaw | 1 | cx-old-loop (record) | yes | 4 | 9819 | 159 | 32.072 | 8.990 | 716.581 | 695.067 | 654.005 | 1411.648 |
| run-and-debug-index-out-of-range | no | mimiclaw | 1 | c-reference | yes | 4 | 8402 | 159 | 0.510 | 0.099 | 32.409 | 7.732 | 7.123 | 40.141 |
| run-and-debug-index-out-of-range | no | mimiclaw | 1 | cx-old-loop | yes | 4 | 8402 | 159 | 30.328 | 9.039 | 4.516 | 71.884 | 32.517 | 76.400 |
| run-and-debug-index-out-of-range | no | mimiclaw | 1 | cx-wasm | yes | 4 | 8402 | 159 | 182.000 | 56.000 | 18.000 | 483.000 | 245.000 | 501.000 |
| run-and-debug-index-out-of-range | no | mimiclaw | 1 | cx-old-loop (record) | yes | 4 | 8402 | 159 | 30.149 | 9.121 | 639.709 | 600.945 | 561.675 | 1240.654 |
| write-program-fizzbuzz | no | femtoclaw | 1 | c-reference | yes | 2 | 4743 | 156 | 0.214 | 0.048 | 9.772 | 4.301 | 4.039 | 14.073 |
| write-program-fizzbuzz | no | femtoclaw | 1 | cx-old-loop | yes | 2 | 4743 | 156 | 20.450 | 6.503 | 4.625 | 68.087 | 41.134 | 72.712 |
| write-program-fizzbuzz | no | femtoclaw | 1 | cx-wasm | yes | 2 | 4743 | 156 | 145.000 | 66.000 | 22.000 | 533.000 | 322.000 | 555.000 |
| write-program-fizzbuzz | no | femtoclaw | 1 | cx-old-loop (record) | yes | 2 | 4743 | 156 | 16.292 | 5.855 | 351.225 | 394.355 | 372.208 | 745.580 |
| write-program-fizzbuzz | no | mimiclaw | 1 | c-reference | yes | 2 | 4034 | 156 | 0.200 | 0.042 | 9.492 | 4.390 | 4.148 | 13.882 |
| write-program-fizzbuzz | no | mimiclaw | 1 | cx-old-loop | yes | 2 | 4034 | 156 | 23.850 | 10.275 | 4.750 | 87.192 | 53.067 | 91.942 |
| write-program-fizzbuzz | no | mimiclaw | 1 | cx-wasm | yes | 2 | 4034 | 156 | 105.000 | 47.000 | 22.000 | 434.000 | 282.000 | 456.000 |
| write-program-fizzbuzz | no | mimiclaw | 1 | cx-old-loop (record) | yes | 2 | 4034 | 156 | 14.798 | 5.843 | 321.454 | 334.274 | 313.633 | 655.728 |
| write-program-hello | no | femtoclaw | 1 | c-reference | yes | 2 | 4516 | 92 | 0.193 | 0.061 | 10.526 | 6.049 | 5.795 | 16.575 |
| write-program-hello | no | femtoclaw | 1 | cx-old-loop | yes | 2 | 4516 | 92 | 16.858 | 4.588 | 2.032 | 41.325 | 19.879 | 43.357 |
| write-program-hello | no | femtoclaw | 1 | cx-wasm | yes | 2 | 4516 | 92 | 124.000 | 44.000 | 10.000 | 355.000 | 187.000 | 365.000 |
| write-program-hello | no | femtoclaw | 1 | cx-old-loop (record) | yes | 2 | 4516 | 92 | 17.953 | 4.681 | 348.665 | 347.619 | 324.985 | 696.284 |
| write-program-hello | no | mimiclaw | 1 | c-reference | yes | 2 | 3808 | 92 | 0.207 | 0.051 | 10.381 | 6.267 | 6.009 | 16.648 |
| write-program-hello | no | mimiclaw | 1 | cx-old-loop | yes | 2 | 3808 | 92 | 14.198 | 4.436 | 2.118 | 39.091 | 20.457 | 41.209 |
| write-program-hello | no | mimiclaw | 1 | cx-wasm | yes | 2 | 3808 | 92 | 143.000 | 47.000 | 8.000 | 409.000 | 219.000 | 417.000 |
| write-program-hello | no | mimiclaw | 1 | cx-old-loop (record) | yes | 2 | 3808 | 92 | 15.730 | 4.651 | 288.284 | 289.101 | 268.720 | 577.385 |
| write-program-primes-below-30 | no | femtoclaw | 1 | c-reference | yes | 2 | 4855 | 184 | 0.247 | 0.045 | 9.536 | 5.982 | 5.690 | 15.518 |
| write-program-primes-below-30 | no | femtoclaw | 1 | cx-old-loop | yes | 2 | 4855 | 184 | 23.375 | 9.743 | 4.623 | 75.345 | 42.227 | 79.968 |
| write-program-primes-below-30 | no | femtoclaw | 1 | cx-wasm | yes | 2 | 4855 | 184 | 97.000 | 41.000 | 20.000 | 478.000 | 340.000 | 498.000 |
| write-program-primes-below-30 | no | femtoclaw | 1 | cx-old-loop (record) | yes | 2 | 4855 | 184 | 18.083 | 6.505 | 365.604 | 418.533 | 393.945 | 784.137 |
| write-program-primes-below-30 | no | mimiclaw | 1 | c-reference | yes | 2 | 4145 | 184 | 0.186 | 0.051 | 11.296 | 4.263 | 4.026 | 15.559 |
| write-program-primes-below-30 | no | mimiclaw | 1 | cx-old-loop | yes | 2 | 4145 | 184 | 17.673 | 10.486 | 6.217 | 74.031 | 45.872 | 80.248 |
| write-program-primes-below-30 | no | mimiclaw | 1 | cx-wasm | yes | 2 | 4145 | 184 | 96.000 | 49.000 | 22.000 | 461.000 | 316.000 | 483.000 |
| write-program-primes-below-30 | no | mimiclaw | 1 | cx-old-loop (record) | yes | 2 | 4145 | 184 | 14.169 | 6.989 | 330.803 | 362.973 | 341.815 | 693.776 |
| write-program-sort-ints | no | femtoclaw | 1 | c-reference | yes | 2 | 5215 | 279 | 0.208 | 0.060 | 11.444 | 6.592 | 6.324 | 18.036 |
| write-program-sort-ints | no | femtoclaw | 1 | cx-old-loop | yes | 2 | 5215 | 279 | 16.919 | 8.386 | 5.606 | 95.024 | 69.719 | 100.630 |
| write-program-sort-ints | no | femtoclaw | 1 | cx-wasm | yes | 2 | 5215 | 279 | 99.000 | 48.000 | 22.000 | 575.000 | 428.000 | 597.000 |
| write-program-sort-ints | no | femtoclaw | 1 | cx-old-loop (record) | yes | 2 | 5215 | 279 | 17.243 | 8.149 | 384.526 | 495.308 | 469.916 | 879.834 |
| write-program-sort-ints | no | mimiclaw | 1 | c-reference | yes | 2 | 4506 | 279 | 0.204 | 0.060 | 10.158 | 4.847 | 4.583 | 15.005 |
| write-program-sort-ints | no | mimiclaw | 1 | cx-old-loop | yes | 2 | 4506 | 279 | 14.541 | 7.823 | 5.186 | 87.365 | 65.001 | 92.551 |
| write-program-sort-ints | no | mimiclaw | 1 | cx-wasm | yes | 2 | 4506 | 279 | 89.000 | 62.000 | 24.000 | 637.000 | 486.000 | 661.000 |
| write-program-sort-ints | no | mimiclaw | 1 | cx-old-loop (record) | yes | 2 | 4506 | 279 | 14.776 | 8.869 | 364.838 | 438.573 | 414.928 | 803.411 |
| write-program-square-function | no | femtoclaw | 1 | c-reference | yes | 3 | 7424 | 239 | 0.302 | 0.063 | 15.749 | 5.508 | 5.143 | 21.257 |
| write-program-square-function | no | femtoclaw | 1 | cx-old-loop | yes | 3 | 7424 | 239 | 27.840 | 11.152 | 5.775 | 80.613 | 41.621 | 86.388 |
| write-program-square-function | no | femtoclaw | 1 | cx-wasm | yes | 3 | 7424 | 239 | 161.000 | 63.000 | 15.000 | 506.000 | 282.000 | 521.000 |
| write-program-square-function | no | femtoclaw | 1 | cx-old-loop (record) | yes | 3 | 7424 | 239 | 25.405 | 9.721 | 542.728 | 567.547 | 532.421 | 1110.275 |
| write-program-square-function | no | mimiclaw | 1 | c-reference | yes | 3 | 6361 | 239 | 0.326 | 0.067 | 14.045 | 5.502 | 5.109 | 19.547 |
| write-program-square-function | no | mimiclaw | 1 | cx-old-loop | yes | 3 | 6361 | 239 | 21.186 | 9.329 | 4.162 | 69.435 | 38.920 | 73.597 |
| write-program-square-function | no | mimiclaw | 1 | cx-wasm | yes | 3 | 6361 | 239 | 174.000 | 75.000 | 17.000 | 544.000 | 295.000 | 561.000 |
| write-program-square-function | no | mimiclaw | 1 | cx-old-loop (record) | yes | 3 | 6361 | 239 | 21.444 | 9.186 | 477.231 | 496.050 | 465.420 | 973.281 |
