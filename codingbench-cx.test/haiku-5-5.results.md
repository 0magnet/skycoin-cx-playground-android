# Coding benchmark run

Model: anthropic at https://api.anthropic.com/v1/messages, model claude-haiku-5-5
Recorded: 2026-11-29 19:07 UTC
Runs per task: 3, a task counts as solved when 2 of them solve it
Cost: $0.1074 from the usage of the replies

| Task | Tier | Category | Network tag | Agent | Run | Solved | Model turns | Tool calls | Bytes sent | Bytes received | Tokens in | Tokens out | Encode ms | Decode ms | Network ms | Other ms | Wall time | Note |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| fix-bug-compile-error-in-three-files | medium | fix-bug | no | femtoclaw | 1 | yes | 4 | 6 | 38205 | 6455 | 1892 | 981 | 33.734 | 29.496 | 5984.349 | 755.987 | 7.0 s |  |
| fix-bug-compile-error-in-three-files | medium | fix-bug | no | femtoclaw | 2 | yes | 4 | 5 | 37927 | 6004 | 1756 | 804 | 36.508 | 29.133 | 5585.032 | 693.780 | 6.5 s |  |
| fix-bug-compile-error-in-three-files | medium | fix-bug | no | femtoclaw | 3 | yes | 4 | 5 | 37890 | 6156 | 1733 | 904 | 33.824 | 28.710 | 5702.556 | 720.402 | 6.7 s |  |
| fix-bug-compile-error-in-three-files | medium | fix-bug | no | mimiclaw | 1 | yes | 4 | 6 | 32480 | 6321 | 1870 | 909 | 29.969 | 28.808 | 7844.801 | 775.488 | 8.9 s |  |
| fix-bug-compile-error-in-three-files | medium | fix-bug | no | mimiclaw | 2 | yes | 3 | 5 | 24534 | 6251 | 1545 | 1072 | 26.254 | 25.692 | 6867.641 | 708.141 | 7.9 s |  |
| fix-bug-compile-error-in-three-files | medium | fix-bug | no | mimiclaw | 3 | yes | 4 | 5 | 32227 | 7562 | 1748 | 1258 | 50.641 | 37.137 | 8340.722 | 709.236 | 9.4 s |  |
| fix-bug-greeting-typo | easy | fix-bug | no | femtoclaw | 1 | yes | 3 | 2 | 26944 | 2070 | 683 | 231 | 27.750 | 13.019 | 2765.780 | 456.947 | 3.5 s |  |
| fix-bug-greeting-typo | easy | fix-bug | no | femtoclaw | 2 | yes | 3 | 2 | 26944 | 2074 | 683 | 236 | 26.196 | 12.877 | 2703.905 | 456.133 | 3.4 s |  |
| fix-bug-greeting-typo | easy | fix-bug | no | femtoclaw | 3 | yes | 3 | 2 | 26944 | 2088 | 683 | 243 | 26.582 | 12.882 | 2514.513 | 567.305 | 3.3 s |  |
| fix-bug-greeting-typo | easy | fix-bug | no | mimiclaw | 1 | yes | 3 | 2 | 22693 | 2074 | 683 | 236 | 24.717 | 16.963 | 3260.881 | 424.900 | 3.9 s |  |
| fix-bug-greeting-typo | easy | fix-bug | no | mimiclaw | 2 | yes | 3 | 2 | 22693 | 2074 | 683 | 236 | 25.244 | 12.433 | 3599.261 | 404.116 | 4.2 s |  |
| fix-bug-greeting-typo | easy | fix-bug | no | mimiclaw | 3 | yes | 3 | 2 | 22693 | 3056 | 683 | 278 | 24.536 | 16.531 | 3490.070 | 403.981 | 4.1 s |  |
| fix-bug-max-of-negatives | medium | fix-bug | no | femtoclaw | 1 | yes | 3 | 2 | 28163 | 5963 | 1153 | 839 | 24.224 | 24.637 | 5371.449 | 594.835 | 6.2 s |  |
| fix-bug-max-of-negatives | medium | fix-bug | no | femtoclaw | 2 | yes | 3 | 2 | 27737 | 7567 | 1020 | 1012 | 25.474 | 31.867 | 6921.175 | 605.431 | 7.8 s |  |
| fix-bug-max-of-negatives | medium | fix-bug | no | femtoclaw | 3 | yes | 3 | 2 | 27895 | 4666 | 1065 | 514 | 24.288 | 21.551 | 4082.785 | 557.569 | 4.9 s |  |
| fix-bug-max-of-negatives | medium | fix-bug | no | mimiclaw | 1 | yes | 3 | 2 | 23486 | 5601 | 1020 | 702 | 23.593 | 22.996 | 4802.019 | 578.377 | 5.6 s |  |
| fix-bug-max-of-negatives | medium | fix-bug | no | mimiclaw | 2 | yes | 3 | 2 | 23486 | 5706 | 1020 | 773 | 22.070 | 23.308 | 4941.951 | 593.979 | 5.9 s |  |
| fix-bug-max-of-negatives | medium | fix-bug | no | mimiclaw | 3 | yes | 4 | 3 | 32749 | 8244 | 1855 | 1105 | 30.059 | 37.601 | 7253.613 | 701.741 | 8.2 s |  |
| fix-bug-remove-debug-print | easy | fix-bug | no | femtoclaw | 1 | yes | 3 | 2 | 27132 | 2037 | 753 | 218 | 29.217 | 12.160 | 2698.875 | 470.032 | 3.4 s |  |
| fix-bug-remove-debug-print | easy | fix-bug | no | femtoclaw | 2 | yes | 3 | 2 | 27132 | 3039 | 753 | 258 | 28.720 | 16.604 | 2684.865 | 468.188 | 3.4 s |  |
| fix-bug-remove-debug-print | easy | fix-bug | no | femtoclaw | 3 | yes | 3 | 2 | 27132 | 2053 | 753 | 226 | 30.313 | 14.128 | 2689.972 | 479.091 | 3.4 s |  |
| fix-bug-remove-debug-print | easy | fix-bug | no | mimiclaw | 1 | yes | 3 | 2 | 22881 | 2037 | 753 | 218 | 22.951 | 12.520 | 3752.999 | 394.679 | 4.3 s |  |
| fix-bug-remove-debug-print | easy | fix-bug | no | mimiclaw | 2 | yes | 3 | 2 | 22881 | 2060 | 753 | 229 | 23.811 | 12.354 | 3609.488 | 439.970 | 4.2 s |  |
| fix-bug-remove-debug-print | easy | fix-bug | no | mimiclaw | 3 | yes | 3 | 2 | 22881 | 2037 | 753 | 218 | 49.368 | 20.294 | 3487.805 | 463.704 | 4.2 s |  |
| fix-bug-sum-off-by-one | easy | fix-bug | no | femtoclaw | 1 | yes | 3 | 2 | 27242 | 3226 | 826 | 357 | 31.172 | 18.924 | 3102.819 | 504.875 | 3.9 s |  |
| fix-bug-sum-off-by-one | easy | fix-bug | no | femtoclaw | 2 | yes | 3 | 2 | 27260 | 3233 | 839 | 363 | 26.936 | 18.695 | 3421.246 | 1461.876 | 5.1 s |  |
| fix-bug-sum-off-by-one | easy | fix-bug | no | femtoclaw | 3 | yes | 3 | 2 | 27242 | 3239 | 826 | 349 | 43.748 | 19.868 | 3711.620 | 907.235 | 5.3 s |  |
| fix-bug-sum-off-by-one | easy | fix-bug | no | mimiclaw | 1 | yes | 3 | 2 | 23006 | 3268 | 838 | 372 | 31.930 | 23.103 | 4707.029 | 548.354 | 5.6 s |  |
| fix-bug-sum-off-by-one | easy | fix-bug | no | mimiclaw | 2 | yes | 3 | 2 | 22991 | 3230 | 826 | 355 | 71.157 | 35.825 | 4272.950 | 524.304 | 5.5 s |  |
| fix-bug-sum-off-by-one | easy | fix-bug | no | mimiclaw | 3 | yes | 3 | 2 | 22991 | 3240 | 826 | 361 | 31.044 | 25.221 | 5633.192 | 1252.577 | 7.2 s |  |
| fix-bug-three-bugs-two-files | hard | fix-bug | no | femtoclaw | 1 | yes | 3 | 4 | 30949 | 10012 | 2380 | 2024 | 41.620 | 44.143 | 9986.079 | 776.188 | 11.4 s |  |
| fix-bug-three-bugs-two-files | hard | fix-bug | no | femtoclaw | 2 | yes | 3 | 4 | 30499 | 9379 | 2232 | 1813 | 25.432 | 38.056 | 8471.000 | 683.778 | 9.4 s |  |
| fix-bug-three-bugs-two-files | hard | fix-bug | no | femtoclaw | 3 | yes | 3 | 4 | 30414 | 9701 | 2191 | 1914 | 26.797 | 44.073 | 9162.573 | 762.081 | 10.2 s |  |
| fix-bug-three-bugs-two-files | hard | fix-bug | no | mimiclaw | 1 | yes | 3 | 4 | 26501 | 10361 | 2320 | 2107 | 23.953 | 39.204 | 10300.874 | 671.808 | 11.2 s |  |
| fix-bug-three-bugs-two-files | hard | fix-bug | no | mimiclaw | 2 | yes | 3 | 4 | 26427 | 11123 | 2296 | 2364 | 21.693 | 41.978 | 11319.043 | 659.103 | 12.2 s |  |
| fix-bug-three-bugs-two-files | hard | fix-bug | no | mimiclaw | 3 | yes | 3 | 4 | 25950 | 9132 | 2111 | 1757 | 21.494 | 33.726 | 8679.343 | 619.355 | 9.5 s |  |
| follow-instructions-aligned-table | medium | follow-instructions | no | femtoclaw | 1 | no | 3 | 2 | 27458 | 7029 | 789 | 817 | 26.264 | 25.174 | 5715.020 | 561.816 | 6.5 s | not solved: table.cx is missing |
| follow-instructions-aligned-table | medium | follow-instructions | no | femtoclaw | 2 | no | 4 | 3 | 37366 | 9625 | 1296 | 1265 | 34.021 | 38.114 | 8066.193 | 791.794 | 9.1 s | not solved: cx table.cx failed: error: table.cx:1:1 no package clause |
| follow-instructions-aligned-table | medium | follow-instructions | no | femtoclaw | 3 | no | 5 | 5 | 47841 | 11272 | 2002 | 1344 | 43.533 | 58.517 | 9376.838 | 2102.829 | 11.8 s | not solved: cx table.cx failed: error: table.cx:1:1 no package clause |
| follow-instructions-aligned-table | medium | follow-instructions | no | mimiclaw | 1 | no | 3 | 2 | 23570 | 7423 | 881 | 919 | 41.416 | 66.071 | 6656.300 | 1188.520 | 8.5 s | not solved: table.cx is missing |
| follow-instructions-aligned-table | medium | follow-instructions | no | mimiclaw | 2 | no | 4 | 3 | 31811 | 9197 | 1344 | 1140 | 53.245 | 42.243 | 7548.021 | 748.575 | 9.2 s | not solved: cx table.cx failed: error: table.cx:1:1 no package clause |
| follow-instructions-aligned-table | medium | follow-instructions | no | mimiclaw | 3 | no | 4 | 3 | 31707 | 9291 | 1290 | 1200 | 28.688 | 34.892 | 7582.072 | 669.915 | 8.5 s | not solved: cx table.cx failed: error: table.cx:1:1 no package clause |
| follow-instructions-change-version-only | easy | follow-instructions | no | femtoclaw | 1 | yes | 3 | 2 | 27427 | 3187 | 837 | 303 | 26.028 | 18.597 | 2897.963 | 1159.801 | 4.3 s |  |
| follow-instructions-change-version-only | easy | follow-instructions | no | femtoclaw | 2 | yes | 3 | 2 | 27427 | 3066 | 837 | 269 | 40.884 | 23.191 | 3752.876 | 607.857 | 4.7 s |  |
| follow-instructions-change-version-only | easy | follow-instructions | no | femtoclaw | 3 | yes | 3 | 2 | 27427 | 3208 | 837 | 307 | 34.715 | 20.453 | 3238.462 | 991.881 | 4.5 s |  |
| follow-instructions-change-version-only | easy | follow-instructions | no | mimiclaw | 1 | yes | 3 | 2 | 23176 | 2083 | 837 | 235 | 35.951 | 15.312 | 2550.001 | 502.364 | 3.3 s |  |
| follow-instructions-change-version-only | easy | follow-instructions | no | mimiclaw | 2 | yes | 3 | 2 | 23176 | 2116 | 837 | 245 | 33.078 | 19.893 | 2979.915 | 507.794 | 3.7 s |  |
| follow-instructions-change-version-only | easy | follow-instructions | no | mimiclaw | 3 | yes | 3 | 2 | 23176 | 2116 | 837 | 245 | 30.990 | 27.326 | 2851.779 | 670.543 | 3.8 s |  |
| follow-instructions-clamp-signature | medium | follow-instructions | no | femtoclaw | 1 | yes | 3 | 3 | 28523 | 6817 | 1402 | 978 | 28.229 | 40.733 | 5663.244 | 643.823 | 6.7 s |  |
| follow-instructions-clamp-signature | medium | follow-instructions | no | femtoclaw | 2 | yes | 3 | 3 | 28487 | 6887 | 1392 | 942 | 25.727 | 25.629 | 5640.111 | 591.329 | 6.5 s |  |
| follow-instructions-clamp-signature | medium | follow-instructions | no | femtoclaw | 3 | yes | 3 | 3 | 28487 | 6737 | 1392 | 941 | 25.735 | 26.540 | 5518.327 | 608.857 | 6.3 s |  |
| follow-instructions-clamp-signature | medium | follow-instructions | no | mimiclaw | 1 | yes | 3 | 4 | 24624 | 6810 | 1584 | 974 | 25.361 | 29.083 | 5696.464 | 564.574 | 6.5 s |  |
| follow-instructions-clamp-signature | medium | follow-instructions | no | mimiclaw | 2 | yes | 3 | 3 | 24236 | 6481 | 1392 | 814 | 23.490 | 28.055 | 5021.140 | 582.493 | 5.8 s |  |
| follow-instructions-clamp-signature | medium | follow-instructions | no | mimiclaw | 3 | yes | 3 | 3 | 24236 | 6614 | 1392 | 848 | 23.393 | 27.559 | 5145.507 | 523.398 | 5.9 s |  |
| follow-instructions-report-from-spec | hard | follow-instructions | no | femtoclaw | 1 | no | 4 | 4 | 38736 | 9328 | 1869 | 1563 | 34.554 | 36.092 | 10124.695 | 773.796 | 11.2 s | not solved: cx report/main.cx report/data.cx failed: error: report/main.cx:1:1 no package clause error: report/data.cx:1:1 no package clause |
| follow-instructions-report-from-spec | hard | follow-instructions | no | femtoclaw | 2 | no | 6 | 7 | 60829 | 14783 | 3561 | 2371 | 51.255 | 59.572 | 16343.372 | 1160.219 | 17.8 s | not solved: cx report/main.cx report/data.cx failed: error: report/main.cx:1:1 no package clause error: report/data.cx:1:1 no package clause |
| follow-instructions-report-from-spec | hard | follow-instructions | no | femtoclaw | 3 | no | 6 | 7 | 61972 | 13599 | 4081 | 1975 | 52.312 | 53.830 | 15275.129 | 1187.871 | 16.8 s | not solved: cx report/main.cx report/data.cx failed: error: report/main.cx:1:1 no package clause error: report/data.cx:1:1 no package clause |
| follow-instructions-report-from-spec | hard | follow-instructions | no | mimiclaw | 1 | no | 6 | 6 | 53362 | 12519 | 3894 | 1918 | 46.642 | 51.356 | 10859.114 | 1071.369 | 12.2 s | not solved: cx report/main.cx report/data.cx failed: error: report/main.cx:1:1 no package clause error: report/data.cx:1:1 no package clause |
| follow-instructions-report-from-spec | hard | follow-instructions | no | mimiclaw | 2 | no | 6 | 6 | 52344 | 16207 | 3420 | 2405 | 46.155 | 59.505 | 13884.486 | 1086.123 | 15.3 s | not solved: cx report/main.cx report/data.cx failed: error: report/main.cx:1:1 no package clause error: report/data.cx:1:1 no package clause |
| follow-instructions-report-from-spec | hard | follow-instructions | no | mimiclaw | 3 | no | 5 | 7 | 43542 | 12554 | 3155 | 2041 | 36.231 | 47.512 | 10529.220 | 897.556 | 11.7 s | not solved: cx report/main.cx report/data.cx failed: error: report/main.cx:1:1 no package clause error: report/data.cx:1:1 no package clause |
| follow-instructions-squares-csv | easy | follow-instructions | no | femtoclaw | 1 | no | 5 | 4 | 47744 | 10460 | 2028 | 1438 | 42.185 | 43.325 | 9008.857 | 970.974 | 10.2 s | not solved: cx squares.cx failed: error: squares.cx:1:1 no package clause |
| follow-instructions-squares-csv | easy | follow-instructions | no | femtoclaw | 2 | no | 4 | 3 | 37153 | 9527 | 1231 | 1209 | 53.643 | 39.509 | 7855.079 | 826.149 | 8.9 s | not solved: cx squares.cx failed: error: squares.cx:1:1 no package clause |
| follow-instructions-squares-csv | easy | follow-instructions | no | femtoclaw | 3 | no | 3 | 3 | 28209 | 6566 | 1135 | 1029 | 33.970 | 27.763 | 5854.657 | 581.625 | 6.7 s | not solved: cx squares.cx failed: error: squares.cx:1:1 no package clause |
| follow-instructions-squares-csv | easy | follow-instructions | no | mimiclaw | 1 | no | 5 | 4 | 40794 | 11130 | 2059 | 1584 | 37.594 | 46.651 | 9397.775 | 953.931 | 10.6 s | not solved: cx squares.cx failed: error: squares.cx:1:1 no package clause |
| follow-instructions-squares-csv | easy | follow-instructions | no | mimiclaw | 2 | no | 5 | 4 | 40758 | 11190 | 2042 | 1638 | 39.612 | 43.985 | 9578.530 | 922.142 | 10.8 s | not solved: cx squares.cx failed: error: squares.cx:1:1 no package clause |
| follow-instructions-squares-csv | easy | follow-instructions | no | mimiclaw | 3 | no | 3 | 3 | 23497 | 7642 | 973 | 1042 | 25.129 | 32.762 | 6316.502 | 552.755 | 7.1 s | not solved: squares.cx is missing |
| organize-files-change-setting-in-config | easy | organize-files | no | femtoclaw | 1 | yes | 3 | 3 | 27674 | 6101 | 1059 | 651 | 28.706 | 39.078 | 6125.801 | 1020.568 | 7.4 s |  |
| organize-files-change-setting-in-config | easy | organize-files | no | femtoclaw | 2 | yes | 3 | 3 | 27674 | 5967 | 1059 | 613 | 29.075 | 24.708 | 5365.819 | 563.066 | 6.2 s |  |
| organize-files-change-setting-in-config | easy | organize-files | no | femtoclaw | 3 | yes | 3 | 3 | 27674 | 5976 | 1059 | 609 | 26.810 | 25.365 | 4972.472 | 539.720 | 5.7 s |  |
| organize-files-change-setting-in-config | easy | organize-files | no | mimiclaw | 1 | yes | 3 | 3 | 23423 | 6015 | 1059 | 644 | 25.469 | 26.845 | 5153.338 | 532.983 | 5.9 s |  |
| organize-files-change-setting-in-config | easy | organize-files | no | mimiclaw | 2 | yes | 3 | 3 | 23423 | 5753 | 1059 | 551 | 25.135 | 30.788 | 5262.465 | 577.137 | 6.1 s |  |
| organize-files-change-setting-in-config | easy | organize-files | no | mimiclaw | 3 | yes | 3 | 3 | 23423 | 5999 | 1059 | 638 | 21.513 | 24.187 | 6191.297 | 663.648 | 7.1 s |  |
| organize-files-copy-template | easy | organize-files | no | femtoclaw | 1 | yes | 4 | 5 | 37916 | 4457 | 1764 | 565 | 36.399 | 26.277 | 4476.731 | 670.127 | 5.4 s |  |
| organize-files-copy-template | easy | organize-files | no | femtoclaw | 2 | yes | 4 | 4 | 37705 | 4577 | 1643 | 572 | 37.239 | 24.887 | 4314.998 | 651.946 | 5.2 s |  |
| organize-files-copy-template | easy | organize-files | no | femtoclaw | 3 | yes | 3 | 3 | 27454 | 3646 | 944 | 453 | 29.579 | 17.163 | 3298.810 | 562.660 | 4.1 s |  |
| organize-files-copy-template | easy | organize-files | no | mimiclaw | 1 | yes | 4 | 5 | 32275 | 4884 | 1774 | 693 | 48.975 | 39.266 | 5099.558 | 600.387 | 6.0 s |  |
| organize-files-copy-template | easy | organize-files | no | mimiclaw | 2 | yes | 3 | 3 | 23146 | 3396 | 865 | 353 | 22.287 | 18.603 | 3038.397 | 429.239 | 3.7 s |  |
| organize-files-copy-template | easy | organize-files | no | mimiclaw | 3 | yes | 4 | 4 | 32031 | 4365 | 1649 | 521 | 31.169 | 22.915 | 4346.392 | 596.656 | 5.2 s |  |
| organize-files-move-function | medium | organize-files | no | femtoclaw | 1 | yes | 3 | 3 | 27796 | 4224 | 1023 | 635 | 26.692 | 18.760 | 4056.449 | 535.339 | 4.8 s |  |
| organize-files-move-function | medium | organize-files | no | femtoclaw | 2 | yes | 3 | 3 | 27796 | 5104 | 1023 | 640 | 27.997 | 22.503 | 4458.709 | 554.502 | 5.2 s |  |
| organize-files-move-function | medium | organize-files | no | femtoclaw | 3 | yes | 3 | 3 | 27833 | 6457 | 1059 | 782 | 28.014 | 26.470 | 4878.812 | 569.588 | 5.7 s |  |
| organize-files-move-function | medium | organize-files | no | mimiclaw | 1 | yes | 4 | 4 | 32495 | 8377 | 1803 | 945 | 29.131 | 34.370 | 8529.002 | 673.803 | 9.4 s |  |
| organize-files-move-function | medium | organize-files | no | mimiclaw | 2 | yes | 3 | 3 | 23545 | 5441 | 1023 | 726 | 22.843 | 25.216 | 5458.969 | 504.231 | 6.2 s |  |
| organize-files-move-function | medium | organize-files | no | mimiclaw | 3 | yes | 3 | 3 | 23545 | 5327 | 1023 | 705 | 22.538 | 23.144 | 6973.634 | 479.550 | 7.7 s |  |
| organize-files-rename-global | medium | organize-files | no | femtoclaw | 1 | yes | 3 | 4 | 28121 | 6685 | 1242 | 855 | 29.844 | 29.384 | 5231.745 | 565.676 | 6.0 s |  |
| organize-files-rename-global | medium | organize-files | no | femtoclaw | 2 | yes | 3 | 4 | 28121 | 6735 | 1242 | 872 | 34.851 | 40.287 | 5589.182 | 697.906 | 6.5 s |  |
| organize-files-rename-global | medium | organize-files | no | femtoclaw | 3 | yes | 3 | 4 | 28246 | 6684 | 1280 | 864 | 43.648 | 26.491 | 5334.256 | 571.667 | 6.2 s |  |
| organize-files-rename-global | medium | organize-files | no | mimiclaw | 1 | yes | 3 | 4 | 23870 | 6843 | 1242 | 901 | 21.382 | 26.464 | 5690.701 | 543.641 | 6.5 s |  |
| organize-files-rename-global | medium | organize-files | no | mimiclaw | 2 | yes | 3 | 4 | 23870 | 7009 | 1242 | 973 | 21.566 | 28.057 | 5999.692 | 541.796 | 6.8 s |  |
| organize-files-rename-global | medium | organize-files | no | mimiclaw | 3 | yes | 3 | 4 | 23870 | 6797 | 1242 | 889 | 27.203 | 34.686 | 5540.796 | 580.952 | 6.4 s |  |
| organize-files-split-into-library | hard | organize-files | no | femtoclaw | 1 | yes | 4 | 7 | 42776 | 9651 | 3833 | 1473 | 46.244 | 40.538 | 7727.495 | 905.353 | 9.1 s |  |
| organize-files-split-into-library | hard | organize-files | no | femtoclaw | 2 | yes | 3 | 6 | 30823 | 7821 | 2363 | 1339 | 26.392 | 36.941 | 6431.920 | 661.130 | 7.3 s |  |
| organize-files-split-into-library | hard | organize-files | no | femtoclaw | 3 | yes | 3 | 6 | 30823 | 7672 | 2363 | 1255 | 25.123 | 33.182 | 6061.169 | 681.807 | 7.0 s |  |
| organize-files-split-into-library | hard | organize-files | no | mimiclaw | 1 | yes | 4 | 8 | 36184 | 9828 | 3387 | 1519 | 31.084 | 44.363 | 7997.194 | 828.303 | 9.1 s |  |
| organize-files-split-into-library | hard | organize-files | no | mimiclaw | 2 | yes | 4 | 7 | 35447 | 8219 | 3068 | 1304 | 30.432 | 35.768 | 7030.883 | 748.002 | 8.0 s |  |
| organize-files-split-into-library | hard | organize-files | no | mimiclaw | 3 | yes | 5 | 7 | 45809 | 9879 | 4412 | 1372 | 41.121 | 42.231 | 7987.510 | 918.634 | 9.2 s |  |
| run-and-debug-calendar-tests | hard | run-and-debug | no | femtoclaw | 1 | yes | 4 | 6 | 44407 | 10928 | 4849 | 1765 | 43.981 | 48.266 | 11299.843 | 1032.906 | 12.6 s |  |
| run-and-debug-calendar-tests | hard | run-and-debug | no | femtoclaw | 2 | yes | 3 | 5 | 32272 | 8884 | 3122 | 1621 | 26.304 | 46.422 | 9596.850 | 715.620 | 10.6 s |  |
| run-and-debug-calendar-tests | hard | run-and-debug | no | femtoclaw | 3 | yes | 4 | 6 | 44447 | 10757 | 4868 | 1706 | 37.344 | 45.678 | 10845.130 | 971.121 | 12.1 s |  |
| run-and-debug-calendar-tests | hard | run-and-debug | no | mimiclaw | 1 | yes | 3 | 4 | 27394 | 8035 | 2843 | 1321 | 25.584 | 41.125 | 8280.815 | 808.714 | 9.3 s |  |
| run-and-debug-calendar-tests | hard | run-and-debug | no | mimiclaw | 2 | yes | 4 | 6 | 38825 | 10941 | 4891 | 1741 | 35.987 | 60.674 | 11258.864 | 1601.432 | 13.2 s |  |
| run-and-debug-calendar-tests | hard | run-and-debug | no | mimiclaw | 3 | yes | 4 | 6 | 38931 | 11178 | 4941 | 1829 | 37.315 | 43.051 | 12518.377 | 916.474 | 13.9 s |  |
| run-and-debug-compile-error | easy | run-and-debug | no | femtoclaw | 1 | yes | 3 | 4 | 28923 | 5280 | 1506 | 695 | 24.986 | 27.546 | 5315.590 | 613.247 | 6.2 s |  |
| run-and-debug-compile-error | easy | run-and-debug | no | femtoclaw | 2 | yes | 3 | 3 | 28485 | 5061 | 1309 | 620 | 26.306 | 21.979 | 5999.272 | 579.636 | 6.8 s |  |
| run-and-debug-compile-error | easy | run-and-debug | no | femtoclaw | 3 | yes | 3 | 3 | 28524 | 5370 | 1320 | 696 | 27.728 | 22.244 | 5214.587 | 600.573 | 6.0 s |  |
| run-and-debug-compile-error | easy | run-and-debug | no | mimiclaw | 1 | yes | 3 | 3 | 24276 | 5531 | 1321 | 776 | 26.566 | 29.263 | 5911.973 | 514.280 | 6.7 s |  |
| run-and-debug-compile-error | easy | run-and-debug | no | mimiclaw | 2 | yes | 3 | 4 | 24722 | 6859 | 1522 | 922 | 24.219 | 27.427 | 6668.881 | 570.428 | 7.5 s |  |
| run-and-debug-compile-error | easy | run-and-debug | no | mimiclaw | 3 | yes | 4 | 4 | 33606 | 7947 | 2193 | 1113 | 34.845 | 34.331 | 9116.925 | 710.995 | 10.1 s |  |
| run-and-debug-failing-self-test | medium | run-and-debug | no | femtoclaw | 1 | yes | 3 | 3 | 29233 | 6302 | 1727 | 868 | 26.820 | 33.659 | 8012.626 | 663.908 | 8.9 s |  |
| run-and-debug-failing-self-test | medium | run-and-debug | no | femtoclaw | 2 | yes | 3 | 3 | 29221 | 6378 | 1719 | 902 | 27.913 | 25.995 | 6497.820 | 721.878 | 7.4 s |  |
| run-and-debug-failing-self-test | medium | run-and-debug | no | femtoclaw | 3 | yes | 3 | 3 | 29172 | 6372 | 1692 | 894 | 38.409 | 26.450 | 6869.545 | 646.677 | 7.8 s |  |
| run-and-debug-failing-self-test | medium | run-and-debug | no | mimiclaw | 1 | yes | 3 | 3 | 24996 | 6381 | 1731 | 879 | 22.963 | 28.320 | 5007.187 | 606.419 | 5.9 s |  |
| run-and-debug-failing-self-test | medium | run-and-debug | no | mimiclaw | 2 | yes | 3 | 3 | 24929 | 6289 | 1700 | 861 | 23.257 | 25.441 | 5110.902 | 573.979 | 5.9 s |  |
| run-and-debug-failing-self-test | medium | run-and-debug | no | mimiclaw | 3 | yes | 3 | 3 | 25008 | 6236 | 1743 | 885 | 25.875 | 32.415 | 4969.554 | 581.886 | 5.8 s |  |
| run-and-debug-index-out-of-range | medium | run-and-debug | no | femtoclaw | 1 | yes | 3 | 3 | 28908 | 4775 | 1592 | 602 | 24.759 | 21.989 | 6795.575 | 593.345 | 7.6 s |  |
| run-and-debug-index-out-of-range | medium | run-and-debug | no | femtoclaw | 2 | yes | 3 | 3 | 28908 | 4586 | 1595 | 521 | 26.097 | 21.362 | 5314.838 | 563.678 | 6.1 s |  |
| run-and-debug-index-out-of-range | medium | run-and-debug | no | femtoclaw | 3 | yes | 3 | 3 | 28942 | 3759 | 1602 | 525 | 25.024 | 17.889 | 5129.346 | 581.228 | 5.9 s |  |
| run-and-debug-index-out-of-range | medium | run-and-debug | no | mimiclaw | 1 | yes | 3 | 3 | 24649 | 4488 | 1583 | 459 | 32.412 | 20.848 | 5827.193 | 541.627 | 6.6 s |  |
| run-and-debug-index-out-of-range | medium | run-and-debug | no | mimiclaw | 2 | yes | 3 | 3 | 24711 | 4652 | 1615 | 542 | 37.265 | 43.902 | 4614.824 | 1052.555 | 6.0 s |  |
| run-and-debug-index-out-of-range | medium | run-and-debug | no | mimiclaw | 3 | yes | 3 | 3 | 24662 | 4712 | 1589 | 574 | 31.462 | 29.318 | 5339.192 | 529.889 | 6.2 s |  |
| write-program-fizzbuzz | easy | write-program | no | femtoclaw | 1 | no | 2 | 1 | 18054 | 3430 | 563 | 545 | 24.185 | 14.847 | 4372.986 | 367.328 | 5.0 s | not solved: cx fizzbuzz.cx failed: error: fizzbuzz.cx:1:1 no package clause |
| write-program-fizzbuzz | easy | write-program | no | femtoclaw | 2 | no | 2 | 1 | 18054 | 3448 | 563 | 545 | 16.701 | 13.881 | 3805.140 | 371.343 | 4.4 s | not solved: cx fizzbuzz.cx failed: error: fizzbuzz.cx:1:1 no package clause |
| write-program-fizzbuzz | easy | write-program | no | femtoclaw | 3 | no | 2 | 2 | 18621 | 3688 | 826 | 668 | 16.868 | 15.805 | 4347.467 | 410.526 | 5.0 s | not solved: cx fizzbuzz.cx failed: error: fizzbuzz.cx:1:1 no package clause |
| write-program-fizzbuzz | easy | write-program | no | mimiclaw | 1 | no | 2 | 2 | 16093 | 3714 | 966 | 718 | 14.656 | 25.506 | 4003.376 | 368.729 | 4.6 s | not solved: cx fizzbuzz.cx failed: error: fizzbuzz.cx:1:1 no package clause |
| write-program-fizzbuzz | easy | write-program | no | mimiclaw | 2 | no | 2 | 2 | 15787 | 3597 | 826 | 631 | 15.469 | 16.111 | 3415.093 | 342.120 | 4.0 s | not solved: cx fizzbuzz.cx failed: error: fizzbuzz.cx:1:1 no package clause |
| write-program-fizzbuzz | easy | write-program | no | mimiclaw | 3 | no | 3 | 2 | 23134 | 6029 | 895 | 937 | 27.471 | 28.933 | 5666.270 | 521.396 | 6.4 s | not solved: cx fizzbuzz.cx failed: error: fizzbuzz.cx:1:1 no package clause |
| write-program-hello | easy | write-program | no | femtoclaw | 1 | yes | 2 | 1 | 17693 | 2951 | 373 | 348 | 17.603 | 19.927 | 3033.051 | 347.777 | 3.6 s |  |
| write-program-hello | easy | write-program | no | femtoclaw | 2 | yes | 3 | 2 | 26886 | 4845 | 627 | 515 | 29.973 | 20.873 | 5723.553 | 533.179 | 6.5 s |  |
| write-program-hello | easy | write-program | no | femtoclaw | 3 | yes | 3 | 2 | 26886 | 5008 | 627 | 552 | 25.393 | 20.641 | 4699.331 | 516.153 | 5.4 s |  |
| write-program-hello | easy | write-program | no | mimiclaw | 1 | yes | 2 | 1 | 14859 | 2754 | 373 | 285 | 14.781 | 15.954 | 2369.171 | 305.997 | 2.9 s |  |
| write-program-hello | easy | write-program | no | mimiclaw | 2 | yes | 2 | 1 | 14859 | 2828 | 373 | 310 | 14.514 | 11.953 | 2355.700 | 291.453 | 2.9 s |  |
| write-program-hello | easy | write-program | no | mimiclaw | 3 | yes | 2 | 1 | 14859 | 3123 | 373 | 386 | 16.502 | 13.553 | 2815.250 | 304.229 | 3.3 s |  |
| write-program-primes-below-30 | medium | write-program | no | femtoclaw | 1 | no | 5 | 4 | 47322 | 12245 | 1669 | 1591 | 45.319 | 47.440 | 9454.014 | 972.034 | 10.7 s | not solved: cx primes.cx failed: error: primes.cx:1:1 no package clause |
| write-program-primes-below-30 | medium | write-program | no | femtoclaw | 2 | no | 3 | 3 | 27634 | 6885 | 881 | 796 | 25.104 | 31.341 | 5674.052 | 607.839 | 6.5 s | not solved: primes.cx is missing |
| write-program-primes-below-30 | medium | write-program | no | femtoclaw | 3 | no | 3 | 2 | 27216 | 7038 | 656 | 821 | 36.145 | 30.827 | 5970.846 | 924.684 | 7.2 s | not solved: primes.cx is missing |
| write-program-primes-below-30 | medium | write-program | no | mimiclaw | 1 | no | 4 | 4 | 31282 | 8819 | 1103 | 984 | 35.972 | 47.364 | 8478.773 | 1895.595 | 10.8 s | not solved: primes.cx is missing |
| write-program-primes-below-30 | medium | write-program | no | mimiclaw | 2 | no | 2 | 2 | 15316 | 5003 | 500 | 631 | 27.366 | 48.098 | 5267.296 | 935.613 | 6.8 s | not solved: primes.cx is missing |
| write-program-primes-below-30 | medium | write-program | no | mimiclaw | 3 | no | 3 | 2 | 22958 | 7333 | 656 | 900 | 52.967 | 192.655 | 10708.352 | 2696.955 | 14.2 s | not solved: primes.cx is missing |
| write-program-sort-ints | hard | write-program | no | femtoclaw | 1 | no | 3 | 2 | 28309 | 7822 | 1198 | 1603 | 98.826 | 86.052 | 9945.619 | 1365.689 | 12.5 s | not solved: cx sort.cx failed: error: sort.cx:3:8 could not import fmt ($CXPATH/src/fmt: source file or library not found) error: sort.cx:8:21 syntax error: unexpected comma, expected { |
| write-program-sort-ints | hard | write-program | no | femtoclaw | 2 | no | 2 | 2 | 20167 | 8065 | 1463 | 1861 | 26.218 | 36.775 | 9312.441 | 616.551 | 10.3 s | not solved: cx sort.cx failed: error: sort.cx:3:8 could not import fmt ($CXPATH/src/fmt: source file or library not found) error: sort.cx:9:21 syntax error: unexpected comma, expected { |
| write-program-sort-ints | hard | write-program | no | femtoclaw | 3 | no | 2 | 2 | 20193 | 5817 | 1475 | 1435 | 22.099 | 38.592 | 6977.064 | 562.828 | 7.8 s | not solved: cx sort.cx failed: error: sort.cx:3:8 could not import fmt ($CXPATH/src/fmt: source file or library not found) error: sort.cx:8:21 syntax error: unexpected comma, expected { |
| write-program-sort-ints | hard | write-program | no | mimiclaw | 1 | no | 2 | 2 | 17660 | 6723 | 1496 | 1362 | 15.275 | 32.364 | 7500.867 | 527.437 | 8.3 s | not solved: cx sort.cx failed: error: sort.cx:1:1 no package clause |
| write-program-sort-ints | hard | write-program | no | mimiclaw | 2 | no | 2 | 2 | 17249 | 6102 | 1447 | 1535 | 17.035 | 37.323 | 8793.955 | 543.472 | 9.6 s | not solved: cx sort.cx failed: error: sort.cx:3:8 could not import fmt ($CXPATH/src/fmt: source file or library not found) error: sort.cx:8:21 syntax error: unexpected comma, expected { |
| write-program-sort-ints | hard | write-program | no | mimiclaw | 3 | no | 3 | 2 | 24123 | 5995 | 1229 | 1024 | 24.338 | 32.600 | 9456.687 | 563.248 | 10.3 s | not solved: cx sort.cx failed: error: sort.cx:3:8 could not import fmt ($CXPATH/src/fmt: source file or library not found) error: sort.cx:8:21 syntax error: unexpected comma, expected { |
| write-program-square-function | medium | write-program | no | femtoclaw | 1 | yes | 3 | 4 | 28153 | 6729 | 1270 | 910 | 33.501 | 27.613 | 5307.273 | 667.549 | 6.2 s |  |
| write-program-square-function | medium | write-program | no | femtoclaw | 2 | yes | 3 | 4 | 28174 | 6652 | 1308 | 893 | 35.640 | 33.602 | 5368.832 | 600.175 | 6.3 s |  |
| write-program-square-function | medium | write-program | no | femtoclaw | 3 | yes | 3 | 4 | 28243 | 6483 | 1364 | 889 | 37.107 | 47.257 | 5234.905 | 734.981 | 6.2 s |  |
| write-program-square-function | medium | write-program | no | mimiclaw | 1 | yes | 3 | 4 | 23992 | 6392 | 1364 | 855 | 23.714 | 29.173 | 6534.600 | 732.823 | 7.5 s |  |
| write-program-square-function | medium | write-program | no | mimiclaw | 2 | yes | 3 | 4 | 23986 | 6762 | 1360 | 987 | 23.975 | 30.832 | 8214.903 | 706.122 | 9.2 s |  |
| write-program-square-function | medium | write-program | no | mimiclaw | 3 | yes | 3 | 4 | 23926 | 6313 | 1332 | 834 | 33.803 | 29.210 | 7360.293 | 607.802 | 8.2 s |  |

| Agent | all | easy | medium | hard | write-program | fix-bug | run-and-debug | organize-files | follow-instructions |
|---|---|---|---|---|---|---|---|---|---|
| femtoclaw | 19 of 25 | 8 of 10 | 8 of 10 | 3 of 5 | 2 of 5 | 6 of 6 | 4 of 4 | 5 of 5 | 2 of 5 |
| mimiclaw | 19 of 25 | 8 of 10 | 8 of 10 | 3 of 5 | 2 of 5 | 6 of 6 | 4 of 4 | 5 of 5 | 2 of 5 |

Each task ran 3 times per agent and counts as solved when 2 of the runs solved it.
zclaw is not run: it has no file tools.

summary femtoclaw: solved 19 of 25 tasks; easy 8 of 10, medium 8 of 10, hard 3 of 5; write-program 2 of 5, fix-bug 6 of 6, run-and-debug 4 of 4, organize-files 5 of 5, follow-instructions 2 of 5
summary mimiclaw: solved 19 of 25 tasks; easy 8 of 10, medium 8 of 10, hard 3 of 5; write-program 2 of 5, fix-bug 6 of 6, run-and-debug 4 of 4, organize-files 5 of 5, follow-instructions 2 of 5

## Metrics per harness

This section shows what each harness measured on each task. It is written by `codingbench -mode report`, and every row of it, per round as well, is in [haiku-5-5.metrics.tsv](haiku-5-5.metrics.tsv). The charts are in [haiku-5-5.chart.html](haiku-5-5.chart.html).

- Encode, decode and network times are measured inside each harness, with clock_gettime in the C references and time.UnixNano in the CX ports. They differ from run to run, so nothing that replay compares holds them.
- Other time is the harness total minus encode, decode and network: tools, files and agent logic. Non-network time is encode, decode and other together. The total starts when the harness starts its agent, so it leaves out the start of cx; wall time in the TSV includes it.
- On cx-wasm the times have a resolution of 1 ms, since time.UnixNano on js/wasm reads the wall clock of Date. A short encode or decode there shows 0 or 1 ms per round.
- Network time of the C reference and of the recording is a real HTTP request through `backendstore post` to a server on the same host, with the start of that process. The CX ports replay their tapes, so their network time is the time to take the reply from the tape. No network is used there.
- A task is tagged network yes when it needs a network tool such as web_search. 0 of the 25 tasks are.

### Pass rate per model, agent and harness

| Model | Agent | Harness | Solved | Rate | easy | medium | hard |
|---|---|---|---|---|---|---|---|
| claude-haiku-5-5 | femtoclaw | c-reference | 19 of 25 | 76% | 8 of 10 | 8 of 10 | 3 of 5 |
| claude-haiku-5-5 | femtoclaw | cx-old-loop | 19 of 25 | 76% | 8 of 10 | 8 of 10 | 3 of 5 |
| claude-haiku-5-5 | femtoclaw | cx-wasm | 19 of 25 | 76% | 8 of 10 | 8 of 10 | 3 of 5 |
| claude-haiku-5-5 | femtoclaw | cx-old-loop (record) | 19 of 25 | 76% | 8 of 10 | 8 of 10 | 3 of 5 |
| claude-haiku-5-5 | mimiclaw | c-reference | 19 of 25 | 76% | 8 of 10 | 8 of 10 | 3 of 5 |
| claude-haiku-5-5 | mimiclaw | cx-old-loop | 19 of 25 | 76% | 8 of 10 | 8 of 10 | 3 of 5 |
| claude-haiku-5-5 | mimiclaw | cx-wasm | 19 of 25 | 76% | 8 of 10 | 8 of 10 | 3 of 5 |
| claude-haiku-5-5 | mimiclaw | cx-old-loop (record) | 19 of 25 | 76% | 8 of 10 | 8 of 10 | 3 of 5 |

### Totals per agent, harness and network tag

| Agent | Harness | Network tag | Runs | Rounds | Tokens in | Tokens out | Encode ms | Decode ms | Network ms | Non-network ms | Other ms | Total ms |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| femtoclaw | c-reference | yes | 0 | | | | | | | | | |
| femtoclaw | c-reference | no | 75 | 242 | 111630 | 67602 | 27.373 | 7.744 | 1236.308 | 540.206 | 505.089 | 1776.514 |
| femtoclaw | cx-old-loop | yes | 0 | | | | | | | | | |
| femtoclaw | cx-old-loop | no | 75 | 242 | 111630 | 67602 | 2080.843 | 1980.226 | 198.099 | 6449.684 | 2388.615 | 6647.783 |
| femtoclaw | cx-wasm | yes | 0 | | | | | | | | | |
| femtoclaw | cx-wasm | no | 75 | 242 | 111630 | 67602 | 17704.000 | 16553.000 | 1315.000 | 59668.000 | 25411.000 | 60983.000 |
| femtoclaw | cx-old-loop (record) | yes | 0 | | | | | | | | | |
| femtoclaw | cx-old-loop (record) | no | 75 | 242 | 111630 | 67602 | 2418.556 | 2244.848 | 456333.380 | 57779.266 | 53115.862 | 514112.646 |
| mimiclaw | c-reference | yes | 0 | | | | | | | | | |
| mimiclaw | c-reference | no | 75 | 245 | 116392 | 68813 | 24.765 | 7.922 | 1239.995 | 551.617 | 518.930 | 1791.612 |
| mimiclaw | cx-old-loop | yes | 0 | | | | | | | | | |
| mimiclaw | cx-old-loop | no | 75 | 245 | 116392 | 68813 | 1848.447 | 1990.885 | 210.312 | 6182.660 | 2343.328 | 6392.972 |
| mimiclaw | cx-wasm | yes | 0 | | | | | | | | | |
| mimiclaw | cx-wasm | no | 75 | 245 | 116392 | 68813 | 16932.000 | 17414.000 | 1335.000 | 61471.000 | 27125.000 | 62806.000 |
| mimiclaw | cx-old-loop (record) | yes | 0 | | | | | | | | | |
| mimiclaw | cx-old-loop (record) | no | 75 | 245 | 116392 | 68813 | 2218.895 | 2502.546 | 480625.609 | 56607.937 | 51886.496 | 537233.546 |

### Per task, agent, run and harness

| Task | Network tag | Agent | Run | Harness | Solved | Rounds | Tokens in | Tokens out | Encode ms | Decode ms | Network ms | Non-network ms | Other ms | Total ms |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| fix-bug-compile-error-in-three-files | no | femtoclaw | 1 | c-reference | yes | 4 | 1892 | 981 | 0.450 | 0.133 | 20.304 | 9.768 | 9.185 | 30.072 |
| fix-bug-compile-error-in-three-files | no | femtoclaw | 1 | cx-old-loop | yes | 4 | 1892 | 981 | 39.571 | 32.759 | 2.429 | 99.000 | 26.670 | 101.429 |
| fix-bug-compile-error-in-three-files | no | femtoclaw | 1 | cx-wasm | yes | 4 | 1892 | 981 | 257.000 | 217.000 | 16.000 | 726.000 | 252.000 | 742.000 |
| fix-bug-compile-error-in-three-files | no | femtoclaw | 1 | cx-old-loop (record) | yes | 4 | 1892 | 981 | 33.734 | 29.496 | 5984.349 | 819.217 | 755.987 | 6803.566 |
| fix-bug-compile-error-in-three-files | no | femtoclaw | 2 | c-reference | yes | 4 | 1756 | 804 | 0.415 | 0.098 | 18.428 | 9.507 | 8.994 | 27.935 |
| fix-bug-compile-error-in-three-files | no | femtoclaw | 2 | cx-old-loop | yes | 4 | 1756 | 804 | 33.877 | 25.076 | 3.021 | 82.173 | 23.220 | 85.194 |
| fix-bug-compile-error-in-three-files | no | femtoclaw | 2 | cx-wasm | yes | 4 | 1756 | 804 | 302.000 | 233.000 | 16.000 | 788.000 | 253.000 | 804.000 |
| fix-bug-compile-error-in-three-files | no | femtoclaw | 2 | cx-old-loop (record) | yes | 4 | 1756 | 804 | 36.508 | 29.133 | 5585.032 | 759.421 | 693.780 | 6344.453 |
| fix-bug-compile-error-in-three-files | no | femtoclaw | 3 | c-reference | yes | 4 | 1733 | 904 | 0.387 | 0.103 | 18.844 | 10.044 | 9.554 | 28.888 |
| fix-bug-compile-error-in-three-files | no | femtoclaw | 3 | cx-old-loop | yes | 4 | 1733 | 904 | 37.022 | 28.051 | 3.172 | 94.732 | 29.659 | 97.904 |
| fix-bug-compile-error-in-three-files | no | femtoclaw | 3 | cx-wasm | yes | 4 | 1733 | 904 | 313.000 | 265.000 | 18.000 | 903.000 | 325.000 | 921.000 |
| fix-bug-compile-error-in-three-files | no | femtoclaw | 3 | cx-old-loop (record) | yes | 4 | 1733 | 904 | 33.824 | 28.710 | 5702.556 | 782.936 | 720.402 | 6485.492 |
| fix-bug-compile-error-in-three-files | no | mimiclaw | 1 | c-reference | yes | 4 | 1870 | 909 | 0.363 | 0.105 | 19.976 | 9.448 | 8.980 | 29.424 |
| fix-bug-compile-error-in-three-files | no | mimiclaw | 1 | cx-old-loop | yes | 4 | 1870 | 909 | 27.810 | 26.176 | 2.579 | 79.790 | 25.804 | 82.369 |
| fix-bug-compile-error-in-three-files | no | mimiclaw | 1 | cx-wasm | yes | 4 | 1870 | 909 | 287.000 | 267.000 | 18.000 | 847.000 | 293.000 | 865.000 |
| fix-bug-compile-error-in-three-files | no | mimiclaw | 1 | cx-old-loop (record) | yes | 4 | 1870 | 909 | 29.969 | 28.808 | 7844.801 | 834.265 | 775.488 | 8679.066 |
| fix-bug-compile-error-in-three-files | no | mimiclaw | 2 | c-reference | yes | 3 | 1545 | 1072 | 0.296 | 0.106 | 16.517 | 8.992 | 8.590 | 25.509 |
| fix-bug-compile-error-in-three-files | no | mimiclaw | 2 | cx-old-loop | yes | 3 | 1545 | 1072 | 20.874 | 23.901 | 2.232 | 71.921 | 27.146 | 74.153 |
| fix-bug-compile-error-in-three-files | no | mimiclaw | 2 | cx-wasm | yes | 3 | 1545 | 1072 | 149.000 | 183.000 | 10.000 | 631.000 | 299.000 | 641.000 |
| fix-bug-compile-error-in-three-files | no | mimiclaw | 2 | cx-old-loop (record) | yes | 3 | 1545 | 1072 | 26.254 | 25.692 | 6867.641 | 760.087 | 708.141 | 7627.728 |
| fix-bug-compile-error-in-three-files | no | mimiclaw | 3 | c-reference | yes | 4 | 1748 | 1258 | 0.371 | 0.100 | 18.638 | 11.003 | 10.532 | 29.641 |
| fix-bug-compile-error-in-three-files | no | mimiclaw | 3 | cx-old-loop | yes | 4 | 1748 | 1258 | 29.167 | 30.350 | 2.526 | 89.183 | 29.666 | 91.709 |
| fix-bug-compile-error-in-three-files | no | mimiclaw | 3 | cx-wasm | yes | 4 | 1748 | 1258 | 250.000 | 249.000 | 15.000 | 813.000 | 314.000 | 828.000 |
| fix-bug-compile-error-in-three-files | no | mimiclaw | 3 | cx-old-loop (record) | yes | 4 | 1748 | 1258 | 50.641 | 37.137 | 8340.722 | 797.014 | 709.236 | 9137.736 |
| fix-bug-greeting-typo | no | femtoclaw | 1 | c-reference | yes | 3 | 683 | 231 | 0.470 | 0.105 | 16.220 | 8.892 | 8.317 | 25.112 |
| fix-bug-greeting-typo | no | femtoclaw | 1 | cx-old-loop | yes | 3 | 683 | 231 | 24.808 | 11.616 | 2.083 | 53.338 | 16.914 | 55.421 |
| fix-bug-greeting-typo | no | femtoclaw | 1 | cx-wasm | yes | 3 | 683 | 231 | 235.000 | 142.000 | 18.000 | 573.000 | 196.000 | 591.000 |
| fix-bug-greeting-typo | no | femtoclaw | 1 | cx-old-loop (record) | yes | 3 | 683 | 231 | 27.750 | 13.019 | 2765.780 | 497.716 | 456.947 | 3263.496 |
| fix-bug-greeting-typo | no | femtoclaw | 2 | c-reference | yes | 3 | 683 | 236 | 0.310 | 0.083 | 15.129 | 5.892 | 5.499 | 21.021 |
| fix-bug-greeting-typo | no | femtoclaw | 2 | cx-old-loop | yes | 3 | 683 | 236 | 24.821 | 11.227 | 2.181 | 51.076 | 15.028 | 53.257 |
| fix-bug-greeting-typo | no | femtoclaw | 2 | cx-wasm | yes | 3 | 683 | 236 | 256.000 | 143.000 | 16.000 | 605.000 | 206.000 | 621.000 |
| fix-bug-greeting-typo | no | femtoclaw | 2 | cx-old-loop (record) | yes | 3 | 683 | 236 | 26.196 | 12.877 | 2703.905 | 495.206 | 456.133 | 3199.111 |
| fix-bug-greeting-typo | no | femtoclaw | 3 | c-reference | yes | 3 | 683 | 243 | 0.321 | 0.077 | 15.459 | 5.348 | 4.950 | 20.807 |
| fix-bug-greeting-typo | no | femtoclaw | 3 | cx-old-loop | yes | 3 | 683 | 243 | 26.235 | 14.682 | 2.349 | 56.983 | 16.066 | 59.332 |
| fix-bug-greeting-typo | no | femtoclaw | 3 | cx-wasm | yes | 3 | 683 | 243 | 198.000 | 107.000 | 15.000 | 520.000 | 215.000 | 535.000 |
| fix-bug-greeting-typo | no | femtoclaw | 3 | cx-old-loop (record) | yes | 3 | 683 | 243 | 26.582 | 12.882 | 2514.513 | 606.769 | 567.305 | 3121.282 |
| fix-bug-greeting-typo | no | mimiclaw | 1 | c-reference | yes | 3 | 683 | 236 | 0.318 | 0.081 | 15.694 | 4.672 | 4.273 | 20.366 |
| fix-bug-greeting-typo | no | mimiclaw | 1 | cx-old-loop | yes | 3 | 683 | 236 | 21.595 | 11.863 | 2.149 | 48.189 | 14.731 | 50.338 |
| fix-bug-greeting-typo | no | mimiclaw | 1 | cx-wasm | yes | 3 | 683 | 236 | 170.000 | 119.000 | 14.000 | 461.000 | 172.000 | 475.000 |
| fix-bug-greeting-typo | no | mimiclaw | 1 | cx-old-loop (record) | yes | 3 | 683 | 236 | 24.717 | 16.963 | 3260.881 | 466.580 | 424.900 | 3727.461 |
| fix-bug-greeting-typo | no | mimiclaw | 2 | c-reference | yes | 3 | 683 | 236 | 0.263 | 0.079 | 14.314 | 4.447 | 4.105 | 18.761 |
| fix-bug-greeting-typo | no | mimiclaw | 2 | cx-old-loop | yes | 3 | 683 | 236 | 23.500 | 16.273 | 2.662 | 55.565 | 15.792 | 58.227 |
| fix-bug-greeting-typo | no | mimiclaw | 2 | cx-wasm | yes | 3 | 683 | 236 | 160.000 | 106.000 | 14.000 | 455.000 | 189.000 | 469.000 |
| fix-bug-greeting-typo | no | mimiclaw | 2 | cx-old-loop (record) | yes | 3 | 683 | 236 | 25.244 | 12.433 | 3599.261 | 441.793 | 404.116 | 4041.054 |
| fix-bug-greeting-typo | no | mimiclaw | 3 | c-reference | yes | 3 | 683 | 278 | 0.268 | 0.088 | 14.648 | 5.645 | 5.289 | 20.293 |
| fix-bug-greeting-typo | no | mimiclaw | 3 | cx-old-loop | yes | 3 | 683 | 278 | 21.520 | 13.588 | 2.115 | 50.608 | 15.500 | 52.723 |
| fix-bug-greeting-typo | no | mimiclaw | 3 | cx-wasm | yes | 3 | 683 | 278 | 158.000 | 136.000 | 16.000 | 462.000 | 168.000 | 478.000 |
| fix-bug-greeting-typo | no | mimiclaw | 3 | cx-old-loop (record) | yes | 3 | 683 | 278 | 24.536 | 16.531 | 3490.070 | 445.048 | 403.981 | 3935.118 |
| fix-bug-max-of-negatives | no | femtoclaw | 1 | c-reference | yes | 3 | 1153 | 839 | 0.335 | 0.090 | 13.859 | 6.394 | 5.969 | 20.253 |
| fix-bug-max-of-negatives | no | femtoclaw | 1 | cx-old-loop | yes | 3 | 1153 | 839 | 24.331 | 22.454 | 2.501 | 78.427 | 31.642 | 80.928 |
| fix-bug-max-of-negatives | no | femtoclaw | 1 | cx-wasm | yes | 3 | 1153 | 839 | 252.000 | 222.000 | 27.000 | 778.000 | 304.000 | 805.000 |
| fix-bug-max-of-negatives | no | femtoclaw | 1 | cx-old-loop (record) | yes | 3 | 1153 | 839 | 24.224 | 24.637 | 5371.449 | 643.696 | 594.835 | 6015.145 |
| fix-bug-max-of-negatives | no | femtoclaw | 2 | c-reference | yes | 3 | 1020 | 1012 | 0.349 | 0.104 | 14.895 | 5.876 | 5.423 | 20.771 |
| fix-bug-max-of-negatives | no | femtoclaw | 2 | cx-old-loop | yes | 3 | 1020 | 1012 | 24.600 | 26.863 | 2.298 | 83.627 | 32.164 | 85.925 |
| fix-bug-max-of-negatives | no | femtoclaw | 2 | cx-wasm | yes | 3 | 1020 | 1012 | 201.000 | 200.000 | 15.000 | 730.000 | 329.000 | 745.000 |
| fix-bug-max-of-negatives | no | femtoclaw | 2 | cx-old-loop (record) | yes | 3 | 1020 | 1012 | 25.474 | 31.867 | 6921.175 | 662.772 | 605.431 | 7583.947 |
| fix-bug-max-of-negatives | no | femtoclaw | 3 | c-reference | yes | 3 | 1065 | 514 | 0.303 | 0.089 | 14.253 | 6.844 | 6.452 | 21.097 |
| fix-bug-max-of-negatives | no | femtoclaw | 3 | cx-old-loop | yes | 3 | 1065 | 514 | 31.727 | 19.808 | 2.430 | 80.286 | 28.751 | 82.716 |
| fix-bug-max-of-negatives | no | femtoclaw | 3 | cx-wasm | yes | 3 | 1065 | 514 | 198.000 | 191.000 | 17.000 | 641.000 | 252.000 | 658.000 |
| fix-bug-max-of-negatives | no | femtoclaw | 3 | cx-old-loop (record) | yes | 3 | 1065 | 514 | 24.288 | 21.551 | 4082.785 | 603.408 | 557.569 | 4686.193 |
| fix-bug-max-of-negatives | no | mimiclaw | 1 | c-reference | yes | 3 | 1020 | 702 | 0.284 | 0.098 | 14.691 | 5.994 | 5.612 | 20.685 |
| fix-bug-max-of-negatives | no | mimiclaw | 1 | cx-old-loop | yes | 3 | 1020 | 702 | 21.062 | 20.829 | 2.185 | 71.140 | 29.249 | 73.325 |
| fix-bug-max-of-negatives | no | mimiclaw | 1 | cx-wasm | yes | 3 | 1020 | 702 | 159.000 | 159.000 | 14.000 | 553.000 | 235.000 | 567.000 |
| fix-bug-max-of-negatives | no | mimiclaw | 1 | cx-old-loop (record) | yes | 3 | 1020 | 702 | 23.593 | 22.996 | 4802.019 | 624.966 | 578.377 | 5426.985 |
| fix-bug-max-of-negatives | no | mimiclaw | 2 | c-reference | yes | 3 | 1020 | 773 | 0.269 | 0.104 | 15.813 | 4.754 | 4.381 | 20.567 |
| fix-bug-max-of-negatives | no | mimiclaw | 2 | cx-old-loop | yes | 3 | 1020 | 773 | 22.689 | 21.858 | 2.419 | 76.965 | 32.418 | 79.384 |
| fix-bug-max-of-negatives | no | mimiclaw | 2 | cx-wasm | yes | 3 | 1020 | 773 | 176.000 | 169.000 | 14.000 | 672.000 | 327.000 | 686.000 |
| fix-bug-max-of-negatives | no | mimiclaw | 2 | cx-old-loop (record) | yes | 3 | 1020 | 773 | 22.070 | 23.308 | 4941.951 | 639.357 | 593.979 | 5581.308 |
| fix-bug-max-of-negatives | no | mimiclaw | 3 | c-reference | yes | 4 | 1855 | 1105 | 0.358 | 0.091 | 18.958 | 6.233 | 5.784 | 25.191 |
| fix-bug-max-of-negatives | no | mimiclaw | 3 | cx-old-loop | yes | 4 | 1855 | 1105 | 35.421 | 35.746 | 5.707 | 108.908 | 37.741 | 114.615 |
| fix-bug-max-of-negatives | no | mimiclaw | 3 | cx-wasm | yes | 4 | 1855 | 1105 | 218.000 | 224.000 | 21.000 | 744.000 | 302.000 | 765.000 |
| fix-bug-max-of-negatives | no | mimiclaw | 3 | cx-old-loop (record) | yes | 4 | 1855 | 1105 | 30.059 | 37.601 | 7253.613 | 769.401 | 701.741 | 8023.014 |
| fix-bug-remove-debug-print | no | femtoclaw | 1 | c-reference | yes | 3 | 753 | 218 | 0.336 | 0.103 | 15.608 | 5.163 | 4.724 | 20.771 |
| fix-bug-remove-debug-print | no | femtoclaw | 1 | cx-old-loop | yes | 3 | 753 | 218 | 24.312 | 11.686 | 1.830 | 51.364 | 15.366 | 53.194 |
| fix-bug-remove-debug-print | no | femtoclaw | 1 | cx-wasm | yes | 3 | 753 | 218 | 244.000 | 102.000 | 14.000 | 555.000 | 209.000 | 569.000 |
| fix-bug-remove-debug-print | no | femtoclaw | 1 | cx-old-loop (record) | yes | 3 | 753 | 218 | 29.217 | 12.160 | 2698.875 | 511.409 | 470.032 | 3210.284 |
| fix-bug-remove-debug-print | no | femtoclaw | 2 | c-reference | yes | 3 | 753 | 258 | 0.309 | 0.078 | 14.290 | 4.805 | 4.418 | 19.095 |
| fix-bug-remove-debug-print | no | femtoclaw | 2 | cx-old-loop | yes | 3 | 753 | 258 | 25.169 | 14.486 | 2.266 | 56.491 | 16.836 | 58.757 |
| fix-bug-remove-debug-print | no | femtoclaw | 2 | cx-wasm | yes | 3 | 753 | 258 | 180.000 | 125.000 | 12.000 | 529.000 | 224.000 | 541.000 |
| fix-bug-remove-debug-print | no | femtoclaw | 2 | cx-old-loop (record) | yes | 3 | 753 | 258 | 28.720 | 16.604 | 2684.865 | 513.512 | 468.188 | 3198.377 |
| fix-bug-remove-debug-print | no | femtoclaw | 3 | c-reference | yes | 3 | 753 | 226 | 0.366 | 0.073 | 14.345 | 6.304 | 5.865 | 20.649 |
| fix-bug-remove-debug-print | no | femtoclaw | 3 | cx-old-loop | yes | 3 | 753 | 226 | 28.502 | 12.579 | 2.245 | 57.956 | 16.875 | 60.201 |
| fix-bug-remove-debug-print | no | femtoclaw | 3 | cx-wasm | yes | 3 | 753 | 226 | 221.000 | 89.000 | 13.000 | 519.000 | 209.000 | 532.000 |
| fix-bug-remove-debug-print | no | femtoclaw | 3 | cx-old-loop (record) | yes | 3 | 753 | 226 | 30.313 | 14.128 | 2689.972 | 523.532 | 479.091 | 3213.504 |
| fix-bug-remove-debug-print | no | mimiclaw | 1 | c-reference | yes | 3 | 753 | 218 | 0.264 | 0.067 | 15.398 | 6.714 | 6.383 | 22.112 |
| fix-bug-remove-debug-print | no | mimiclaw | 1 | cx-old-loop | yes | 3 | 753 | 218 | 21.168 | 10.947 | 2.021 | 47.569 | 15.454 | 49.590 |
| fix-bug-remove-debug-print | no | mimiclaw | 1 | cx-wasm | yes | 3 | 753 | 218 | 156.000 | 111.000 | 14.000 | 445.000 | 178.000 | 459.000 |
| fix-bug-remove-debug-print | no | mimiclaw | 1 | cx-old-loop (record) | yes | 3 | 753 | 218 | 22.951 | 12.520 | 3752.999 | 430.150 | 394.679 | 4183.149 |
| fix-bug-remove-debug-print | no | mimiclaw | 2 | c-reference | yes | 3 | 753 | 229 | 0.311 | 0.128 | 16.474 | 5.414 | 4.975 | 21.888 |
| fix-bug-remove-debug-print | no | mimiclaw | 2 | cx-old-loop | yes | 3 | 753 | 229 | 27.901 | 14.348 | 3.002 | 60.373 | 18.124 | 63.375 |
| fix-bug-remove-debug-print | no | mimiclaw | 2 | cx-wasm | yes | 3 | 753 | 229 | 167.000 | 104.000 | 15.000 | 449.000 | 178.000 | 464.000 |
| fix-bug-remove-debug-print | no | mimiclaw | 2 | cx-old-loop (record) | yes | 3 | 753 | 229 | 23.811 | 12.354 | 3609.488 | 476.135 | 439.970 | 4085.623 |
| fix-bug-remove-debug-print | no | mimiclaw | 3 | c-reference | yes | 3 | 753 | 218 | 0.321 | 0.076 | 14.208 | 6.002 | 5.605 | 20.210 |
| fix-bug-remove-debug-print | no | mimiclaw | 3 | cx-old-loop | yes | 3 | 753 | 218 | 21.536 | 11.869 | 2.120 | 49.168 | 15.763 | 51.288 |
| fix-bug-remove-debug-print | no | mimiclaw | 3 | cx-wasm | yes | 3 | 753 | 218 | 204.000 | 120.000 | 15.000 | 513.000 | 189.000 | 528.000 |
| fix-bug-remove-debug-print | no | mimiclaw | 3 | cx-old-loop (record) | yes | 3 | 753 | 218 | 49.368 | 20.294 | 3487.805 | 533.366 | 463.704 | 4021.171 |
| fix-bug-sum-off-by-one | no | femtoclaw | 1 | c-reference | yes | 3 | 826 | 357 | 0.319 | 0.087 | 15.270 | 5.631 | 5.225 | 20.901 |
| fix-bug-sum-off-by-one | no | femtoclaw | 1 | cx-old-loop | yes | 3 | 826 | 357 | 24.944 | 15.713 | 2.030 | 59.586 | 18.929 | 61.616 |
| fix-bug-sum-off-by-one | no | femtoclaw | 1 | cx-wasm | yes | 3 | 826 | 357 | 195.000 | 148.000 | 13.000 | 555.000 | 212.000 | 568.000 |
| fix-bug-sum-off-by-one | no | femtoclaw | 1 | cx-old-loop (record) | yes | 3 | 826 | 357 | 31.172 | 18.924 | 3102.819 | 554.971 | 504.875 | 3657.790 |
| fix-bug-sum-off-by-one | no | femtoclaw | 2 | c-reference | yes | 3 | 839 | 363 | 0.385 | 0.109 | 16.911 | 5.176 | 4.682 | 22.087 |
| fix-bug-sum-off-by-one | no | femtoclaw | 2 | cx-old-loop | yes | 3 | 839 | 363 | 25.646 | 17.731 | 2.005 | 62.446 | 19.069 | 64.451 |
| fix-bug-sum-off-by-one | no | femtoclaw | 2 | cx-wasm | yes | 3 | 839 | 363 | 204.000 | 124.000 | 14.000 | 539.000 | 211.000 | 553.000 |
| fix-bug-sum-off-by-one | no | femtoclaw | 2 | cx-old-loop (record) | yes | 3 | 839 | 363 | 26.936 | 18.695 | 3421.246 | 1507.507 | 1461.876 | 4928.753 |
| fix-bug-sum-off-by-one | no | femtoclaw | 3 | c-reference | yes | 3 | 826 | 349 | 0.305 | 0.075 | 14.850 | 5.981 | 5.601 | 20.831 |
| fix-bug-sum-off-by-one | no | femtoclaw | 3 | cx-old-loop | yes | 3 | 826 | 349 | 23.389 | 15.645 | 1.666 | 57.226 | 18.192 | 58.892 |
| fix-bug-sum-off-by-one | no | femtoclaw | 3 | cx-wasm | yes | 3 | 826 | 349 | 252.000 | 188.000 | 17.000 | 686.000 | 246.000 | 703.000 |
| fix-bug-sum-off-by-one | no | femtoclaw | 3 | cx-old-loop (record) | yes | 3 | 826 | 349 | 43.748 | 19.868 | 3711.620 | 970.851 | 907.235 | 4682.471 |
| fix-bug-sum-off-by-one | no | mimiclaw | 1 | c-reference | yes | 3 | 838 | 372 | 0.311 | 0.080 | 15.104 | 5.693 | 5.302 | 20.797 |
| fix-bug-sum-off-by-one | no | mimiclaw | 1 | cx-old-loop | yes | 3 | 838 | 372 | 26.952 | 20.203 | 2.525 | 68.085 | 20.930 | 70.610 |
| fix-bug-sum-off-by-one | no | mimiclaw | 1 | cx-wasm | yes | 3 | 838 | 372 | 206.000 | 155.000 | 18.000 | 617.000 | 256.000 | 635.000 |
| fix-bug-sum-off-by-one | no | mimiclaw | 1 | cx-old-loop (record) | yes | 3 | 838 | 372 | 31.930 | 23.103 | 4707.029 | 603.387 | 548.354 | 5310.416 |
| fix-bug-sum-off-by-one | no | mimiclaw | 2 | c-reference | yes | 3 | 826 | 355 | 0.317 | 0.094 | 15.440 | 5.548 | 5.137 | 20.988 |
| fix-bug-sum-off-by-one | no | mimiclaw | 2 | cx-old-loop | yes | 3 | 826 | 355 | 21.567 | 15.189 | 1.898 | 55.063 | 18.307 | 56.961 |
| fix-bug-sum-off-by-one | no | mimiclaw | 2 | cx-wasm | yes | 3 | 826 | 355 | 190.000 | 167.000 | 18.000 | 594.000 | 237.000 | 612.000 |
| fix-bug-sum-off-by-one | no | mimiclaw | 2 | cx-old-loop (record) | yes | 3 | 826 | 355 | 71.157 | 35.825 | 4272.950 | 631.286 | 524.304 | 4904.236 |
| fix-bug-sum-off-by-one | no | mimiclaw | 3 | c-reference | yes | 3 | 826 | 361 | 0.288 | 0.079 | 13.561 | 5.573 | 5.206 | 19.134 |
| fix-bug-sum-off-by-one | no | mimiclaw | 3 | cx-old-loop | yes | 3 | 826 | 361 | 21.157 | 14.413 | 1.903 | 53.520 | 17.950 | 55.423 |
| fix-bug-sum-off-by-one | no | mimiclaw | 3 | cx-wasm | yes | 3 | 826 | 361 | 159.000 | 138.000 | 13.000 | 493.000 | 196.000 | 506.000 |
| fix-bug-sum-off-by-one | no | mimiclaw | 3 | cx-old-loop (record) | yes | 3 | 826 | 361 | 31.044 | 25.221 | 5633.192 | 1308.842 | 1252.577 | 6942.034 |
| fix-bug-three-bugs-two-files | no | femtoclaw | 1 | c-reference | yes | 3 | 2380 | 2024 | 0.302 | 0.092 | 14.833 | 6.232 | 5.838 | 21.065 |
| fix-bug-three-bugs-two-files | no | femtoclaw | 1 | cx-old-loop | yes | 3 | 2380 | 2024 | 26.881 | 37.136 | 3.791 | 112.753 | 48.736 | 116.544 |
| fix-bug-three-bugs-two-files | no | femtoclaw | 1 | cx-wasm | yes | 3 | 2380 | 2024 | 183.000 | 264.000 | 19.000 | 896.000 | 449.000 | 915.000 |
| fix-bug-three-bugs-two-files | no | femtoclaw | 1 | cx-old-loop (record) | yes | 3 | 2380 | 2024 | 41.620 | 44.143 | 9986.079 | 861.951 | 776.188 | 10848.030 |
| fix-bug-three-bugs-two-files | no | femtoclaw | 2 | c-reference | yes | 3 | 2232 | 1813 | 0.360 | 0.127 | 15.037 | 5.821 | 5.334 | 20.858 |
| fix-bug-three-bugs-two-files | no | femtoclaw | 2 | cx-old-loop | yes | 3 | 2232 | 1813 | 27.896 | 37.979 | 2.744 | 111.700 | 45.825 | 114.444 |
| fix-bug-three-bugs-two-files | no | femtoclaw | 2 | cx-wasm | yes | 3 | 2232 | 1813 | 190.000 | 263.000 | 22.000 | 926.000 | 473.000 | 948.000 |
| fix-bug-three-bugs-two-files | no | femtoclaw | 2 | cx-old-loop (record) | yes | 3 | 2232 | 1813 | 25.432 | 38.056 | 8471.000 | 747.266 | 683.778 | 9218.266 |
| fix-bug-three-bugs-two-files | no | femtoclaw | 3 | c-reference | yes | 3 | 2191 | 1914 | 0.313 | 0.098 | 14.627 | 6.042 | 5.631 | 20.669 |
| fix-bug-three-bugs-two-files | no | femtoclaw | 3 | cx-old-loop | yes | 3 | 2191 | 1914 | 25.993 | 37.178 | 4.419 | 116.386 | 53.215 | 120.805 |
| fix-bug-three-bugs-two-files | no | femtoclaw | 3 | cx-wasm | yes | 3 | 2191 | 1914 | 208.000 | 276.000 | 25.000 | 971.000 | 487.000 | 996.000 |
| fix-bug-three-bugs-two-files | no | femtoclaw | 3 | cx-old-loop (record) | yes | 3 | 2191 | 1914 | 26.797 | 44.073 | 9162.573 | 832.951 | 762.081 | 9995.524 |
| fix-bug-three-bugs-two-files | no | mimiclaw | 1 | c-reference | yes | 3 | 2320 | 2107 | 0.317 | 0.092 | 15.499 | 5.793 | 5.384 | 21.292 |
| fix-bug-three-bugs-two-files | no | mimiclaw | 1 | cx-old-loop | yes | 3 | 2320 | 2107 | 20.967 | 36.810 | 4.410 | 110.356 | 52.579 | 114.766 |
| fix-bug-three-bugs-two-files | no | mimiclaw | 1 | cx-wasm | yes | 3 | 2320 | 2107 | 202.000 | 292.000 | 29.000 | 994.000 | 500.000 | 1023.000 |
| fix-bug-three-bugs-two-files | no | mimiclaw | 1 | cx-old-loop (record) | yes | 3 | 2320 | 2107 | 23.953 | 39.204 | 10300.874 | 734.965 | 671.808 | 11035.839 |
| fix-bug-three-bugs-two-files | no | mimiclaw | 2 | c-reference | yes | 3 | 2296 | 2364 | 0.310 | 0.111 | 15.801 | 7.090 | 6.669 | 22.891 |
| fix-bug-three-bugs-two-files | no | mimiclaw | 2 | cx-old-loop | yes | 3 | 2296 | 2364 | 21.942 | 39.993 | 4.520 | 113.861 | 51.926 | 118.381 |
| fix-bug-three-bugs-two-files | no | mimiclaw | 2 | cx-wasm | yes | 3 | 2296 | 2364 | 169.000 | 296.000 | 22.000 | 939.000 | 474.000 | 961.000 |
| fix-bug-three-bugs-two-files | no | mimiclaw | 2 | cx-old-loop (record) | yes | 3 | 2296 | 2364 | 21.693 | 41.978 | 11319.043 | 722.774 | 659.103 | 12041.817 |
| fix-bug-three-bugs-two-files | no | mimiclaw | 3 | c-reference | yes | 3 | 2111 | 1757 | 0.290 | 0.131 | 13.743 | 6.482 | 6.061 | 20.225 |
| fix-bug-three-bugs-two-files | no | mimiclaw | 3 | cx-old-loop | yes | 3 | 2111 | 1757 | 23.683 | 36.171 | 4.998 | 111.626 | 51.772 | 116.624 |
| fix-bug-three-bugs-two-files | no | mimiclaw | 3 | cx-wasm | yes | 3 | 2111 | 1757 | 235.000 | 343.000 | 33.000 | 1083.000 | 505.000 | 1116.000 |
| fix-bug-three-bugs-two-files | no | mimiclaw | 3 | cx-old-loop (record) | yes | 3 | 2111 | 1757 | 21.494 | 33.726 | 8679.343 | 674.575 | 619.355 | 9353.918 |
| follow-instructions-aligned-table | no | femtoclaw | 1 | c-reference | no | 3 | 789 | 817 | 0.300 | 0.105 | 13.986 | 8.984 | 8.579 | 22.970 |
| follow-instructions-aligned-table | no | femtoclaw | 1 | cx-old-loop | no | 3 | 789 | 817 | 24.724 | 25.661 | 1.604 | 80.038 | 29.653 | 81.642 |
| follow-instructions-aligned-table | no | femtoclaw | 1 | cx-wasm | no | 3 | 789 | 817 | 223.000 | 187.000 | 13.000 | 691.000 | 281.000 | 704.000 |
| follow-instructions-aligned-table | no | femtoclaw | 1 | cx-old-loop (record) | no | 3 | 789 | 817 | 26.264 | 25.174 | 5715.020 | 613.254 | 561.816 | 6328.274 |
| follow-instructions-aligned-table | no | femtoclaw | 2 | c-reference | no | 4 | 1296 | 1265 | 0.453 | 0.106 | 20.835 | 8.750 | 8.191 | 29.585 |
| follow-instructions-aligned-table | no | femtoclaw | 2 | cx-old-loop | no | 4 | 1296 | 1265 | 33.284 | 36.732 | 1.523 | 105.251 | 35.235 | 106.774 |
| follow-instructions-aligned-table | no | femtoclaw | 2 | cx-wasm | no | 4 | 1296 | 1265 | 296.000 | 348.000 | 10.000 | 983.000 | 339.000 | 993.000 |
| follow-instructions-aligned-table | no | femtoclaw | 2 | cx-old-loop (record) | no | 4 | 1296 | 1265 | 34.021 | 38.114 | 8066.193 | 863.929 | 791.794 | 8930.122 |
| follow-instructions-aligned-table | no | femtoclaw | 3 | c-reference | no | 5 | 2002 | 1344 | 0.538 | 0.131 | 27.383 | 15.354 | 14.685 | 42.737 |
| follow-instructions-aligned-table | no | femtoclaw | 3 | cx-old-loop | no | 5 | 2002 | 1344 | 40.495 | 41.248 | 3.062 | 115.146 | 33.403 | 118.208 |
| follow-instructions-aligned-table | no | femtoclaw | 3 | cx-wasm | no | 5 | 2002 | 1344 | 387.000 | 386.000 | 22.000 | 1118.000 | 345.000 | 1140.000 |
| follow-instructions-aligned-table | no | femtoclaw | 3 | cx-old-loop (record) | no | 5 | 2002 | 1344 | 43.533 | 58.517 | 9376.838 | 2204.879 | 2102.829 | 11581.717 |
| follow-instructions-aligned-table | no | mimiclaw | 1 | c-reference | no | 3 | 881 | 919 | 0.282 | 0.098 | 18.135 | 9.295 | 8.915 | 27.430 |
| follow-instructions-aligned-table | no | mimiclaw | 1 | cx-old-loop | no | 3 | 881 | 919 | 27.944 | 32.136 | 2.152 | 88.425 | 28.345 | 90.577 |
| follow-instructions-aligned-table | no | mimiclaw | 1 | cx-wasm | no | 3 | 881 | 919 | 253.000 | 238.000 | 13.000 | 802.000 | 311.000 | 815.000 |
| follow-instructions-aligned-table | no | mimiclaw | 1 | cx-old-loop (record) | no | 3 | 881 | 919 | 41.416 | 66.071 | 6656.300 | 1296.007 | 1188.520 | 7952.307 |
| follow-instructions-aligned-table | no | mimiclaw | 2 | c-reference | no | 4 | 1344 | 1140 | 0.353 | 0.108 | 19.716 | 8.901 | 8.440 | 28.617 |
| follow-instructions-aligned-table | no | mimiclaw | 2 | cx-old-loop | no | 4 | 1344 | 1140 | 28.607 | 36.438 | 2.626 | 103.493 | 38.448 | 106.119 |
| follow-instructions-aligned-table | no | mimiclaw | 2 | cx-wasm | no | 4 | 1344 | 1140 | 218.000 | 230.000 | 18.000 | 739.000 | 291.000 | 757.000 |
| follow-instructions-aligned-table | no | mimiclaw | 2 | cx-old-loop (record) | no | 4 | 1344 | 1140 | 53.245 | 42.243 | 7548.021 | 844.063 | 748.575 | 8392.084 |
| follow-instructions-aligned-table | no | mimiclaw | 3 | c-reference | no | 4 | 1290 | 1200 | 0.347 | 0.132 | 24.425 | 9.505 | 9.026 | 33.930 |
| follow-instructions-aligned-table | no | mimiclaw | 3 | cx-old-loop | no | 4 | 1290 | 1200 | 28.721 | 40.588 | 2.252 | 100.298 | 30.989 | 102.550 |
| follow-instructions-aligned-table | no | mimiclaw | 3 | cx-wasm | no | 4 | 1290 | 1200 | 278.000 | 272.000 | 17.000 | 873.000 | 323.000 | 890.000 |
| follow-instructions-aligned-table | no | mimiclaw | 3 | cx-old-loop (record) | no | 4 | 1290 | 1200 | 28.688 | 34.892 | 7582.072 | 733.495 | 669.915 | 8315.567 |
| follow-instructions-change-version-only | no | femtoclaw | 1 | c-reference | yes | 3 | 837 | 303 | 0.282 | 0.074 | 14.621 | 5.762 | 5.406 | 20.383 |
| follow-instructions-change-version-only | no | femtoclaw | 1 | cx-old-loop | yes | 3 | 837 | 303 | 24.674 | 14.836 | 1.688 | 59.833 | 20.323 | 61.521 |
| follow-instructions-change-version-only | no | femtoclaw | 1 | cx-wasm | yes | 3 | 837 | 303 | 210.000 | 126.000 | 11.000 | 578.000 | 242.000 | 589.000 |
| follow-instructions-change-version-only | no | femtoclaw | 1 | cx-old-loop (record) | yes | 3 | 837 | 303 | 26.028 | 18.597 | 2897.963 | 1204.426 | 1159.801 | 4102.389 |
| follow-instructions-change-version-only | no | femtoclaw | 2 | c-reference | yes | 3 | 837 | 269 | 0.309 | 0.101 | 15.738 | 5.119 | 4.709 | 20.857 |
| follow-instructions-change-version-only | no | femtoclaw | 2 | cx-old-loop | yes | 3 | 837 | 269 | 24.260 | 13.833 | 1.981 | 57.836 | 19.743 | 59.817 |
| follow-instructions-change-version-only | no | femtoclaw | 2 | cx-wasm | yes | 3 | 837 | 269 | 179.000 | 113.000 | 13.000 | 496.000 | 204.000 | 509.000 |
| follow-instructions-change-version-only | no | femtoclaw | 2 | cx-old-loop (record) | yes | 3 | 837 | 269 | 40.884 | 23.191 | 3752.876 | 671.932 | 607.857 | 4424.808 |
| follow-instructions-change-version-only | no | femtoclaw | 3 | c-reference | yes | 3 | 837 | 307 | 0.295 | 0.078 | 14.706 | 4.570 | 4.197 | 19.276 |
| follow-instructions-change-version-only | no | femtoclaw | 3 | cx-old-loop | yes | 3 | 837 | 307 | 24.116 | 15.016 | 2.135 | 60.672 | 21.540 | 62.807 |
| follow-instructions-change-version-only | no | femtoclaw | 3 | cx-wasm | yes | 3 | 837 | 307 | 200.000 | 156.000 | 15.000 | 588.000 | 232.000 | 603.000 |
| follow-instructions-change-version-only | no | femtoclaw | 3 | cx-old-loop (record) | yes | 3 | 837 | 307 | 34.715 | 20.453 | 3238.462 | 1047.049 | 991.881 | 4285.511 |
| follow-instructions-change-version-only | no | mimiclaw | 1 | c-reference | yes | 3 | 837 | 235 | 0.288 | 0.063 | 14.888 | 4.587 | 4.236 | 19.475 |
| follow-instructions-change-version-only | no | mimiclaw | 1 | cx-old-loop | yes | 3 | 837 | 235 | 21.817 | 13.073 | 2.630 | 53.444 | 18.554 | 56.074 |
| follow-instructions-change-version-only | no | mimiclaw | 1 | cx-wasm | yes | 3 | 837 | 235 | 187.000 | 126.000 | 18.000 | 557.000 | 244.000 | 575.000 |
| follow-instructions-change-version-only | no | mimiclaw | 1 | cx-old-loop (record) | yes | 3 | 837 | 235 | 35.951 | 15.312 | 2550.001 | 553.627 | 502.364 | 3103.628 |
| follow-instructions-change-version-only | no | mimiclaw | 2 | c-reference | yes | 3 | 837 | 245 | 0.264 | 0.074 | 14.171 | 4.487 | 4.149 | 18.658 |
| follow-instructions-change-version-only | no | mimiclaw | 2 | cx-old-loop | yes | 3 | 837 | 245 | 21.996 | 11.653 | 2.050 | 53.170 | 19.521 | 55.220 |
| follow-instructions-change-version-only | no | mimiclaw | 2 | cx-wasm | yes | 3 | 837 | 245 | 138.000 | 72.000 | 9.000 | 408.000 | 198.000 | 417.000 |
| follow-instructions-change-version-only | no | mimiclaw | 2 | cx-old-loop (record) | yes | 3 | 837 | 245 | 33.078 | 19.893 | 2979.915 | 560.765 | 507.794 | 3540.680 |
| follow-instructions-change-version-only | no | mimiclaw | 3 | c-reference | yes | 3 | 837 | 245 | 0.263 | 0.083 | 17.247 | 5.053 | 4.707 | 22.300 |
| follow-instructions-change-version-only | no | mimiclaw | 3 | cx-old-loop | yes | 3 | 837 | 245 | 21.173 | 11.366 | 1.994 | 51.446 | 18.907 | 53.440 |
| follow-instructions-change-version-only | no | mimiclaw | 3 | cx-wasm | yes | 3 | 837 | 245 | 168.000 | 99.000 | 9.000 | 459.000 | 192.000 | 468.000 |
| follow-instructions-change-version-only | no | mimiclaw | 3 | cx-old-loop (record) | yes | 3 | 837 | 245 | 30.990 | 27.326 | 2851.779 | 728.859 | 670.543 | 3580.638 |
| follow-instructions-clamp-signature | no | femtoclaw | 1 | c-reference | yes | 3 | 1402 | 978 | 0.322 | 0.087 | 14.821 | 6.123 | 5.714 | 20.944 |
| follow-instructions-clamp-signature | no | femtoclaw | 1 | cx-old-loop | yes | 3 | 1402 | 978 | 24.898 | 25.792 | 2.592 | 104.156 | 53.466 | 106.748 |
| follow-instructions-clamp-signature | no | femtoclaw | 1 | cx-wasm | yes | 3 | 1402 | 978 | 147.000 | 162.000 | 11.000 | 566.000 | 257.000 | 577.000 |
| follow-instructions-clamp-signature | no | femtoclaw | 1 | cx-old-loop (record) | yes | 3 | 1402 | 978 | 28.229 | 40.733 | 5663.244 | 712.785 | 643.823 | 6376.029 |
| follow-instructions-clamp-signature | no | femtoclaw | 2 | c-reference | yes | 3 | 1392 | 942 | 0.347 | 0.106 | 16.667 | 5.201 | 4.748 | 21.868 |
| follow-instructions-clamp-signature | no | femtoclaw | 2 | cx-old-loop | yes | 3 | 1392 | 942 | 24.019 | 29.258 | 2.540 | 84.447 | 31.170 | 86.987 |
| follow-instructions-clamp-signature | no | femtoclaw | 2 | cx-wasm | yes | 3 | 1392 | 942 | 172.000 | 155.000 | 10.000 | 566.000 | 239.000 | 576.000 |
| follow-instructions-clamp-signature | no | femtoclaw | 2 | cx-old-loop (record) | yes | 3 | 1392 | 942 | 25.727 | 25.629 | 5640.111 | 642.685 | 591.329 | 6282.796 |
| follow-instructions-clamp-signature | no | femtoclaw | 3 | c-reference | yes | 3 | 1392 | 941 | 0.299 | 0.080 | 15.088 | 4.952 | 4.573 | 20.040 |
| follow-instructions-clamp-signature | no | femtoclaw | 3 | cx-old-loop | yes | 3 | 1392 | 941 | 24.778 | 27.512 | 2.537 | 102.629 | 50.339 | 105.166 |
| follow-instructions-clamp-signature | no | femtoclaw | 3 | cx-wasm | yes | 3 | 1392 | 941 | 158.000 | 171.000 | 12.000 | 598.000 | 269.000 | 610.000 |
| follow-instructions-clamp-signature | no | femtoclaw | 3 | cx-old-loop (record) | yes | 3 | 1392 | 941 | 25.735 | 26.540 | 5518.327 | 661.132 | 608.857 | 6179.459 |
| follow-instructions-clamp-signature | no | mimiclaw | 1 | c-reference | yes | 3 | 1584 | 974 | 0.310 | 0.124 | 15.347 | 5.250 | 4.816 | 20.597 |
| follow-instructions-clamp-signature | no | mimiclaw | 1 | cx-old-loop | yes | 3 | 1584 | 974 | 21.394 | 25.371 | 2.379 | 84.062 | 37.297 | 86.441 |
| follow-instructions-clamp-signature | no | mimiclaw | 1 | cx-wasm | yes | 3 | 1584 | 974 | 141.000 | 175.000 | 11.000 | 588.000 | 272.000 | 599.000 |
| follow-instructions-clamp-signature | no | mimiclaw | 1 | cx-old-loop (record) | yes | 3 | 1584 | 974 | 25.361 | 29.083 | 5696.464 | 619.018 | 564.574 | 6315.482 |
| follow-instructions-clamp-signature | no | mimiclaw | 2 | c-reference | yes | 3 | 1392 | 814 | 0.310 | 0.104 | 15.353 | 5.507 | 5.093 | 20.860 |
| follow-instructions-clamp-signature | no | mimiclaw | 2 | cx-old-loop | yes | 3 | 1392 | 814 | 21.095 | 24.352 | 2.315 | 82.408 | 36.961 | 84.723 |
| follow-instructions-clamp-signature | no | mimiclaw | 2 | cx-wasm | yes | 3 | 1392 | 814 | 134.000 | 151.000 | 10.000 | 541.000 | 256.000 | 551.000 |
| follow-instructions-clamp-signature | no | mimiclaw | 2 | cx-old-loop (record) | yes | 3 | 1392 | 814 | 23.490 | 28.055 | 5021.140 | 634.038 | 582.493 | 5655.178 |
| follow-instructions-clamp-signature | no | mimiclaw | 3 | c-reference | yes | 3 | 1392 | 848 | 0.286 | 0.092 | 13.694 | 6.077 | 5.699 | 19.771 |
| follow-instructions-clamp-signature | no | mimiclaw | 3 | cx-old-loop | yes | 3 | 1392 | 848 | 22.299 | 24.596 | 2.466 | 79.111 | 32.216 | 81.577 |
| follow-instructions-clamp-signature | no | mimiclaw | 3 | cx-wasm | yes | 3 | 1392 | 848 | 144.000 | 164.000 | 10.000 | 564.000 | 256.000 | 574.000 |
| follow-instructions-clamp-signature | no | mimiclaw | 3 | cx-old-loop (record) | yes | 3 | 1392 | 848 | 23.393 | 27.559 | 5145.507 | 574.350 | 523.398 | 5719.857 |
| follow-instructions-report-from-spec | no | femtoclaw | 1 | c-reference | no | 4 | 1869 | 1563 | 0.395 | 0.133 | 20.062 | 10.876 | 10.348 | 30.938 |
| follow-instructions-report-from-spec | no | femtoclaw | 1 | cx-old-loop | no | 4 | 1869 | 1563 | 33.046 | 34.777 | 3.142 | 98.628 | 30.805 | 101.770 |
| follow-instructions-report-from-spec | no | femtoclaw | 1 | cx-wasm | no | 4 | 1869 | 1563 | 211.000 | 209.000 | 12.000 | 660.000 | 240.000 | 672.000 |
| follow-instructions-report-from-spec | no | femtoclaw | 1 | cx-old-loop (record) | no | 4 | 1869 | 1563 | 34.554 | 36.092 | 10124.695 | 844.442 | 773.796 | 10969.137 |
| follow-instructions-report-from-spec | no | femtoclaw | 2 | c-reference | no | 6 | 3561 | 2371 | 0.631 | 0.200 | 28.470 | 13.962 | 13.131 | 42.432 |
| follow-instructions-report-from-spec | no | femtoclaw | 2 | cx-old-loop | no | 6 | 3561 | 2371 | 56.567 | 58.896 | 2.990 | 161.214 | 45.751 | 164.204 |
| follow-instructions-report-from-spec | no | femtoclaw | 2 | cx-wasm | no | 6 | 3561 | 2371 | 344.000 | 382.000 | 17.000 | 1068.000 | 342.000 | 1085.000 |
| follow-instructions-report-from-spec | no | femtoclaw | 2 | cx-old-loop (record) | no | 6 | 3561 | 2371 | 51.255 | 59.572 | 16343.372 | 1271.046 | 1160.219 | 17614.418 |
| follow-instructions-report-from-spec | no | femtoclaw | 3 | c-reference | no | 6 | 4081 | 1975 | 0.640 | 0.170 | 27.920 | 17.737 | 16.927 | 45.657 |
| follow-instructions-report-from-spec | no | femtoclaw | 3 | cx-old-loop | no | 6 | 4081 | 1975 | 51.237 | 50.873 | 2.832 | 138.136 | 36.026 | 140.968 |
| follow-instructions-report-from-spec | no | femtoclaw | 3 | cx-wasm | no | 6 | 4081 | 1975 | 359.000 | 363.000 | 19.000 | 1037.000 | 315.000 | 1056.000 |
| follow-instructions-report-from-spec | no | femtoclaw | 3 | cx-old-loop (record) | no | 6 | 4081 | 1975 | 52.312 | 53.830 | 15275.129 | 1294.013 | 1187.871 | 16569.142 |
| follow-instructions-report-from-spec | no | mimiclaw | 1 | c-reference | no | 6 | 3894 | 1918 | 0.590 | 0.206 | 29.198 | 14.623 | 13.827 | 43.821 |
| follow-instructions-report-from-spec | no | mimiclaw | 1 | cx-old-loop | no | 6 | 3894 | 1918 | 49.150 | 49.554 | 4.938 | 137.588 | 38.884 | 142.526 |
| follow-instructions-report-from-spec | no | mimiclaw | 1 | cx-wasm | no | 6 | 3894 | 1918 | 318.000 | 417.000 | 22.000 | 1109.000 | 374.000 | 1131.000 |
| follow-instructions-report-from-spec | no | mimiclaw | 1 | cx-old-loop (record) | no | 6 | 3894 | 1918 | 46.642 | 51.356 | 10859.114 | 1169.367 | 1071.369 | 12028.481 |
| follow-instructions-report-from-spec | no | mimiclaw | 2 | c-reference | no | 6 | 3420 | 2405 | 0.640 | 0.157 | 28.668 | 13.176 | 12.379 | 41.844 |
| follow-instructions-report-from-spec | no | mimiclaw | 2 | cx-old-loop | no | 6 | 3420 | 2405 | 54.145 | 69.936 | 6.054 | 165.220 | 41.139 | 171.274 |
| follow-instructions-report-from-spec | no | mimiclaw | 2 | cx-wasm | no | 6 | 3420 | 2405 | 353.000 | 495.000 | 22.000 | 1297.000 | 449.000 | 1319.000 |
| follow-instructions-report-from-spec | no | mimiclaw | 2 | cx-old-loop (record) | no | 6 | 3420 | 2405 | 46.155 | 59.505 | 13884.486 | 1191.783 | 1086.123 | 15076.269 |
| follow-instructions-report-from-spec | no | mimiclaw | 3 | c-reference | no | 5 | 3155 | 2041 | 0.513 | 0.158 | 24.693 | 17.602 | 16.931 | 42.295 |
| follow-instructions-report-from-spec | no | mimiclaw | 3 | cx-old-loop | no | 5 | 3155 | 2041 | 38.654 | 48.725 | 3.740 | 122.449 | 35.070 | 126.189 |
| follow-instructions-report-from-spec | no | mimiclaw | 3 | cx-wasm | no | 5 | 3155 | 2041 | 301.000 | 372.000 | 20.000 | 1034.000 | 361.000 | 1054.000 |
| follow-instructions-report-from-spec | no | mimiclaw | 3 | cx-old-loop (record) | no | 5 | 3155 | 2041 | 36.231 | 47.512 | 10529.220 | 981.299 | 897.556 | 11510.519 |
| follow-instructions-squares-csv | no | femtoclaw | 1 | c-reference | no | 5 | 2028 | 1438 | 0.550 | 0.160 | 26.062 | 9.755 | 9.045 | 35.817 |
| follow-instructions-squares-csv | no | femtoclaw | 1 | cx-old-loop | no | 5 | 2028 | 1438 | 48.559 | 40.275 | 3.057 | 126.157 | 37.323 | 129.214 |
| follow-instructions-squares-csv | no | femtoclaw | 1 | cx-wasm | no | 5 | 2028 | 1438 | 377.000 | 383.000 | 22.000 | 1101.000 | 341.000 | 1123.000 |
| follow-instructions-squares-csv | no | femtoclaw | 1 | cx-old-loop (record) | no | 5 | 2028 | 1438 | 42.185 | 43.325 | 9008.857 | 1056.484 | 970.974 | 10065.341 |
| follow-instructions-squares-csv | no | femtoclaw | 2 | c-reference | no | 4 | 1231 | 1209 | 0.416 | 0.099 | 19.685 | 9.486 | 8.971 | 29.171 |
| follow-instructions-squares-csv | no | femtoclaw | 2 | cx-old-loop | no | 4 | 1231 | 1209 | 34.548 | 37.516 | 1.708 | 106.465 | 34.401 | 108.173 |
| follow-instructions-squares-csv | no | femtoclaw | 2 | cx-wasm | no | 4 | 1231 | 1209 | 254.000 | 231.000 | 11.000 | 808.000 | 323.000 | 819.000 |
| follow-instructions-squares-csv | no | femtoclaw | 2 | cx-old-loop (record) | no | 4 | 1231 | 1209 | 53.643 | 39.509 | 7855.079 | 919.301 | 826.149 | 8774.380 |
| follow-instructions-squares-csv | no | femtoclaw | 3 | c-reference | no | 3 | 1135 | 1029 | 0.369 | 0.126 | 19.138 | 10.674 | 10.179 | 29.812 |
| follow-instructions-squares-csv | no | femtoclaw | 3 | cx-old-loop | no | 3 | 1135 | 1029 | 24.918 | 30.830 | 2.239 | 86.645 | 30.897 | 88.884 |
| follow-instructions-squares-csv | no | femtoclaw | 3 | cx-wasm | no | 3 | 1135 | 1029 | 177.000 | 174.000 | 12.000 | 625.000 | 274.000 | 637.000 |
| follow-instructions-squares-csv | no | femtoclaw | 3 | cx-old-loop (record) | no | 3 | 1135 | 1029 | 33.970 | 27.763 | 5854.657 | 643.358 | 581.625 | 6498.015 |
| follow-instructions-squares-csv | no | mimiclaw | 1 | c-reference | no | 5 | 2059 | 1584 | 0.526 | 0.172 | 24.175 | 9.589 | 8.891 | 33.764 |
| follow-instructions-squares-csv | no | mimiclaw | 1 | cx-old-loop | no | 5 | 2059 | 1584 | 38.035 | 43.395 | 3.870 | 121.588 | 40.158 | 125.458 |
| follow-instructions-squares-csv | no | mimiclaw | 1 | cx-wasm | no | 5 | 2059 | 1584 | 291.000 | 286.000 | 16.000 | 946.000 | 369.000 | 962.000 |
| follow-instructions-squares-csv | no | mimiclaw | 1 | cx-old-loop (record) | no | 5 | 2059 | 1584 | 37.594 | 46.651 | 9397.775 | 1038.176 | 953.931 | 10435.951 |
| follow-instructions-squares-csv | no | mimiclaw | 2 | c-reference | no | 5 | 2042 | 1638 | 0.444 | 0.158 | 23.230 | 10.236 | 9.634 | 33.466 |
| follow-instructions-squares-csv | no | mimiclaw | 2 | cx-old-loop | no | 5 | 2042 | 1638 | 37.319 | 42.189 | 3.622 | 117.341 | 37.833 | 120.963 |
| follow-instructions-squares-csv | no | mimiclaw | 2 | cx-wasm | no | 5 | 2042 | 1638 | 288.000 | 322.000 | 15.000 | 961.000 | 351.000 | 976.000 |
| follow-instructions-squares-csv | no | mimiclaw | 2 | cx-old-loop (record) | no | 5 | 2042 | 1638 | 39.612 | 43.985 | 9578.530 | 1005.739 | 922.142 | 10584.269 |
| follow-instructions-squares-csv | no | mimiclaw | 3 | c-reference | no | 3 | 973 | 1042 | 0.387 | 0.187 | 17.993 | 17.146 | 16.572 | 35.139 |
| follow-instructions-squares-csv | no | mimiclaw | 3 | cx-old-loop | no | 3 | 973 | 1042 | 21.517 | 30.370 | 2.136 | 86.964 | 35.077 | 89.100 |
| follow-instructions-squares-csv | no | mimiclaw | 3 | cx-wasm | no | 3 | 973 | 1042 | 175.000 | 229.000 | 12.000 | 705.000 | 301.000 | 717.000 |
| follow-instructions-squares-csv | no | mimiclaw | 3 | cx-old-loop (record) | no | 3 | 973 | 1042 | 25.129 | 32.762 | 6316.502 | 610.646 | 552.755 | 6927.148 |
| organize-files-change-setting-in-config | no | femtoclaw | 1 | c-reference | yes | 3 | 1059 | 651 | 0.295 | 0.120 | 14.967 | 5.652 | 5.237 | 20.619 |
| organize-files-change-setting-in-config | no | femtoclaw | 1 | cx-old-loop | yes | 3 | 1059 | 651 | 23.659 | 22.704 | 2.150 | 68.289 | 21.926 | 70.439 |
| organize-files-change-setting-in-config | no | femtoclaw | 1 | cx-wasm | yes | 3 | 1059 | 651 | 160.000 | 151.000 | 10.000 | 525.000 | 214.000 | 535.000 |
| organize-files-change-setting-in-config | no | femtoclaw | 1 | cx-old-loop (record) | yes | 3 | 1059 | 651 | 28.706 | 39.078 | 6125.801 | 1088.352 | 1020.568 | 7214.153 |
| organize-files-change-setting-in-config | no | femtoclaw | 2 | c-reference | yes | 3 | 1059 | 613 | 0.335 | 0.099 | 14.201 | 5.231 | 4.797 | 19.432 |
| organize-files-change-setting-in-config | no | femtoclaw | 2 | cx-old-loop | yes | 3 | 1059 | 613 | 24.271 | 22.795 | 1.481 | 67.295 | 20.229 | 68.776 |
| organize-files-change-setting-in-config | no | femtoclaw | 2 | cx-wasm | yes | 3 | 1059 | 613 | 200.000 | 196.000 | 10.000 | 597.000 | 201.000 | 607.000 |
| organize-files-change-setting-in-config | no | femtoclaw | 2 | cx-old-loop (record) | yes | 3 | 1059 | 613 | 29.075 | 24.708 | 5365.819 | 616.849 | 563.066 | 5982.668 |
| organize-files-change-setting-in-config | no | femtoclaw | 3 | c-reference | yes | 3 | 1059 | 609 | 0.308 | 0.098 | 14.005 | 4.891 | 4.485 | 18.896 |
| organize-files-change-setting-in-config | no | femtoclaw | 3 | cx-old-loop | yes | 3 | 1059 | 609 | 25.125 | 23.873 | 2.400 | 68.025 | 19.027 | 70.425 |
| organize-files-change-setting-in-config | no | femtoclaw | 3 | cx-wasm | yes | 3 | 1059 | 609 | 166.000 | 158.000 | 9.000 | 496.000 | 172.000 | 505.000 |
| organize-files-change-setting-in-config | no | femtoclaw | 3 | cx-old-loop (record) | yes | 3 | 1059 | 609 | 26.810 | 25.365 | 4972.472 | 591.895 | 539.720 | 5564.367 |
| organize-files-change-setting-in-config | no | mimiclaw | 1 | c-reference | yes | 3 | 1059 | 644 | 0.293 | 0.092 | 13.956 | 5.676 | 5.291 | 19.632 |
| organize-files-change-setting-in-config | no | mimiclaw | 1 | cx-old-loop | yes | 3 | 1059 | 644 | 21.373 | 23.833 | 2.001 | 67.574 | 22.368 | 69.575 |
| organize-files-change-setting-in-config | no | mimiclaw | 1 | cx-wasm | yes | 3 | 1059 | 644 | 191.000 | 162.000 | 10.000 | 559.000 | 206.000 | 569.000 |
| organize-files-change-setting-in-config | no | mimiclaw | 1 | cx-old-loop (record) | yes | 3 | 1059 | 644 | 25.469 | 26.845 | 5153.338 | 585.297 | 532.983 | 5738.635 |
| organize-files-change-setting-in-config | no | mimiclaw | 2 | c-reference | yes | 3 | 1059 | 551 | 0.273 | 0.084 | 15.372 | 5.652 | 5.295 | 21.024 |
| organize-files-change-setting-in-config | no | mimiclaw | 2 | cx-old-loop | yes | 3 | 1059 | 551 | 20.769 | 21.672 | 1.868 | 61.601 | 19.160 | 63.469 |
| organize-files-change-setting-in-config | no | mimiclaw | 2 | cx-wasm | yes | 3 | 1059 | 551 | 330.000 | 459.000 | 20.000 | 1158.000 | 369.000 | 1178.000 |
| organize-files-change-setting-in-config | no | mimiclaw | 2 | cx-old-loop (record) | yes | 3 | 1059 | 551 | 25.135 | 30.788 | 5262.465 | 633.060 | 577.137 | 5895.525 |
| organize-files-change-setting-in-config | no | mimiclaw | 3 | c-reference | yes | 3 | 1059 | 638 | 0.311 | 0.128 | 13.978 | 6.050 | 5.611 | 20.028 |
| organize-files-change-setting-in-config | no | mimiclaw | 3 | cx-old-loop | yes | 3 | 1059 | 638 | 24.421 | 28.989 | 2.653 | 74.556 | 21.146 | 77.209 |
| organize-files-change-setting-in-config | no | mimiclaw | 3 | cx-wasm | yes | 3 | 1059 | 638 | 139.000 | 159.000 | 10.000 | 494.000 | 196.000 | 504.000 |
| organize-files-change-setting-in-config | no | mimiclaw | 3 | cx-old-loop (record) | yes | 3 | 1059 | 638 | 21.513 | 24.187 | 6191.297 | 709.348 | 663.648 | 6900.645 |
| organize-files-copy-template | no | femtoclaw | 1 | c-reference | yes | 4 | 1764 | 565 | 0.458 | 0.117 | 19.792 | 6.353 | 5.778 | 26.145 |
| organize-files-copy-template | no | femtoclaw | 1 | cx-old-loop | yes | 4 | 1764 | 565 | 36.465 | 24.622 | 3.113 | 84.013 | 22.926 | 87.126 |
| organize-files-copy-template | no | femtoclaw | 1 | cx-wasm | yes | 4 | 1764 | 565 | 204.000 | 132.000 | 11.000 | 511.000 | 175.000 | 522.000 |
| organize-files-copy-template | no | femtoclaw | 1 | cx-old-loop (record) | yes | 4 | 1764 | 565 | 36.399 | 26.277 | 4476.731 | 732.803 | 670.127 | 5209.534 |
| organize-files-copy-template | no | femtoclaw | 2 | c-reference | yes | 4 | 1643 | 572 | 0.426 | 0.119 | 19.225 | 5.683 | 5.138 | 24.908 |
| organize-files-copy-template | no | femtoclaw | 2 | cx-old-loop | yes | 4 | 1643 | 572 | 33.965 | 20.934 | 2.924 | 75.731 | 20.832 | 78.655 |
| organize-files-copy-template | no | femtoclaw | 2 | cx-wasm | yes | 4 | 1643 | 572 | 225.000 | 158.000 | 13.000 | 612.000 | 229.000 | 625.000 |
| organize-files-copy-template | no | femtoclaw | 2 | cx-old-loop (record) | yes | 4 | 1643 | 572 | 37.239 | 24.887 | 4314.998 | 714.072 | 651.946 | 5029.070 |
| organize-files-copy-template | no | femtoclaw | 3 | c-reference | yes | 3 | 944 | 453 | 0.347 | 0.082 | 14.493 | 4.693 | 4.264 | 19.186 |
| organize-files-copy-template | no | femtoclaw | 3 | cx-old-loop | yes | 3 | 944 | 453 | 24.701 | 18.082 | 2.124 | 62.107 | 19.324 | 64.231 |
| organize-files-copy-template | no | femtoclaw | 3 | cx-wasm | yes | 3 | 944 | 453 | 261.000 | 168.000 | 15.000 | 726.000 | 297.000 | 741.000 |
| organize-files-copy-template | no | femtoclaw | 3 | cx-old-loop (record) | yes | 3 | 944 | 453 | 29.579 | 17.163 | 3298.810 | 609.402 | 562.660 | 3908.212 |
| organize-files-copy-template | no | mimiclaw | 1 | c-reference | yes | 4 | 1774 | 693 | 0.382 | 0.123 | 20.606 | 6.396 | 5.891 | 27.002 |
| organize-files-copy-template | no | mimiclaw | 1 | cx-old-loop | yes | 4 | 1774 | 693 | 28.139 | 22.234 | 2.506 | 74.961 | 24.588 | 77.467 |
| organize-files-copy-template | no | mimiclaw | 1 | cx-wasm | yes | 4 | 1774 | 693 | 189.000 | 141.000 | 12.000 | 552.000 | 222.000 | 564.000 |
| organize-files-copy-template | no | mimiclaw | 1 | cx-old-loop (record) | yes | 4 | 1774 | 693 | 48.975 | 39.266 | 5099.558 | 688.628 | 600.387 | 5788.186 |
| organize-files-copy-template | no | mimiclaw | 2 | c-reference | yes | 3 | 865 | 353 | 0.278 | 0.082 | 14.173 | 4.541 | 4.181 | 18.714 |
| organize-files-copy-template | no | mimiclaw | 2 | cx-old-loop | yes | 3 | 865 | 353 | 22.054 | 15.793 | 2.233 | 55.428 | 17.581 | 57.661 |
| organize-files-copy-template | no | mimiclaw | 2 | cx-wasm | yes | 3 | 865 | 353 | 195.000 | 187.000 | 13.000 | 845.000 | 463.000 | 858.000 |
| organize-files-copy-template | no | mimiclaw | 2 | cx-old-loop (record) | yes | 3 | 865 | 353 | 22.287 | 18.603 | 3038.397 | 470.129 | 429.239 | 3508.526 |
| organize-files-copy-template | no | mimiclaw | 3 | c-reference | yes | 4 | 1649 | 521 | 0.403 | 0.135 | 18.582 | 6.346 | 5.808 | 24.928 |
| organize-files-copy-template | no | mimiclaw | 3 | cx-old-loop | yes | 4 | 1649 | 521 | 28.623 | 20.414 | 2.462 | 68.258 | 19.221 | 70.720 |
| organize-files-copy-template | no | mimiclaw | 3 | cx-wasm | yes | 4 | 1649 | 521 | 197.000 | 133.000 | 13.000 | 510.000 | 180.000 | 523.000 |
| organize-files-copy-template | no | mimiclaw | 3 | cx-old-loop (record) | yes | 4 | 1649 | 521 | 31.169 | 22.915 | 4346.392 | 650.740 | 596.656 | 4997.132 |
| organize-files-move-function | no | femtoclaw | 1 | c-reference | yes | 3 | 1023 | 635 | 0.313 | 0.106 | 15.054 | 5.733 | 5.314 | 20.787 |
| organize-files-move-function | no | femtoclaw | 1 | cx-old-loop | yes | 3 | 1023 | 635 | 24.049 | 17.926 | 2.186 | 68.956 | 26.981 | 71.142 |
| organize-files-move-function | no | femtoclaw | 1 | cx-wasm | yes | 3 | 1023 | 635 | 168.000 | 126.000 | 11.000 | 536.000 | 242.000 | 547.000 |
| organize-files-move-function | no | femtoclaw | 1 | cx-old-loop (record) | yes | 3 | 1023 | 635 | 26.692 | 18.760 | 4056.449 | 580.791 | 535.339 | 4637.240 |
| organize-files-move-function | no | femtoclaw | 2 | c-reference | yes | 3 | 1023 | 640 | 0.343 | 0.087 | 14.879 | 5.167 | 4.737 | 20.046 |
| organize-files-move-function | no | femtoclaw | 2 | cx-old-loop | yes | 3 | 1023 | 640 | 25.318 | 21.048 | 2.532 | 75.172 | 28.806 | 77.704 |
| organize-files-move-function | no | femtoclaw | 2 | cx-wasm | yes | 3 | 1023 | 640 | 162.000 | 148.000 | 13.000 | 526.000 | 216.000 | 539.000 |
| organize-files-move-function | no | femtoclaw | 2 | cx-old-loop (record) | yes | 3 | 1023 | 640 | 27.997 | 22.503 | 4458.709 | 605.002 | 554.502 | 5063.711 |
| organize-files-move-function | no | femtoclaw | 3 | c-reference | yes | 3 | 1059 | 782 | 0.333 | 0.109 | 15.574 | 5.233 | 4.791 | 20.807 |
| organize-files-move-function | no | femtoclaw | 3 | cx-old-loop | yes | 3 | 1059 | 782 | 24.930 | 26.437 | 2.781 | 82.057 | 30.690 | 84.838 |
| organize-files-move-function | no | femtoclaw | 3 | cx-wasm | yes | 3 | 1059 | 782 | 155.000 | 153.000 | 12.000 | 535.000 | 227.000 | 547.000 |
| organize-files-move-function | no | femtoclaw | 3 | cx-old-loop (record) | yes | 3 | 1059 | 782 | 28.014 | 26.470 | 4878.812 | 624.072 | 569.588 | 5502.884 |
| organize-files-move-function | no | mimiclaw | 1 | c-reference | yes | 4 | 1803 | 945 | 0.387 | 0.115 | 18.862 | 6.183 | 5.681 | 25.045 |
| organize-files-move-function | no | mimiclaw | 1 | cx-old-loop | yes | 4 | 1803 | 945 | 27.860 | 33.023 | 3.928 | 88.034 | 27.151 | 91.962 |
| organize-files-move-function | no | mimiclaw | 1 | cx-wasm | yes | 4 | 1803 | 945 | 175.000 | 181.000 | 17.000 | 566.000 | 210.000 | 583.000 |
| organize-files-move-function | no | mimiclaw | 1 | cx-old-loop (record) | yes | 4 | 1803 | 945 | 29.131 | 34.370 | 8529.002 | 737.304 | 673.803 | 9266.306 |
| organize-files-move-function | no | mimiclaw | 2 | c-reference | yes | 3 | 1023 | 726 | 0.303 | 0.117 | 15.114 | 6.109 | 5.689 | 21.223 |
| organize-files-move-function | no | mimiclaw | 2 | cx-old-loop | yes | 3 | 1023 | 726 | 21.254 | 21.530 | 2.162 | 69.521 | 26.737 | 71.683 |
| organize-files-move-function | no | mimiclaw | 2 | cx-wasm | yes | 3 | 1023 | 726 | 153.000 | 132.000 | 11.000 | 517.000 | 232.000 | 528.000 |
| organize-files-move-function | no | mimiclaw | 2 | cx-old-loop (record) | yes | 3 | 1023 | 726 | 22.843 | 25.216 | 5458.969 | 552.290 | 504.231 | 6011.259 |
| organize-files-move-function | no | mimiclaw | 3 | c-reference | yes | 3 | 1023 | 705 | 0.314 | 0.099 | 14.770 | 4.901 | 4.488 | 19.671 |
| organize-files-move-function | no | mimiclaw | 3 | cx-old-loop | yes | 3 | 1023 | 705 | 21.902 | 21.094 | 2.851 | 69.522 | 26.526 | 72.373 |
| organize-files-move-function | no | mimiclaw | 3 | cx-wasm | yes | 3 | 1023 | 705 | 145.000 | 155.000 | 9.000 | 563.000 | 263.000 | 572.000 |
| organize-files-move-function | no | mimiclaw | 3 | cx-old-loop (record) | yes | 3 | 1023 | 705 | 22.538 | 23.144 | 6973.634 | 525.232 | 479.550 | 7498.866 |
| organize-files-rename-global | no | femtoclaw | 1 | c-reference | yes | 3 | 1242 | 855 | 0.332 | 0.094 | 14.574 | 5.113 | 4.687 | 19.687 |
| organize-files-rename-global | no | femtoclaw | 1 | cx-old-loop | yes | 3 | 1242 | 855 | 28.335 | 25.154 | 2.102 | 82.821 | 29.332 | 84.923 |
| organize-files-rename-global | no | femtoclaw | 1 | cx-wasm | yes | 3 | 1242 | 855 | 158.000 | 163.000 | 9.000 | 553.000 | 232.000 | 562.000 |
| organize-files-rename-global | no | femtoclaw | 1 | cx-old-loop (record) | yes | 3 | 1242 | 855 | 29.844 | 29.384 | 5231.745 | 624.904 | 565.676 | 5856.649 |
| organize-files-rename-global | no | femtoclaw | 2 | c-reference | yes | 3 | 1242 | 872 | 0.312 | 0.102 | 16.617 | 5.822 | 5.408 | 22.439 |
| organize-files-rename-global | no | femtoclaw | 2 | cx-old-loop | yes | 3 | 1242 | 872 | 23.747 | 24.684 | 2.154 | 74.560 | 26.129 | 76.714 |
| organize-files-rename-global | no | femtoclaw | 2 | cx-wasm | yes | 3 | 1242 | 872 | 185.000 | 174.000 | 9.000 | 593.000 | 234.000 | 602.000 |
| organize-files-rename-global | no | femtoclaw | 2 | cx-old-loop (record) | yes | 3 | 1242 | 872 | 34.851 | 40.287 | 5589.182 | 773.044 | 697.906 | 6362.226 |
| organize-files-rename-global | no | femtoclaw | 3 | c-reference | yes | 3 | 1280 | 864 | 0.337 | 0.093 | 14.159 | 5.064 | 4.634 | 19.223 |
| organize-files-rename-global | no | femtoclaw | 3 | cx-old-loop | yes | 3 | 1280 | 864 | 25.858 | 27.013 | 1.869 | 78.640 | 25.769 | 80.509 |
| organize-files-rename-global | no | femtoclaw | 3 | cx-wasm | yes | 3 | 1280 | 864 | 566.000 | 369.000 | 18.000 | 1426.000 | 491.000 | 1444.000 |
| organize-files-rename-global | no | femtoclaw | 3 | cx-old-loop (record) | yes | 3 | 1280 | 864 | 43.648 | 26.491 | 5334.256 | 641.806 | 571.667 | 5976.062 |
| organize-files-rename-global | no | mimiclaw | 1 | c-reference | yes | 3 | 1242 | 901 | 0.404 | 0.134 | 17.454 | 6.406 | 5.868 | 23.860 |
| organize-files-rename-global | no | mimiclaw | 1 | cx-old-loop | yes | 3 | 1242 | 901 | 22.172 | 26.710 | 2.072 | 79.530 | 30.648 | 81.602 |
| organize-files-rename-global | no | mimiclaw | 1 | cx-wasm | yes | 3 | 1242 | 901 | 228.000 | 305.000 | 21.000 | 1175.000 | 642.000 | 1196.000 |
| organize-files-rename-global | no | mimiclaw | 1 | cx-old-loop (record) | yes | 3 | 1242 | 901 | 21.382 | 26.464 | 5690.701 | 591.487 | 543.641 | 6282.188 |
| organize-files-rename-global | no | mimiclaw | 2 | c-reference | yes | 3 | 1242 | 973 | 0.331 | 0.096 | 15.062 | 5.920 | 5.493 | 20.982 |
| organize-files-rename-global | no | mimiclaw | 2 | cx-old-loop | yes | 3 | 1242 | 973 | 20.652 | 26.148 | 2.175 | 76.013 | 29.213 | 78.188 |
| organize-files-rename-global | no | mimiclaw | 2 | cx-wasm | yes | 3 | 1242 | 973 | 145.000 | 177.000 | 11.000 | 561.000 | 239.000 | 572.000 |
| organize-files-rename-global | no | mimiclaw | 2 | cx-old-loop (record) | yes | 3 | 1242 | 973 | 21.566 | 28.057 | 5999.692 | 591.419 | 541.796 | 6591.111 |
| organize-files-rename-global | no | mimiclaw | 3 | c-reference | yes | 3 | 1242 | 889 | 0.293 | 0.106 | 14.379 | 5.512 | 5.113 | 19.891 |
| organize-files-rename-global | no | mimiclaw | 3 | cx-old-loop | yes | 3 | 1242 | 889 | 21.683 | 27.014 | 2.188 | 75.060 | 26.363 | 77.248 |
| organize-files-rename-global | no | mimiclaw | 3 | cx-wasm | yes | 3 | 1242 | 889 | 146.000 | 168.000 | 13.000 | 529.000 | 215.000 | 542.000 |
| organize-files-rename-global | no | mimiclaw | 3 | cx-old-loop (record) | yes | 3 | 1242 | 889 | 27.203 | 34.686 | 5540.796 | 642.841 | 580.952 | 6183.637 |
| organize-files-split-into-library | no | femtoclaw | 1 | c-reference | yes | 4 | 3833 | 1473 | 0.515 | 0.135 | 20.361 | 14.056 | 13.406 | 34.417 |
| organize-files-split-into-library | no | femtoclaw | 1 | cx-old-loop | yes | 4 | 3833 | 1473 | 31.612 | 39.337 | 4.807 | 119.364 | 48.415 | 124.171 |
| organize-files-split-into-library | no | femtoclaw | 1 | cx-wasm | yes | 4 | 3833 | 1473 | 259.000 | 293.000 | 21.000 | 1004.000 | 452.000 | 1025.000 |
| organize-files-split-into-library | no | femtoclaw | 1 | cx-old-loop (record) | yes | 4 | 3833 | 1473 | 46.244 | 40.538 | 7727.495 | 992.135 | 905.353 | 8719.630 |
| organize-files-split-into-library | no | femtoclaw | 2 | c-reference | yes | 3 | 2363 | 1339 | 0.361 | 0.111 | 14.130 | 9.615 | 9.143 | 23.745 |
| organize-files-split-into-library | no | femtoclaw | 2 | cx-old-loop | yes | 3 | 2363 | 1339 | 25.527 | 30.363 | 3.188 | 103.850 | 47.960 | 107.038 |
| organize-files-split-into-library | no | femtoclaw | 2 | cx-wasm | yes | 3 | 2363 | 1339 | 233.000 | 226.000 | 18.000 | 1185.000 | 726.000 | 1203.000 |
| organize-files-split-into-library | no | femtoclaw | 2 | cx-old-loop (record) | yes | 3 | 2363 | 1339 | 26.392 | 36.941 | 6431.920 | 724.463 | 661.130 | 7156.383 |
| organize-files-split-into-library | no | femtoclaw | 3 | c-reference | yes | 3 | 2363 | 1255 | 0.427 | 0.089 | 15.912 | 9.690 | 9.174 | 25.602 |
| organize-files-split-into-library | no | femtoclaw | 3 | cx-old-loop | yes | 3 | 2363 | 1255 | 26.245 | 31.980 | 3.170 | 105.639 | 47.414 | 108.809 |
| organize-files-split-into-library | no | femtoclaw | 3 | cx-wasm | yes | 3 | 2363 | 1255 | 408.000 | 368.000 | 23.000 | 1673.000 | 897.000 | 1696.000 |
| organize-files-split-into-library | no | femtoclaw | 3 | cx-old-loop (record) | yes | 3 | 2363 | 1255 | 25.123 | 33.182 | 6061.169 | 740.112 | 681.807 | 6801.281 |
| organize-files-split-into-library | no | mimiclaw | 1 | c-reference | yes | 4 | 3387 | 1519 | 0.422 | 0.171 | 20.185 | 17.916 | 17.323 | 38.101 |
| organize-files-split-into-library | no | mimiclaw | 1 | cx-old-loop | yes | 4 | 3387 | 1519 | 31.923 | 47.256 | 2.764 | 131.415 | 52.236 | 134.179 |
| organize-files-split-into-library | no | mimiclaw | 1 | cx-wasm | yes | 4 | 3387 | 1519 | 581.000 | 819.000 | 48.000 | 2575.000 | 1175.000 | 2623.000 |
| organize-files-split-into-library | no | mimiclaw | 1 | cx-old-loop (record) | yes | 4 | 3387 | 1519 | 31.084 | 44.363 | 7997.194 | 903.750 | 828.303 | 8900.944 |
| organize-files-split-into-library | no | mimiclaw | 2 | c-reference | yes | 4 | 3068 | 1304 | 0.406 | 0.136 | 19.847 | 14.925 | 14.383 | 34.772 |
| organize-files-split-into-library | no | mimiclaw | 2 | cx-old-loop | yes | 4 | 3068 | 1304 | 28.624 | 34.226 | 3.705 | 108.557 | 45.707 | 112.262 |
| organize-files-split-into-library | no | mimiclaw | 2 | cx-wasm | yes | 4 | 3068 | 1304 | 464.000 | 458.000 | 41.000 | 1730.000 | 808.000 | 1771.000 |
| organize-files-split-into-library | no | mimiclaw | 2 | cx-old-loop (record) | yes | 4 | 3068 | 1304 | 30.432 | 35.768 | 7030.883 | 814.202 | 748.002 | 7845.085 |
| organize-files-split-into-library | no | mimiclaw | 3 | c-reference | yes | 5 | 4412 | 1372 | 0.648 | 0.172 | 34.529 | 16.248 | 15.428 | 50.777 |
| organize-files-split-into-library | no | mimiclaw | 3 | cx-old-loop | yes | 5 | 4412 | 1372 | 44.553 | 44.347 | 4.458 | 139.587 | 50.687 | 144.045 |
| organize-files-split-into-library | no | mimiclaw | 3 | cx-wasm | yes | 5 | 4412 | 1372 | 1321.000 | 880.000 | 73.000 | 3976.000 | 1775.000 | 4049.000 |
| organize-files-split-into-library | no | mimiclaw | 3 | cx-old-loop (record) | yes | 5 | 4412 | 1372 | 41.121 | 42.231 | 7987.510 | 1001.986 | 918.634 | 8989.496 |
| run-and-debug-calendar-tests | no | femtoclaw | 1 | c-reference | yes | 4 | 4849 | 1765 | 0.589 | 0.135 | 28.526 | 8.372 | 7.648 | 36.898 |
| run-and-debug-calendar-tests | no | femtoclaw | 1 | cx-old-loop | yes | 4 | 4849 | 1765 | 41.976 | 62.662 | 7.802 | 189.583 | 84.945 | 197.385 |
| run-and-debug-calendar-tests | no | femtoclaw | 1 | cx-wasm | yes | 4 | 4849 | 1765 | 494.000 | 503.000 | 42.000 | 2402.000 | 1405.000 | 2444.000 |
| run-and-debug-calendar-tests | no | femtoclaw | 1 | cx-old-loop (record) | yes | 4 | 4849 | 1765 | 43.981 | 48.266 | 11299.843 | 1125.153 | 1032.906 | 12424.996 |
| run-and-debug-calendar-tests | no | femtoclaw | 2 | c-reference | yes | 3 | 3122 | 1621 | 0.350 | 0.100 | 14.322 | 5.280 | 4.830 | 19.602 |
| run-and-debug-calendar-tests | no | femtoclaw | 2 | cx-old-loop | yes | 3 | 3122 | 1621 | 27.616 | 48.314 | 3.055 | 132.209 | 56.279 | 135.264 |
| run-and-debug-calendar-tests | no | femtoclaw | 2 | cx-wasm | yes | 3 | 3122 | 1621 | 1160.000 | 1553.000 | 175.000 | 4665.000 | 1952.000 | 4840.000 |
| run-and-debug-calendar-tests | no | femtoclaw | 2 | cx-old-loop (record) | yes | 3 | 3122 | 1621 | 26.304 | 46.422 | 9596.850 | 788.346 | 715.620 | 10385.196 |
| run-and-debug-calendar-tests | no | femtoclaw | 3 | c-reference | yes | 4 | 4868 | 1706 | 0.650 | 0.132 | 20.757 | 5.286 | 4.504 | 26.043 |
| run-and-debug-calendar-tests | no | femtoclaw | 3 | cx-old-loop | yes | 4 | 4868 | 1706 | 33.253 | 41.371 | 6.517 | 126.624 | 52.000 | 133.141 |
| run-and-debug-calendar-tests | no | femtoclaw | 3 | cx-wasm | yes | 4 | 4868 | 1706 | 416.000 | 483.000 | 52.000 | 1702.000 | 803.000 | 1754.000 |
| run-and-debug-calendar-tests | no | femtoclaw | 3 | cx-old-loop (record) | yes | 4 | 4868 | 1706 | 37.344 | 45.678 | 10845.130 | 1054.143 | 971.121 | 11899.273 |
| run-and-debug-calendar-tests | no | mimiclaw | 1 | c-reference | yes | 3 | 2843 | 1321 | 0.333 | 0.094 | 16.784 | 8.082 | 7.655 | 24.866 |
| run-and-debug-calendar-tests | no | mimiclaw | 1 | cx-old-loop | yes | 3 | 2843 | 1321 | 22.640 | 31.127 | 4.820 | 100.403 | 46.636 | 105.223 |
| run-and-debug-calendar-tests | no | mimiclaw | 1 | cx-wasm | yes | 3 | 2843 | 1321 | 455.000 | 441.000 | 50.000 | 1811.000 | 915.000 | 1861.000 |
| run-and-debug-calendar-tests | no | mimiclaw | 1 | cx-old-loop (record) | yes | 3 | 2843 | 1321 | 25.584 | 41.125 | 8280.815 | 875.423 | 808.714 | 9156.238 |
| run-and-debug-calendar-tests | no | mimiclaw | 2 | c-reference | yes | 4 | 4891 | 1741 | 0.387 | 0.118 | 20.274 | 5.981 | 5.476 | 26.255 |
| run-and-debug-calendar-tests | no | mimiclaw | 2 | cx-old-loop | yes | 4 | 4891 | 1741 | 29.319 | 43.837 | 4.838 | 123.493 | 50.337 | 128.331 |
| run-and-debug-calendar-tests | no | mimiclaw | 2 | cx-wasm | yes | 4 | 4891 | 1741 | 185.000 | 263.000 | 17.000 | 886.000 | 438.000 | 903.000 |
| run-and-debug-calendar-tests | no | mimiclaw | 2 | cx-old-loop (record) | yes | 4 | 4891 | 1741 | 35.987 | 60.674 | 11258.864 | 1698.093 | 1601.432 | 12956.957 |
| run-and-debug-calendar-tests | no | mimiclaw | 3 | c-reference | yes | 4 | 4941 | 1829 | 0.387 | 0.107 | 19.736 | 5.583 | 5.089 | 25.319 |
| run-and-debug-calendar-tests | no | mimiclaw | 3 | cx-old-loop | yes | 4 | 4941 | 1829 | 28.742 | 40.412 | 6.875 | 117.834 | 48.680 | 124.709 |
| run-and-debug-calendar-tests | no | mimiclaw | 3 | cx-wasm | yes | 4 | 4941 | 1829 | 886.000 | 959.000 | 104.000 | 2877.000 | 1032.000 | 2981.000 |
| run-and-debug-calendar-tests | no | mimiclaw | 3 | cx-old-loop (record) | yes | 4 | 4941 | 1829 | 37.315 | 43.051 | 12518.377 | 996.840 | 916.474 | 13515.217 |
| run-and-debug-compile-error | no | femtoclaw | 1 | c-reference | yes | 3 | 1506 | 695 | 0.328 | 0.108 | 15.573 | 7.205 | 6.769 | 22.778 |
| run-and-debug-compile-error | no | femtoclaw | 1 | cx-old-loop | yes | 3 | 1506 | 695 | 23.965 | 22.362 | 2.595 | 75.979 | 29.652 | 78.574 |
| run-and-debug-compile-error | no | femtoclaw | 1 | cx-wasm | yes | 3 | 1506 | 695 | 332.000 | 398.000 | 35.000 | 1260.000 | 530.000 | 1295.000 |
| run-and-debug-compile-error | no | femtoclaw | 1 | cx-old-loop (record) | yes | 3 | 1506 | 695 | 24.986 | 27.546 | 5315.590 | 665.779 | 613.247 | 5981.369 |
| run-and-debug-compile-error | no | femtoclaw | 2 | c-reference | yes | 3 | 1309 | 620 | 0.398 | 0.115 | 26.648 | 6.235 | 5.722 | 32.883 |
| run-and-debug-compile-error | no | femtoclaw | 2 | cx-old-loop | yes | 3 | 1309 | 620 | 24.878 | 21.989 | 2.198 | 76.464 | 29.597 | 78.662 |
| run-and-debug-compile-error | no | femtoclaw | 2 | cx-wasm | yes | 3 | 1309 | 620 | 374.000 | 334.000 | 24.000 | 1267.000 | 559.000 | 1291.000 |
| run-and-debug-compile-error | no | femtoclaw | 2 | cx-old-loop (record) | yes | 3 | 1309 | 620 | 26.306 | 21.979 | 5999.272 | 627.921 | 579.636 | 6627.193 |
| run-and-debug-compile-error | no | femtoclaw | 3 | c-reference | yes | 3 | 1320 | 696 | 0.298 | 0.106 | 15.571 | 5.080 | 4.676 | 20.651 |
| run-and-debug-compile-error | no | femtoclaw | 3 | cx-old-loop | yes | 3 | 1320 | 696 | 26.202 | 22.731 | 2.627 | 80.163 | 31.230 | 82.790 |
| run-and-debug-compile-error | no | femtoclaw | 3 | cx-wasm | yes | 3 | 1320 | 696 | 267.000 | 294.000 | 18.000 | 976.000 | 415.000 | 994.000 |
| run-and-debug-compile-error | no | femtoclaw | 3 | cx-old-loop (record) | yes | 3 | 1320 | 696 | 27.728 | 22.244 | 5214.587 | 650.545 | 600.573 | 5865.132 |
| run-and-debug-compile-error | no | mimiclaw | 1 | c-reference | yes | 3 | 1321 | 776 | 0.287 | 0.103 | 18.540 | 5.055 | 4.665 | 23.595 |
| run-and-debug-compile-error | no | mimiclaw | 1 | cx-old-loop | yes | 3 | 1321 | 776 | 22.000 | 23.431 | 2.443 | 79.513 | 34.082 | 81.956 |
| run-and-debug-compile-error | no | mimiclaw | 1 | cx-wasm | yes | 3 | 1321 | 776 | 183.000 | 202.000 | 13.000 | 727.000 | 342.000 | 740.000 |
| run-and-debug-compile-error | no | mimiclaw | 1 | cx-old-loop (record) | yes | 3 | 1321 | 776 | 26.566 | 29.263 | 5911.973 | 570.109 | 514.280 | 6482.082 |
| run-and-debug-compile-error | no | mimiclaw | 2 | c-reference | yes | 3 | 1522 | 922 | 0.330 | 0.104 | 13.950 | 5.107 | 4.673 | 19.057 |
| run-and-debug-compile-error | no | mimiclaw | 2 | cx-old-loop | yes | 3 | 1522 | 922 | 22.067 | 27.179 | 2.682 | 90.264 | 41.018 | 92.946 |
| run-and-debug-compile-error | no | mimiclaw | 2 | cx-wasm | yes | 3 | 1522 | 922 | 722.000 | 764.000 | 54.000 | 3150.000 | 1664.000 | 3204.000 |
| run-and-debug-compile-error | no | mimiclaw | 2 | cx-old-loop (record) | yes | 3 | 1522 | 922 | 24.219 | 27.427 | 6668.881 | 622.074 | 570.428 | 7290.955 |
| run-and-debug-compile-error | no | mimiclaw | 3 | c-reference | yes | 4 | 2193 | 1113 | 0.395 | 0.127 | 20.417 | 5.594 | 5.072 | 26.011 |
| run-and-debug-compile-error | no | mimiclaw | 3 | cx-old-loop | yes | 4 | 2193 | 1113 | 34.581 | 34.163 | 4.468 | 107.862 | 39.118 | 112.330 |
| run-and-debug-compile-error | no | mimiclaw | 3 | cx-wasm | yes | 4 | 2193 | 1113 | 318.000 | 313.000 | 32.000 | 1359.000 | 728.000 | 1391.000 |
| run-and-debug-compile-error | no | mimiclaw | 3 | cx-old-loop (record) | yes | 4 | 2193 | 1113 | 34.845 | 34.331 | 9116.925 | 780.171 | 710.995 | 9897.096 |
| run-and-debug-failing-self-test | no | femtoclaw | 1 | c-reference | yes | 3 | 1727 | 868 | 0.321 | 0.079 | 14.980 | 4.981 | 4.581 | 19.961 |
| run-and-debug-failing-self-test | no | femtoclaw | 1 | cx-old-loop | yes | 3 | 1727 | 868 | 24.520 | 24.565 | 1.994 | 87.082 | 37.997 | 89.076 |
| run-and-debug-failing-self-test | no | femtoclaw | 1 | cx-wasm | yes | 3 | 1727 | 868 | 173.000 | 166.000 | 11.000 | 645.000 | 306.000 | 656.000 |
| run-and-debug-failing-self-test | no | femtoclaw | 1 | cx-old-loop (record) | yes | 3 | 1727 | 868 | 26.820 | 33.659 | 8012.626 | 724.387 | 663.908 | 8737.013 |
| run-and-debug-failing-self-test | no | femtoclaw | 2 | c-reference | yes | 3 | 1719 | 902 | 0.325 | 0.073 | 15.325 | 5.236 | 4.838 | 20.561 |
| run-and-debug-failing-self-test | no | femtoclaw | 2 | cx-old-loop | yes | 3 | 1719 | 902 | 25.396 | 25.201 | 2.333 | 85.975 | 35.378 | 88.308 |
| run-and-debug-failing-self-test | no | femtoclaw | 2 | cx-wasm | yes | 3 | 1719 | 902 | 238.000 | 219.000 | 13.000 | 808.000 | 351.000 | 821.000 |
| run-and-debug-failing-self-test | no | femtoclaw | 2 | cx-old-loop (record) | yes | 3 | 1719 | 902 | 27.913 | 25.995 | 6497.820 | 775.786 | 721.878 | 7273.606 |
| run-and-debug-failing-self-test | no | femtoclaw | 3 | c-reference | yes | 3 | 1692 | 894 | 0.290 | 0.089 | 14.048 | 5.134 | 4.755 | 19.182 |
| run-and-debug-failing-self-test | no | femtoclaw | 3 | cx-old-loop | yes | 3 | 1692 | 894 | 23.900 | 25.127 | 2.548 | 84.956 | 35.929 | 87.504 |
| run-and-debug-failing-self-test | no | femtoclaw | 3 | cx-wasm | yes | 3 | 1692 | 894 | 319.000 | 267.000 | 25.000 | 1154.000 | 568.000 | 1179.000 |
| run-and-debug-failing-self-test | no | femtoclaw | 3 | cx-old-loop (record) | yes | 3 | 1692 | 894 | 38.409 | 26.450 | 6869.545 | 711.536 | 646.677 | 7581.081 |
| run-and-debug-failing-self-test | no | mimiclaw | 1 | c-reference | yes | 3 | 1731 | 879 | 0.330 | 0.102 | 15.651 | 6.305 | 5.873 | 21.956 |
| run-and-debug-failing-self-test | no | mimiclaw | 1 | cx-old-loop | yes | 3 | 1731 | 879 | 23.192 | 26.484 | 2.396 | 86.243 | 36.567 | 88.639 |
| run-and-debug-failing-self-test | no | mimiclaw | 1 | cx-wasm | yes | 3 | 1731 | 879 | 251.000 | 236.000 | 19.000 | 969.000 | 482.000 | 988.000 |
| run-and-debug-failing-self-test | no | mimiclaw | 1 | cx-old-loop (record) | yes | 3 | 1731 | 879 | 22.963 | 28.320 | 5007.187 | 657.702 | 606.419 | 5664.889 |
| run-and-debug-failing-self-test | no | mimiclaw | 2 | c-reference | yes | 3 | 1700 | 861 | 0.286 | 0.096 | 14.412 | 5.536 | 5.154 | 19.948 |
| run-and-debug-failing-self-test | no | mimiclaw | 2 | cx-old-loop | yes | 3 | 1700 | 861 | 21.074 | 24.990 | 2.340 | 82.055 | 35.991 | 84.395 |
| run-and-debug-failing-self-test | no | mimiclaw | 2 | cx-wasm | yes | 3 | 1700 | 861 | 228.000 | 236.000 | 15.000 | 912.000 | 448.000 | 927.000 |
| run-and-debug-failing-self-test | no | mimiclaw | 2 | cx-old-loop (record) | yes | 3 | 1700 | 861 | 23.257 | 25.441 | 5110.902 | 622.677 | 573.979 | 5733.579 |
| run-and-debug-failing-self-test | no | mimiclaw | 3 | c-reference | yes | 3 | 1743 | 885 | 0.287 | 0.083 | 14.189 | 6.703 | 6.333 | 20.892 |
| run-and-debug-failing-self-test | no | mimiclaw | 3 | cx-old-loop | yes | 3 | 1743 | 885 | 21.873 | 23.497 | 2.502 | 79.407 | 34.037 | 81.909 |
| run-and-debug-failing-self-test | no | mimiclaw | 3 | cx-wasm | yes | 3 | 1743 | 885 | 161.000 | 154.000 | 10.000 | 591.000 | 276.000 | 601.000 |
| run-and-debug-failing-self-test | no | mimiclaw | 3 | cx-old-loop (record) | yes | 3 | 1743 | 885 | 25.875 | 32.415 | 4969.554 | 640.176 | 581.886 | 5609.730 |
| run-and-debug-index-out-of-range | no | femtoclaw | 1 | c-reference | yes | 3 | 1592 | 602 | 0.404 | 0.112 | 15.743 | 5.026 | 4.510 | 20.769 |
| run-and-debug-index-out-of-range | no | femtoclaw | 1 | cx-old-loop | yes | 3 | 1592 | 602 | 24.464 | 20.518 | 2.429 | 77.772 | 32.790 | 80.201 |
| run-and-debug-index-out-of-range | no | femtoclaw | 1 | cx-wasm | yes | 3 | 1592 | 602 | 171.000 | 124.000 | 12.000 | 576.000 | 281.000 | 588.000 |
| run-and-debug-index-out-of-range | no | femtoclaw | 1 | cx-old-loop (record) | yes | 3 | 1592 | 602 | 24.759 | 21.989 | 6795.575 | 640.093 | 593.345 | 7435.668 |
| run-and-debug-index-out-of-range | no | femtoclaw | 2 | c-reference | yes | 3 | 1595 | 521 | 0.314 | 0.082 | 13.536 | 5.790 | 5.394 | 19.326 |
| run-and-debug-index-out-of-range | no | femtoclaw | 2 | cx-old-loop | yes | 3 | 1595 | 521 | 24.724 | 19.315 | 1.925 | 73.105 | 29.066 | 75.030 |
| run-and-debug-index-out-of-range | no | femtoclaw | 2 | cx-wasm | yes | 3 | 1595 | 521 | 152.000 | 120.000 | 11.000 | 498.000 | 226.000 | 509.000 |
| run-and-debug-index-out-of-range | no | femtoclaw | 2 | cx-old-loop (record) | yes | 3 | 1595 | 521 | 26.097 | 21.362 | 5314.838 | 611.137 | 563.678 | 5925.975 |
| run-and-debug-index-out-of-range | no | femtoclaw | 3 | c-reference | yes | 3 | 1602 | 525 | 0.467 | 0.106 | 14.895 | 6.463 | 5.890 | 21.358 |
| run-and-debug-index-out-of-range | no | femtoclaw | 3 | cx-old-loop | yes | 3 | 1602 | 525 | 25.421 | 17.311 | 2.323 | 76.252 | 33.520 | 78.575 |
| run-and-debug-index-out-of-range | no | femtoclaw | 3 | cx-wasm | yes | 3 | 1602 | 525 | 231.000 | 159.000 | 13.000 | 723.000 | 333.000 | 736.000 |
| run-and-debug-index-out-of-range | no | femtoclaw | 3 | cx-old-loop (record) | yes | 3 | 1602 | 525 | 25.024 | 17.889 | 5129.346 | 624.141 | 581.228 | 5753.487 |
| run-and-debug-index-out-of-range | no | mimiclaw | 1 | c-reference | yes | 3 | 1583 | 459 | 0.392 | 0.103 | 14.408 | 6.268 | 5.773 | 20.676 |
| run-and-debug-index-out-of-range | no | mimiclaw | 1 | cx-old-loop | yes | 3 | 1583 | 459 | 21.349 | 19.168 | 2.347 | 66.819 | 26.302 | 69.166 |
| run-and-debug-index-out-of-range | no | mimiclaw | 1 | cx-wasm | yes | 3 | 1583 | 459 | 125.000 | 109.000 | 8.000 | 428.000 | 194.000 | 436.000 |
| run-and-debug-index-out-of-range | no | mimiclaw | 1 | cx-old-loop (record) | yes | 3 | 1583 | 459 | 32.412 | 20.848 | 5827.193 | 594.887 | 541.627 | 6422.080 |
| run-and-debug-index-out-of-range | no | mimiclaw | 2 | c-reference | yes | 3 | 1615 | 542 | 0.307 | 0.108 | 14.087 | 6.231 | 5.816 | 20.318 |
| run-and-debug-index-out-of-range | no | mimiclaw | 2 | cx-old-loop | yes | 3 | 1615 | 542 | 24.458 | 20.275 | 3.416 | 74.398 | 29.665 | 77.814 |
| run-and-debug-index-out-of-range | no | mimiclaw | 2 | cx-wasm | yes | 3 | 1615 | 542 | 148.000 | 128.000 | 11.000 | 481.000 | 205.000 | 492.000 |
| run-and-debug-index-out-of-range | no | mimiclaw | 2 | cx-old-loop (record) | yes | 3 | 1615 | 542 | 37.265 | 43.902 | 4614.824 | 1133.722 | 1052.555 | 5748.546 |
| run-and-debug-index-out-of-range | no | mimiclaw | 3 | c-reference | yes | 3 | 1589 | 574 | 0.331 | 0.093 | 14.104 | 5.655 | 5.231 | 19.759 |
| run-and-debug-index-out-of-range | no | mimiclaw | 3 | cx-old-loop | yes | 3 | 1589 | 574 | 20.805 | 19.438 | 2.246 | 71.109 | 30.866 | 73.355 |
| run-and-debug-index-out-of-range | no | mimiclaw | 3 | cx-wasm | yes | 3 | 1589 | 574 | 121.000 | 119.000 | 10.000 | 460.000 | 220.000 | 470.000 |
| run-and-debug-index-out-of-range | no | mimiclaw | 3 | cx-old-loop (record) | yes | 3 | 1589 | 574 | 31.462 | 29.318 | 5339.192 | 590.669 | 529.889 | 5929.861 |
| write-program-fizzbuzz | no | femtoclaw | 1 | c-reference | no | 2 | 563 | 545 | 0.197 | 0.073 | 9.866 | 4.594 | 4.324 | 14.460 |
| write-program-fizzbuzz | no | femtoclaw | 1 | cx-old-loop | no | 2 | 563 | 545 | 16.223 | 17.370 | 1.550 | 58.263 | 24.670 | 59.813 |
| write-program-fizzbuzz | no | femtoclaw | 1 | cx-wasm | no | 2 | 563 | 545 | 99.000 | 105.000 | 10.000 | 409.000 | 205.000 | 419.000 |
| write-program-fizzbuzz | no | femtoclaw | 1 | cx-old-loop (record) | no | 2 | 563 | 545 | 24.185 | 14.847 | 4372.986 | 406.360 | 367.328 | 4779.346 |
| write-program-fizzbuzz | no | femtoclaw | 2 | c-reference | no | 2 | 563 | 545 | 0.207 | 0.071 | 11.129 | 5.090 | 4.812 | 16.219 |
| write-program-fizzbuzz | no | femtoclaw | 2 | cx-old-loop | no | 2 | 563 | 545 | 16.164 | 13.873 | 1.907 | 54.153 | 24.116 | 56.060 |
| write-program-fizzbuzz | no | femtoclaw | 2 | cx-wasm | no | 2 | 563 | 545 | 104.000 | 107.000 | 12.000 | 404.000 | 193.000 | 416.000 |
| write-program-fizzbuzz | no | femtoclaw | 2 | cx-old-loop (record) | no | 2 | 563 | 545 | 16.701 | 13.881 | 3805.140 | 401.925 | 371.343 | 4207.065 |
| write-program-fizzbuzz | no | femtoclaw | 3 | c-reference | no | 2 | 826 | 668 | 0.236 | 0.070 | 11.220 | 6.490 | 6.184 | 17.710 |
| write-program-fizzbuzz | no | femtoclaw | 3 | cx-old-loop | no | 2 | 826 | 668 | 15.446 | 16.456 | 2.114 | 57.928 | 26.026 | 60.042 |
| write-program-fizzbuzz | no | femtoclaw | 3 | cx-wasm | no | 2 | 826 | 668 | 115.000 | 105.000 | 11.000 | 443.000 | 223.000 | 454.000 |
| write-program-fizzbuzz | no | femtoclaw | 3 | cx-old-loop (record) | no | 2 | 826 | 668 | 16.868 | 15.805 | 4347.467 | 443.199 | 410.526 | 4790.666 |
| write-program-fizzbuzz | no | mimiclaw | 1 | c-reference | no | 2 | 966 | 718 | 0.224 | 0.068 | 10.936 | 7.215 | 6.923 | 18.151 |
| write-program-fizzbuzz | no | mimiclaw | 1 | cx-old-loop | no | 2 | 966 | 718 | 14.771 | 18.010 | 2.645 | 64.326 | 31.545 | 66.971 |
| write-program-fizzbuzz | no | mimiclaw | 1 | cx-wasm | no | 2 | 966 | 718 | 92.000 | 97.000 | 13.000 | 423.000 | 234.000 | 436.000 |
| write-program-fizzbuzz | no | mimiclaw | 1 | cx-old-loop (record) | no | 2 | 966 | 718 | 14.656 | 25.506 | 4003.376 | 408.891 | 368.729 | 4412.267 |
| write-program-fizzbuzz | no | mimiclaw | 2 | c-reference | no | 2 | 826 | 631 | 0.204 | 0.085 | 10.535 | 5.268 | 4.979 | 15.803 |
| write-program-fizzbuzz | no | mimiclaw | 2 | cx-old-loop | no | 2 | 826 | 631 | 14.214 | 14.868 | 2.025 | 56.059 | 26.977 | 58.084 |
| write-program-fizzbuzz | no | mimiclaw | 2 | cx-wasm | no | 2 | 826 | 631 | 93.000 | 113.000 | 10.000 | 399.000 | 193.000 | 409.000 |
| write-program-fizzbuzz | no | mimiclaw | 2 | cx-old-loop (record) | no | 2 | 826 | 631 | 15.469 | 16.111 | 3415.093 | 373.700 | 342.120 | 3788.793 |
| write-program-fizzbuzz | no | mimiclaw | 3 | c-reference | no | 3 | 895 | 937 | 0.272 | 0.110 | 13.400 | 8.220 | 7.838 | 21.620 |
| write-program-fizzbuzz | no | mimiclaw | 3 | cx-old-loop | no | 3 | 895 | 937 | 21.065 | 22.745 | 1.957 | 72.094 | 28.284 | 74.051 |
| write-program-fizzbuzz | no | mimiclaw | 3 | cx-wasm | no | 3 | 895 | 937 | 141.000 | 145.000 | 9.000 | 507.000 | 221.000 | 516.000 |
| write-program-fizzbuzz | no | mimiclaw | 3 | cx-old-loop (record) | no | 3 | 895 | 937 | 27.471 | 28.933 | 5666.270 | 577.800 | 521.396 | 6244.070 |
| write-program-hello | no | femtoclaw | 1 | c-reference | yes | 2 | 373 | 348 | 0.191 | 0.055 | 10.231 | 4.635 | 4.389 | 14.866 |
| write-program-hello | no | femtoclaw | 1 | cx-old-loop | yes | 2 | 373 | 348 | 16.077 | 11.756 | 1.169 | 45.170 | 17.337 | 46.339 |
| write-program-hello | no | femtoclaw | 1 | cx-wasm | yes | 2 | 373 | 348 | 114.000 | 79.000 | 7.000 | 373.000 | 180.000 | 380.000 |
| write-program-hello | no | femtoclaw | 1 | cx-old-loop (record) | yes | 2 | 373 | 348 | 17.603 | 19.927 | 3033.051 | 385.307 | 347.777 | 3418.358 |
| write-program-hello | no | femtoclaw | 2 | c-reference | yes | 3 | 627 | 515 | 0.403 | 0.103 | 15.507 | 10.059 | 9.553 | 25.566 |
| write-program-hello | no | femtoclaw | 2 | cx-old-loop | yes | 3 | 627 | 515 | 27.870 | 22.200 | 2.316 | 70.582 | 20.512 | 72.898 |
| write-program-hello | no | femtoclaw | 2 | cx-wasm | yes | 3 | 627 | 515 | 153.000 | 114.000 | 9.000 | 416.000 | 149.000 | 425.000 |
| write-program-hello | no | femtoclaw | 2 | cx-old-loop (record) | yes | 3 | 627 | 515 | 29.973 | 20.873 | 5723.553 | 584.025 | 533.179 | 6307.578 |
| write-program-hello | no | femtoclaw | 3 | c-reference | yes | 3 | 627 | 552 | 0.384 | 0.143 | 14.995 | 10.730 | 10.203 | 25.725 |
| write-program-hello | no | femtoclaw | 3 | cx-old-loop | yes | 3 | 627 | 552 | 25.034 | 20.615 | 2.275 | 64.403 | 18.754 | 66.678 |
| write-program-hello | no | femtoclaw | 3 | cx-wasm | yes | 3 | 627 | 552 | 155.000 | 136.000 | 9.000 | 452.000 | 161.000 | 461.000 |
| write-program-hello | no | femtoclaw | 3 | cx-old-loop (record) | yes | 3 | 627 | 552 | 25.393 | 20.641 | 4699.331 | 562.187 | 516.153 | 5261.518 |
| write-program-hello | no | mimiclaw | 1 | c-reference | yes | 2 | 373 | 285 | 0.238 | 0.069 | 9.988 | 5.183 | 4.876 | 15.171 |
| write-program-hello | no | mimiclaw | 1 | cx-old-loop | yes | 2 | 373 | 285 | 13.930 | 12.293 | 0.845 | 41.935 | 15.712 | 42.780 |
| write-program-hello | no | mimiclaw | 1 | cx-wasm | yes | 2 | 373 | 285 | 87.000 | 78.000 | 6.000 | 296.000 | 131.000 | 302.000 |
| write-program-hello | no | mimiclaw | 1 | cx-old-loop (record) | yes | 2 | 373 | 285 | 14.781 | 15.954 | 2369.171 | 336.732 | 305.997 | 2705.903 |
| write-program-hello | no | mimiclaw | 2 | c-reference | yes | 2 | 373 | 310 | 0.180 | 0.055 | 9.799 | 4.619 | 4.384 | 14.418 |
| write-program-hello | no | mimiclaw | 2 | cx-old-loop | yes | 2 | 373 | 310 | 15.610 | 11.581 | 1.930 | 43.049 | 15.858 | 44.979 |
| write-program-hello | no | mimiclaw | 2 | cx-wasm | yes | 2 | 373 | 310 | 91.000 | 107.000 | 6.000 | 361.000 | 163.000 | 367.000 |
| write-program-hello | no | mimiclaw | 2 | cx-old-loop (record) | yes | 2 | 373 | 310 | 14.514 | 11.953 | 2355.700 | 317.920 | 291.453 | 2673.620 |
| write-program-hello | no | mimiclaw | 3 | c-reference | yes | 2 | 373 | 386 | 0.185 | 0.059 | 9.920 | 6.585 | 6.341 | 16.505 |
| write-program-hello | no | mimiclaw | 3 | cx-old-loop | yes | 2 | 373 | 386 | 14.200 | 12.353 | 1.637 | 42.117 | 15.564 | 43.754 |
| write-program-hello | no | mimiclaw | 3 | cx-wasm | yes | 2 | 373 | 386 | 98.000 | 81.000 | 9.000 | 322.000 | 143.000 | 331.000 |
| write-program-hello | no | mimiclaw | 3 | cx-old-loop (record) | yes | 2 | 373 | 386 | 16.502 | 13.553 | 2815.250 | 334.284 | 304.229 | 3149.534 |
| write-program-primes-below-30 | no | femtoclaw | 1 | c-reference | no | 5 | 1669 | 1591 | 0.501 | 0.145 | 24.441 | 14.106 | 13.460 | 38.547 |
| write-program-primes-below-30 | no | femtoclaw | 1 | cx-old-loop | no | 5 | 1669 | 1591 | 42.111 | 48.357 | 3.205 | 126.936 | 36.468 | 130.141 |
| write-program-primes-below-30 | no | femtoclaw | 1 | cx-wasm | no | 5 | 1669 | 1591 | 246.000 | 246.000 | 14.000 | 749.000 | 257.000 | 763.000 |
| write-program-primes-below-30 | no | femtoclaw | 1 | cx-old-loop (record) | no | 5 | 1669 | 1591 | 45.319 | 47.440 | 9454.014 | 1064.793 | 972.034 | 10518.807 |
| write-program-primes-below-30 | no | femtoclaw | 2 | c-reference | no | 3 | 881 | 796 | 0.309 | 0.099 | 14.605 | 14.764 | 14.356 | 29.369 |
| write-program-primes-below-30 | no | femtoclaw | 2 | cx-old-loop | no | 3 | 881 | 796 | 26.835 | 25.496 | 1.983 | 81.687 | 29.356 | 83.670 |
| write-program-primes-below-30 | no | femtoclaw | 2 | cx-wasm | no | 3 | 881 | 796 | 150.000 | 154.000 | 8.000 | 494.000 | 190.000 | 502.000 |
| write-program-primes-below-30 | no | femtoclaw | 2 | cx-old-loop (record) | no | 3 | 881 | 796 | 25.104 | 31.341 | 5674.052 | 664.284 | 607.839 | 6338.336 |
| write-program-primes-below-30 | no | femtoclaw | 3 | c-reference | no | 3 | 656 | 821 | 0.324 | 0.101 | 15.233 | 9.270 | 8.845 | 24.503 |
| write-program-primes-below-30 | no | femtoclaw | 3 | cx-old-loop | no | 3 | 656 | 821 | 24.596 | 25.836 | 1.958 | 78.204 | 27.772 | 80.162 |
| write-program-primes-below-30 | no | femtoclaw | 3 | cx-wasm | no | 3 | 656 | 821 | 145.000 | 148.000 | 8.000 | 506.000 | 213.000 | 514.000 |
| write-program-primes-below-30 | no | femtoclaw | 3 | cx-old-loop (record) | no | 3 | 656 | 821 | 36.145 | 30.827 | 5970.846 | 991.656 | 924.684 | 6962.502 |
| write-program-primes-below-30 | no | mimiclaw | 1 | c-reference | no | 4 | 1103 | 984 | 0.394 | 0.112 | 19.865 | 13.616 | 13.110 | 33.481 |
| write-program-primes-below-30 | no | mimiclaw | 1 | cx-old-loop | no | 4 | 1103 | 984 | 29.888 | 34.579 | 2.427 | 97.447 | 32.980 | 99.874 |
| write-program-primes-below-30 | no | mimiclaw | 1 | cx-wasm | no | 4 | 1103 | 984 | 183.000 | 194.000 | 10.000 | 637.000 | 260.000 | 647.000 |
| write-program-primes-below-30 | no | mimiclaw | 1 | cx-old-loop (record) | no | 4 | 1103 | 984 | 35.972 | 47.364 | 8478.773 | 1978.931 | 1895.595 | 10457.704 |
| write-program-primes-below-30 | no | mimiclaw | 2 | c-reference | no | 2 | 500 | 631 | 0.199 | 0.074 | 9.673 | 8.780 | 8.507 | 18.453 |
| write-program-primes-below-30 | no | mimiclaw | 2 | cx-old-loop | no | 2 | 500 | 631 | 14.369 | 18.225 | 0.602 | 57.052 | 24.458 | 57.654 |
| write-program-primes-below-30 | no | mimiclaw | 2 | cx-wasm | no | 2 | 500 | 631 | 84.000 | 102.000 | 4.000 | 363.000 | 177.000 | 367.000 |
| write-program-primes-below-30 | no | mimiclaw | 2 | cx-old-loop (record) | no | 2 | 500 | 631 | 27.366 | 48.098 | 5267.296 | 1011.077 | 935.613 | 6278.373 |
| write-program-primes-below-30 | no | mimiclaw | 3 | c-reference | no | 3 | 656 | 900 | 0.341 | 0.087 | 14.664 | 9.372 | 8.944 | 24.036 |
| write-program-primes-below-30 | no | mimiclaw | 3 | cx-old-loop | no | 3 | 656 | 900 | 20.983 | 26.100 | 1.758 | 73.945 | 26.862 | 75.703 |
| write-program-primes-below-30 | no | mimiclaw | 3 | cx-wasm | no | 3 | 656 | 900 | 143.000 | 168.000 | 6.000 | 520.000 | 209.000 | 526.000 |
| write-program-primes-below-30 | no | mimiclaw | 3 | cx-old-loop (record) | no | 3 | 656 | 900 | 52.967 | 192.655 | 10708.352 | 2942.577 | 2696.955 | 13650.929 |
| write-program-sort-ints | no | femtoclaw | 1 | c-reference | no | 3 | 1198 | 1603 | 0.308 | 0.092 | 14.089 | 8.264 | 7.864 | 22.353 |
| write-program-sort-ints | no | femtoclaw | 1 | cx-old-loop | no | 3 | 1198 | 1603 | 27.141 | 31.604 | 4.315 | 99.920 | 41.175 | 104.235 |
| write-program-sort-ints | no | femtoclaw | 1 | cx-wasm | no | 3 | 1198 | 1603 | 150.000 | 162.000 | 13.000 | 603.000 | 291.000 | 616.000 |
| write-program-sort-ints | no | femtoclaw | 1 | cx-old-loop (record) | no | 3 | 1198 | 1603 | 98.826 | 86.052 | 9945.619 | 1550.567 | 1365.689 | 11496.186 |
| write-program-sort-ints | no | femtoclaw | 2 | c-reference | no | 2 | 1463 | 1861 | 0.235 | 0.074 | 10.087 | 5.314 | 5.005 | 15.401 |
| write-program-sort-ints | no | femtoclaw | 2 | cx-old-loop | no | 2 | 1463 | 1861 | 17.085 | 28.071 | 4.267 | 89.500 | 44.344 | 93.767 |
| write-program-sort-ints | no | femtoclaw | 2 | cx-wasm | no | 2 | 1463 | 1861 | 100.000 | 166.000 | 16.000 | 589.000 | 323.000 | 605.000 |
| write-program-sort-ints | no | femtoclaw | 2 | cx-old-loop (record) | no | 2 | 1463 | 1861 | 26.218 | 36.775 | 9312.441 | 679.544 | 616.551 | 9991.985 |
| write-program-sort-ints | no | femtoclaw | 3 | c-reference | no | 2 | 1475 | 1435 | 0.302 | 0.097 | 11.048 | 4.951 | 4.552 | 15.999 |
| write-program-sort-ints | no | femtoclaw | 3 | cx-old-loop | no | 2 | 1475 | 1435 | 23.710 | 30.763 | 6.262 | 128.321 | 73.848 | 134.583 |
| write-program-sort-ints | no | femtoclaw | 3 | cx-wasm | no | 2 | 1475 | 1435 | 105.000 | 128.000 | 18.000 | 551.000 | 318.000 | 569.000 |
| write-program-sort-ints | no | femtoclaw | 3 | cx-old-loop (record) | no | 2 | 1475 | 1435 | 22.099 | 38.592 | 6977.064 | 623.519 | 562.828 | 7600.583 |
| write-program-sort-ints | no | mimiclaw | 1 | c-reference | no | 2 | 1496 | 1362 | 0.245 | 0.101 | 13.792 | 4.825 | 4.479 | 18.617 |
| write-program-sort-ints | no | mimiclaw | 1 | cx-old-loop | no | 2 | 1496 | 1362 | 14.860 | 28.239 | 1.489 | 117.492 | 74.393 | 118.981 |
| write-program-sort-ints | no | mimiclaw | 1 | cx-wasm | no | 2 | 1496 | 1362 | 114.000 | 161.000 | 10.000 | 708.000 | 433.000 | 718.000 |
| write-program-sort-ints | no | mimiclaw | 1 | cx-old-loop (record) | no | 2 | 1496 | 1362 | 15.275 | 32.364 | 7500.867 | 575.076 | 527.437 | 8075.943 |
| write-program-sort-ints | no | mimiclaw | 2 | c-reference | no | 2 | 1447 | 1535 | 0.278 | 0.083 | 10.373 | 5.288 | 4.927 | 15.661 |
| write-program-sort-ints | no | mimiclaw | 2 | cx-old-loop | no | 2 | 1447 | 1535 | 16.327 | 24.863 | 3.303 | 91.430 | 50.240 | 94.733 |
| write-program-sort-ints | no | mimiclaw | 2 | cx-wasm | no | 2 | 1447 | 1535 | 85.000 | 132.000 | 15.000 | 534.000 | 317.000 | 549.000 |
| write-program-sort-ints | no | mimiclaw | 2 | cx-old-loop (record) | no | 2 | 1447 | 1535 | 17.035 | 37.323 | 8793.955 | 597.830 | 543.472 | 9391.785 |
| write-program-sort-ints | no | mimiclaw | 3 | c-reference | no | 3 | 1229 | 1024 | 0.281 | 0.085 | 14.869 | 9.114 | 8.748 | 23.983 |
| write-program-sort-ints | no | mimiclaw | 3 | cx-old-loop | no | 3 | 1229 | 1024 | 30.328 | 29.237 | 4.371 | 99.844 | 40.279 | 104.215 |
| write-program-sort-ints | no | mimiclaw | 3 | cx-wasm | no | 3 | 1229 | 1024 | 131.000 | 141.000 | 11.000 | 541.000 | 269.000 | 552.000 |
| write-program-sort-ints | no | mimiclaw | 3 | cx-old-loop (record) | no | 3 | 1229 | 1024 | 24.338 | 32.600 | 9456.687 | 620.186 | 563.248 | 10076.873 |
| write-program-square-function | no | femtoclaw | 1 | c-reference | yes | 3 | 1270 | 910 | 0.441 | 0.103 | 17.026 | 5.722 | 5.178 | 22.748 |
| write-program-square-function | no | femtoclaw | 1 | cx-old-loop | yes | 3 | 1270 | 910 | 25.096 | 28.686 | 2.036 | 86.539 | 32.757 | 88.575 |
| write-program-square-function | no | femtoclaw | 1 | cx-wasm | yes | 3 | 1270 | 910 | 145.000 | 152.000 | 11.000 | 522.000 | 225.000 | 533.000 |
| write-program-square-function | no | femtoclaw | 1 | cx-old-loop (record) | yes | 3 | 1270 | 910 | 33.501 | 27.613 | 5307.273 | 728.663 | 667.549 | 6035.936 |
| write-program-square-function | no | femtoclaw | 2 | c-reference | yes | 3 | 1308 | 893 | 0.315 | 0.096 | 15.793 | 5.342 | 4.931 | 21.135 |
| write-program-square-function | no | femtoclaw | 2 | cx-old-loop | yes | 3 | 1308 | 893 | 27.999 | 28.235 | 1.912 | 90.391 | 34.157 | 92.303 |
| write-program-square-function | no | femtoclaw | 2 | cx-wasm | yes | 3 | 1308 | 893 | 156.000 | 153.000 | 10.000 | 530.000 | 221.000 | 540.000 |
| write-program-square-function | no | femtoclaw | 2 | cx-old-loop (record) | yes | 3 | 1308 | 893 | 35.640 | 33.602 | 5368.832 | 669.417 | 600.175 | 6038.249 |
| write-program-square-function | no | femtoclaw | 3 | c-reference | yes | 3 | 1364 | 889 | 0.363 | 0.144 | 14.827 | 5.766 | 5.259 | 20.593 |
| write-program-square-function | no | femtoclaw | 3 | cx-old-loop | yes | 3 | 1364 | 889 | 25.487 | 26.766 | 2.413 | 82.201 | 29.948 | 84.614 |
| write-program-square-function | no | femtoclaw | 3 | cx-wasm | yes | 3 | 1364 | 889 | 147.000 | 150.000 | 9.000 | 530.000 | 233.000 | 539.000 |
| write-program-square-function | no | femtoclaw | 3 | cx-old-loop (record) | yes | 3 | 1364 | 889 | 37.107 | 47.257 | 5234.905 | 819.345 | 734.981 | 6054.250 |
| write-program-square-function | no | mimiclaw | 1 | c-reference | yes | 3 | 1364 | 855 | 0.287 | 0.095 | 15.438 | 4.590 | 4.208 | 20.028 |
| write-program-square-function | no | mimiclaw | 1 | cx-old-loop | yes | 3 | 1364 | 855 | 21.723 | 30.282 | 2.195 | 80.035 | 28.030 | 82.230 |
| write-program-square-function | no | mimiclaw | 1 | cx-wasm | yes | 3 | 1364 | 855 | 141.000 | 155.000 | 8.000 | 507.000 | 211.000 | 515.000 |
| write-program-square-function | no | mimiclaw | 1 | cx-old-loop (record) | yes | 3 | 1364 | 855 | 23.714 | 29.173 | 6534.600 | 785.710 | 732.823 | 7320.310 |
| write-program-square-function | no | mimiclaw | 2 | c-reference | yes | 3 | 1360 | 987 | 0.322 | 0.096 | 14.448 | 5.604 | 5.186 | 20.052 |
| write-program-square-function | no | mimiclaw | 2 | cx-old-loop | yes | 3 | 1360 | 987 | 21.140 | 26.588 | 2.071 | 77.052 | 29.324 | 79.123 |
| write-program-square-function | no | mimiclaw | 2 | cx-wasm | yes | 3 | 1360 | 987 | 134.000 | 161.000 | 9.000 | 539.000 | 244.000 | 548.000 |
| write-program-square-function | no | mimiclaw | 2 | cx-old-loop (record) | yes | 3 | 1360 | 987 | 23.975 | 30.832 | 8214.903 | 760.929 | 706.122 | 8975.832 |
| write-program-square-function | no | mimiclaw | 3 | c-reference | yes | 3 | 1332 | 834 | 0.293 | 0.089 | 13.464 | 5.926 | 5.544 | 19.390 |
| write-program-square-function | no | mimiclaw | 3 | cx-old-loop | yes | 3 | 1332 | 834 | 22.560 | 28.369 | 2.463 | 80.869 | 29.940 | 83.332 |
| write-program-square-function | no | mimiclaw | 3 | cx-wasm | yes | 3 | 1332 | 834 | 131.000 | 153.000 | 9.000 | 505.000 | 221.000 | 514.000 |
| write-program-square-function | no | mimiclaw | 3 | cx-old-loop (record) | yes | 3 | 1332 | 834 | 33.803 | 29.210 | 7360.293 | 670.815 | 607.802 | 8031.108 |
