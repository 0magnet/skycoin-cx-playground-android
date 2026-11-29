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

| Agent | Harness | Network tag | Tasks | Rounds | Tokens in (estimated) | Tokens out (estimated) | Encode ms | Decode ms | Network ms | Non-network ms | Other ms | Total ms |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| femtoclaw | c-reference | yes | 0 | | | | | | | | | |
| femtoclaw | c-reference | no | 25 | 71 | 174096 | 4470 | 8.049 | 1.647 | 370.186 | 157.219 | 147.523 | 527.405 |
| femtoclaw | cx-old-loop | yes | 0 | | | | | | | | | |
| femtoclaw | cx-old-loop | no | 25 | 71 | 174096 | 4470 | 598.447 | 199.570 | 98.112 | 1740.402 | 942.385 | 1838.514 |
| femtoclaw | cx-wasm | yes | 0 | | | | | | | | | |
| femtoclaw | cx-wasm | no | 25 | 71 | 174096 | 4470 | 3657.000 | 1218.000 | 382.000 | 11801.000 | 6926.000 | 12183.000 |
| femtoclaw | cx-old-loop (record) | yes | 0 | | | | | | | | | |
| femtoclaw | cx-old-loop (record) | no | 25 | 71 | 174096 | 4470 | 598.562 | 193.576 | 12989.423 | 13306.144 | 12514.006 | 26295.567 |
| mimiclaw | c-reference | yes | 0 | | | | | | | | | |
| mimiclaw | c-reference | no | 25 | 71 | 148941 | 4470 | 7.673 | 1.654 | 362.063 | 153.336 | 144.009 | 515.399 |
| mimiclaw | cx-old-loop | yes | 0 | | | | | | | | | |
| mimiclaw | cx-old-loop | no | 25 | 71 | 148941 | 4470 | 520.757 | 194.295 | 93.090 | 1628.368 | 913.316 | 1721.458 |
| mimiclaw | cx-wasm | yes | 0 | | | | | | | | | |
| mimiclaw | cx-wasm | no | 25 | 71 | 148941 | 4470 | 3183.000 | 1281.000 | 362.000 | 10867.000 | 6403.000 | 11229.000 |
| mimiclaw | cx-old-loop (record) | yes | 0 | | | | | | | | | |
| mimiclaw | cx-old-loop (record) | no | 25 | 71 | 148941 | 4470 | 527.543 | 196.544 | 11365.832 | 11751.300 | 11027.213 | 23117.132 |

### Per task, agent and harness

| Task | Network tag | Agent | Harness | Solved | Rounds | Tokens in (estimated) | Tokens out (estimated) | Encode ms | Decode ms | Network ms | Non-network ms | Other ms | Total ms |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| fix-bug-compile-error-in-three-files | no | femtoclaw | c-reference | yes | 4 | 9775 | 204 | 0.428 | 0.071 | 18.145 | 10.260 | 9.761 | 28.405 |
| fix-bug-compile-error-in-three-files | no | femtoclaw | cx-old-loop | yes | 4 | 9775 | 204 | 32.773 | 9.806 | 4.711 | 70.386 | 27.807 | 75.097 |
| fix-bug-compile-error-in-three-files | no | femtoclaw | cx-wasm | yes | 4 | 9775 | 204 | 190.000 | 58.000 | 14.000 | 449.000 | 201.000 | 463.000 |
| fix-bug-compile-error-in-three-files | no | femtoclaw | cx-old-loop (record) | yes | 4 | 9775 | 204 | 32.205 | 10.290 | 729.900 | 688.917 | 646.422 | 1418.817 |
| fix-bug-compile-error-in-three-files | no | mimiclaw | c-reference | yes | 4 | 8358 | 204 | 0.397 | 0.080 | 20.413 | 10.408 | 9.931 | 30.821 |
| fix-bug-compile-error-in-three-files | no | mimiclaw | cx-old-loop | yes | 4 | 8358 | 204 | 30.346 | 10.523 | 3.504 | 70.850 | 29.981 | 74.354 |
| fix-bug-compile-error-in-three-files | no | mimiclaw | cx-wasm | yes | 4 | 8358 | 204 | 169.000 | 65.000 | 12.000 | 433.000 | 199.000 | 445.000 |
| fix-bug-compile-error-in-three-files | no | mimiclaw | cx-old-loop (record) | yes | 4 | 8358 | 204 | 30.103 | 11.286 | 661.802 | 629.565 | 588.176 | 1291.367 |
| fix-bug-greeting-typo | no | femtoclaw | c-reference | yes | 2 | 4454 | 81 | 0.234 | 0.051 | 9.271 | 4.711 | 4.426 | 13.982 |
| fix-bug-greeting-typo | no | femtoclaw | cx-old-loop | yes | 2 | 4454 | 81 | 16.069 | 4.173 | 1.682 | 37.510 | 17.268 | 39.192 |
| fix-bug-greeting-typo | no | femtoclaw | cx-wasm | yes | 2 | 4454 | 81 | 106.000 | 36.000 | 9.000 | 299.000 | 157.000 | 308.000 |
| fix-bug-greeting-typo | no | femtoclaw | cx-old-loop (record) | yes | 2 | 4454 | 81 | 16.008 | 4.324 | 326.812 | 315.205 | 294.873 | 642.017 |
| fix-bug-greeting-typo | no | mimiclaw | c-reference | yes | 2 | 3746 | 81 | 0.204 | 0.035 | 9.402 | 6.175 | 5.936 | 15.577 |
| fix-bug-greeting-typo | no | mimiclaw | cx-old-loop | yes | 2 | 3746 | 81 | 14.471 | 4.180 | 1.552 | 35.066 | 16.415 | 36.618 |
| fix-bug-greeting-typo | no | mimiclaw | cx-wasm | yes | 2 | 3746 | 81 | 99.000 | 30.000 | 7.000 | 274.000 | 145.000 | 281.000 |
| fix-bug-greeting-typo | no | mimiclaw | cx-old-loop (record) | yes | 2 | 3746 | 81 | 14.089 | 4.318 | 287.108 | 285.927 | 267.520 | 573.035 |
| fix-bug-max-of-negatives | no | femtoclaw | c-reference | yes | 3 | 7067 | 121 | 0.385 | 0.062 | 15.863 | 5.032 | 4.585 | 20.895 |
| fix-bug-max-of-negatives | no | femtoclaw | cx-old-loop | yes | 3 | 7067 | 121 | 28.966 | 6.706 | 1.854 | 62.832 | 27.160 | 64.686 |
| fix-bug-max-of-negatives | no | femtoclaw | cx-wasm | yes | 3 | 7067 | 121 | 167.000 | 40.000 | 10.000 | 418.000 | 211.000 | 428.000 |
| fix-bug-max-of-negatives | no | femtoclaw | cx-old-loop (record) | yes | 3 | 7067 | 121 | 24.465 | 6.737 | 548.758 | 508.761 | 477.559 | 1057.519 |
| fix-bug-max-of-negatives | no | mimiclaw | c-reference | yes | 3 | 6004 | 121 | 0.389 | 0.083 | 15.258 | 5.051 | 4.579 | 20.309 |
| fix-bug-max-of-negatives | no | mimiclaw | cx-old-loop | yes | 3 | 6004 | 121 | 22.622 | 6.439 | 2.425 | 55.834 | 26.773 | 58.259 |
| fix-bug-max-of-negatives | no | mimiclaw | cx-wasm | yes | 3 | 6004 | 121 | 131.000 | 47.000 | 13.000 | 381.000 | 203.000 | 394.000 |
| fix-bug-max-of-negatives | no | mimiclaw | cx-old-loop (record) | yes | 3 | 6004 | 121 | 22.060 | 6.586 | 467.137 | 460.673 | 432.027 | 927.810 |
| fix-bug-remove-debug-print | no | femtoclaw | c-reference | yes | 2 | 4482 | 89 | 0.193 | 0.044 | 9.616 | 5.627 | 5.390 | 15.243 |
| fix-bug-remove-debug-print | no | femtoclaw | cx-old-loop | yes | 2 | 4482 | 89 | 16.289 | 4.363 | 1.730 | 39.423 | 18.771 | 41.153 |
| fix-bug-remove-debug-print | no | femtoclaw | cx-wasm | yes | 2 | 4482 | 89 | 108.000 | 35.000 | 11.000 | 311.000 | 168.000 | 322.000 |
| fix-bug-remove-debug-print | no | femtoclaw | cx-old-loop (record) | yes | 2 | 4482 | 89 | 18.913 | 4.271 | 327.153 | 332.004 | 308.820 | 659.157 |
| fix-bug-remove-debug-print | no | mimiclaw | c-reference | yes | 2 | 3773 | 89 | 0.169 | 0.045 | 8.858 | 5.776 | 5.562 | 14.634 |
| fix-bug-remove-debug-print | no | mimiclaw | cx-old-loop | yes | 2 | 3773 | 89 | 13.791 | 4.309 | 2.033 | 36.408 | 18.308 | 38.441 |
| fix-bug-remove-debug-print | no | mimiclaw | cx-wasm | yes | 2 | 3773 | 89 | 92.000 | 29.000 | 8.000 | 278.000 | 157.000 | 286.000 |
| fix-bug-remove-debug-print | no | mimiclaw | cx-old-loop (record) | yes | 2 | 3773 | 89 | 14.578 | 4.428 | 288.550 | 293.538 | 274.532 | 582.088 |
| fix-bug-sum-off-by-one | no | femtoclaw | c-reference | yes | 3 | 6913 | 118 | 0.303 | 0.050 | 14.130 | 5.856 | 5.503 | 19.986 |
| fix-bug-sum-off-by-one | no | femtoclaw | cx-old-loop | yes | 3 | 6913 | 118 | 24.588 | 6.399 | 2.221 | 53.001 | 22.014 | 55.222 |
| fix-bug-sum-off-by-one | no | femtoclaw | cx-wasm | yes | 3 | 6913 | 118 | 148.000 | 37.000 | 10.000 | 356.000 | 171.000 | 366.000 |
| fix-bug-sum-off-by-one | no | femtoclaw | cx-old-loop (record) | yes | 3 | 6913 | 118 | 25.202 | 6.620 | 522.773 | 499.777 | 467.955 | 1022.550 |
| fix-bug-sum-off-by-one | no | mimiclaw | c-reference | yes | 3 | 5850 | 118 | 0.448 | 0.085 | 16.548 | 6.960 | 6.427 | 23.508 |
| fix-bug-sum-off-by-one | no | mimiclaw | cx-old-loop | yes | 3 | 5850 | 118 | 21.836 | 6.447 | 2.140 | 56.403 | 28.120 | 58.543 |
| fix-bug-sum-off-by-one | no | mimiclaw | cx-wasm | yes | 3 | 5850 | 118 | 132.000 | 40.000 | 9.000 | 343.000 | 171.000 | 352.000 |
| fix-bug-sum-off-by-one | no | mimiclaw | cx-old-loop (record) | yes | 3 | 5850 | 118 | 22.504 | 6.915 | 437.689 | 423.201 | 393.782 | 860.890 |
| fix-bug-three-bugs-two-files | no | femtoclaw | c-reference | yes | 3 | 8001 | 323 | 0.335 | 0.082 | 15.151 | 5.082 | 4.665 | 20.233 |
| fix-bug-three-bugs-two-files | no | femtoclaw | cx-old-loop | yes | 3 | 8001 | 323 | 26.468 | 14.157 | 6.695 | 119.026 | 78.401 | 125.721 |
| fix-bug-three-bugs-two-files | no | femtoclaw | cx-wasm | yes | 3 | 8001 | 323 | 148.000 | 64.000 | 23.000 | 655.000 | 443.000 | 678.000 |
| fix-bug-three-bugs-two-files | no | femtoclaw | cx-old-loop (record) | yes | 3 | 8001 | 323 | 25.353 | 10.998 | 592.673 | 688.669 | 652.318 | 1281.342 |
| fix-bug-three-bugs-two-files | no | mimiclaw | c-reference | yes | 3 | 6939 | 323 | 0.324 | 0.087 | 15.156 | 5.275 | 4.864 | 20.431 |
| fix-bug-three-bugs-two-files | no | mimiclaw | cx-old-loop | yes | 3 | 6939 | 323 | 21.659 | 11.238 | 5.660 | 97.685 | 64.788 | 103.345 |
| fix-bug-three-bugs-two-files | no | mimiclaw | cx-wasm | yes | 3 | 6939 | 323 | 141.000 | 81.000 | 22.000 | 643.000 | 421.000 | 665.000 |
| fix-bug-three-bugs-two-files | no | mimiclaw | cx-old-loop (record) | yes | 3 | 6939 | 323 | 22.571 | 11.095 | 527.458 | 635.486 | 601.820 | 1162.944 |
| follow-instructions-aligned-table | no | femtoclaw | c-reference | yes | 2 | 4860 | 170 | 0.309 | 0.078 | 10.901 | 5.636 | 5.249 | 16.537 |
| follow-instructions-aligned-table | no | femtoclaw | cx-old-loop | yes | 2 | 4860 | 170 | 16.879 | 6.447 | 3.057 | 67.719 | 44.393 | 70.776 |
| follow-instructions-aligned-table | no | femtoclaw | cx-wasm | yes | 2 | 4860 | 170 | 113.000 | 37.000 | 11.000 | 457.000 | 307.000 | 468.000 |
| follow-instructions-aligned-table | no | femtoclaw | cx-old-loop (record) | yes | 2 | 4860 | 170 | 16.890 | 5.863 | 365.255 | 410.301 | 387.548 | 775.556 |
| follow-instructions-aligned-table | no | mimiclaw | c-reference | yes | 2 | 4152 | 170 | 0.226 | 0.050 | 10.483 | 5.177 | 4.901 | 15.660 |
| follow-instructions-aligned-table | no | mimiclaw | cx-old-loop | yes | 2 | 4152 | 170 | 14.301 | 5.809 | 2.430 | 60.457 | 40.347 | 62.887 |
| follow-instructions-aligned-table | no | mimiclaw | cx-wasm | yes | 2 | 4152 | 170 | 87.000 | 37.000 | 12.000 | 406.000 | 282.000 | 418.000 |
| follow-instructions-aligned-table | no | mimiclaw | cx-old-loop (record) | yes | 2 | 4152 | 170 | 14.193 | 6.093 | 303.930 | 360.425 | 340.139 | 664.355 |
| follow-instructions-change-version-only | no | femtoclaw | c-reference | yes | 2 | 4479 | 81 | 0.212 | 0.043 | 11.224 | 5.341 | 5.086 | 16.565 |
| follow-instructions-change-version-only | no | femtoclaw | cx-old-loop | yes | 2 | 4479 | 81 | 17.467 | 4.426 | 1.870 | 49.849 | 27.956 | 51.719 |
| follow-instructions-change-version-only | no | femtoclaw | cx-wasm | yes | 2 | 4479 | 81 | 103.000 | 27.000 | 7.000 | 302.000 | 172.000 | 309.000 |
| follow-instructions-change-version-only | no | femtoclaw | cx-old-loop (record) | yes | 2 | 4479 | 81 | 16.862 | 4.270 | 344.091 | 335.914 | 314.782 | 680.005 |
| follow-instructions-change-version-only | no | mimiclaw | c-reference | yes | 2 | 3770 | 81 | 0.261 | 0.066 | 12.903 | 6.215 | 5.888 | 19.118 |
| follow-instructions-change-version-only | no | mimiclaw | cx-old-loop | yes | 2 | 3770 | 81 | 14.350 | 4.290 | 1.812 | 38.849 | 20.209 | 40.661 |
| follow-instructions-change-version-only | no | mimiclaw | cx-wasm | yes | 2 | 3770 | 81 | 97.000 | 36.000 | 8.000 | 302.000 | 169.000 | 310.000 |
| follow-instructions-change-version-only | no | mimiclaw | cx-old-loop (record) | yes | 2 | 3770 | 81 | 14.308 | 4.422 | 284.006 | 292.454 | 273.724 | 576.460 |
| follow-instructions-clamp-signature | no | femtoclaw | c-reference | yes | 3 | 7194 | 157 | 0.308 | 0.073 | 16.249 | 5.938 | 5.557 | 22.187 |
| follow-instructions-clamp-signature | no | femtoclaw | cx-old-loop | yes | 3 | 7194 | 157 | 23.892 | 7.699 | 4.075 | 66.316 | 34.725 | 70.391 |
| follow-instructions-clamp-signature | no | femtoclaw | cx-wasm | yes | 3 | 7194 | 157 | 172.000 | 50.000 | 19.000 | 493.000 | 271.000 | 512.000 |
| follow-instructions-clamp-signature | no | femtoclaw | cx-old-loop (record) | yes | 3 | 7194 | 157 | 24.532 | 7.249 | 519.680 | 535.338 | 503.557 | 1055.018 |
| follow-instructions-clamp-signature | no | mimiclaw | c-reference | yes | 3 | 6132 | 157 | 0.272 | 0.091 | 15.987 | 5.651 | 5.288 | 21.638 |
| follow-instructions-clamp-signature | no | mimiclaw | cx-old-loop | yes | 3 | 6132 | 157 | 21.537 | 7.509 | 4.231 | 63.593 | 34.547 | 67.824 |
| follow-instructions-clamp-signature | no | mimiclaw | cx-wasm | yes | 3 | 6132 | 157 | 135.000 | 51.000 | 17.000 | 445.000 | 259.000 | 462.000 |
| follow-instructions-clamp-signature | no | mimiclaw | cx-old-loop (record) | yes | 3 | 6132 | 157 | 23.099 | 7.490 | 457.731 | 494.950 | 464.361 | 952.681 |
| follow-instructions-report-from-spec | no | femtoclaw | c-reference | yes | 3 | 7763 | 284 | 0.316 | 0.079 | 15.534 | 4.626 | 4.231 | 20.160 |
| follow-instructions-report-from-spec | no | femtoclaw | cx-old-loop | yes | 3 | 7763 | 284 | 25.234 | 10.219 | 5.935 | 86.108 | 50.655 | 92.043 |
| follow-instructions-report-from-spec | no | femtoclaw | cx-wasm | yes | 3 | 7763 | 284 | 152.000 | 65.000 | 22.000 | 544.000 | 327.000 | 566.000 |
| follow-instructions-report-from-spec | no | femtoclaw | cx-old-loop (record) | yes | 3 | 7763 | 284 | 24.633 | 11.295 | 582.506 | 617.134 | 581.206 | 1199.640 |
| follow-instructions-report-from-spec | no | mimiclaw | c-reference | yes | 3 | 6700 | 284 | 0.292 | 0.072 | 16.074 | 5.286 | 4.922 | 21.360 |
| follow-instructions-report-from-spec | no | mimiclaw | cx-old-loop | yes | 3 | 6700 | 284 | 21.801 | 10.015 | 3.874 | 82.567 | 50.751 | 86.441 |
| follow-instructions-report-from-spec | no | mimiclaw | cx-wasm | yes | 3 | 6700 | 284 | 133.000 | 67.000 | 19.000 | 541.000 | 341.000 | 560.000 |
| follow-instructions-report-from-spec | no | mimiclaw | cx-old-loop (record) | yes | 3 | 6700 | 284 | 22.708 | 9.941 | 491.502 | 558.809 | 526.160 | 1050.311 |
| follow-instructions-squares-csv | no | femtoclaw | c-reference | yes | 2 | 4734 | 140 | 0.231 | 0.093 | 10.381 | 5.962 | 5.638 | 16.343 |
| follow-instructions-squares-csv | no | femtoclaw | cx-old-loop | yes | 2 | 4734 | 140 | 16.258 | 5.653 | 2.670 | 59.984 | 38.073 | 62.654 |
| follow-instructions-squares-csv | no | femtoclaw | cx-wasm | yes | 2 | 4734 | 140 | 101.000 | 35.000 | 11.000 | 378.000 | 242.000 | 389.000 |
| follow-instructions-squares-csv | no | femtoclaw | cx-old-loop (record) | yes | 2 | 4734 | 140 | 16.006 | 5.428 | 366.587 | 384.227 | 362.793 | 750.814 |
| follow-instructions-squares-csv | no | mimiclaw | c-reference | yes | 2 | 4026 | 140 | 0.185 | 0.051 | 10.303 | 4.982 | 4.746 | 15.285 |
| follow-instructions-squares-csv | no | mimiclaw | cx-old-loop | yes | 2 | 4026 | 140 | 14.266 | 5.564 | 2.516 | 54.336 | 34.506 | 56.852 |
| follow-instructions-squares-csv | no | mimiclaw | cx-wasm | yes | 2 | 4026 | 140 | 87.000 | 41.000 | 11.000 | 376.000 | 248.000 | 387.000 |
| follow-instructions-squares-csv | no | mimiclaw | cx-old-loop (record) | yes | 2 | 4026 | 140 | 14.775 | 5.844 | 306.851 | 341.331 | 320.712 | 648.182 |
| organize-files-change-setting-in-config | no | femtoclaw | c-reference | yes | 2 | 4496 | 87 | 0.224 | 0.044 | 11.250 | 5.712 | 5.444 | 16.962 |
| organize-files-change-setting-in-config | no | femtoclaw | cx-old-loop | yes | 2 | 4496 | 87 | 17.206 | 4.445 | 1.683 | 42.243 | 20.592 | 43.926 |
| organize-files-change-setting-in-config | no | femtoclaw | cx-wasm | yes | 2 | 4496 | 87 | 127.000 | 34.000 | 7.000 | 329.000 | 168.000 | 336.000 |
| organize-files-change-setting-in-config | no | femtoclaw | cx-old-loop (record) | yes | 2 | 4496 | 87 | 16.119 | 4.399 | 335.884 | 333.886 | 313.368 | 669.770 |
| organize-files-change-setting-in-config | no | mimiclaw | c-reference | yes | 2 | 3787 | 87 | 0.229 | 0.041 | 10.001 | 5.755 | 5.485 | 15.756 |
| organize-files-change-setting-in-config | no | mimiclaw | cx-old-loop | yes | 2 | 3787 | 87 | 14.188 | 4.166 | 1.512 | 36.891 | 18.537 | 38.403 |
| organize-files-change-setting-in-config | no | mimiclaw | cx-wasm | yes | 2 | 3787 | 87 | 93.000 | 31.000 | 8.000 | 270.000 | 146.000 | 278.000 |
| organize-files-change-setting-in-config | no | mimiclaw | cx-old-loop (record) | yes | 2 | 3787 | 87 | 14.793 | 4.539 | 288.188 | 287.568 | 268.236 | 575.756 |
| organize-files-copy-template | no | femtoclaw | c-reference | yes | 4 | 9507 | 180 | 0.386 | 0.064 | 23.204 | 5.776 | 5.326 | 28.980 |
| organize-files-copy-template | no | femtoclaw | cx-old-loop | yes | 4 | 9507 | 180 | 39.250 | 11.268 | 3.966 | 81.487 | 30.969 | 85.453 |
| organize-files-copy-template | no | femtoclaw | cx-wasm | yes | 4 | 9507 | 180 | 204.000 | 61.000 | 13.000 | 481.000 | 216.000 | 494.000 |
| organize-files-copy-template | no | femtoclaw | cx-old-loop (record) | yes | 4 | 9507 | 180 | 33.073 | 9.259 | 696.378 | 663.628 | 621.296 | 1360.006 |
| organize-files-copy-template | no | mimiclaw | c-reference | yes | 4 | 8089 | 180 | 0.421 | 0.076 | 18.986 | 6.061 | 5.564 | 25.047 |
| organize-files-copy-template | no | mimiclaw | cx-old-loop | yes | 4 | 8089 | 180 | 28.395 | 9.403 | 4.213 | 64.915 | 27.117 | 69.128 |
| organize-files-copy-template | no | mimiclaw | cx-wasm | yes | 4 | 8089 | 180 | 189.000 | 53.000 | 13.000 | 439.000 | 197.000 | 452.000 |
| organize-files-copy-template | no | mimiclaw | cx-old-loop (record) | yes | 4 | 8089 | 180 | 29.768 | 9.507 | 614.273 | 595.619 | 556.344 | 1209.892 |
| organize-files-move-function | no | femtoclaw | c-reference | yes | 5 | 12630 | 233 | 0.500 | 0.093 | 23.450 | 9.616 | 9.023 | 33.066 |
| organize-files-move-function | no | femtoclaw | cx-old-loop | yes | 5 | 12630 | 233 | 40.633 | 12.044 | 6.671 | 90.899 | 38.222 | 97.570 |
| organize-files-move-function | no | femtoclaw | cx-wasm | yes | 5 | 12630 | 233 | 247.000 | 71.000 | 28.000 | 587.000 | 269.000 | 615.000 |
| organize-files-move-function | no | femtoclaw | cx-old-loop (record) | yes | 5 | 12630 | 233 | 42.638 | 11.716 | 965.145 | 882.090 | 827.736 | 1847.235 |
| organize-files-move-function | no | mimiclaw | c-reference | yes | 5 | 10860 | 233 | 0.570 | 0.082 | 25.363 | 9.546 | 8.894 | 34.909 |
| organize-files-move-function | no | mimiclaw | cx-old-loop | yes | 5 | 10860 | 233 | 37.556 | 12.938 | 8.407 | 89.538 | 39.044 | 97.945 |
| organize-files-move-function | no | mimiclaw | cx-wasm | yes | 5 | 10860 | 233 | 212.000 | 83.000 | 28.000 | 552.000 | 257.000 | 580.000 |
| organize-files-move-function | no | mimiclaw | cx-old-loop (record) | yes | 5 | 10860 | 233 | 37.533 | 12.122 | 828.883 | 768.170 | 718.515 | 1597.053 |
| organize-files-rename-global | no | femtoclaw | c-reference | yes | 3 | 7300 | 181 | 0.419 | 0.062 | 15.015 | 5.584 | 5.103 | 20.599 |
| organize-files-rename-global | no | femtoclaw | cx-old-loop | yes | 3 | 7300 | 181 | 25.086 | 7.789 | 4.111 | 65.788 | 32.913 | 69.899 |
| organize-files-rename-global | no | femtoclaw | cx-wasm | yes | 3 | 7300 | 181 | 172.000 | 59.000 | 17.000 | 914.000 | 683.000 | 931.000 |
| organize-files-rename-global | no | femtoclaw | cx-old-loop (record) | yes | 3 | 7300 | 181 | 25.000 | 8.025 | 543.679 | 541.360 | 508.335 | 1085.039 |
| organize-files-rename-global | no | mimiclaw | c-reference | yes | 3 | 6236 | 181 | 0.282 | 0.085 | 16.052 | 5.754 | 5.387 | 21.806 |
| organize-files-rename-global | no | mimiclaw | cx-old-loop | yes | 3 | 6236 | 181 | 23.435 | 7.960 | 3.331 | 66.586 | 35.191 | 69.917 |
| organize-files-rename-global | no | mimiclaw | cx-wasm | yes | 3 | 6236 | 181 | 137.000 | 44.000 | 11.000 | 407.000 | 226.000 | 418.000 |
| organize-files-rename-global | no | mimiclaw | cx-old-loop (record) | yes | 3 | 6236 | 181 | 21.985 | 8.587 | 485.536 | 471.518 | 440.946 | 957.054 |
| organize-files-split-into-library | no | femtoclaw | c-reference | yes | 4 | 11603 | 385 | 0.635 | 0.108 | 26.549 | 11.293 | 10.550 | 37.842 |
| organize-files-split-into-library | no | femtoclaw | cx-old-loop | yes | 4 | 11603 | 385 | 32.399 | 13.992 | 9.900 | 130.783 | 84.392 | 140.683 |
| organize-files-split-into-library | no | femtoclaw | cx-wasm | yes | 4 | 11603 | 385 | 198.000 | 82.000 | 33.000 | 757.000 | 477.000 | 790.000 |
| organize-files-split-into-library | no | femtoclaw | cx-old-loop (record) | yes | 4 | 11603 | 385 | 32.389 | 13.519 | 847.884 | 901.745 | 855.837 | 1749.629 |
| organize-files-split-into-library | no | mimiclaw | c-reference | yes | 4 | 10186 | 385 | 0.482 | 0.099 | 19.903 | 10.183 | 9.602 | 30.086 |
| organize-files-split-into-library | no | mimiclaw | cx-old-loop | yes | 4 | 10186 | 385 | 28.647 | 13.680 | 9.739 | 114.574 | 72.247 | 124.313 |
| organize-files-split-into-library | no | mimiclaw | cx-wasm | yes | 4 | 10186 | 385 | 177.000 | 83.000 | 32.000 | 742.000 | 482.000 | 774.000 |
| organize-files-split-into-library | no | mimiclaw | cx-old-loop (record) | yes | 4 | 10186 | 385 | 28.590 | 13.835 | 776.715 | 814.432 | 772.007 | 1591.147 |
| run-and-debug-calendar-tests | no | femtoclaw | c-reference | yes | 3 | 7600 | 233 | 0.311 | 0.053 | 14.164 | 7.068 | 6.704 | 21.232 |
| run-and-debug-calendar-tests | no | femtoclaw | cx-old-loop | yes | 3 | 7600 | 233 | 25.128 | 9.041 | 4.139 | 81.794 | 47.625 | 85.933 |
| run-and-debug-calendar-tests | no | femtoclaw | cx-wasm | yes | 3 | 7600 | 233 | 175.000 | 61.000 | 14.000 | 557.000 | 321.000 | 571.000 |
| run-and-debug-calendar-tests | no | femtoclaw | cx-old-loop (record) | yes | 3 | 7600 | 233 | 25.932 | 9.263 | 560.503 | 607.245 | 572.050 | 1167.748 |
| run-and-debug-calendar-tests | no | mimiclaw | c-reference | yes | 3 | 6537 | 233 | 0.369 | 0.070 | 15.050 | 5.557 | 5.118 | 20.607 |
| run-and-debug-calendar-tests | no | mimiclaw | cx-old-loop | yes | 3 | 6537 | 233 | 22.651 | 9.903 | 3.321 | 78.522 | 45.968 | 81.843 |
| run-and-debug-calendar-tests | no | mimiclaw | cx-wasm | yes | 3 | 6537 | 233 | 136.000 | 66.000 | 11.000 | 552.000 | 350.000 | 563.000 |
| run-and-debug-calendar-tests | no | mimiclaw | cx-old-loop (record) | yes | 3 | 6537 | 233 | 21.955 | 8.984 | 492.142 | 548.030 | 517.091 | 1040.172 |
| run-and-debug-compile-error | no | femtoclaw | c-reference | yes | 3 | 7225 | 142 | 0.308 | 0.065 | 14.819 | 6.213 | 5.840 | 21.032 |
| run-and-debug-compile-error | no | femtoclaw | cx-old-loop | yes | 3 | 7225 | 142 | 26.198 | 8.550 | 1.768 | 64.174 | 29.426 | 65.942 |
| run-and-debug-compile-error | no | femtoclaw | cx-wasm | yes | 3 | 7225 | 142 | 146.000 | 42.000 | 9.000 | 394.000 | 206.000 | 403.000 |
| run-and-debug-compile-error | no | femtoclaw | cx-old-loop (record) | yes | 3 | 7225 | 142 | 31.303 | 8.799 | 547.126 | 562.543 | 522.441 | 1109.669 |
| run-and-debug-compile-error | no | mimiclaw | c-reference | yes | 3 | 6162 | 142 | 0.329 | 0.054 | 14.748 | 4.564 | 4.181 | 19.312 |
| run-and-debug-compile-error | no | mimiclaw | cx-old-loop | yes | 3 | 6162 | 142 | 21.407 | 7.199 | 2.664 | 55.827 | 27.221 | 58.491 |
| run-and-debug-compile-error | no | mimiclaw | cx-wasm | yes | 3 | 6162 | 142 | 126.000 | 41.000 | 11.000 | 356.000 | 189.000 | 367.000 |
| run-and-debug-compile-error | no | mimiclaw | cx-old-loop (record) | yes | 3 | 6162 | 142 | 25.744 | 8.479 | 463.545 | 467.002 | 432.779 | 930.547 |
| run-and-debug-failing-self-test | no | femtoclaw | c-reference | yes | 3 | 7441 | 152 | 0.353 | 0.068 | 17.511 | 6.433 | 6.012 | 23.944 |
| run-and-debug-failing-self-test | no | femtoclaw | cx-old-loop | yes | 3 | 7441 | 152 | 25.703 | 7.234 | 3.148 | 69.945 | 37.008 | 73.093 |
| run-and-debug-failing-self-test | no | femtoclaw | cx-wasm | yes | 3 | 7441 | 152 | 147.000 | 49.000 | 13.000 | 448.000 | 252.000 | 461.000 |
| run-and-debug-failing-self-test | no | femtoclaw | cx-old-loop (record) | yes | 3 | 7441 | 152 | 23.991 | 7.350 | 557.307 | 578.971 | 547.630 | 1136.278 |
| run-and-debug-failing-self-test | no | mimiclaw | c-reference | yes | 3 | 6378 | 152 | 0.300 | 0.068 | 15.122 | 4.860 | 4.492 | 19.982 |
| run-and-debug-failing-self-test | no | mimiclaw | cx-old-loop | yes | 3 | 6378 | 152 | 20.887 | 8.139 | 2.804 | 63.556 | 34.530 | 66.360 |
| run-and-debug-failing-self-test | no | mimiclaw | cx-wasm | yes | 3 | 6378 | 152 | 134.000 | 51.000 | 15.000 | 445.000 | 260.000 | 460.000 |
| run-and-debug-failing-self-test | no | mimiclaw | cx-old-loop (record) | yes | 3 | 6378 | 152 | 21.121 | 7.414 | 480.467 | 500.686 | 472.151 | 981.153 |
| run-and-debug-index-out-of-range | no | femtoclaw | c-reference | yes | 4 | 9819 | 159 | 0.383 | 0.059 | 19.874 | 5.862 | 5.420 | 25.736 |
| run-and-debug-index-out-of-range | no | femtoclaw | cx-old-loop | yes | 4 | 9819 | 159 | 32.327 | 8.612 | 3.712 | 72.319 | 31.380 | 76.031 |
| run-and-debug-index-out-of-range | no | femtoclaw | cx-wasm | yes | 4 | 9819 | 159 | 189.000 | 52.000 | 11.000 | 458.000 | 217.000 | 469.000 |
| run-and-debug-index-out-of-range | no | femtoclaw | cx-old-loop (record) | yes | 4 | 9819 | 159 | 32.072 | 8.990 | 716.581 | 695.067 | 654.005 | 1411.648 |
| run-and-debug-index-out-of-range | no | mimiclaw | c-reference | yes | 4 | 8402 | 159 | 0.414 | 0.071 | 18.254 | 5.786 | 5.301 | 24.040 |
| run-and-debug-index-out-of-range | no | mimiclaw | cx-old-loop | yes | 4 | 8402 | 159 | 29.993 | 9.012 | 4.632 | 74.529 | 35.524 | 79.161 |
| run-and-debug-index-out-of-range | no | mimiclaw | cx-wasm | yes | 4 | 8402 | 159 | 175.000 | 57.000 | 14.000 | 463.000 | 231.000 | 477.000 |
| run-and-debug-index-out-of-range | no | mimiclaw | cx-old-loop (record) | yes | 4 | 8402 | 159 | 30.149 | 9.121 | 639.709 | 600.945 | 561.675 | 1240.654 |
| write-program-fizzbuzz | no | femtoclaw | c-reference | yes | 2 | 4743 | 156 | 0.263 | 0.059 | 10.747 | 5.131 | 4.809 | 15.878 |
| write-program-fizzbuzz | no | femtoclaw | cx-old-loop | yes | 2 | 4743 | 156 | 15.756 | 5.730 | 4.248 | 55.208 | 33.722 | 59.456 |
| write-program-fizzbuzz | no | femtoclaw | cx-wasm | yes | 2 | 4743 | 156 | 98.000 | 50.000 | 22.000 | 418.000 | 270.000 | 440.000 |
| write-program-fizzbuzz | no | femtoclaw | cx-old-loop (record) | yes | 2 | 4743 | 156 | 16.292 | 5.855 | 351.225 | 394.355 | 372.208 | 745.580 |
| write-program-fizzbuzz | no | mimiclaw | c-reference | yes | 2 | 4034 | 156 | 0.211 | 0.043 | 9.767 | 5.437 | 5.183 | 15.204 |
| write-program-fizzbuzz | no | mimiclaw | cx-old-loop | yes | 2 | 4034 | 156 | 13.777 | 5.672 | 2.863 | 53.410 | 33.961 | 56.273 |
| write-program-fizzbuzz | no | mimiclaw | cx-wasm | yes | 2 | 4034 | 156 | 89.000 | 43.000 | 15.000 | 386.000 | 254.000 | 401.000 |
| write-program-fizzbuzz | no | mimiclaw | cx-old-loop (record) | yes | 2 | 4034 | 156 | 14.798 | 5.843 | 321.454 | 334.274 | 313.633 | 655.728 |
| write-program-hello | no | femtoclaw | c-reference | yes | 2 | 4516 | 92 | 0.205 | 0.057 | 10.608 | 6.480 | 6.218 | 17.088 |
| write-program-hello | no | femtoclaw | cx-old-loop | yes | 2 | 4516 | 92 | 16.370 | 4.668 | 1.979 | 43.250 | 22.212 | 45.229 |
| write-program-hello | no | femtoclaw | cx-wasm | yes | 2 | 4516 | 92 | 101.000 | 27.000 | 9.000 | 290.000 | 162.000 | 299.000 |
| write-program-hello | no | femtoclaw | cx-old-loop (record) | yes | 2 | 4516 | 92 | 17.953 | 4.681 | 348.665 | 347.619 | 324.985 | 696.284 |
| write-program-hello | no | mimiclaw | c-reference | yes | 2 | 3808 | 92 | 0.191 | 0.049 | 12.461 | 4.908 | 4.668 | 17.369 |
| write-program-hello | no | mimiclaw | cx-old-loop | yes | 2 | 3808 | 92 | 14.448 | 5.902 | 2.926 | 40.244 | 19.894 | 43.170 |
| write-program-hello | no | mimiclaw | cx-wasm | yes | 2 | 3808 | 92 | 91.000 | 28.000 | 8.000 | 286.000 | 167.000 | 294.000 |
| write-program-hello | no | mimiclaw | cx-old-loop (record) | yes | 2 | 3808 | 92 | 15.730 | 4.651 | 288.284 | 289.101 | 268.720 | 577.385 |
| write-program-primes-below-30 | no | femtoclaw | c-reference | yes | 2 | 4855 | 184 | 0.255 | 0.052 | 9.185 | 5.610 | 5.303 | 14.795 |
| write-program-primes-below-30 | no | femtoclaw | cx-old-loop | yes | 2 | 4855 | 184 | 15.956 | 6.650 | 4.929 | 64.733 | 42.127 | 69.662 |
| write-program-primes-below-30 | no | femtoclaw | cx-wasm | yes | 2 | 4855 | 184 | 107.000 | 43.000 | 21.000 | 439.000 | 289.000 | 460.000 |
| write-program-primes-below-30 | no | femtoclaw | cx-old-loop (record) | yes | 2 | 4855 | 184 | 18.083 | 6.505 | 365.604 | 418.533 | 393.945 | 784.137 |
| write-program-primes-below-30 | no | mimiclaw | c-reference | yes | 2 | 4145 | 184 | 0.186 | 0.066 | 10.627 | 4.823 | 4.571 | 15.450 |
| write-program-primes-below-30 | no | mimiclaw | cx-old-loop | yes | 2 | 4145 | 184 | 14.533 | 6.438 | 4.472 | 62.421 | 41.450 | 66.893 |
| write-program-primes-below-30 | no | mimiclaw | cx-wasm | yes | 2 | 4145 | 184 | 94.000 | 47.000 | 20.000 | 459.000 | 318.000 | 479.000 |
| write-program-primes-below-30 | no | mimiclaw | cx-old-loop (record) | yes | 2 | 4145 | 184 | 14.169 | 6.989 | 330.803 | 362.973 | 341.815 | 693.776 |
| write-program-sort-ints | no | femtoclaw | c-reference | yes | 2 | 5215 | 279 | 0.240 | 0.063 | 10.932 | 5.479 | 5.176 | 16.411 |
| write-program-sort-ints | no | femtoclaw | cx-old-loop | yes | 2 | 5215 | 279 | 17.282 | 8.865 | 6.871 | 92.612 | 66.465 | 99.483 |
| write-program-sort-ints | no | femtoclaw | cx-wasm | yes | 2 | 5215 | 279 | 103.000 | 50.000 | 23.000 | 602.000 | 449.000 | 625.000 |
| write-program-sort-ints | no | femtoclaw | cx-old-loop (record) | yes | 2 | 5215 | 279 | 17.243 | 8.149 | 384.526 | 495.308 | 469.916 | 879.834 |
| write-program-sort-ints | no | mimiclaw | c-reference | yes | 2 | 4506 | 279 | 0.223 | 0.044 | 9.674 | 6.391 | 6.124 | 16.065 |
| write-program-sort-ints | no | mimiclaw | cx-old-loop | yes | 2 | 4506 | 279 | 14.303 | 8.439 | 5.563 | 97.641 | 74.899 | 103.204 |
| write-program-sort-ints | no | mimiclaw | cx-wasm | yes | 2 | 4506 | 279 | 86.000 | 52.000 | 21.000 | 561.000 | 423.000 | 582.000 |
| write-program-sort-ints | no | mimiclaw | cx-old-loop (record) | yes | 2 | 4506 | 279 | 14.776 | 8.869 | 364.838 | 438.573 | 414.928 | 803.411 |
| write-program-square-function | no | femtoclaw | c-reference | yes | 3 | 7424 | 239 | 0.313 | 0.074 | 16.413 | 6.891 | 6.504 | 23.304 |
| write-program-square-function | no | femtoclaw | cx-old-loop | yes | 3 | 7424 | 239 | 24.270 | 10.634 | 4.487 | 73.013 | 38.109 | 77.500 |
| write-program-square-function | no | femtoclaw | cx-wasm | yes | 3 | 7424 | 239 | 135.000 | 53.000 | 15.000 | 465.000 | 277.000 | 480.000 |
| write-program-square-function | no | femtoclaw | cx-old-loop (record) | yes | 3 | 7424 | 239 | 25.405 | 9.721 | 542.728 | 567.547 | 532.421 | 1110.275 |
| write-program-square-function | no | mimiclaw | c-reference | yes | 3 | 6361 | 239 | 0.299 | 0.061 | 14.670 | 6.755 | 6.395 | 21.425 |
| write-program-square-function | no | mimiclaw | cx-old-loop | yes | 3 | 6361 | 239 | 25.557 | 9.121 | 4.466 | 77.666 | 42.988 | 82.132 |
| write-program-square-function | no | mimiclaw | cx-wasm | yes | 3 | 6361 | 239 | 141.000 | 78.000 | 17.000 | 527.000 | 308.000 | 544.000 |
| write-program-square-function | no | mimiclaw | cx-old-loop (record) | yes | 3 | 6361 | 239 | 21.444 | 9.186 | 477.231 | 496.050 | 465.420 | 973.281 |
