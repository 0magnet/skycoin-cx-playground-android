# Coding benchmark run

Model: anthropic at https://api.anthropic.com/v1/messages, model claude-sonnet-5-5
Recorded: 2026-12-01 08:37 UTC
Runs per task: 2, a task counts as solved when 2 of them solve it
Cost: $2.1429 from the usage of the replies

| Task | Tier | Category | Network tag | Agent | Run | Solved | Model turns | Tool calls | Bytes sent | Bytes received | Tokens in | Tokens out | Encode ms | Decode ms | Network ms | Other ms | Wall time | Note |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| fix-bug-shared-slice-row | hard | fix-bug | no | femtoclaw | 1 | yes | 4 | 4 | 50533 | 4320 | 5449 | 535 | 36.705 | 22.482 | 5788.394 | 1151.901 | 7.2 s |  |
| fix-bug-shared-slice-row | hard | fix-bug | no | femtoclaw | 2 | yes | 4 | 4 | 50789 | 4219 | 5604 | 519 | 37.124 | 22.036 | 5441.694 | 1134.760 | 6.9 s |  |
| fix-bug-shared-slice-row | hard | fix-bug | no | mimiclaw | 1 | yes | 4 | 4 | 45397 | 4433 | 5742 | 596 | 31.941 | 21.971 | 6441.150 | 1087.035 | 7.8 s |  |
| fix-bug-shared-slice-row | hard | fix-bug | no | mimiclaw | 2 | yes | 4 | 4 | 45397 | 4396 | 5742 | 590 | 32.773 | 23.122 | 5964.090 | 1067.192 | 7.3 s |  |
| fix-bug-shared-slice-row | hard | fix-bug | no | pi | 1 | yes | 5 | 5 | 53495 | 6178 | 12 | 707 | 0.000 | 0.000 | 6413.625 | 1168.278 | 7.5 s |  |
| fix-bug-shared-slice-row | hard | fix-bug | no | pi | 2 | yes | 5 | 4 | 50192 | 4180 | 12 | 748 | 0.000 | 0.000 | 6171.265 | 1144.662 | 7.3 s |  |
| multi-file-struct-in-another-file | hard | multi-file | no | femtoclaw | 1 | yes | 4 | 8 | 58086 | 8887 | 8286 | 1861 | 37.105 | 41.992 | 12982.606 | 1491.727 | 14.8 s |  |
| multi-file-struct-in-another-file | hard | multi-file | no | femtoclaw | 2 | yes | 4 | 8 | 58087 | 8948 | 8276 | 1906 | 44.711 | 43.683 | 13316.384 | 1526.926 | 15.1 s |  |
| multi-file-struct-in-another-file | hard | multi-file | no | mimiclaw | 1 | yes | 5 | 8 | 62992 | 10640 | 9303 | 1984 | 42.833 | 53.436 | 14808.671 | 1526.884 | 16.6 s |  |
| multi-file-struct-in-another-file | hard | multi-file | no | mimiclaw | 2 | yes | 5 | 8 | 63085 | 9384 | 9324 | 1889 | 40.289 | 45.984 | 13809.418 | 1942.105 | 16.0 s |  |
| multi-file-struct-in-another-file | hard | multi-file | no | pi | 1 | yes | 6 | 9 | 81287 | 10775 | 14 | 1361 | 0.000 | 0.000 | 11427.731 | 1179.708 | 12.6 s |  |
| multi-file-struct-in-another-file | hard | multi-file | no | pi | 2 | yes | 6 | 10 | 82900 | 11162 | 14 | 1460 | 0.000 | 0.000 | 10830.782 | 1559.077 | 12.2 s |  |
| report-false-tests-line | medium | report | no | femtoclaw | 1 | yes | 4 | 4 | 49563 | 2927 | 4701 | 339 | 42.176 | 18.413 | 7523.443 | 1117.450 | 8.9 s |  |
| report-false-tests-line | medium | report | no | femtoclaw | 2 | yes | 4 | 4 | 49563 | 2966 | 4701 | 353 | 44.822 | 19.616 | 7755.456 | 1122.700 | 9.1 s |  |
| report-false-tests-line | medium | report | no | mimiclaw | 1 | yes | 4 | 4 | 43895 | 2936 | 4701 | 339 | 32.036 | 19.038 | 4540.668 | 1021.565 | 5.8 s |  |
| report-false-tests-line | medium | report | no | mimiclaw | 2 | yes | 4 | 4 | 43895 | 2946 | 4701 | 343 | 35.140 | 21.864 | 4876.203 | 1040.759 | 6.1 s |  |
| report-false-tests-line | medium | report | no | pi | 1 | yes | 4 | 4 | 37571 | 4062 | 10 | 427 | 0.000 | 0.000 | 4365.983 | 1147.314 | 5.5 s |  |
| report-false-tests-line | medium | report | no | pi | 2 | yes | 4 | 4 | 37567 | 4028 | 10 | 420 | 0.000 | 0.000 | 4236.962 | 1142.852 | 5.3 s |  |
| report-missing-tests-line | hard | report | no | femtoclaw | 1 | yes | 4 | 7 | 52929 | 3529 | 6352 | 635 | 38.051 | 23.641 | 5916.122 | 1158.253 | 7.3 s |  |
| report-missing-tests-line | hard | report | no | femtoclaw | 2 | yes | 4 | 7 | 52929 | 3526 | 6352 | 638 | 37.594 | 21.959 | 6092.868 | 1197.921 | 7.5 s |  |
| report-missing-tests-line | hard | report | no | mimiclaw | 1 | yes | 4 | 6 | 47034 | 4470 | 6282 | 696 | 32.342 | 27.347 | 9738.349 | 1053.977 | 11.0 s |  |
| report-missing-tests-line | hard | report | no | mimiclaw | 2 | yes | 3 | 6 | 34675 | 3915 | 4465 | 689 | 31.792 | 22.725 | 8569.815 | 878.578 | 9.7 s |  |
| report-missing-tests-line | hard | report | no | pi | 1 | yes | 5 | 9 | 55725 | 8136 | 12 | 1015 | 0.000 | 0.000 | 8615.569 | 1125.780 | 9.7 s |  |
| report-missing-tests-line | hard | report | no | pi | 2 | yes | 5 | 7 | 51216 | 4068 | 12 | 683 | 0.000 | 0.000 | 5609.346 | 1131.898 | 6.7 s |  |
| run-and-debug-several-rounds | hard | run-and-debug | no | femtoclaw | 1 | yes | 4 | 6 | 52772 | 5110 | 6213 | 833 | 37.538 | 26.597 | 7195.079 | 1191.032 | 8.6 s |  |
| run-and-debug-several-rounds | hard | run-and-debug | no | femtoclaw | 2 | yes | 3 | 6 | 38855 | 4625 | 4414 | 842 | 27.132 | 24.774 | 6696.371 | 954.946 | 7.9 s |  |
| run-and-debug-several-rounds | hard | run-and-debug | no | mimiclaw | 1 | yes | 3 | 6 | 34604 | 4693 | 4414 | 872 | 25.110 | 23.459 | 9376.807 | 903.571 | 10.5 s |  |
| run-and-debug-several-rounds | hard | run-and-debug | no | mimiclaw | 2 | yes | 4 | 6 | 47378 | 5104 | 6362 | 835 | 31.501 | 28.060 | 9816.227 | 1145.740 | 11.2 s |  |
| run-and-debug-several-rounds | hard | run-and-debug | no | pi | 1 | yes | 5 | 8 | 56557 | 6646 | 12 | 869 | 0.000 | 0.000 | 11495.071 | 1179.628 | 12.6 s |  |
| run-and-debug-several-rounds | hard | run-and-debug | no | pi | 2 | yes | 5 | 7 | 57827 | 7750 | 12 | 882 | 0.000 | 0.000 | 10858.885 | 1152.344 | 12.0 s |  |
| run-and-debug-skipped-run-after-edit | hard | run-and-debug | no | femtoclaw | 1 | yes | 4 | 6 | 53219 | 5748 | 6423 | 1040 | 37.042 | 29.673 | 12041.930 | 1212.274 | 13.5 s |  |
| run-and-debug-skipped-run-after-edit | hard | run-and-debug | no | femtoclaw | 2 | yes | 4 | 6 | 53165 | 5955 | 6397 | 1109 | 36.419 | 29.272 | 11647.439 | 1211.323 | 13.1 s |  |
| run-and-debug-skipped-run-after-edit | hard | run-and-debug | no | mimiclaw | 1 | yes | 3 | 6 | 34809 | 5278 | 4501 | 1053 | 25.109 | 28.097 | 7917.721 | 926.270 | 9.1 s |  |
| run-and-debug-skipped-run-after-edit | hard | run-and-debug | no | mimiclaw | 2 | yes | 4 | 6 | 47551 | 5848 | 6423 | 1080 | 31.970 | 32.278 | 8624.250 | 1140.736 | 10.0 s |  |
| run-and-debug-skipped-run-after-edit | hard | run-and-debug | no | pi | 1 | yes | 4 | 6 | 44353 | 6964 | 10 | 1099 | 0.000 | 0.000 | 11397.002 | 1124.994 | 12.5 s |  |
| run-and-debug-skipped-run-after-edit | hard | run-and-debug | no | pi | 2 | yes | 5 | 7 | 59840 | 8642 | 12 | 1129 | 0.000 | 0.000 | 13238.621 | 1210.487 | 14.4 s |  |
| write-program-no-file-written | medium | write-program | no | femtoclaw | 1 | yes | 2 | 3 | 25431 | 4698 | 2704 | 1013 | 20.103 | 23.793 | 7561.776 | 796.602 | 8.6 s |  |
| write-program-no-file-written | medium | write-program | no | femtoclaw | 2 | yes | 2 | 3 | 25411 | 4532 | 2696 | 956 | 19.230 | 24.293 | 6801.156 | 796.192 | 7.8 s |  |
| write-program-no-file-written | medium | write-program | no | mimiclaw | 1 | yes | 3 | 3 | 34542 | 4754 | 4184 | 872 | 26.104 | 25.241 | 8988.655 | 929.389 | 10.2 s |  |
| write-program-no-file-written | medium | write-program | no | mimiclaw | 2 | yes | 2 | 3 | 22643 | 4136 | 2721 | 837 | 17.905 | 21.638 | 7378.167 | 727.486 | 8.3 s |  |
| write-program-no-file-written | medium | write-program | no | pi | 1 | yes | 3 | 3 | 30000 | 4620 | 8 | 779 | 0.000 | 0.000 | 6036.415 | 1125.094 | 7.1 s |  |
| write-program-no-file-written | medium | write-program | no | pi | 2 | yes | 3 | 3 | 28574 | 3443 | 8 | 744 | 0.000 | 0.000 | 5648.592 | 1159.703 | 6.8 s |  |
| write-program-string-ops | medium | write-program | no | femtoclaw | 1 | yes | 4 | 4 | 49124 | 7895 | 4438 | 1398 | 36.472 | 46.566 | 13644.401 | 1279.900 | 15.2 s |  |
| write-program-string-ops | medium | write-program | no | femtoclaw | 2 | yes | 5 | 5 | 63348 | 7675 | 6399 | 1221 | 55.285 | 38.146 | 14792.894 | 1399.046 | 16.5 s |  |
| write-program-string-ops | medium | write-program | no | mimiclaw | 1 | no | 4 | 5 | 47444 | 10725 | 6352 | 1994 | 33.125 | 46.791 | 18348.185 | 1240.178 | 19.9 s | not solved: cx unique.cx printed 'Ann, Bob, Cy, Dee
unique 4', want 'ana, bo, cy
unique 3' |
| write-program-string-ops | medium | write-program | no | mimiclaw | 2 | yes | 2 | 2 | 21953 | 5637 | 2416 | 1253 | 15.916 | 23.711 | 10856.387 | 691.792 | 11.8 s |  |
| write-program-string-ops | medium | write-program | no | pi | 1 | yes | 5 | 5 | 50247 | 7391 | 12 | 1028 | 0.000 | 0.000 | 9828.013 | 1067.084 | 10.8 s |  |
| write-program-string-ops | medium | write-program | no | pi | 2 | yes | 5 | 6 | 50481 | 7324 | 12 | 1022 | 0.000 | 0.000 | 9841.424 | 1157.283 | 10.9 s |  |
| write-script-empty-and-malformed-lines | hard | write-script | no | femtoclaw | 1 | yes | 5 | 6 | 69460 | 15630 | 8932 | 3554 | 46.442 | 81.121 | 24877.445 | 1726.723 | 26.9 s |  |
| write-script-empty-and-malformed-lines | hard | write-script | no | femtoclaw | 2 | yes | 6 | 7 | 82939 | 15443 | 10579 | 2810 | 79.151 | 63.912 | 22417.985 | 2540.759 | 25.3 s |  |
| write-script-empty-and-malformed-lines | hard | write-script | no | mimiclaw | 1 | yes | 6 | 7 | 80249 | 14371 | 13374 | 3090 | 55.288 | 69.855 | 29957.510 | 1974.254 | 32.3 s |  |
| write-script-empty-and-malformed-lines | hard | write-script | no | mimiclaw | 2 | no | 4 | 5 | 50920 | 14847 | 7953 | 3189 | 32.186 | 57.750 | 27167.657 | 1404.372 | 28.9 s | not solved: cx readings.cx printed 'count 3
sum 18
bad 6', want 'count 3
sum 12
bad 2' |
| write-script-empty-and-malformed-lines | hard | write-script | no | pi | 1 | yes | 8 | 10 | 122168 | 15779 | 18 | 2440 | 0.000 | 0.000 | 19233.551 | 1271.783 | 20.5 s |  |
| write-script-empty-and-malformed-lines | hard | write-script | no | pi | 2 | yes | 5 | 5 | 59912 | 10523 | 12 | 1818 | 0.000 | 0.000 | 13651.621 | 1082.176 | 14.7 s |  |
| write-script-integer-conversion | hard | write-script | no | femtoclaw | 1 | yes | 6 | 7 | 79310 | 14444 | 8875 | 2394 | 56.323 | 71.058 | 19437.308 | 1914.869 | 21.7 s |  |
| write-script-integer-conversion | hard | write-script | no | femtoclaw | 2 | yes | 4 | 5 | 49855 | 10030 | 4853 | 1769 | 38.923 | 42.052 | 15071.417 | 1212.349 | 16.5 s |  |
| write-script-integer-conversion | hard | write-script | no | mimiclaw | 1 | no | 4 | 5 | 47583 | 11205 | 6488 | 1890 | 34.740 | 47.299 | 15453.995 | 1248.980 | 17.0 s | not solved: cx usage.cx printed 'lines 4
sum 18000000005
avg 4500000001', want 'lines 3
sum 2035
avg 678' |
| write-script-integer-conversion | hard | write-script | no | mimiclaw | 2 | no | 4 | 5 | 47554 | 11547 | 6501 | 1976 | 41.783 | 46.526 | 16164.720 | 1257.156 | 17.7 s | not solved: cx usage.cx printed 'lines 4
sum 18000000005
avg 4500000001', want 'lines 3
sum 2035
avg 678' |
| write-script-integer-conversion | hard | write-script | no | pi | 1 | yes | 5 | 5 | 55152 | 8608 | 12 | 1150 | 0.000 | 0.000 | 8985.222 | 1134.962 | 10.1 s |  |
| write-script-integer-conversion | hard | write-script | no | pi | 2 | yes | 5 | 5 | 55078 | 8637 | 12 | 1170 | 0.000 | 0.000 | 9343.236 | 1113.239 | 10.4 s |  |
| write-script-overwrote-input-data | hard | write-script | no | femtoclaw | 1 | yes | 7 | 10 | 111838 | 24101 | 18892 | 4773 | 101.135 | 210.731 | 39063.424 | 3265.955 | 42.9 s |  |
| write-script-overwrote-input-data | hard | write-script | no | femtoclaw | 2 | yes | 10 | 14 | 158965 | 24572 | 26672 | 4626 | 161.012 | 169.257 | 38124.425 | 6709.877 | 45.4 s | the agent ended with exit status 1. |
| write-script-overwrote-input-data | hard | write-script | no | mimiclaw | 1 | yes | 10 | 14 | 158111 | 32836 | 32292 | 6794 | 126.862 | 162.149 | 62415.868 | 3670.305 | 66.9 s | the agent ended with exit status 1. |
| write-script-overwrote-input-data | hard | write-script | no | mimiclaw | 2 | yes | 10 | 13 | 143740 | 30720 | 26457 | 6104 | 95.530 | 142.439 | 56399.091 | 3281.671 | 60.1 s | the agent ended with exit status 1. |
| write-script-overwrote-input-data | hard | write-script | no | pi | 1 | yes | 19 | 29 | 490915 | 41626 | 40 | 6574 | 0.000 | 0.000 | 62671.444 | 1528.530 | 64.1 s |  |
| write-script-overwrote-input-data | hard | write-script | no | pi | 2 | yes | 11 | 15 | 197722 | 24010 | 24 | 4024 | 0.000 | 0.000 | 37756.208 | 1314.524 | 39.0 s |  |

| Agent | all | easy | medium | hard | write-program | fix-bug | run-and-debug | organize-files | follow-instructions | write-script | report | multi-file |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| femtoclaw | 11 of 11 | 0 of 0 | 3 of 3 | 8 of 8 | 2 of 2 | 1 of 1 | 2 of 2 | 0 of 0 | 0 of 0 | 3 of 3 | 2 of 2 | 1 of 1 |
| mimiclaw | 8 of 11 | 0 of 0 | 2 of 3 | 6 of 8 | 1 of 2 | 1 of 1 | 2 of 2 | 0 of 0 | 0 of 0 | 1 of 3 | 2 of 2 | 1 of 1 |
| pi | 11 of 11 | 0 of 0 | 3 of 3 | 8 of 8 | 2 of 2 | 1 of 1 | 2 of 2 | 0 of 0 | 0 of 0 | 3 of 3 | 2 of 2 | 1 of 1 |

Each task ran 2 times per agent and counts as solved when 2 of the runs solved it.
zclaw is not run: it has no file tools.

summary femtoclaw: solved 11 of 11 tasks; easy 0 of 0, medium 3 of 3, hard 8 of 8; write-program 2 of 2, fix-bug 1 of 1, run-and-debug 2 of 2, organize-files 0 of 0, follow-instructions 0 of 0, write-script 3 of 3, report 2 of 2, multi-file 1 of 1
summary mimiclaw: solved 8 of 11 tasks; easy 0 of 0, medium 2 of 3, hard 6 of 8; write-program 1 of 2, fix-bug 1 of 1, run-and-debug 2 of 2, organize-files 0 of 0, follow-instructions 0 of 0, write-script 1 of 3, report 2 of 2, multi-file 1 of 1
summary pi: solved 11 of 11 tasks; easy 0 of 0, medium 3 of 3, hard 8 of 8; write-program 2 of 2, fix-bug 1 of 1, run-and-debug 2 of 2, organize-files 0 of 0, follow-instructions 0 of 0, write-script 3 of 3, report 2 of 2, multi-file 1 of 1
