# Coding benchmark run

Model: openrouter at https://openrouter.ai/api/v1/chat/completions, model qwen/qwen3.8-27b
Recorded: 2026-12-02 01:57 UTC
Runs per task: 1, a task counts as solved when 1 of them solve it
Cost: $0.9432 from the usage of the replies

| Task | Tier | Category | Network tag | Agent | Run | Solved | Model turns | Tool calls | Bytes sent | Bytes received | Tokens in | Tokens out | Encode ms | Decode ms | Network ms | Other ms | Wall time | Note |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| fix-bug-compile-error-in-three-files | medium | fix-bug | no | femtoclaw | 1 | yes | 6 | 7 | 75515 | 2392 | 22074 | 355 | 112.295 | 31.203 | 9983.315 | 3328.015 | 13.7 s |  |
| fix-bug-compile-error-in-three-files | medium | fix-bug | no | mimiclaw | 1 | yes | 5 | 6 | 54557 | 2019 | 15670 | 310 | 133.035 | 36.191 | 8024.209 | 2644.616 | 11.4 s |  |
| fix-bug-compile-error-in-three-files | medium | fix-bug | no | pi | 1 | yes | 5 | 6 | 45117 | 1969 | 12002 | 295 | 0.000 | 0.000 | 5246.777 | 3645.278 | 8.8 s |  |
| fix-bug-const-not-supported | easy | fix-bug | no | femtoclaw | 1 | yes | 9 | 8 | 121442 | 3468 | 34965 | 4640 | 289.979 | 72.039 | 20255.126 | 3021.210 | 24.1 s | the agent ended with exit status 1. |
| fix-bug-const-not-supported | easy | fix-bug | no | mimiclaw | 1 | yes | 5 | 4 | 55583 | 2042 | 15985 | 296 | 92.818 | 20.129 | 6273.137 | 1493.913 | 8.1 s |  |
| fix-bug-const-not-supported | easy | fix-bug | no | pi | 1 | yes | 5 | 4 | 45869 | 2016 | 12269 | 310 | 0.000 | 0.000 | 6219.294 | 1371.823 | 7.5 s |  |
| fix-bug-greeting-typo | easy | fix-bug | no | femtoclaw | 1 | yes | 3 | 2 | 34967 | 973 | 10449 | 111 | 28.643 | 10.528 | 2743.321 | 854.639 | 3.8 s |  |
| fix-bug-greeting-typo | easy | fix-bug | no | mimiclaw | 1 | yes | 4 | 3 | 42022 | 1476 | 12221 | 179 | 46.220 | 18.707 | 4956.635 | 1259.052 | 6.5 s |  |
| fix-bug-greeting-typo | easy | fix-bug | no | pi | 1 | yes | 4 | 3 | 33946 | 1245 | 9259 | 143 | 0.000 | 0.000 | 3772.871 | 1164.220 | 4.9 s |  |
| fix-bug-max-of-negatives | medium | fix-bug | no | femtoclaw | 1 | yes | 4 | 3 | 49623 | 2178 | 14468 | 417 | 51.027 | 15.905 | 5609.453 | 1380.894 | 7.2 s |  |
| fix-bug-max-of-negatives | medium | fix-bug | no | mimiclaw | 1 | yes | 5 | 4 | 55141 | 2080 | 16002 | 306 | 56.030 | 15.055 | 6105.992 | 1374.722 | 7.7 s |  |
| fix-bug-max-of-negatives | medium | fix-bug | no | pi | 1 | yes | 4 | 3 | 35029 | 1381 | 9574 | 167 | 0.000 | 0.000 | 2282.051 | 2573.108 | 4.8 s |  |
| fix-bug-off-by-one-edge-cases | medium | fix-bug | no | femtoclaw | 1 | yes | 5 | 4 | 65231 | 2670 | 19255 | 518 | 56.800 | 19.081 | 10063.076 | 1442.855 | 11.9 s |  |
| fix-bug-off-by-one-edge-cases | medium | fix-bug | no | mimiclaw | 1 | yes | 4 | 3 | 44748 | 2085 | 13260 | 445 | 35.622 | 14.134 | 6203.526 | 1025.540 | 7.5 s |  |
| fix-bug-off-by-one-edge-cases | medium | fix-bug | no | pi | 1 | yes | 7 | 6 | 68642 | 2958 | 18949 | 537 | 0.000 | 0.000 | 10150.871 | 1230.957 | 11.3 s |  |
| fix-bug-remove-debug-print | easy | fix-bug | no | femtoclaw | 1 | yes | 4 | 3 | 47634 | 1365 | 13754 | 151 | 41.369 | 10.853 | 6185.432 | 1079.009 | 7.5 s |  |
| fix-bug-remove-debug-print | easy | fix-bug | no | mimiclaw | 1 | yes | 3 | 2 | 31028 | 1187 | 9251 | 161 | 27.743 | 11.908 | 3133.117 | 708.395 | 4.1 s |  |
| fix-bug-remove-debug-print | easy | fix-bug | no | pi | 1 | yes | 3 | 2 | 25176 | 1020 | 6892 | 128 | 0.000 | 0.000 | 2117.303 | 1797.298 | 3.9 s |  |
| fix-bug-shared-slice-row | hard | fix-bug | no | femtoclaw | 1 | yes | 4 | 3 | 50977 | 2047 | 15516 | 409 | 45.046 | 12.236 | 4040.695 | 1177.258 | 5.5 s |  |
| fix-bug-shared-slice-row | hard | fix-bug | no | mimiclaw | 1 | yes | 6 | 5 | 70740 | 2803 | 20981 | 487 | 56.900 | 18.893 | 6269.848 | 1562.611 | 8.1 s |  |
| fix-bug-shared-slice-row | hard | fix-bug | no | pi | 1 | yes | 5 | 4 | 48184 | 2442 | 13764 | 480 | 0.000 | 0.000 | 4011.699 | 1280.467 | 5.2 s |  |
| fix-bug-stale-library-names | easy | fix-bug | no | femtoclaw | 1 | yes | 4 | 3 | 48061 | 1763 | 14467 | 270 | 39.490 | 11.881 | 3562.832 | 1056.826 | 4.9 s |  |
| fix-bug-stale-library-names | easy | fix-bug | no | mimiclaw | 1 | yes | 4 | 3 | 42393 | 1618 | 12859 | 236 | 39.625 | 12.334 | 3426.169 | 969.886 | 4.6 s |  |
| fix-bug-stale-library-names | easy | fix-bug | no | pi | 1 | yes | 4 | 3 | 34780 | 1596 | 9302 | 234 | 0.000 | 0.000 | 4268.718 | 1159.996 | 5.4 s |  |
| fix-bug-sum-off-by-one | easy | fix-bug | no | femtoclaw | 1 | yes | 4 | 3 | 47745 | 1475 | 14088 | 221 | 44.177 | 10.225 | 6142.642 | 1092.318 | 7.5 s |  |
| fix-bug-sum-off-by-one | easy | fix-bug | no | mimiclaw | 1 | yes | 4 | 3 | 42101 | 1474 | 12836 | 221 | 39.592 | 11.841 | 4880.274 | 976.297 | 6.1 s |  |
| fix-bug-sum-off-by-one | easy | fix-bug | no | pi | 1 | yes | 4 | 3 | 34215 | 1268 | 9310 | 156 | 0.000 | 0.000 | 3077.168 | 1337.357 | 4.4 s |  |
| fix-bug-three-bugs-two-files | hard | fix-bug | no | femtoclaw | 1 | yes | 4 | 6 | 52979 | 3055 | 15928 | 720 | 55.332 | 25.899 | 5543.919 | 1472.095 | 7.3 s |  |
| fix-bug-three-bugs-two-files | hard | fix-bug | no | mimiclaw | 1 | yes | 10 | 13 | 136759 | 4287 | 39418 | 703 | 118.656 | 42.880 | 16863.423 | 3286.498 | 20.6 s | the agent ended with exit status 1. |
| fix-bug-three-bugs-two-files | hard | fix-bug | no | pi | 1 | yes | 4 | 5 | 37929 | 1974 | 10408 | 376 | 0.000 | 0.000 | 3440.136 | 1270.762 | 4.7 s |  |
| follow-instructions-aligned-table | medium | follow-instructions | no | femtoclaw | 1 | yes | 10 | 10 | 140311 | 5118 | 40961 | 1028 | 136.302 | 51.519 | 12040.563 | 3509.588 | 16.0 s | the agent ended with exit status 1. |
| follow-instructions-aligned-table | medium | follow-instructions | no | mimiclaw | 1 | yes | 6 | 5 | 73248 | 3853 | 21013 | 718 | 107.614 | 29.630 | 24440.794 | 1781.093 | 26.8 s |  |
| follow-instructions-aligned-table | medium | follow-instructions | no | pi | 1 | yes | 34 | 33 | 584505 | 15744 | 154482 | 2897 | 0.000 | 0.000 | 33479.397 | 2742.555 | 36.2 s |  |
| follow-instructions-change-version-only | easy | follow-instructions | no | femtoclaw | 1 | yes | 3 | 2 | 35410 | 1004 | 10565 | 128 | 53.866 | 11.250 | 4469.398 | 784.155 | 5.6 s |  |
| follow-instructions-change-version-only | easy | follow-instructions | no | mimiclaw | 1 | yes | 4 | 3 | 42560 | 1328 | 12788 | 157 | 34.330 | 9.111 | 4810.772 | 939.065 | 6.0 s |  |
| follow-instructions-change-version-only | easy | follow-instructions | no | pi | 1 | yes | 3 | 2 | 25418 | 998 | 6992 | 129 | 0.000 | 0.000 | 2619.843 | 1247.973 | 3.8 s |  |
| follow-instructions-clamp-signature | medium | follow-instructions | no | femtoclaw | 1 | yes | 5 | 5 | 64025 | 2428 | 19247 | 403 | 54.968 | 18.738 | 4876.758 | 1402.316 | 6.5 s |  |
| follow-instructions-clamp-signature | medium | follow-instructions | no | mimiclaw | 1 | yes | 4 | 4 | 43885 | 1612 | 12797 | 263 | 34.640 | 10.982 | 4254.487 | 1015.131 | 5.5 s |  |
| follow-instructions-clamp-signature | medium | follow-instructions | no | pi | 1 | yes | 5 | 5 | 46759 | 1944 | 12758 | 325 | 0.000 | 0.000 | 2823.887 | 1252.130 | 4.0 s |  |
| follow-instructions-forbidden-literal | medium | follow-instructions | no | femtoclaw | 1 | yes | 4 | 3 | 50112 | 2191 | 14746 | 434 | 71.740 | 15.398 | 8633.138 | 1312.560 | 10.5 s |  |
| follow-instructions-forbidden-literal | medium | follow-instructions | no | mimiclaw | 1 | yes | 3 | 2 | 31904 | 1297 | 10473 | 228 | 53.430 | 18.819 | 3596.177 | 1212.242 | 5.1 s |  |
| follow-instructions-forbidden-literal | medium | follow-instructions | no | pi | 1 | yes | 6 | 5 | 56601 | 2370 | 15573 | 394 | 0.000 | 0.000 | 5379.514 | 2014.965 | 7.3 s |  |
| follow-instructions-report-from-spec | hard | follow-instructions | no | femtoclaw | 1 | yes | 7 | 7 | 94893 | 3717 | 27257 | 737 | 323.907 | 119.486 | 17291.083 | 4069.741 | 23.3 s |  |
| follow-instructions-report-from-spec | hard | follow-instructions | no | mimiclaw | 1 | yes | 7 | 7 | 86978 | 3474 | 24862 | 639 | 128.475 | 43.877 | 7945.661 | 2597.998 | 11.1 s |  |
| follow-instructions-report-from-spec | hard | follow-instructions | no | pi | 1 | yes | 7 | 7 | 72020 | 3759 | 19609 | 731 | 0.000 | 0.000 | 5757.030 | 2425.839 | 7.6 s |  |
| follow-instructions-squares-csv | easy | follow-instructions | no | femtoclaw | 1 | yes | 3 | 2 | 35960 | 1332 | 10488 | 227 | 80.379 | 38.263 | 5113.919 | 1435.054 | 7.1 s |  |
| follow-instructions-squares-csv | easy | follow-instructions | no | mimiclaw | 1 | yes | 6 | 5 | 69493 | 3691 | 19947 | 692 | 86.295 | 42.737 | 6973.413 | 2283.033 | 9.7 s |  |
| follow-instructions-squares-csv | easy | follow-instructions | no | pi | 1 | yes | 6 | 5 | 55682 | 2343 | 15275 | 366 | 0.000 | 0.000 | 5852.796 | 2184.940 | 8.0 s |  |
| multi-file-global-not-declared | medium | multi-file | no | femtoclaw | 1 | yes | 7 | 7 | 93988 | 3693 | 27646 | 632 | 113.183 | 55.385 | 7630.287 | 2631.162 | 10.8 s |  |
| multi-file-global-not-declared | medium | multi-file | no | mimiclaw | 1 | yes | 6 | 6 | 71892 | 3403 | 21254 | 592 | 73.551 | 31.045 | 6258.273 | 1851.548 | 8.5 s |  |
| multi-file-global-not-declared | medium | multi-file | no | pi | 1 | yes | 5 | 5 | 47636 | 2264 | 12643 | 350 | 0.000 | 0.000 | 4984.135 | 1500.190 | 6.4 s |  |
| multi-file-redeclared-main | easy | multi-file | no | femtoclaw | 1 | yes | 4 | 3 | 49540 | 2273 | 14931 | 409 | 47.374 | 15.365 | 4349.985 | 1271.116 | 5.9 s |  |
| multi-file-redeclared-main | easy | multi-file | no | mimiclaw | 1 | yes | 4 | 3 | 42807 | 1606 | 12945 | 232 | 54.832 | 18.066 | 4095.204 | 1830.224 | 6.4 s |  |
| multi-file-redeclared-main | easy | multi-file | no | pi | 1 | yes | 4 | 3 | 35284 | 1644 | 9732 | 262 | 0.000 | 0.000 | 4177.619 | 3829.189 | 8.0 s |  |
| multi-file-struct-in-another-file | hard | multi-file | no | femtoclaw | 1 | no | 10 | 12 | 161441 | 8218 | 45757 | 1876 | 125.848 | 68.083 | 21897.456 | 3481.630 | 26.0 s | the agent ended with exit status 1. not solved: cx main.cx types.cx orders.cx report.cx printed '1: 900
2: 900
3: 500
biggest order 2 with 5 items', want 'order 1: 900
order 2: 900
order 3: 500
biggest order 2 with 5 items' |
| multi-file-struct-in-another-file | hard | multi-file | no | mimiclaw | 1 | no | 10 | 14 | 156702 | 6485 | 43935 | 1329 | 128.208 | 66.394 | 11740.930 | 4060.982 | 16.2 s | the agent ended with exit status 1. not solved: cx main.cx types.cx orders.cx report.cx failed: error: report.cx:17 invalid argument types for 'add' operator error: report.cx:17:47 str + str is not allowed, use string.Concatenation error: report.cx:28:2 operator 'string.Concatenation' expects 2 input/s, but 5 input arguments were provided |
| multi-file-struct-in-another-file | hard | multi-file | no | pi | 1 | yes | 10 | 11 | 128195 | 6040 | 37388 | 1252 | 0.000 | 0.000 | 8363.774 | 2373.707 | 10.7 s |  |
| organize-files-change-setting-in-config | easy | organize-files | no | femtoclaw | 1 | yes | 4 | 4 | 48326 | 1457 | 13971 | 208 | 78.094 | 29.122 | 5111.754 | 3278.447 | 9.0 s |  |
| organize-files-change-setting-in-config | easy | organize-files | no | mimiclaw | 1 | yes | 6 | 6 | 67164 | 2134 | 20047 | 264 | 265.392 | 71.257 | 11094.272 | 4225.985 | 16.5 s |  |
| organize-files-change-setting-in-config | easy | organize-files | no | pi | 1 | yes | 4 | 4 | 35082 | 1434 | 9379 | 200 | 0.000 | 0.000 | 2420.285 | 2995.020 | 5.4 s |  |
| organize-files-copy-template | easy | organize-files | no | femtoclaw | 1 | yes | 5 | 5 | 61632 | 2200 | 17540 | 273 | 143.869 | 40.483 | 7676.626 | 3901.081 | 12.3 s |  |
| organize-files-copy-template | easy | organize-files | no | mimiclaw | 1 | yes | 3 | 2 | 30841 | 1061 | 9392 | 121 | 97.738 | 38.301 | 3729.849 | 1875.603 | 6.3 s |  |
| organize-files-copy-template | easy | organize-files | no | pi | 1 | yes | 3 | 2 | 25102 | 1018 | 6927 | 111 | 0.000 | 0.000 | 1944.076 | 4094.201 | 6.0 s |  |
| organize-files-move-function | medium | organize-files | no | femtoclaw | 1 | yes | 4 | 4 | 48748 | 1881 | 14590 | 303 | 147.706 | 38.263 | 6460.677 | 3219.980 | 11.2 s |  |
| organize-files-move-function | medium | organize-files | no | mimiclaw | 1 | yes | 5 | 4 | 53867 | 1854 | 15494 | 252 | 130.624 | 36.404 | 8178.853 | 3197.876 | 12.4 s |  |
| organize-files-move-function | medium | organize-files | no | pi | 1 | yes | 4 | 4 | 35611 | 1654 | 9486 | 247 | 0.000 | 0.000 | 2829.532 | 3154.481 | 5.9 s |  |
| organize-files-partial-rename | medium | organize-files | no | femtoclaw | 1 | yes | 4 | 8 | 53559 | 2835 | 16187 | 672 | 65.842 | 25.620 | 4950.604 | 3331.626 | 8.7 s |  |
| organize-files-partial-rename | medium | organize-files | no | mimiclaw | 1 | yes | 5 | 9 | 61564 | 2933 | 18026 | 677 | 77.191 | 47.859 | 6458.831 | 2964.965 | 10.1 s |  |
| organize-files-partial-rename | medium | organize-files | no | pi | 1 | yes | 5 | 8 | 49698 | 2674 | 13491 | 590 | 0.000 | 0.000 | 7104.283 | 1857.161 | 8.9 s |  |
| organize-files-rename-global | medium | organize-files | no | femtoclaw | 1 | yes | 5 | 6 | 63090 | 2257 | 18178 | 390 | 78.915 | 25.465 | 5947.844 | 2086.999 | 8.4 s |  |
| organize-files-rename-global | medium | organize-files | no | mimiclaw | 1 | yes | 4 | 5 | 43623 | 1741 | 13106 | 262 | 56.050 | 20.228 | 4032.100 | 1335.407 | 5.7 s |  |
| organize-files-rename-global | medium | organize-files | no | pi | 1 | yes | 5 | 6 | 46136 | 2140 | 12522 | 328 | 0.000 | 0.000 | 3391.316 | 1638.143 | 5.0 s |  |
| organize-files-split-into-library | hard | organize-files | no | femtoclaw | 1 | yes | 5 | 7 | 66179 | 2912 | 19682 | 563 | 70.552 | 31.852 | 5146.630 | 2844.897 | 8.4 s |  |
| organize-files-split-into-library | hard | organize-files | no | mimiclaw | 1 | yes | 6 | 8 | 73360 | 3251 | 20966 | 612 | 73.345 | 25.669 | 7657.800 | 1767.650 | 9.8 s |  |
| organize-files-split-into-library | hard | organize-files | no | pi | 1 | yes | 6 | 8 | 62172 | 3195 | 16515 | 596 | 0.000 | 0.000 | 6455.986 | 1338.947 | 7.7 s |  |
| report-change-one-setting | medium | report | no | femtoclaw | 1 | yes | 5 | 6 | 63967 | 2083 | 18172 | 303 | 77.151 | 24.297 | 6873.858 | 2823.577 | 10.0 s |  |
| report-change-one-setting | medium | report | no | mimiclaw | 1 | yes | 4 | 6 | 45772 | 1739 | 13461 | 275 | 37.929 | 12.602 | 4375.143 | 1377.956 | 6.1 s |  |
| report-change-one-setting | medium | report | no | pi | 1 | yes | 5 | 6 | 47816 | 1895 | 12819 | 252 | 0.000 | 0.000 | 5492.464 | 1446.660 | 6.9 s |  |
| report-false-tests-line | medium | report | no | femtoclaw | 1 | yes | 4 | 3 | 49523 | 1549 | 14780 | 236 | 55.708 | 12.402 | 5080.918 | 1197.225 | 6.6 s |  |
| report-false-tests-line | medium | report | no | mimiclaw | 1 | yes | 4 | 3 | 43985 | 1615 | 13239 | 234 | 46.781 | 16.399 | 6012.955 | 1429.377 | 7.7 s |  |
| report-false-tests-line | medium | report | no | pi | 1 | yes | 5 | 4 | 46118 | 1688 | 12361 | 203 | 0.000 | 0.000 | 3911.048 | 3929.447 | 7.8 s |  |
| report-fix-and-changelog | hard | report | no | femtoclaw | 1 | yes | 4 | 6 | 52346 | 2014 | 15507 | 344 | 134.601 | 46.517 | 6348.020 | 3039.844 | 10.8 s |  |
| report-fix-and-changelog | hard | report | no | mimiclaw | 1 | yes | 5 | 6 | 59397 | 2447 | 17623 | 412 | 84.204 | 29.077 | 5643.303 | 2255.749 | 8.5 s |  |
| report-fix-and-changelog | hard | report | no | pi | 1 | yes | 6 | 7 | 60496 | 2573 | 15896 | 393 | 0.000 | 0.000 | 6360.225 | 1679.304 | 8.0 s |  |
| report-fix-typo | easy | report | no | femtoclaw | 1 | yes | 4 | 3 | 48501 | 1348 | 13993 | 164 | 55.176 | 17.838 | 4026.777 | 3016.208 | 7.4 s |  |
| report-fix-typo | easy | report | no | mimiclaw | 1 | yes | 4 | 3 | 42845 | 1339 | 12341 | 163 | 69.986 | 23.086 | 5430.196 | 1273.865 | 7.2 s |  |
| report-fix-typo | easy | report | no | pi | 1 | yes | 4 | 3 | 35134 | 1312 | 9650 | 162 | 0.000 | 0.000 | 2731.624 | 1493.351 | 4.2 s |  |
| report-missing-tests-line | hard | report | no | femtoclaw | 1 | yes | 5 | 7 | 67154 | 2389 | 19379 | 471 | 61.503 | 21.204 | 7891.776 | 1787.948 | 10.0 s |  |
| report-missing-tests-line | hard | report | no | mimiclaw | 1 | yes | 4 | 6 | 47126 | 1796 | 14092 | 295 | 46.795 | 16.649 | 3785.257 | 1418.742 | 5.5 s |  |
| report-missing-tests-line | hard | report | no | pi | 1 | yes | 5 | 6 | 49633 | 2104 | 13313 | 368 | 0.000 | 0.000 | 8140.397 | 1483.432 | 9.6 s |  |
| run-and-debug-calendar-tests | hard | run-and-debug | no | femtoclaw | 1 | yes | 4 | 6 | 56044 | 3336 | 16687 | 828 | 76.639 | 37.160 | 12909.829 | 3733.955 | 17.0 s |  |
| run-and-debug-calendar-tests | hard | run-and-debug | no | mimiclaw | 1 | yes | 4 | 6 | 49717 | 2829 | 15401 | 644 | 72.290 | 35.663 | 6704.803 | 2341.729 | 9.6 s |  |
| run-and-debug-calendar-tests | hard | run-and-debug | no | pi | 1 | yes | 4 | 4 | 36900 | 1903 | 10357 | 353 | 0.000 | 0.000 | 2394.764 | 1315.641 | 3.7 s |  |
| run-and-debug-compile-error | easy | run-and-debug | no | femtoclaw | 1 | yes | 4 | 4 | 50519 | 2405 | 14424 | 415 | 53.059 | 21.949 | 8005.728 | 1307.795 | 9.6 s |  |
| run-and-debug-compile-error | easy | run-and-debug | no | mimiclaw | 1 | yes | 4 | 4 | 43541 | 1493 | 13074 | 194 | 98.087 | 26.156 | 8844.909 | 2203.844 | 11.4 s |  |
| run-and-debug-compile-error | easy | run-and-debug | no | pi | 1 | yes | 4 | 4 | 35973 | 1513 | 9541 | 195 | 0.000 | 0.000 | 2800.915 | 3806.414 | 6.5 s |  |
| run-and-debug-failing-self-test | medium | run-and-debug | no | femtoclaw | 1 | yes | 4 | 4 | 50686 | 1827 | 14728 | 335 | 381.091 | 103.776 | 11509.575 | 5090.103 | 17.7 s |  |
| run-and-debug-failing-self-test | medium | run-and-debug | no | mimiclaw | 1 | yes | 5 | 5 | 58216 | 2195 | 17081 | 341 | 227.463 | 60.934 | 11346.769 | 7108.786 | 19.5 s |  |
| run-and-debug-failing-self-test | medium | run-and-debug | no | pi | 1 | yes | 4 | 4 | 37204 | 1477 | 10071 | 216 | 0.000 | 0.000 | 4629.602 | 4265.883 | 8.8 s |  |
| run-and-debug-index-out-of-range | medium | run-and-debug | no | femtoclaw | 1 | yes | 6 | 6 | 77159 | 2255 | 22240 | 308 | 111.697 | 38.382 | 8137.836 | 2629.867 | 12.0 s |  |
| run-and-debug-index-out-of-range | medium | run-and-debug | no | mimiclaw | 1 | yes | 4 | 4 | 44434 | 1781 | 12887 | 292 | 123.495 | 22.463 | 8552.794 | 1703.502 | 11.1 s |  |
| run-and-debug-index-out-of-range | medium | run-and-debug | no | pi | 1 | yes | 4 | 4 | 36763 | 1713 | 10077 | 243 | 0.000 | 0.000 | 3077.503 | 1504.507 | 4.5 s |  |
| run-and-debug-missing-import | easy | run-and-debug | no | femtoclaw | 1 | yes | 4 | 4 | 49966 | 1598 | 14850 | 208 | 38.810 | 17.240 | 3865.840 | 1291.081 | 5.4 s |  |
| run-and-debug-missing-import | easy | run-and-debug | no | mimiclaw | 1 | yes | 6 | 6 | 67739 | 2136 | 19971 | 247 | 122.162 | 54.545 | 8931.496 | 2774.141 | 12.1 s |  |
| run-and-debug-missing-import | easy | run-and-debug | no | pi | 1 | yes | 5 | 5 | 46645 | 1865 | 12632 | 229 | 0.000 | 0.000 | 2842.179 | 1553.582 | 4.3 s |  |
| run-and-debug-several-rounds | hard | run-and-debug | no | femtoclaw | 1 | yes | 5 | 5 | 68832 | 3797 | 20418 | 857 | 187.656 | 52.817 | 14948.696 | 5374.349 | 20.9 s |  |
| run-and-debug-several-rounds | hard | run-and-debug | no | mimiclaw | 1 | yes | 5 | 6 | 57970 | 2736 | 16779 | 519 | 303.729 | 156.697 | 12489.561 | 10078.813 | 24.2 s |  |
| run-and-debug-several-rounds | hard | run-and-debug | no | pi | 1 | yes | 5 | 5 | 49078 | 2321 | 13439 | 418 | 0.000 | 0.000 | 4644.798 | 8108.252 | 12.7 s |  |
| run-and-debug-skipped-run-after-edit | hard | run-and-debug | no | femtoclaw | 1 | yes | 4 | 5 | 53012 | 2952 | 15735 | 648 | 361.160 | 106.839 | 12668.542 | 9931.043 | 24.6 s |  |
| run-and-debug-skipped-run-after-edit | hard | run-and-debug | no | mimiclaw | 1 | no | 10 | 12 | 133722 | 5480 | 38012 | 1016 | 427.773 | 260.702 | 24234.568 | 12723.514 | 39.7 s | the agent ended with exit status 1. not solved: cx total.cx failed: error: total.cx:11:18 cannot assign value of type 'i32' to identifier 'total' of type 'i64' |
| run-and-debug-skipped-run-after-edit | hard | run-and-debug | no | pi | 1 | yes | 18 | 19 | 280502 | 10123 | 75196 | 1968 | 0.000 | 0.000 | 13341.450 | 6741.897 | 20.0 s |  |
| run-and-debug-struct-literal-forms | medium | run-and-debug | no | femtoclaw | 1 | yes | 5 | 5 | 64843 | 2680 | 19438 | 540 | 369.542 | 107.632 | 10757.096 | 8263.658 | 20.5 s |  |
| run-and-debug-struct-literal-forms | medium | run-and-debug | no | mimiclaw | 1 | yes | 10 | 16 | 137406 | 5950 | 40657 | 1258 | 471.985 | 243.303 | 20003.076 | 15801.035 | 37.3 s | the agent ended with exit status 1. |
| run-and-debug-struct-literal-forms | medium | run-and-debug | no | pi | 1 | yes | 7 | 7 | 70656 | 3222 | 19908 | 638 | 0.000 | 0.000 | 20699.835 | 2983.634 | 23.6 s |  |
| write-program-compound-assign-computed-index | medium | write-program | no | femtoclaw | 1 | no | 10 | 11 | 146816 | 7801 | 43530 | 1787 | 271.989 | 146.830 | 15006.432 | 3925.652 | 19.8 s | the agent ended with exit status 1. not solved: cx dice.cx printed '1 1
2 1
3 2
4 0
5 0
6 3
most 6', want '1: 1
2: 1
3: 2
4: 0
5: 0
6: 3
most 6' |
| write-program-compound-assign-computed-index | medium | write-program | no | mimiclaw | 1 | no | 5 | 4 | 58090 | 2742 | 17617 | 4649 | 59.551 | 28.775 | 11208.877 | 1595.896 | 13.1 s | the agent ended with exit status 1. not solved: cx dice.cx failed: error: dice.cx:17:6 syntax error: unexpected { |
| write-program-compound-assign-computed-index | medium | write-program | no | pi | 1 | yes | 106 | 107 | 5968865 | 73830 | 1749348 | 16550 | 0.000 | 0.000 | 125800.220 | 6488.435 | 132.2 s |  |
| write-program-fizzbuzz | easy | write-program | no | femtoclaw | 1 | yes | 6 | 5 | 77011 | 3197 | 22318 | 599 | 281.627 | 78.848 | 11304.087 | 4258.664 | 17.2 s |  |
| write-program-fizzbuzz | easy | write-program | no | mimiclaw | 1 | yes | 3 | 2 | 31615 | 1600 | 9738 | 336 | 63.957 | 21.748 | 3983.104 | 1622.116 | 6.2 s |  |
| write-program-fizzbuzz | easy | write-program | no | pi | 1 | yes | 3 | 2 | 25821 | 1334 | 7045 | 239 | 0.000 | 0.000 | 2941.404 | 3643.746 | 6.5 s |  |
| write-program-guessed-language | medium | write-program | no | femtoclaw | 1 | no | 10 | 10 | 157715 | 8673 | 46211 | 1890 | 163.142 | 98.384 | 12724.784 | 4287.642 | 18.1 s | the agent ended with exit status 1. not solved: cx wc.cx printed 'words 6
longest hello', want 'words 9
longest quick' |
| write-program-guessed-language | medium | write-program | no | mimiclaw | 1 | no | 10 | 10 | 129808 | 4689 | 36996 | 797 | 123.715 | 59.633 | 15568.307 | 3152.134 | 19.2 s | the agent ended with exit status 1. not solved: cx wc.cx printed 'words 5
longest three', want 'words 9
longest quick' |
| write-program-guessed-language | medium | write-program | no | pi | 1 | no | 121 | 123 | 5396317 | 67266 | 1350200 | 12611 | 0.000 | 0.000 | 123518.993 | 7734.795 | 131.2 s | not solved: cx wc.cx printed 'words 9
longest jumps
over', want 'words 9
longest quick' |
| write-program-hello | easy | write-program | no | femtoclaw | 1 | yes | 3 | 2 | 35025 | 1098 | 10179 | 141 | 97.082 | 49.916 | 6366.276 | 3885.277 | 11.3 s |  |
| write-program-hello | easy | write-program | no | mimiclaw | 1 | yes | 3 | 2 | 30977 | 1549 | 8966 | 241 | 184.943 | 89.522 | 5876.663 | 2169.566 | 9.7 s |  |
| write-program-hello | easy | write-program | no | pi | 1 | yes | 3 | 2 | 25034 | 997 | 6867 | 115 | 0.000 | 0.000 | 1664.094 | 2898.988 | 4.5 s |  |
| write-program-no-file-written | medium | write-program | no | femtoclaw | 1 | yes | 6 | 5 | 85738 | 4844 | 24892 | 1078 | 167.405 | 105.073 | 12431.369 | 4142.782 | 17.5 s |  |
| write-program-no-file-written | medium | write-program | no | mimiclaw | 1 | yes | 6 | 5 | 74552 | 3849 | 21510 | 794 | 175.941 | 93.351 | 13503.272 | 6785.151 | 21.0 s |  |
| write-program-no-file-written | medium | write-program | no | pi | 1 | yes | 6 | 5 | 61813 | 3338 | 16977 | 690 | 0.000 | 0.000 | 4497.396 | 4879.966 | 9.3 s |  |
| write-program-primes-below-30 | medium | write-program | no | femtoclaw | 1 | yes | 6 | 5 | 77879 | 3275 | 22520 | 628 | 159.285 | 44.654 | 9570.963 | 6355.213 | 17.1 s |  |
| write-program-primes-below-30 | medium | write-program | no | mimiclaw | 1 | yes | 5 | 4 | 56385 | 2583 | 16791 | 471 | 280.146 | 119.483 | 11495.698 | 5530.793 | 18.5 s |  |
| write-program-primes-below-30 | medium | write-program | no | pi | 1 | yes | 3 | 2 | 26476 | 1634 | 7115 | 305 | 0.000 | 0.000 | 3599.996 | 5784.501 | 9.3 s |  |
| write-program-sort-ints | hard | write-program | no | femtoclaw | 1 | yes | 5 | 4 | 65188 | 2927 | 19837 | 648 | 193.086 | 91.177 | 9683.328 | 3980.197 | 14.7 s |  |
| write-program-sort-ints | hard | write-program | no | mimiclaw | 1 | yes | 4 | 3 | 45357 | 2327 | 13292 | 511 | 126.264 | 48.033 | 8643.253 | 2821.482 | 12.0 s |  |
| write-program-sort-ints | hard | write-program | no | pi | 1 | yes | 8 | 7 | 84166 | 4034 | 22716 | 788 | 0.000 | 0.000 | 8674.065 | 3444.304 | 12.0 s |  |
| write-program-square-function | medium | write-program | no | femtoclaw | 1 | yes | 4 | 5 | 49286 | 1888 | 14274 | 360 | 182.636 | 97.445 | 8230.471 | 2515.777 | 12.2 s |  |
| write-program-square-function | medium | write-program | no | mimiclaw | 1 | yes | 6 | 7 | 68579 | 2721 | 20351 | 473 | 113.965 | 41.050 | 9916.015 | 2309.368 | 12.9 s |  |
| write-program-square-function | medium | write-program | no | pi | 1 | yes | 4 | 5 | 36159 | 1908 | 9766 | 395 | 0.000 | 0.000 | 2577.473 | 3997.815 | 6.5 s |  |
| write-program-string-ops | medium | write-program | no | femtoclaw | 1 | no | 6 | 5 | 81690 | 4297 | 24226 | 886 | 167.887 | 77.370 | 9984.117 | 2626.498 | 14.0 s | not solved: cx unique.cx printed 'Alice, Bob, Charlie
unique 3', want 'ana, bo, cy
unique 3' |
| write-program-string-ops | medium | write-program | no | mimiclaw | 1 | no | 10 | 10 | 129397 | 4804 | 38181 | 835 | 126.214 | 45.055 | 9815.920 | 3548.913 | 13.8 s | the agent ended with exit status 1. not solved: names.txt was changed |
| write-program-string-ops | medium | write-program | no | pi | 1 | yes | 12 | 11 | 152746 | 6109 | 40324 | 1067 | 0.000 | 0.000 | 11350.868 | 1639.141 | 12.9 s |  |
| write-script-count-lines | easy | write-script | no | femtoclaw | 1 | no | 9 | 8 | 128108 | 11084 | 36031 | 2144 | 121.910 | 78.433 | 22954.337 | 3391.517 | 26.8 s | not solved: data.txt was changed |
| write-script-count-lines | easy | write-script | no | mimiclaw | 1 | no | 10 | 10 | 129190 | 5222 | 38095 | 910 | 141.458 | 83.485 | 10604.109 | 6527.534 | 17.6 s | the agent ended with exit status 1. not solved: data.txt was changed |
| write-script-count-lines | easy | write-script | no | pi | 1 | yes | 27 | 28 | 355670 | 9664 | 88699 | 6745 | 0.000 | 0.000 | 35228.789 | 4636.596 | 39.8 s |  |
| write-script-empty-and-malformed-lines | hard | write-script | no | femtoclaw | 1 | yes | 10 | 11 | 179800 | 10979 | 53354 | 2691 | 348.235 | 126.264 | 23317.591 | 6930.899 | 31.3 s | the agent ended with exit status 1. |
| write-script-empty-and-malformed-lines | hard | write-script | no | mimiclaw | 1 | no | 10 | 10 | 175119 | 11725 | 52079 | 2870 | 89.666 | 82.816 | 13611.323 | 6707.201 | 20.7 s | the agent ended with exit status 1. not solved: cx readings.cx failed: error: readings.cx:69:6 syntax error: unexpected { |
| write-script-empty-and-malformed-lines | hard | write-script | no | pi | 1 | yes | 113 | 112 | 5481647 | 68735 | 1387790 | 12923 | 0.000 | 0.000 | 128303.801 | 6538.177 | 134.8 s |  |
| write-script-filter-errors | medium | write-script | no | femtoclaw | 1 | no | 10 | 10 | 146317 | 5350 | 41530 | 986 | 167.486 | 65.642 | 17665.469 | 4328.016 | 22.6 s | the agent ended with exit status 1. not solved: cx errors.cx printed '2: ERROR one
4: ERROR two
5: ERROR three
errors: 3', want '2: ERROR disk full
5: ERROR timeout
errors: 2' |
| write-script-filter-errors | medium | write-script | no | mimiclaw | 1 | yes | 8 | 7 | 112890 | 6577 | 32135 | 1382 | 101.351 | 70.782 | 20295.603 | 2804.298 | 23.6 s |  |
| write-script-filter-errors | medium | write-script | no | pi | 1 | no | 67 | 72 | 1902995 | 31257 | 468376 | 16964 | 0.000 | 0.000 | 50346.711 | 2964.585 | 53.3 s | not solved: cx errors.cx printed '2: [ERROR] disk full
5: [ERROR] timeout
errors: 2', want '2: ERROR disk full
5: ERROR timeout
errors: 2' |
| write-script-integer-conversion | hard | write-script | no | femtoclaw | 1 | no | 10 | 10 | 154533 | 6446 | 45700 | 1352 | 260.067 | 107.970 | 16064.526 | 5438.436 | 22.3 s | the agent ended with exit status 1. not solved: cx usage.cx failed: error: usage.cx:10:9 function 'int64' not found in package 'main' error: usage.cx:25:5 assignment mismatch: 2 variables but 1 value error: usage.cx:33:9 function 'int64' not found in package 'main' |
| write-script-integer-conversion | hard | write-script | no | mimiclaw | 1 | no | 10 | 10 | 139136 | 6448 | 39798 | 1337 | 134.669 | 77.177 | 21260.550 | 3572.167 | 25.2 s | the agent ended with exit status 1. not solved: cx usage.cx failed: error: usage.cx:34:19 syntax error: unexpected (, expected . |
| write-script-integer-conversion | hard | write-script | no | pi | 1 | no | 17 | 16 | 280290 | 11392 | 72528 | 6210 | 0.000 | 0.000 | 17641.882 | 1963.737 | 19.5 s | not solved: cx usage.cx failed: error: usage.cx:43:32 syntax error: unexpected (, expected . |
| write-script-overwrote-input-data | hard | write-script | no | femtoclaw | 1 | no | 10 | 10 | 167120 | 9361 | 48258 | 1988 | 155.993 | 67.274 | 13470.256 | 3380.100 | 17.5 s | the agent ended with exit status 1. not solved: cx stock.cx failed: error: stock.cx:72:23 syntax error: unexpected : |
| write-script-overwrote-input-data | hard | write-script | no | mimiclaw | 1 | no | 10 | 10 | 143041 | 8963 | 40781 | 1983 | 145.738 | 78.877 | 41229.834 | 5324.630 | 46.9 s | the agent ended with exit status 1. not solved: cx stock.cx failed: error: stock.cx:69:15 syntax error: unexpected comma, expected { |
| write-script-overwrote-input-data | hard | write-script | no | pi | 1 | yes | 111 | 117 | 5063177 | 75347 | 1310447 | 15959 | 0.000 | 0.000 | 75576.729 | 7190.037 | 82.7 s |  |
| write-script-sum-by-name | hard | write-script | no | femtoclaw | 1 | no | 10 | 11 | 185821 | 8410 | 55706 | 1853 | 161.241 | 99.691 | 13373.495 | 6815.923 | 20.9 s | the agent ended with exit status 1. not solved: cx sum.cx printed 'alice 13
bob 7
carol 7
total 27', want 'ana 15
bo 8
cy 3
total 26' |
| write-script-sum-by-name | hard | write-script | no | mimiclaw | 1 | no | 10 | 10 | 172200 | 11108 | 49015 | 2621 | 151.211 | 154.260 | 23904.084 | 4787.969 | 29.5 s | the agent ended with exit status 1. not solved: cx sum.cx printed 'Zoe 10
Amy 150
Ben 1
total 161', want 'ana 15
bo 8
cy 3
total 26' |
| write-script-sum-by-name | hard | write-script | no | pi | 1 | yes | 10 | 9 | 125242 | 5863 | 35993 | 1111 | 0.000 | 0.000 | 8909.167 | 1635.762 | 10.5 s |  |

| Agent | all | easy | medium | hard | write-program | fix-bug | run-and-debug | organize-files | follow-instructions | write-script | report | multi-file |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| femtoclaw | 44 of 53 | 15 of 16 | 18 of 22 | 11 of 15 | 6 of 9 | 10 of 10 | 8 of 8 | 6 of 6 | 6 of 6 | 1 of 6 | 5 of 5 | 2 of 3 |
| mimiclaw | 43 of 53 | 15 of 16 | 19 of 22 | 9 of 15 | 6 of 9 | 10 of 10 | 7 of 8 | 6 of 6 | 6 of 6 | 1 of 6 | 5 of 5 | 2 of 3 |
| pi | 50 of 53 | 16 of 16 | 20 of 22 | 14 of 15 | 8 of 9 | 10 of 10 | 8 of 8 | 6 of 6 | 6 of 6 | 4 of 6 | 5 of 5 | 3 of 3 |

zclaw is not run: it has no file tools.

summary femtoclaw: solved 44 of 53 tasks; easy 15 of 16, medium 18 of 22, hard 11 of 15; write-program 6 of 9, fix-bug 10 of 10, run-and-debug 8 of 8, organize-files 6 of 6, follow-instructions 6 of 6, write-script 1 of 6, report 5 of 5, multi-file 2 of 3
summary mimiclaw: solved 43 of 53 tasks; easy 15 of 16, medium 19 of 22, hard 9 of 15; write-program 6 of 9, fix-bug 10 of 10, run-and-debug 7 of 8, organize-files 6 of 6, follow-instructions 6 of 6, write-script 1 of 6, report 5 of 5, multi-file 2 of 3
summary pi: solved 50 of 53 tasks; easy 16 of 16, medium 20 of 22, hard 14 of 15; write-program 8 of 9, fix-bug 10 of 10, run-and-debug 8 of 8, organize-files 6 of 6, follow-instructions 6 of 6, write-script 4 of 6, report 5 of 5, multi-file 3 of 3
