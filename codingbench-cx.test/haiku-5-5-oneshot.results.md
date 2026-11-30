# Coding benchmark run

Model: anthropic at https://api.anthropic.com/v1/messages, model claude-haiku-5-5
Recorded: 2026-11-30 02:57 UTC
Runs per task: 3, a task counts as solved when 2 of them solve it
Cost: $0.2582 from the usage of the replies

| Task | Tier | Category | Network tag | Agent | Run | Solved | Model turns | Tool calls | Bytes sent | Bytes received | Tokens in | Tokens out | Encode ms | Decode ms | Network ms | Other ms | Wall time | Note |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| fix-bug-compile-error-in-three-files | medium | fix-bug | no | femtoclaw | 1 | yes | 4 | 5 | 37940 | 6035 | 1765 | 859 | 50.517 | 42.467 | 5890.578 | 759.634 | 7.0 s |  |
| fix-bug-compile-error-in-three-files | medium | fix-bug | no | femtoclaw | 2 | yes | 4 | 5 | 37881 | 6271 | 1736 | 925 | 45.003 | 33.336 | 5594.937 | 770.479 | 6.6 s |  |
| fix-bug-compile-error-in-three-files | medium | fix-bug | no | femtoclaw | 3 | yes | 4 | 5 | 37897 | 5877 | 1749 | 773 | 42.441 | 26.917 | 5217.754 | 729.353 | 6.2 s |  |
| fix-bug-compile-error-in-three-files | medium | fix-bug | no | mimiclaw | 1 | yes | 4 | 5 | 32236 | 6210 | 1755 | 908 | 36.201 | 36.984 | 6008.457 | 673.174 | 6.9 s |  |
| fix-bug-compile-error-in-three-files | medium | fix-bug | no | mimiclaw | 2 | yes | 4 | 5 | 32234 | 6063 | 1753 | 828 | 37.865 | 34.755 | 5887.023 | 650.860 | 6.8 s |  |
| fix-bug-compile-error-in-three-files | medium | fix-bug | no | mimiclaw | 3 | yes | 4 | 5 | 32225 | 5940 | 1750 | 828 | 33.230 | 29.145 | 5408.742 | 721.545 | 6.3 s |  |
| fix-bug-compile-error-in-three-files | medium | fix-bug | no | pi | 1 | yes | 5 | 7 | 35847 | 5720 | 12 | 928 | 0.000 | 0.000 | 5584.576 | 4141.936 | 9.4 s |  |
| fix-bug-compile-error-in-three-files | medium | fix-bug | no | pi | 2 | yes | 5 | 7 | 36359 | 5775 | 12 | 926 | 0.000 | 0.000 | 5142.686 | 1197.291 | 6.3 s |  |
| fix-bug-compile-error-in-three-files | medium | fix-bug | no | pi | 3 | yes | 4 | 6 | 26978 | 5384 | 10 | 891 | 0.000 | 0.000 | 4704.597 | 788.655 | 5.4 s |  |
| fix-bug-greeting-typo | easy | fix-bug | no | femtoclaw | 1 | yes | 3 | 2 | 26944 | 2092 | 683 | 239 | 35.782 | 15.853 | 4109.938 | 516.861 | 4.8 s |  |
| fix-bug-greeting-typo | easy | fix-bug | no | femtoclaw | 2 | yes | 3 | 2 | 26944 | 2074 | 683 | 236 | 36.932 | 12.730 | 4838.356 | 506.624 | 5.5 s |  |
| fix-bug-greeting-typo | easy | fix-bug | no | femtoclaw | 3 | yes | 3 | 2 | 26944 | 2094 | 683 | 244 | 27.837 | 12.873 | 4064.663 | 505.214 | 4.8 s |  |
| fix-bug-greeting-typo | easy | fix-bug | no | mimiclaw | 1 | yes | 3 | 2 | 22693 | 2139 | 683 | 257 | 25.688 | 12.821 | 3490.613 | 433.345 | 4.1 s |  |
| fix-bug-greeting-typo | easy | fix-bug | no | mimiclaw | 2 | yes | 3 | 2 | 22693 | 2111 | 683 | 249 | 23.569 | 13.149 | 3639.466 | 429.216 | 4.2 s |  |
| fix-bug-greeting-typo | easy | fix-bug | no | mimiclaw | 3 | yes | 3 | 2 | 22693 | 2108 | 683 | 247 | 23.656 | 12.644 | 3481.240 | 458.419 | 4.1 s |  |
| fix-bug-greeting-typo | easy | fix-bug | no | pi | 1 | yes | 4 | 3 | 23750 | 2736 | 10 | 331 | 0.000 | 0.000 | 9081.034 | 847.958 | 9.9 s |  |
| fix-bug-greeting-typo | easy | fix-bug | no | pi | 2 | yes | 3 | 2 | 17045 | 2065 | 8 | 230 | 0.000 | 0.000 | 4801.354 | 839.970 | 5.6 s |  |
| fix-bug-greeting-typo | easy | fix-bug | no | pi | 3 | yes | 3 | 2 | 17045 | 2028 | 8 | 219 | 0.000 | 0.000 | 2990.465 | 830.014 | 3.8 s |  |
| fix-bug-max-of-negatives | medium | fix-bug | no | femtoclaw | 1 | yes | 3 | 2 | 27880 | 5960 | 1076 | 868 | 26.694 | 29.973 | 5643.085 | 610.984 | 6.5 s |  |
| fix-bug-max-of-negatives | medium | fix-bug | no | femtoclaw | 2 | yes | 3 | 2 | 27920 | 5110 | 1069 | 596 | 27.222 | 22.553 | 4684.176 | 577.871 | 5.5 s |  |
| fix-bug-max-of-negatives | medium | fix-bug | no | femtoclaw | 3 | yes | 3 | 2 | 28119 | 5945 | 1141 | 805 | 26.861 | 25.847 | 5599.104 | 610.162 | 6.4 s |  |
| fix-bug-max-of-negatives | medium | fix-bug | no | mimiclaw | 1 | yes | 3 | 2 | 23486 | 5962 | 1020 | 788 | 26.887 | 27.107 | 5227.541 | 794.182 | 6.3 s |  |
| fix-bug-max-of-negatives | medium | fix-bug | no | mimiclaw | 2 | yes | 3 | 2 | 23643 | 4844 | 1062 | 534 | 24.927 | 22.414 | 3974.996 | 554.950 | 4.8 s |  |
| fix-bug-max-of-negatives | medium | fix-bug | no | mimiclaw | 3 | yes | 3 | 2 | 23673 | 5522 | 1070 | 731 | 45.207 | 52.804 | 5107.235 | 1116.476 | 6.5 s |  |
| fix-bug-max-of-negatives | medium | fix-bug | no | pi | 1 | yes | 4 | 3 | 27925 | 4380 | 10 | 580 | 0.000 | 0.000 | 4581.363 | 1261.332 | 5.8 s |  |
| fix-bug-max-of-negatives | medium | fix-bug | no | pi | 2 | yes | 3 | 2 | 19069 | 3505 | 8 | 401 | 0.000 | 0.000 | 4254.545 | 3248.616 | 7.4 s |  |
| fix-bug-max-of-negatives | medium | fix-bug | no | pi | 3 | yes | 4 | 3 | 27605 | 4540 | 10 | 661 | 0.000 | 0.000 | 5674.920 | 2436.256 | 8.1 s |  |
| fix-bug-remove-debug-print | easy | fix-bug | no | femtoclaw | 1 | yes | 3 | 2 | 27132 | 2056 | 753 | 227 | 43.435 | 28.485 | 2879.987 | 695.276 | 3.8 s |  |
| fix-bug-remove-debug-print | easy | fix-bug | no | femtoclaw | 2 | yes | 3 | 2 | 27132 | 2037 | 753 | 218 | 40.130 | 26.912 | 2716.832 | 712.384 | 3.7 s |  |
| fix-bug-remove-debug-print | easy | fix-bug | no | femtoclaw | 3 | yes | 3 | 2 | 27132 | 2056 | 753 | 227 | 32.562 | 18.913 | 2652.291 | 514.935 | 3.4 s |  |
| fix-bug-remove-debug-print | easy | fix-bug | no | mimiclaw | 1 | yes | 3 | 2 | 22881 | 2037 | 753 | 218 | 27.326 | 17.624 | 3827.380 | 462.813 | 4.5 s |  |
| fix-bug-remove-debug-print | easy | fix-bug | no | mimiclaw | 2 | yes | 3 | 2 | 22881 | 2060 | 753 | 229 | 25.098 | 15.916 | 3378.798 | 453.878 | 4.1 s |  |
| fix-bug-remove-debug-print | easy | fix-bug | no | mimiclaw | 3 | yes | 3 | 2 | 22881 | 3070 | 753 | 271 | 27.822 | 22.880 | 4002.943 | 470.335 | 4.7 s |  |
| fix-bug-remove-debug-print | easy | fix-bug | no | pi | 1 | yes | 4 | 3 | 24286 | 2942 | 10 | 394 | 0.000 | 0.000 | 3884.163 | 1128.512 | 5.0 s |  |
| fix-bug-remove-debug-print | easy | fix-bug | no | pi | 2 | yes | 4 | 3 | 24286 | 2862 | 10 | 375 | 0.000 | 0.000 | 4065.921 | 1127.555 | 5.1 s |  |
| fix-bug-remove-debug-print | easy | fix-bug | no | pi | 3 | yes | 4 | 3 | 24286 | 2841 | 10 | 364 | 0.000 | 0.000 | 4518.807 | 862.640 | 5.3 s |  |
| fix-bug-sum-off-by-one | easy | fix-bug | no | femtoclaw | 1 | yes | 3 | 2 | 27261 | 3293 | 836 | 379 | 30.189 | 32.129 | 3460.565 | 967.772 | 4.7 s |  |
| fix-bug-sum-off-by-one | easy | fix-bug | no | femtoclaw | 2 | yes | 3 | 2 | 27257 | 3267 | 838 | 365 | 53.528 | 34.045 | 3521.361 | 823.553 | 4.7 s |  |
| fix-bug-sum-off-by-one | easy | fix-bug | no | femtoclaw | 3 | yes | 3 | 2 | 27261 | 3261 | 836 | 371 | 35.507 | 18.597 | 3412.740 | 652.320 | 4.4 s |  |
| fix-bug-sum-off-by-one | easy | fix-bug | no | mimiclaw | 1 | yes | 3 | 2 | 23012 | 3272 | 838 | 374 | 32.730 | 23.351 | 4127.464 | 481.635 | 4.8 s |  |
| fix-bug-sum-off-by-one | easy | fix-bug | no | mimiclaw | 2 | yes | 3 | 2 | 23012 | 3293 | 838 | 384 | 29.105 | 19.047 | 3991.113 | 510.179 | 4.7 s |  |
| fix-bug-sum-off-by-one | easy | fix-bug | no | mimiclaw | 3 | yes | 3 | 2 | 23012 | 3262 | 838 | 376 | 33.294 | 28.844 | 3946.906 | 499.626 | 4.7 s |  |
| fix-bug-sum-off-by-one | easy | fix-bug | no | pi | 1 | yes | 3 | 2 | 17381 | 2273 | 8 | 320 | 0.000 | 0.000 | 3510.933 | 875.954 | 4.3 s |  |
| fix-bug-sum-off-by-one | easy | fix-bug | no | pi | 2 | yes | 3 | 2 | 17386 | 2271 | 8 | 318 | 0.000 | 0.000 | 3063.267 | 892.755 | 3.9 s |  |
| fix-bug-sum-off-by-one | easy | fix-bug | no | pi | 3 | yes | 3 | 2 | 17396 | 2257 | 8 | 307 | 0.000 | 0.000 | 2854.854 | 880.972 | 3.7 s |  |
| fix-bug-three-bugs-two-files | hard | fix-bug | no | femtoclaw | 1 | yes | 3 | 4 | 30770 | 9278 | 2313 | 1821 | 37.966 | 51.540 | 8595.018 | 1605.112 | 10.5 s |  |
| fix-bug-three-bugs-two-files | hard | fix-bug | no | femtoclaw | 2 | yes | 3 | 4 | 30635 | 9393 | 2251 | 1853 | 67.188 | 122.191 | 9929.153 | 1820.943 | 12.4 s |  |
| fix-bug-three-bugs-two-files | hard | fix-bug | no | femtoclaw | 3 | yes | 3 | 4 | 30442 | 9605 | 2200 | 1812 | 83.773 | 118.076 | 10037.401 | 1898.085 | 12.5 s |  |
| fix-bug-three-bugs-two-files | hard | fix-bug | no | mimiclaw | 1 | yes | 3 | 4 | 25983 | 10207 | 2126 | 2021 | 93.850 | 161.182 | 11620.120 | 1555.561 | 13.9 s |  |
| fix-bug-three-bugs-two-files | hard | fix-bug | no | mimiclaw | 2 | yes | 3 | 4 | 26339 | 10543 | 2241 | 2180 | 41.023 | 50.280 | 11204.573 | 773.123 | 12.4 s |  |
| fix-bug-three-bugs-two-files | hard | fix-bug | no | mimiclaw | 3 | yes | 3 | 4 | 26025 | 9262 | 2136 | 1777 | 40.551 | 47.206 | 9543.799 | 740.495 | 10.6 s |  |
| fix-bug-three-bugs-two-files | hard | fix-bug | no | pi | 1 | yes | 3 | 5 | 26758 | 8791 | 8 | 1909 | 0.000 | 0.000 | 10257.828 | 1061.993 | 11.3 s |  |
| fix-bug-three-bugs-two-files | hard | fix-bug | no | pi | 2 | yes | 3 | 5 | 26511 | 8540 | 8 | 1804 | 0.000 | 0.000 | 9294.293 | 871.410 | 10.1 s |  |
| fix-bug-three-bugs-two-files | hard | fix-bug | no | pi | 3 | yes | 4 | 5 | 39359 | 11364 | 10 | 2292 | 0.000 | 0.000 | 11674.704 | 905.053 | 12.5 s |  |
| follow-instructions-aligned-table | medium | follow-instructions | no | femtoclaw | 1 | no | 5 | 4 | 47445 | 11364 | 1781 | 1369 | 45.302 | 46.495 | 8983.451 | 1082.152 | 10.3 s | not solved: cx table.cx failed: error: table.cx:1:1 no package clause |
| follow-instructions-aligned-table | medium | follow-instructions | no | femtoclaw | 2 | no | 4 | 3 | 37686 | 9952 | 1398 | 1321 | 56.719 | 66.261 | 8633.255 | 899.813 | 9.8 s | not solved: cx table.cx failed: error: table.cx:1:1 no package clause |
| follow-instructions-aligned-table | medium | follow-instructions | no | femtoclaw | 3 | no | 3 | 3 | 28201 | 7368 | 1098 | 925 | 27.857 | 31.120 | 5877.373 | 681.378 | 6.8 s | not solved: table.cx is missing |
| follow-instructions-aligned-table | medium | follow-instructions | no | mimiclaw | 1 | no | 4 | 3 | 31825 | 9831 | 1346 | 1343 | 30.849 | 44.687 | 7824.800 | 816.199 | 8.9 s | not solved: cx table.cx failed: error: table.cx:1:1 no package clause |
| follow-instructions-aligned-table | medium | follow-instructions | no | mimiclaw | 2 | no | 5 | 4 | 40430 | 11882 | 1817 | 1532 | 83.933 | 73.400 | 9688.686 | 1044.927 | 11.1 s | not solved: cx table.cx failed: error: table.cx:1:1 no package clause |
| follow-instructions-aligned-table | medium | follow-instructions | no | mimiclaw | 3 | no | 3 | 2 | 23520 | 7584 | 869 | 969 | 24.830 | 31.737 | 6319.517 | 607.224 | 7.1 s | not solved: table.cx is missing |
| follow-instructions-aligned-table | medium | follow-instructions | no | pi | 1 | no | 8 | 16 | 266975 | 15178 | 18 | 2041 | 0.000 | 0.000 | 11376.247 | 925.879 | 12.3 s | not solved: table.cx is missing |
| follow-instructions-aligned-table | medium | follow-instructions | no | pi | 2 | no | 6 | 7 | 108046 | 11647 | 14 | 1229 | 0.000 | 0.000 | 7655.601 | 860.859 | 8.5 s | not solved: table.cx is missing |
| follow-instructions-aligned-table | medium | follow-instructions | no | pi | 3 | no | 6 | 10 | 131594 | 11132 | 14 | 1379 | 0.000 | 0.000 | 7779.822 | 887.453 | 8.6 s | not solved: table.cx is missing |
| follow-instructions-change-version-only | easy | follow-instructions | no | femtoclaw | 1 | yes | 3 | 2 | 27427 | 2127 | 837 | 248 | 28.676 | 13.905 | 2764.971 | 524.078 | 3.5 s |  |
| follow-instructions-change-version-only | easy | follow-instructions | no | femtoclaw | 2 | yes | 3 | 2 | 27427 | 3074 | 837 | 269 | 26.988 | 16.067 | 3089.812 | 525.033 | 3.8 s |  |
| follow-instructions-change-version-only | easy | follow-instructions | no | femtoclaw | 3 | yes | 3 | 2 | 27427 | 3159 | 837 | 295 | 26.513 | 16.271 | 2935.103 | 526.220 | 3.6 s |  |
| follow-instructions-change-version-only | easy | follow-instructions | no | mimiclaw | 1 | yes | 3 | 2 | 23176 | 3182 | 837 | 302 | 22.945 | 15.587 | 3308.408 | 475.800 | 4.0 s |  |
| follow-instructions-change-version-only | easy | follow-instructions | no | mimiclaw | 2 | yes | 3 | 2 | 23176 | 3213 | 837 | 309 | 25.269 | 17.783 | 3173.490 | 453.322 | 3.8 s |  |
| follow-instructions-change-version-only | easy | follow-instructions | no | mimiclaw | 3 | yes | 3 | 2 | 23176 | 3258 | 837 | 318 | 24.484 | 18.008 | 3865.811 | 512.976 | 4.6 s |  |
| follow-instructions-change-version-only | easy | follow-instructions | no | pi | 1 | yes | 3 | 2 | 17528 | 2063 | 8 | 224 | 0.000 | 0.000 | 3226.085 | 838.218 | 4.0 s |  |
| follow-instructions-change-version-only | easy | follow-instructions | no | pi | 2 | yes | 3 | 2 | 17528 | 2073 | 8 | 228 | 0.000 | 0.000 | 2933.594 | 847.002 | 3.7 s |  |
| follow-instructions-change-version-only | easy | follow-instructions | no | pi | 3 | yes | 3 | 2 | 17528 | 2073 | 8 | 228 | 0.000 | 0.000 | 2704.972 | 850.346 | 3.5 s |  |
| follow-instructions-clamp-signature | medium | follow-instructions | no | femtoclaw | 1 | yes | 3 | 3 | 28487 | 7248 | 1392 | 1071 | 27.707 | 34.474 | 6925.401 | 619.648 | 7.8 s |  |
| follow-instructions-clamp-signature | medium | follow-instructions | no | femtoclaw | 2 | yes | 5 | 5 | 49241 | 11524 | 2898 | 1483 | 58.811 | 48.769 | 10947.763 | 1109.151 | 12.4 s |  |
| follow-instructions-clamp-signature | medium | follow-instructions | no | femtoclaw | 3 | yes | 3 | 4 | 28942 | 7576 | 1638 | 1184 | 26.361 | 31.646 | 7664.208 | 891.517 | 8.8 s |  |
| follow-instructions-clamp-signature | medium | follow-instructions | no | mimiclaw | 1 | yes | 3 | 4 | 24624 | 6889 | 1584 | 996 | 41.092 | 66.104 | 6332.426 | 1217.708 | 7.8 s |  |
| follow-instructions-clamp-signature | medium | follow-instructions | no | mimiclaw | 2 | yes | 3 | 4 | 24656 | 6881 | 1592 | 1000 | 65.821 | 74.887 | 6454.965 | 1269.990 | 8.2 s |  |
| follow-instructions-clamp-signature | medium | follow-instructions | no | mimiclaw | 3 | yes | 3 | 3 | 24236 | 6548 | 1392 | 882 | 25.264 | 38.639 | 5632.044 | 610.082 | 6.5 s |  |
| follow-instructions-clamp-signature | medium | follow-instructions | no | pi | 1 | yes | 4 | 4 | 32015 | 6947 | 10 | 784 | 0.000 | 0.000 | 4488.070 | 809.597 | 5.2 s |  |
| follow-instructions-clamp-signature | medium | follow-instructions | no | pi | 2 | yes | 4 | 4 | 29440 | 6014 | 10 | 808 | 0.000 | 0.000 | 4687.483 | 1721.803 | 6.4 s |  |
| follow-instructions-clamp-signature | medium | follow-instructions | no | pi | 3 | yes | 4 | 5 | 32837 | 7500 | 10 | 993 | 0.000 | 0.000 | 5702.697 | 1030.107 | 6.7 s |  |
| follow-instructions-report-from-spec | hard | follow-instructions | no | femtoclaw | 1 | no | 5 | 5 | 49431 | 13386 | 2553 | 2318 | 74.108 | 81.765 | 15379.228 | 1053.519 | 16.8 s | not solved: cx report/main.cx report/data.cx failed: error: report/main.cx:1:1 no package clause error: report/data.cx:1:1 no package clause |
| follow-instructions-report-from-spec | hard | follow-instructions | no | femtoclaw | 2 | no | 5 | 5 | 50012 | 12605 | 2723 | 2130 | 55.897 | 54.850 | 13451.335 | 1194.389 | 14.9 s | not solved: cx report/main.cx report/data.cx failed: error: report/main.cx:1:1 no package clause error: report/data.cx:1:1 no package clause |
| follow-instructions-report-from-spec | hard | follow-instructions | no | femtoclaw | 3 | no | 6 | 6 | 61308 | 16739 | 3765 | 2621 | 55.404 | 67.884 | 16759.831 | 1457.605 | 18.5 s | not solved: cx report/main.cx report/data.cx failed: error: report/main.cx:1:1 no package clause error: report/data.cx:1:1 no package clause |
| follow-instructions-report-from-spec | hard | follow-instructions | no | mimiclaw | 1 | no | 6 | 6 | 52819 | 13667 | 3698 | 1929 | 54.559 | 71.842 | 11179.001 | 1127.755 | 12.6 s | not solved: cx report/main.cx report/data.cx failed: error: report/main.cx:1:1 no package clause error: report/data.cx:1:1 no package clause |
| follow-instructions-report-from-spec | hard | follow-instructions | no | mimiclaw | 2 | no | 5 | 5 | 42422 | 13479 | 2596 | 2161 | 40.291 | 54.214 | 11638.974 | 965.176 | 12.8 s | not solved: cx report/main.cx report/data.cx failed: error: report/main.cx:1:1 no package clause error: report/data.cx:1:1 no package clause |
| follow-instructions-report-from-spec | hard | follow-instructions | no | mimiclaw | 3 | no | 5 | 7 | 43541 | 12251 | 3157 | 1967 | 38.651 | 54.280 | 10734.028 | 962.013 | 11.9 s | not solved: cx report/main.cx report/data.cx failed: error: report/main.cx:1:1 no package clause error: report/data.cx:1:1 no package clause |
| follow-instructions-report-from-spec | hard | follow-instructions | no | pi | 1 | no | 11 | 22 | 295738 | 21443 | 24 | 2876 | 0.000 | 0.000 | 22644.803 | 1011.134 | 23.6 s | not solved: report/main.cx is missing |
| follow-instructions-report-from-spec | hard | follow-instructions | no | pi | 2 | no | 12 | 19 | 298070 | 23970 | 26 | 3237 | 0.000 | 0.000 | 23785.393 | 869.756 | 24.6 s | not solved: cx report/main.cx report/data.cx failed: error: report/main.cx:1:1 no package clause error: report/data.cx:1:1 no package clause |
| follow-instructions-report-from-spec | hard | follow-instructions | no | pi | 3 | no | 11 | 21 | 324238 | 19715 | 24 | 2255 | 0.000 | 0.000 | 21698.450 | 901.242 | 22.5 s | not solved: report/main.cx is missing |
| follow-instructions-squares-csv | easy | follow-instructions | no | femtoclaw | 1 | no | 4 | 3 | 37206 | 9144 | 1254 | 1139 | 39.237 | 37.322 | 8339.031 | 788.388 | 9.4 s | not solved: cx squares.cx failed: error: squares.cx:1:1 no package clause |
| follow-instructions-squares-csv | easy | follow-instructions | no | femtoclaw | 2 | no | 5 | 4 | 47931 | 12746 | 2063 | 1804 | 47.718 | 50.656 | 12416.292 | 1043.073 | 13.7 s | not solved: cx squares.cx failed: error: squares.cx:1:1 no package clause |
| follow-instructions-squares-csv | easy | follow-instructions | no | femtoclaw | 3 | no | 5 | 4 | 47556 | 11499 | 1911 | 1413 | 44.910 | 46.744 | 10145.686 | 980.213 | 11.4 s | not solved: cx squares.cx failed: error: squares.cx:1:1 no package clause |
| follow-instructions-squares-csv | easy | follow-instructions | no | mimiclaw | 1 | no | 3 | 3 | 24284 | 7066 | 1246 | 1163 | 24.253 | 34.951 | 6885.181 | 573.190 | 7.7 s | not solved: cx squares.cx failed: error: squares.cx:1:1 no package clause |
| follow-instructions-squares-csv | easy | follow-instructions | no | mimiclaw | 2 | no | 5 | 6 | 42033 | 10682 | 2695 | 1528 | 55.100 | 66.088 | 9245.257 | 2016.594 | 11.6 s | not solved: cx squares.cx failed: error: squares.cx:1:1 no package clause |
| follow-instructions-squares-csv | easy | follow-instructions | no | mimiclaw | 3 | no | 6 | 5 | 49524 | 11854 | 2554 | 1452 | 147.435 | 258.080 | 12142.035 | 1697.111 | 14.7 s | not solved: cx squares.cx failed: error: squares.cx:1:1 no package clause |
| follow-instructions-squares-csv | easy | follow-instructions | no | pi | 1 | no | 5 | 5 | 90908 | 11032 | 12 | 1140 | 0.000 | 0.000 | 7961.687 | 1342.892 | 9.3 s | not solved: squares.cx is missing |
| follow-instructions-squares-csv | easy | follow-instructions | no | pi | 2 | no | 7 | 10 | 135690 | 13835 | 16 | 1484 | 0.000 | 0.000 | 10764.191 | 1217.839 | 11.9 s | not solved: squares.cx is missing |
| follow-instructions-squares-csv | easy | follow-instructions | no | pi | 3 | no | 6 | 7 | 123264 | 11932 | 14 | 1239 | 0.000 | 0.000 | 9236.709 | 968.602 | 10.2 s | not solved: squares.cx is missing |
| organize-files-change-setting-in-config | easy | organize-files | no | femtoclaw | 1 | yes | 3 | 3 | 27674 | 6245 | 1059 | 689 | 33.042 | 30.745 | 5400.495 | 609.230 | 6.3 s |  |
| organize-files-change-setting-in-config | easy | organize-files | no | femtoclaw | 2 | yes | 3 | 3 | 27674 | 6314 | 1059 | 709 | 30.589 | 36.460 | 5929.998 | 697.163 | 6.8 s |  |
| organize-files-change-setting-in-config | easy | organize-files | no | femtoclaw | 3 | yes | 3 | 3 | 27674 | 6060 | 1059 | 632 | 30.291 | 28.073 | 5328.634 | 602.039 | 6.1 s |  |
| organize-files-change-setting-in-config | easy | organize-files | no | mimiclaw | 1 | yes | 3 | 4 | 23655 | 6142 | 1178 | 673 | 36.885 | 53.661 | 4711.843 | 852.712 | 5.8 s |  |
| organize-files-change-setting-in-config | easy | organize-files | no | mimiclaw | 2 | yes | 3 | 3 | 23423 | 6145 | 1059 | 676 | 61.986 | 28.444 | 5840.040 | 647.069 | 7.0 s |  |
| organize-files-change-setting-in-config | easy | organize-files | no | mimiclaw | 3 | yes | 3 | 3 | 23423 | 6099 | 1059 | 653 | 32.807 | 36.726 | 6811.128 | 535.380 | 7.6 s |  |
| organize-files-change-setting-in-config | easy | organize-files | no | pi | 1 | yes | 3 | 3 | 20932 | 4680 | 8 | 494 | 0.000 | 0.000 | 2970.244 | 916.025 | 3.8 s |  |
| organize-files-change-setting-in-config | easy | organize-files | no | pi | 2 | yes | 3 | 3 | 19158 | 3746 | 8 | 488 | 0.000 | 0.000 | 2901.096 | 920.998 | 3.8 s |  |
| organize-files-change-setting-in-config | easy | organize-files | no | pi | 3 | yes | 3 | 3 | 18998 | 3584 | 8 | 449 | 0.000 | 0.000 | 2711.170 | 893.229 | 3.6 s |  |
| organize-files-copy-template | easy | organize-files | no | femtoclaw | 1 | yes | 4 | 5 | 37970 | 4820 | 1776 | 647 | 39.752 | 25.800 | 5381.599 | 1096.128 | 6.7 s |  |
| organize-files-copy-template | easy | organize-files | no | femtoclaw | 2 | yes | 4 | 4 | 37496 | 4346 | 1590 | 515 | 72.417 | 44.751 | 5535.916 | 1756.668 | 7.8 s |  |
| organize-files-copy-template | easy | organize-files | no | femtoclaw | 3 | yes | 4 | 5 | 37944 | 4697 | 1771 | 633 | 92.821 | 55.280 | 6125.050 | 1352.333 | 8.0 s |  |
| organize-files-copy-template | easy | organize-files | no | mimiclaw | 1 | yes | 4 | 5 | 32288 | 4663 | 1774 | 613 | 89.193 | 52.616 | 5371.029 | 1377.396 | 7.3 s |  |
| organize-files-copy-template | easy | organize-files | no | mimiclaw | 2 | yes | 4 | 4 | 31828 | 4378 | 1590 | 530 | 73.215 | 56.081 | 5077.519 | 1287.472 | 6.8 s |  |
| organize-files-copy-template | easy | organize-files | no | mimiclaw | 3 | yes | 4 | 5 | 32274 | 4564 | 1771 | 597 | 68.256 | 51.261 | 5232.267 | 1264.105 | 6.9 s |  |
| organize-files-copy-template | easy | organize-files | no | pi | 1 | yes | 3 | 2 | 17212 | 2125 | 8 | 234 | 0.000 | 0.000 | 1889.963 | 1372.166 | 3.2 s |  |
| organize-files-copy-template | easy | organize-files | no | pi | 2 | yes | 3 | 2 | 17212 | 2113 | 8 | 234 | 0.000 | 0.000 | 1932.129 | 1651.685 | 3.5 s |  |
| organize-files-copy-template | easy | organize-files | no | pi | 3 | yes | 3 | 2 | 17212 | 2115 | 8 | 234 | 0.000 | 0.000 | 1939.496 | 861.588 | 2.8 s |  |
| organize-files-move-function | medium | organize-files | no | femtoclaw | 1 | yes | 4 | 4 | 38163 | 7510 | 1803 | 941 | 66.968 | 57.296 | 6829.618 | 801.400 | 7.9 s |  |
| organize-files-move-function | medium | organize-files | no | femtoclaw | 2 | yes | 3 | 3 | 27833 | 6414 | 1059 | 774 | 27.201 | 32.721 | 4766.245 | 623.865 | 5.6 s |  |
| organize-files-move-function | medium | organize-files | no | femtoclaw | 3 | yes | 3 | 3 | 27796 | 4264 | 1023 | 641 | 36.271 | 24.667 | 4071.368 | 593.682 | 4.9 s |  |
| organize-files-move-function | medium | organize-files | no | mimiclaw | 1 | yes | 3 | 4 | 23903 | 6642 | 1182 | 871 | 23.270 | 34.241 | 6503.782 | 676.776 | 7.4 s |  |
| organize-files-move-function | medium | organize-files | no | mimiclaw | 2 | yes | 3 | 4 | 23957 | 5763 | 1253 | 824 | 25.263 | 29.225 | 6100.112 | 628.700 | 7.0 s |  |
| organize-files-move-function | medium | organize-files | no | mimiclaw | 3 | yes | 4 | 4 | 32495 | 8118 | 1803 | 873 | 38.777 | 36.379 | 6949.168 | 732.934 | 7.9 s |  |
| organize-files-move-function | medium | organize-files | no | pi | 1 | yes | 4 | 4 | 27100 | 6092 | 10 | 787 | 0.000 | 0.000 | 4991.584 | 849.054 | 5.8 s |  |
| organize-files-move-function | medium | organize-files | no | pi | 2 | yes | 4 | 4 | 28141 | 5974 | 10 | 735 | 0.000 | 0.000 | 4839.462 | 802.162 | 5.6 s |  |
| organize-files-move-function | medium | organize-files | no | pi | 3 | yes | 5 | 6 | 38106 | 5746 | 12 | 886 | 0.000 | 0.000 | 5633.260 | 981.242 | 6.6 s |  |
| organize-files-rename-global | medium | organize-files | no | femtoclaw | 1 | yes | 3 | 4 | 28121 | 6641 | 1242 | 848 | 33.729 | 31.234 | 5119.661 | 685.642 | 6.0 s |  |
| organize-files-rename-global | medium | organize-files | no | femtoclaw | 2 | yes | 3 | 4 | 28121 | 6623 | 1242 | 850 | 29.428 | 35.009 | 4971.839 | 736.251 | 5.9 s |  |
| organize-files-rename-global | medium | organize-files | no | femtoclaw | 3 | yes | 3 | 4 | 28121 | 6537 | 1242 | 828 | 28.002 | 35.916 | 6976.750 | 1005.153 | 8.3 s |  |
| organize-files-rename-global | medium | organize-files | no | mimiclaw | 1 | yes | 3 | 4 | 23870 | 6966 | 1242 | 957 | 35.200 | 85.373 | 6607.455 | 1163.082 | 8.1 s |  |
| organize-files-rename-global | medium | organize-files | no | mimiclaw | 2 | yes | 3 | 4 | 23870 | 6866 | 1242 | 894 | 45.708 | 36.643 | 6065.540 | 582.770 | 7.0 s |  |
| organize-files-rename-global | medium | organize-files | no | mimiclaw | 3 | yes | 3 | 4 | 23870 | 7167 | 1242 | 991 | 31.261 | 30.215 | 6139.142 | 583.876 | 7.0 s |  |
| organize-files-rename-global | medium | organize-files | no | pi | 1 | yes | 3 | 4 | 21961 | 6575 | 8 | 844 | 0.000 | 0.000 | 4678.522 | 891.371 | 5.5 s |  |
| organize-files-rename-global | medium | organize-files | no | pi | 2 | yes | 4 | 5 | 32528 | 7046 | 10 | 858 | 0.000 | 0.000 | 6599.706 | 828.426 | 7.4 s |  |
| organize-files-rename-global | medium | organize-files | no | pi | 3 | yes | 4 | 5 | 32928 | 7338 | 10 | 946 | 0.000 | 0.000 | 6873.041 | 802.081 | 7.6 s |  |
| organize-files-split-into-library | hard | organize-files | no | femtoclaw | 1 | yes | 3 | 6 | 30823 | 8425 | 2363 | 1480 | 26.222 | 37.326 | 7023.882 | 749.047 | 8.0 s |  |
| organize-files-split-into-library | hard | organize-files | no | femtoclaw | 2 | yes | 3 | 6 | 30823 | 7745 | 2363 | 1301 | 26.771 | 33.958 | 6213.812 | 707.020 | 7.1 s |  |
| organize-files-split-into-library | hard | organize-files | no | femtoclaw | 3 | yes | 3 | 6 | 30823 | 7963 | 2363 | 1338 | 27.028 | 34.547 | 6360.815 | 715.250 | 7.3 s |  |
| organize-files-split-into-library | hard | organize-files | no | mimiclaw | 1 | yes | 4 | 7 | 37108 | 9912 | 3833 | 1511 | 34.514 | 44.418 | 8434.903 | 861.853 | 9.6 s |  |
| organize-files-split-into-library | hard | organize-files | no | mimiclaw | 2 | yes | 4 | 7 | 37108 | 9608 | 3833 | 1460 | 32.575 | 44.358 | 8677.002 | 829.973 | 9.8 s |  |
| organize-files-split-into-library | hard | organize-files | no | mimiclaw | 3 | yes | 4 | 7 | 37108 | 9493 | 3833 | 1406 | 31.433 | 44.328 | 7892.386 | 831.268 | 9.0 s |  |
| organize-files-split-into-library | hard | organize-files | no | pi | 1 | yes | 4 | 7 | 35895 | 8796 | 10 | 1378 | 0.000 | 0.000 | 8762.262 | 830.276 | 9.5 s |  |
| organize-files-split-into-library | hard | organize-files | no | pi | 2 | yes | 4 | 6 | 29803 | 7659 | 10 | 1518 | 0.000 | 0.000 | 9398.065 | 846.649 | 10.2 s |  |
| organize-files-split-into-library | hard | organize-files | no | pi | 3 | yes | 4 | 6 | 29362 | 5967 | 10 | 1185 | 0.000 | 0.000 | 8241.553 | 835.020 | 9.0 s |  |
| report-change-one-setting | medium | report | no | femtoclaw | 1 | yes | 4 | 5 | 39122 | 7192 | 1983 | 784 | 36.473 | 39.048 | 5809.542 | 795.994 | 6.8 s |  |
| report-change-one-setting | medium | report | no | femtoclaw | 2 | yes | 4 | 5 | 39285 | 6636 | 2098 | 677 | 38.074 | 32.631 | 5292.956 | 773.479 | 6.3 s |  |
| report-change-one-setting | medium | report | no | femtoclaw | 3 | yes | 4 | 5 | 39285 | 6631 | 2094 | 665 | 37.486 | 33.172 | 5270.706 | 767.195 | 6.3 s |  |
| report-change-one-setting | medium | report | no | mimiclaw | 1 | yes | 4 | 5 | 33608 | 6562 | 2092 | 665 | 30.570 | 29.617 | 5827.129 | 687.915 | 6.7 s |  |
| report-change-one-setting | medium | report | no | mimiclaw | 2 | yes | 4 | 6 | 33924 | 7098 | 2238 | 805 | 31.610 | 32.462 | 6176.534 | 725.915 | 7.1 s |  |
| report-change-one-setting | medium | report | no | mimiclaw | 3 | yes | 4 | 6 | 33918 | 6920 | 2241 | 763 | 32.404 | 31.319 | 5641.810 | 732.705 | 6.6 s |  |
| report-change-one-setting | medium | report | no | pi | 1 | yes | 4 | 5 | 32514 | 6694 | 10 | 696 | 0.000 | 0.000 | 3970.556 | 852.174 | 4.8 s |  |
| report-change-one-setting | medium | report | no | pi | 2 | yes | 4 | 5 | 32260 | 6716 | 10 | 692 | 0.000 | 0.000 | 4126.542 | 819.682 | 4.9 s |  |
| report-change-one-setting | medium | report | no | pi | 3 | yes | 4 | 5 | 29800 | 5947 | 10 | 734 | 0.000 | 0.000 | 4320.120 | 832.414 | 5.1 s |  |
| report-fix-and-changelog | hard | report | no | femtoclaw | 1 | yes | 3 | 5 | 30438 | 7237 | 2149 | 1153 | 27.541 | 31.954 | 7665.732 | 738.070 | 8.6 s |  |
| report-fix-and-changelog | hard | report | no | femtoclaw | 2 | yes | 4 | 8 | 41849 | 9923 | 3321 | 1498 | 36.099 | 41.778 | 9814.756 | 901.916 | 11.0 s |  |
| report-fix-and-changelog | hard | report | no | femtoclaw | 3 | yes | 3 | 5 | 30358 | 7323 | 2105 | 1129 | 26.855 | 31.003 | 8759.991 | 697.240 | 9.7 s |  |
| report-fix-and-changelog | hard | report | no | mimiclaw | 1 | yes | 3 | 5 | 25998 | 8009 | 2069 | 1320 | 25.911 | 33.551 | 8944.257 | 624.565 | 9.8 s |  |
| report-fix-and-changelog | hard | report | no | mimiclaw | 2 | yes | 3 | 5 | 26118 | 7186 | 2097 | 1102 | 23.082 | 32.470 | 5508.788 | 634.130 | 6.4 s |  |
| report-fix-and-changelog | hard | report | no | mimiclaw | 3 | yes | 3 | 5 | 26104 | 7433 | 2104 | 1143 | 22.642 | 30.917 | 5844.427 | 635.836 | 6.7 s |  |
| report-fix-and-changelog | hard | report | no | pi | 1 | yes | 3 | 5 | 22445 | 5088 | 8 | 963 | 0.000 | 0.000 | 4861.384 | 826.419 | 5.6 s |  |
| report-fix-and-changelog | hard | report | no | pi | 2 | yes | 4 | 7 | 33367 | 6977 | 10 | 1238 | 0.000 | 0.000 | 5861.706 | 857.830 | 6.7 s |  |
| report-fix-and-changelog | hard | report | no | pi | 3 | yes | 3 | 5 | 21949 | 4590 | 8 | 835 | 0.000 | 0.000 | 4039.116 | 870.464 | 4.9 s |  |
| report-fix-typo | easy | report | no | femtoclaw | 1 | yes | 4 | 3 | 37839 | 4018 | 1534 | 408 | 40.708 | 24.136 | 3714.317 | 713.067 | 4.6 s |  |
| report-fix-typo | easy | report | no | femtoclaw | 2 | yes | 4 | 3 | 37839 | 5221 | 1534 | 507 | 36.987 | 24.723 | 4100.806 | 715.568 | 5.0 s |  |
| report-fix-typo | easy | report | no | femtoclaw | 3 | yes | 3 | 2 | 27835 | 3470 | 977 | 394 | 26.593 | 16.321 | 3140.172 | 529.937 | 3.9 s |  |
| report-fix-typo | easy | report | no | mimiclaw | 1 | yes | 4 | 3 | 32171 | 2844 | 1534 | 342 | 31.515 | 19.215 | 5105.198 | 599.130 | 5.9 s |  |
| report-fix-typo | easy | report | no | mimiclaw | 2 | yes | 4 | 3 | 32171 | 4211 | 1534 | 451 | 34.886 | 22.825 | 4816.764 | 613.410 | 5.6 s |  |
| report-fix-typo | easy | report | no | mimiclaw | 3 | yes | 4 | 3 | 32171 | 3902 | 1534 | 383 | 31.188 | 20.520 | 4501.055 | 636.569 | 5.3 s |  |
| report-fix-typo | easy | report | no | pi | 1 | yes | 4 | 3 | 24938 | 2830 | 10 | 370 | 0.000 | 0.000 | 2691.543 | 814.851 | 3.5 s |  |
| report-fix-typo | easy | report | no | pi | 2 | yes | 4 | 3 | 24938 | 2814 | 10 | 369 | 0.000 | 0.000 | 2663.048 | 816.237 | 3.4 s |  |
| report-fix-typo | easy | report | no | pi | 3 | yes | 4 | 3 | 24938 | 2833 | 10 | 381 | 0.000 | 0.000 | 2740.428 | 814.466 | 3.5 s |  |
| run-and-debug-calendar-tests | hard | run-and-debug | no | femtoclaw | 1 | yes | 4 | 6 | 44499 | 11110 | 4887 | 1946 | 35.308 | 50.622 | 12658.250 | 1035.585 | 13.9 s |  |
| run-and-debug-calendar-tests | hard | run-and-debug | no | femtoclaw | 2 | yes | 3 | 5 | 31815 | 8504 | 3000 | 1520 | 31.929 | 35.257 | 9243.827 | 746.070 | 10.2 s |  |
| run-and-debug-calendar-tests | hard | run-and-debug | no | femtoclaw | 3 | yes | 3 | 5 | 31802 | 8432 | 2996 | 1496 | 26.312 | 34.603 | 9153.796 | 750.750 | 10.1 s |  |
| run-and-debug-calendar-tests | hard | run-and-debug | no | mimiclaw | 1 | yes | 3 | 5 | 27746 | 9032 | 2973 | 1669 | 23.317 | 41.268 | 11134.129 | 685.249 | 12.0 s |  |
| run-and-debug-calendar-tests | hard | run-and-debug | no | mimiclaw | 2 | yes | 4 | 6 | 38947 | 10457 | 4948 | 1672 | 30.983 | 43.039 | 11979.075 | 906.160 | 13.1 s |  |
| run-and-debug-calendar-tests | hard | run-and-debug | no | mimiclaw | 3 | yes | 3 | 4 | 27356 | 7934 | 2822 | 1281 | 26.900 | 31.886 | 9476.780 | 651.977 | 10.3 s |  |
| run-and-debug-calendar-tests | hard | run-and-debug | no | pi | 1 | yes | 4 | 6 | 36991 | 7834 | 10 | 1490 | 0.000 | 0.000 | 7049.214 | 827.777 | 7.8 s |  |
| run-and-debug-calendar-tests | hard | run-and-debug | no | pi | 2 | yes | 4 | 5 | 34838 | 6081 | 10 | 1244 | 0.000 | 0.000 | 6301.461 | 812.732 | 7.1 s |  |
| run-and-debug-calendar-tests | hard | run-and-debug | no | pi | 3 | yes | 3 | 4 | 23554 | 6482 | 8 | 1137 | 0.000 | 0.000 | 5517.166 | 822.277 | 6.3 s |  |
| run-and-debug-compile-error | easy | run-and-debug | no | femtoclaw | 1 | yes | 4 | 4 | 39220 | 7167 | 2167 | 863 | 35.059 | 29.802 | 6010.429 | 797.626 | 7.0 s |  |
| run-and-debug-compile-error | easy | run-and-debug | no | femtoclaw | 2 | yes | 3 | 3 | 28537 | 7072 | 1327 | 976 | 36.767 | 32.311 | 6462.799 | 667.015 | 7.4 s |  |
| run-and-debug-compile-error | easy | run-and-debug | no | femtoclaw | 3 | yes | 3 | 3 | 28547 | 5502 | 1332 | 750 | 26.607 | 23.160 | 5436.866 | 584.328 | 6.2 s |  |
| run-and-debug-compile-error | easy | run-and-debug | no | mimiclaw | 1 | yes | 3 | 3 | 24310 | 5261 | 1338 | 686 | 22.849 | 28.363 | 6136.562 | 531.946 | 6.9 s |  |
| run-and-debug-compile-error | easy | run-and-debug | no | mimiclaw | 2 | yes | 3 | 3 | 24256 | 5474 | 1318 | 752 | 22.989 | 26.322 | 6607.028 | 528.085 | 7.3 s |  |
| run-and-debug-compile-error | easy | run-and-debug | no | mimiclaw | 3 | yes | 3 | 3 | 24243 | 5308 | 1311 | 701 | 24.660 | 22.716 | 6991.640 | 529.589 | 7.7 s |  |
| run-and-debug-compile-error | easy | run-and-debug | no | pi | 1 | yes | 3 | 3 | 19680 | 3891 | 8 | 544 | 0.000 | 0.000 | 3180.185 | 801.484 | 3.9 s |  |
| run-and-debug-compile-error | easy | run-and-debug | no | pi | 2 | yes | 4 | 4 | 28264 | 4443 | 10 | 612 | 0.000 | 0.000 | 3870.947 | 926.640 | 4.7 s |  |
| run-and-debug-compile-error | easy | run-and-debug | no | pi | 3 | yes | 3 | 3 | 19705 | 3799 | 8 | 495 | 0.000 | 0.000 | 3025.600 | 860.645 | 3.8 s |  |
| run-and-debug-failing-self-test | medium | run-and-debug | no | femtoclaw | 1 | yes | 3 | 3 | 29321 | 6641 | 1763 | 994 | 25.763 | 26.938 | 6851.967 | 658.062 | 7.7 s |  |
| run-and-debug-failing-self-test | medium | run-and-debug | no | femtoclaw | 2 | yes | 3 | 3 | 29157 | 6311 | 1689 | 848 | 26.570 | 25.952 | 5671.970 | 686.845 | 6.6 s |  |
| run-and-debug-failing-self-test | medium | run-and-debug | no | femtoclaw | 3 | yes | 3 | 3 | 29275 | 6439 | 1739 | 928 | 27.573 | 26.077 | 6449.979 | 639.470 | 7.3 s |  |
| run-and-debug-failing-self-test | medium | run-and-debug | no | mimiclaw | 1 | yes | 3 | 3 | 24952 | 6366 | 1710 | 876 | 24.800 | 26.292 | 5342.507 | 612.323 | 6.2 s |  |
| run-and-debug-failing-self-test | medium | run-and-debug | no | mimiclaw | 2 | yes | 3 | 3 | 25044 | 6295 | 1745 | 903 | 25.116 | 27.919 | 5778.348 | 580.204 | 6.6 s |  |
| run-and-debug-failing-self-test | medium | run-and-debug | no | mimiclaw | 3 | yes | 3 | 3 | 24944 | 6327 | 1706 | 881 | 23.314 | 27.896 | 7316.896 | 577.261 | 8.1 s |  |
| run-and-debug-failing-self-test | medium | run-and-debug | no | pi | 1 | yes | 3 | 3 | 20517 | 3862 | 8 | 594 | 0.000 | 0.000 | 5366.118 | 826.465 | 6.1 s |  |
| run-and-debug-failing-self-test | medium | run-and-debug | no | pi | 2 | yes | 3 | 3 | 20466 | 3831 | 8 | 596 | 0.000 | 0.000 | 5813.112 | 908.461 | 6.7 s |  |
| run-and-debug-failing-self-test | medium | run-and-debug | no | pi | 3 | yes | 4 | 4 | 29876 | 4821 | 10 | 846 | 0.000 | 0.000 | 6805.713 | 1355.242 | 7.7 s |  |
| run-and-debug-index-out-of-range | medium | run-and-debug | no | femtoclaw | 1 | yes | 3 | 3 | 28897 | 4560 | 1585 | 507 | 25.976 | 20.319 | 5109.168 | 597.563 | 5.9 s |  |
| run-and-debug-index-out-of-range | medium | run-and-debug | no | femtoclaw | 2 | yes | 3 | 3 | 28856 | 4471 | 1568 | 472 | 27.006 | 21.535 | 4719.221 | 634.464 | 5.6 s |  |
| run-and-debug-index-out-of-range | medium | run-and-debug | no | femtoclaw | 3 | yes | 3 | 3 | 28910 | 4569 | 1591 | 474 | 26.904 | 22.014 | 6072.169 | 590.630 | 6.9 s |  |
| run-and-debug-index-out-of-range | medium | run-and-debug | no | mimiclaw | 1 | yes | 3 | 3 | 24651 | 4526 | 1587 | 468 | 40.622 | 20.732 | 4160.691 | 516.681 | 4.9 s |  |
| run-and-debug-index-out-of-range | medium | run-and-debug | no | mimiclaw | 2 | yes | 3 | 4 | 25050 | 4925 | 1779 | 647 | 28.270 | 27.335 | 4888.027 | 556.325 | 5.6 s |  |
| run-and-debug-index-out-of-range | medium | run-and-debug | no | mimiclaw | 3 | yes | 3 | 3 | 24673 | 4701 | 1592 | 542 | 24.838 | 20.656 | 5267.599 | 547.990 | 6.0 s |  |
| run-and-debug-index-out-of-range | medium | run-and-debug | no | pi | 1 | yes | 3 | 3 | 19027 | 2553 | 8 | 394 | 0.000 | 0.000 | 2512.829 | 885.287 | 3.3 s |  |
| run-and-debug-index-out-of-range | medium | run-and-debug | no | pi | 2 | yes | 3 | 3 | 19049 | 2639 | 8 | 443 | 0.000 | 0.000 | 2896.277 | 805.392 | 3.7 s |  |
| run-and-debug-index-out-of-range | medium | run-and-debug | no | pi | 3 | yes | 4 | 4 | 26876 | 3332 | 10 | 563 | 0.000 | 0.000 | 3384.763 | 791.131 | 4.1 s |  |
| write-program-fizzbuzz | easy | write-program | no | femtoclaw | 1 | no | 2 | 2 | 18691 | 5218 | 888 | 827 | 19.789 | 21.064 | 5155.004 | 428.819 | 5.8 s | not solved: cx fizzbuzz.cx failed: error: fizzbuzz.cx:1:1 no package clause |
| write-program-fizzbuzz | easy | write-program | no | femtoclaw | 2 | no | 2 | 1 | 18089 | 3626 | 594 | 642 | 17.394 | 17.728 | 5090.711 | 399.417 | 5.7 s | not solved: cx fizzbuzz.cx failed: error: fizzbuzz.cx:1:1 no package clause |
| write-program-fizzbuzz | easy | write-program | no | femtoclaw | 3 | no | 2 | 1 | 18054 | 3356 | 563 | 516 | 17.472 | 15.133 | 4879.607 | 384.849 | 5.5 s | not solved: cx fizzbuzz.cx failed: error: fizzbuzz.cx:1:1 no package clause |
| write-program-fizzbuzz | easy | write-program | no | mimiclaw | 1 | no | 2 | 2 | 15635 | 3618 | 790 | 647 | 16.583 | 16.099 | 3620.538 | 364.726 | 4.2 s | not solved: cx fizzbuzz.cx failed: error: fizzbuzz.cx:1:1 no package clause |
| write-program-fizzbuzz | easy | write-program | no | mimiclaw | 2 | no | 2 | 2 | 15865 | 4881 | 890 | 749 | 15.667 | 22.626 | 4501.802 | 387.734 | 5.1 s | not solved: cx fizzbuzz.cx failed: error: fizzbuzz.cx:1:1 no package clause |
| write-program-fizzbuzz | easy | write-program | no | mimiclaw | 3 | no | 2 | 1 | 15206 | 3414 | 576 | 567 | 15.774 | 16.638 | 3430.625 | 375.303 | 4.0 s | not solved: cx fizzbuzz.cx failed: error: fizzbuzz.cx:1:1 no package clause |
| write-program-fizzbuzz | easy | write-program | no | pi | 1 | no | 3 | 2 | 21505 | 5597 | 8 | 771 | 0.000 | 0.000 | 4290.340 | 817.803 | 5.1 s | not solved: cx fizzbuzz.cx failed: error: fizzbuzz.cx:1:1 no package clause |
| write-program-fizzbuzz | easy | write-program | no | pi | 2 | no | 3 | 2 | 21286 | 5383 | 8 | 680 | 0.000 | 0.000 | 3906.289 | 817.097 | 4.7 s | not solved: cx fizzbuzz.cx failed: error: fizzbuzz.cx:1:1 no package clause |
| write-program-fizzbuzz | easy | write-program | no | pi | 3 | no | 3 | 2 | 21206 | 5203 | 8 | 669 | 0.000 | 0.000 | 3600.351 | 815.166 | 4.4 s | not solved: cx fizzbuzz.cx failed: error: fizzbuzz.cx:1:1 no package clause |
| write-program-hello | easy | write-program | no | femtoclaw | 1 | yes | 2 | 1 | 17695 | 3755 | 373 | 319 | 18.279 | 15.913 | 4148.585 | 388.905 | 4.7 s |  |
| write-program-hello | easy | write-program | no | femtoclaw | 2 | yes | 2 | 1 | 17695 | 3072 | 373 | 378 | 17.539 | 13.544 | 3252.839 | 353.323 | 3.8 s |  |
| write-program-hello | easy | write-program | no | femtoclaw | 3 | yes | 2 | 1 | 17693 | 3002 | 373 | 350 | 18.435 | 13.434 | 2967.236 | 355.357 | 3.5 s |  |
| write-program-hello | easy | write-program | no | mimiclaw | 1 | yes | 2 | 1 | 14861 | 3231 | 373 | 417 | 16.589 | 14.909 | 5089.968 | 317.813 | 5.6 s |  |
| write-program-hello | easy | write-program | no | mimiclaw | 2 | yes | 2 | 1 | 14861 | 2988 | 373 | 342 | 16.968 | 15.171 | 4121.116 | 333.212 | 4.6 s |  |
| write-program-hello | easy | write-program | no | mimiclaw | 3 | yes | 3 | 2 | 22635 | 5031 | 627 | 557 | 23.129 | 22.543 | 4883.087 | 461.488 | 5.5 s |  |
| write-program-hello | easy | write-program | no | pi | 1 | yes | 3 | 2 | 20284 | 4586 | 8 | 399 | 0.000 | 0.000 | 2782.133 | 812.581 | 3.5 s |  |
| write-program-hello | easy | write-program | no | pi | 2 | yes | 3 | 2 | 20304 | 4460 | 8 | 377 | 0.000 | 0.000 | 2613.432 | 821.622 | 3.4 s |  |
| write-program-hello | easy | write-program | no | pi | 3 | yes | 3 | 3 | 20962 | 4743 | 8 | 462 | 0.000 | 0.000 | 2860.584 | 851.756 | 3.7 s |  |
| write-program-primes-below-30 | medium | write-program | no | femtoclaw | 1 | no | 3 | 2 | 27203 | 7375 | 653 | 951 | 28.572 | 29.653 | 6260.773 | 601.929 | 7.1 s | not solved: primes.cx is missing |
| write-program-primes-below-30 | medium | write-program | no | femtoclaw | 2 | no | 3 | 3 | 28469 | 7987 | 1182 | 1414 | 30.901 | 33.232 | 8153.129 | 660.132 | 9.0 s | not solved: cx primes.cx failed: error: primes.cx:1:1 no package clause |
| write-program-primes-below-30 | medium | write-program | no | femtoclaw | 3 | no | 3 | 2 | 27236 | 7644 | 663 | 1021 | 28.070 | 34.126 | 6710.620 | 679.979 | 7.6 s | not solved: primes.cx is missing |
| write-program-primes-below-30 | medium | write-program | no | mimiclaw | 1 | no | 2 | 2 | 15327 | 5167 | 507 | 727 | 15.337 | 22.057 | 6355.169 | 422.450 | 7.0 s | not solved: primes.cx is missing |
| write-program-primes-below-30 | medium | write-program | no | mimiclaw | 2 | no | 5 | 5 | 40748 | 12093 | 1967 | 1570 | 44.561 | 50.495 | 12159.623 | 931.257 | 13.3 s | not solved: cx primes.cx failed: error: primes.cx:1:1 no package clause |
| write-program-primes-below-30 | medium | write-program | no | mimiclaw | 3 | no | 3 | 3 | 23340 | 7029 | 864 | 837 | 24.695 | 44.279 | 8077.410 | 596.509 | 8.9 s | not solved: primes.cx is missing |
| write-program-primes-below-30 | medium | write-program | no | pi | 1 | no | 7 | 15 | 171020 | 14474 | 16 | 2007 | 0.000 | 0.000 | 19567.797 | 1066.951 | 20.6 s | not solved: primes.cx is missing |
| write-program-primes-below-30 | medium | write-program | no | pi | 2 | no | 8 | 14 | 165087 | 15095 | 18 | 1674 | 0.000 | 0.000 | 14422.977 | 941.355 | 15.3 s | not solved: primes.cx is missing |
| write-program-primes-below-30 | medium | write-program | no | pi | 3 | no | 8 | 13 | 167901 | 15241 | 18 | 1714 | 0.000 | 0.000 | 15594.190 | 1153.785 | 16.7 s | not solved: primes.cx is missing |
| write-program-sort-ints | hard | write-program | no | femtoclaw | 1 | no | 2 | 1 | 19040 | 5446 | 902 | 1298 | 17.979 | 22.699 | 6118.058 | 462.665 | 6.8 s | not solved: cx sort.cx failed: error: sort.cx:3:8 could not import fmt ($CXPATH/src/fmt: source file or library not found) error: sort.cx:8:24 syntax error: unexpected comma, expected { |
| write-program-sort-ints | hard | write-program | no | femtoclaw | 2 | no | 4 | 3 | 38125 | 10026 | 1582 | 1822 | 35.794 | 44.875 | 9771.382 | 858.496 | 10.9 s | not solved: cx sort.cx failed: error: sort.cx:3:8 could not import fmt ($CXPATH/src/fmt: source file or library not found) error: sort.cx:8:24 syntax error: unexpected comma, expected { |
| write-program-sort-ints | hard | write-program | no | femtoclaw | 3 | no | 2 | 2 | 20151 | 5518 | 1405 | 1295 | 17.735 | 35.311 | 6558.434 | 524.582 | 7.3 s | not solved: cx sort.cx failed: error: sort.cx:3:8 could not import fmt ($CXPATH/src/fmt: source file or library not found) error: sort.cx:8:24 syntax error: unexpected comma, expected { |
| write-program-sort-ints | hard | write-program | no | mimiclaw | 1 | no | 3 | 2 | 24224 | 7538 | 1237 | 1502 | 25.162 | 30.358 | 7557.563 | 582.196 | 8.4 s | not solved: cx sort.cx failed: error: sort.cx:3:8 could not import fmt ($CXPATH/src/fmt: source file or library not found) error: sort.cx:8:24 syntax error: unexpected comma, expected { |
| write-program-sort-ints | hard | write-program | no | mimiclaw | 2 | no | 2 | 2 | 17135 | 5676 | 1393 | 1408 | 16.379 | 26.377 | 7014.619 | 472.679 | 7.7 s | not solved: cx sort.cx failed: error: sort.cx:3:8 could not import fmt ($CXPATH/src/fmt: source file or library not found) error: sort.cx:8:21 syntax error: unexpected comma, expected { |
| write-program-sort-ints | hard | write-program | no | mimiclaw | 3 | no | 3 | 2 | 24231 | 6510 | 1276 | 1176 | 24.321 | 35.397 | 8665.777 | 586.550 | 9.5 s | not solved: cx sort.cx failed: error: sort.cx:3:8 could not import fmt ($CXPATH/src/fmt: source file or library not found) error: sort.cx:9:21 syntax error: unexpected comma, expected { |
| write-program-sort-ints | hard | write-program | no | pi | 1 | no | 3 | 2 | 24158 | 7851 | 8 | 1588 | 0.000 | 0.000 | 7118.754 | 864.047 | 7.9 s | not solved: cx sort.cx failed: error: sort.cx:1:1 no package clause |
| write-program-sort-ints | hard | write-program | no | pi | 2 | no | 8 | 7 | 77795 | 13014 | 18 | 1806 | 0.000 | 0.000 | 9535.559 | 864.265 | 10.3 s | not solved: cx sort.cx failed: error: sort.cx:3:8 could not import fmt ($CXPATH/src/fmt: source file or library not found) error: sort.cx:8:21 syntax error: unexpected comma, expected { |
| write-program-sort-ints | hard | write-program | no | pi | 3 | no | 5 | 5 | 70017 | 11672 | 12 | 1905 | 0.000 | 0.000 | 9129.668 | 864.784 | 9.9 s | not solved: cx sort.cx failed: error: sort.cx:1:1 no package clause |
| write-program-square-function | medium | write-program | no | femtoclaw | 1 | yes | 3 | 4 | 28174 | 6659 | 1308 | 906 | 28.415 | 30.970 | 5116.843 | 602.367 | 5.9 s |  |
| write-program-square-function | medium | write-program | no | femtoclaw | 2 | yes | 3 | 4 | 28237 | 6256 | 1360 | 782 | 27.041 | 26.817 | 4809.916 | 596.443 | 5.6 s |  |
| write-program-square-function | medium | write-program | no | femtoclaw | 3 | yes | 3 | 4 | 28153 | 6747 | 1270 | 918 | 26.653 | 30.739 | 5414.264 | 623.696 | 6.2 s |  |
| write-program-square-function | medium | write-program | no | mimiclaw | 1 | yes | 3 | 4 | 23923 | 6362 | 1308 | 800 | 23.120 | 28.636 | 5542.745 | 521.257 | 6.3 s |  |
| write-program-square-function | medium | write-program | no | mimiclaw | 2 | yes | 3 | 4 | 23902 | 6025 | 1270 | 666 | 24.354 | 27.922 | 4977.913 | 515.354 | 5.7 s |  |
| write-program-square-function | medium | write-program | no | mimiclaw | 3 | yes | 3 | 4 | 23932 | 6335 | 1336 | 847 | 23.115 | 28.340 | 6355.119 | 519.816 | 7.1 s |  |
| write-program-square-function | medium | write-program | no | pi | 1 | yes | 3 | 4 | 21687 | 5187 | 8 | 749 | 0.000 | 0.000 | 3707.009 | 875.649 | 4.5 s |  |
| write-program-square-function | medium | write-program | no | pi | 2 | yes | 3 | 4 | 21439 | 5050 | 8 | 711 | 0.000 | 0.000 | 3481.821 | 825.269 | 4.3 s |  |
| write-program-square-function | medium | write-program | no | pi | 3 | yes | 3 | 4 | 21755 | 5189 | 8 | 739 | 0.000 | 0.000 | 3645.043 | 813.835 | 4.4 s |  |
| write-script-count-lines | easy | write-script | no | femtoclaw | 1 | no | 5 | 4 | 49127 | 17725 | 2414 | 3114 | 43.875 | 69.909 | 19037.688 | 1155.433 | 20.5 s | not solved: cx count.cx failed: error: count.cx:1:1 no package clause |
| write-script-count-lines | easy | write-script | no | femtoclaw | 2 | no | 5 | 4 | 48084 | 14401 | 2008 | 2130 | 48.084 | 58.737 | 16113.755 | 1058.315 | 17.4 s | not solved: cx count.cx failed: error: count.cx:1:1 no package clause |
| write-script-count-lines | easy | write-script | no | femtoclaw | 3 | no | 4 | 3 | 37868 | 11866 | 1461 | 1845 | 35.576 | 47.451 | 12548.151 | 845.902 | 13.7 s | not solved: cx count.cx failed: error: count.cx:1:1 no package clause |
| write-script-count-lines | easy | write-script | no | mimiclaw | 1 | no | 3 | 3 | 24531 | 9786 | 1324 | 1664 | 25.008 | 40.815 | 13380.738 | 615.913 | 14.2 s | not solved: cx count.cx failed: error: count.cx:1:1 no package clause |
| write-script-count-lines | easy | write-script | no | mimiclaw | 2 | no | 3 | 3 | 24484 | 9168 | 1315 | 1497 | 25.994 | 34.092 | 9949.731 | 606.180 | 10.8 s | not solved: cx count.cx failed: error: count.cx:1:1 no package clause |
| write-script-count-lines | easy | write-script | no | mimiclaw | 3 | no | 5 | 5 | 41919 | 15238 | 2360 | 2407 | 38.390 | 57.400 | 21342.364 | 996.249 | 22.6 s | not solved: cx count.cx failed: error: count.cx:1:1 no package clause |
| write-script-count-lines | easy | write-script | no | pi | 1 | no | 8 | 7 | 138282 | 16773 | 18 | 2385 | 0.000 | 0.000 | 13265.242 | 869.108 | 14.1 s | not solved: cx count.cx failed: error: count.cx:1:1 no package clause |
| write-script-count-lines | easy | write-script | no | pi | 2 | no | 7 | 6 | 82283 | 13906 | 16 | 1738 | 0.000 | 0.000 | 10160.563 | 943.878 | 11.1 s | not solved: cx count.cx failed: error: count.cx:1:1 no package clause |
| write-script-count-lines | easy | write-script | no | pi | 3 | no | 6 | 5 | 53565 | 10915 | 14 | 1303 | 0.000 | 0.000 | 8018.775 | 833.207 | 8.8 s | not solved: cx count.cx failed: error: count.cx:1:1 no package clause |
| write-script-filter-errors | medium | write-script | no | femtoclaw | 1 | no | 3 | 2 | 28880 | 10703 | 1358 | 2039 | 34.836 | 43.027 | 13057.710 | 722.613 | 14.0 s | not solved: cx errors.cx failed: error: errors.cx:1:1 no package clause |
| write-script-filter-errors | medium | write-script | no | femtoclaw | 2 | no | 3 | 2 | 28950 | 12459 | 1397 | 2566 | 26.353 | 50.742 | 15124.096 | 958.165 | 16.3 s | not solved: cx errors.cx failed: error: errors.cx:1:1 no package clause |
| write-script-filter-errors | medium | write-script | no | femtoclaw | 3 | no | 4 | 5 | 40175 | 13164 | 2371 | 2354 | 42.795 | 56.683 | 14985.004 | 954.322 | 16.2 s | not solved: cx errors.cx failed: error: errors.cx:1:1 no package clause |
| write-script-filter-errors | medium | write-script | no | mimiclaw | 1 | no | 5 | 5 | 42293 | 13989 | 2560 | 2090 | 41.973 | 56.887 | 13077.365 | 956.763 | 14.3 s | not solved: cx errors.cx failed: error: errors.cx:1:1 no package clause |
| write-script-filter-errors | medium | write-script | no | mimiclaw | 2 | no | 5 | 4 | 43083 | 15371 | 2677 | 2546 | 39.441 | 63.429 | 15770.699 | 1018.099 | 17.1 s | not solved: cx errors.cx failed: error: errors.cx:1:1 no package clause |
| write-script-filter-errors | medium | write-script | no | mimiclaw | 3 | no | 6 | 5 | 53328 | 16916 | 3930 | 2853 | 45.785 | 69.696 | 18137.177 | 1230.016 | 19.6 s | not solved: cx errors.cx failed: error: errors.cx:1:1 no package clause |
| write-script-filter-errors | medium | write-script | no | pi | 1 | no | 10 | 15 | 355727 | 17010 | 22 | 2300 | 0.000 | 0.000 | 14051.369 | 1001.937 | 15.0 s | not solved: errors.cx is missing |
| write-script-filter-errors | medium | write-script | no | pi | 2 | no | 7 | 9 | 189641 | 15991 | 16 | 2492 | 0.000 | 0.000 | 13440.789 | 926.299 | 14.3 s | not solved: cx errors.cx failed: error: errors.cx:1:1 no package clause |
| write-script-filter-errors | medium | write-script | no | pi | 3 | no | 7 | 12 | 187189 | 17119 | 16 | 2609 | 0.000 | 0.000 | 13911.249 | 916.968 | 14.8 s | not solved: cx errors.cx failed: error: errors.cx:1:1 no package clause |
| write-script-sum-by-name | hard | write-script | no | femtoclaw | 1 | no | 4 | 4 | 41488 | 12970 | 2729 | 2506 | 36.592 | 51.478 | 12274.514 | 986.357 | 13.5 s | not solved: cx sum.cx failed: error: sum.cx:1:1 no package clause |
| write-script-sum-by-name | hard | write-script | no | femtoclaw | 2 | no | 4 | 5 | 41905 | 13262 | 2983 | 2366 | 36.149 | 56.211 | 12075.349 | 1004.526 | 13.3 s | not solved: cx sum.cx failed: error: sum.cx:1:1 no package clause |
| write-script-sum-by-name | hard | write-script | no | femtoclaw | 3 | no | 6 | 5 | 64956 | 19370 | 4816 | 3206 | 53.804 | 83.707 | 17393.399 | 1427.115 | 19.1 s | not solved: cx sum.cx failed: error: sum.cx:1:1 no package clause |
| write-script-sum-by-name | hard | write-script | no | mimiclaw | 1 | no | 4 | 5 | 35991 | 11142 | 2924 | 1998 | 32.690 | 53.160 | 11437.061 | 953.411 | 12.6 s | not solved: cx sum.cx failed: error: sum.cx:1:1 no package clause |
| write-script-sum-by-name | hard | write-script | no | mimiclaw | 2 | no | 4 | 5 | 36518 | 11717 | 3077 | 2245 | 36.096 | 49.595 | 12547.325 | 885.571 | 13.7 s | not solved: cx sum.cx failed: error: sum.cx:1:1 no package clause |
| write-script-sum-by-name | hard | write-script | no | mimiclaw | 3 | no | 3 | 3 | 25978 | 10473 | 1798 | 1866 | 30.571 | 61.296 | 10835.122 | 932.560 | 12.0 s | not solved: cx sum.cx failed: error: sum.cx:1:1 no package clause |
| write-script-sum-by-name | hard | write-script | no | pi | 1 | no | 8 | 9 | 101668 | 16681 | 18 | 2424 | 0.000 | 0.000 | 12769.460 | 990.501 | 13.7 s | not solved: cx sum.cx failed: error: sum.cx:1:1 no package clause |
| write-script-sum-by-name | hard | write-script | no | pi | 2 | no | 6 | 11 | 175166 | 19272 | 14 | 3741 | 0.000 | 0.000 | 16421.891 | 922.875 | 17.3 s | not solved: cx sum.cx failed: error: sum.cx:1:1 no package clause |
| write-script-sum-by-name | hard | write-script | no | pi | 3 | no | 8 | 16 | 249850 | 19494 | 18 | 3446 | 0.000 | 0.000 | 16806.693 | 929.932 | 17.7 s | not solved: cx sum.cx failed: error: sum.cx:1:1 no package clause |

| Agent | all | easy | medium | hard | write-program | fix-bug | run-and-debug | organize-files | follow-instructions | write-script | report |
|---|---|---|---|---|---|---|---|---|---|---|---|
| femtoclaw | 22 of 31 | 9 of 12 | 9 of 12 | 4 of 7 | 2 of 5 | 6 of 6 | 4 of 4 | 5 of 5 | 2 of 5 | 0 of 3 | 3 of 3 |
| mimiclaw | 22 of 31 | 9 of 12 | 9 of 12 | 4 of 7 | 2 of 5 | 6 of 6 | 4 of 4 | 5 of 5 | 2 of 5 | 0 of 3 | 3 of 3 |
| pi | 22 of 31 | 9 of 12 | 9 of 12 | 4 of 7 | 2 of 5 | 6 of 6 | 4 of 4 | 5 of 5 | 2 of 5 | 0 of 3 | 3 of 3 |

Each task ran 3 times per agent and counts as solved when 2 of the runs solved it.
zclaw is not run: it has no file tools.

summary femtoclaw: solved 22 of 31 tasks; easy 9 of 12, medium 9 of 12, hard 4 of 7; write-program 2 of 5, fix-bug 6 of 6, run-and-debug 4 of 4, organize-files 5 of 5, follow-instructions 2 of 5, write-script 0 of 3, report 3 of 3
summary mimiclaw: solved 22 of 31 tasks; easy 9 of 12, medium 9 of 12, hard 4 of 7; write-program 2 of 5, fix-bug 6 of 6, run-and-debug 4 of 4, organize-files 5 of 5, follow-instructions 2 of 5, write-script 0 of 3, report 3 of 3
summary pi: solved 22 of 31 tasks; easy 9 of 12, medium 9 of 12, hard 4 of 7; write-program 2 of 5, fix-bug 6 of 6, run-and-debug 4 of 4, organize-files 5 of 5, follow-instructions 2 of 5, write-script 0 of 3, report 3 of 3

## Metrics per harness

This section shows what each harness measured on each task. It is written by `codingbench -mode report`, and every row of it, per round as well, is in [haiku-5-5-oneshot.metrics.tsv](haiku-5-5-oneshot.metrics.tsv). The charts are in [haiku-5-5-oneshot.chart.html](haiku-5-5-oneshot.chart.html).

- Encode, decode and network times are measured inside each harness, with clock_gettime in the C references and time.UnixNano in the CX ports. They differ from run to run, so nothing that replay compares holds them.
- Other time is the harness total minus encode, decode and network: tools, files and agent logic. Non-network time is encode, decode and other together. The total starts when the harness starts its agent, so it leaves out the start of cx; wall time in the TSV includes it.
- On cx-wasm the times have a resolution of 1 ms, since time.UnixNano on js/wasm reads the wall clock of Date. A short encode or decode there shows 0 or 1 ms per round.
- Network time of the C reference and of the recording is a real HTTP request through `backendstore post` to a server on the same host, with the start of that process. The CX ports replay their tapes, so their network time is the time to take the reply from the tape. No network is used there.
- A task is tagged network yes when it needs a network tool such as web_search. 0 of the 31 tasks are.

### Pass rate per model, agent and harness

| Model | Agent | Harness | Solved | Rate | easy | medium | hard |
|---|---|---|---|---|---|---|---|
| claude-haiku-5-5 | femtoclaw | c-reference | 22 of 31 | 71% | 9 of 12 | 9 of 12 | 4 of 7 |
| claude-haiku-5-5 | femtoclaw | cx-old-loop | 22 of 31 | 71% | 9 of 12 | 9 of 12 | 4 of 7 |
| claude-haiku-5-5 | femtoclaw | cx-wasm | 22 of 31 | 71% | 9 of 12 | 9 of 12 | 4 of 7 |
| claude-haiku-5-5 | femtoclaw | cx-old-loop (record) | 22 of 31 | 71% | 9 of 12 | 9 of 12 | 4 of 7 |
| claude-haiku-5-5 | mimiclaw | c-reference | 22 of 31 | 71% | 9 of 12 | 9 of 12 | 4 of 7 |
| claude-haiku-5-5 | mimiclaw | cx-old-loop | 22 of 31 | 71% | 9 of 12 | 9 of 12 | 4 of 7 |
| claude-haiku-5-5 | mimiclaw | cx-wasm | 22 of 31 | 71% | 9 of 12 | 9 of 12 | 4 of 7 |
| claude-haiku-5-5 | mimiclaw | cx-old-loop (record) | 22 of 31 | 71% | 9 of 12 | 9 of 12 | 4 of 7 |
| claude-haiku-5-5 | pi | pi-cli (record) | 22 of 31 | 71% | 9 of 12 | 9 of 12 | 4 of 7 |

### Totals per agent, harness and network tag

| Agent | Harness | Network tag | Runs | Rounds | Tokens in | Tokens out | Encode ms | Decode ms | Network ms | Non-network ms | Other ms | Total ms |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| femtoclaw | c-reference | yes | 0 | | | | | | | | | |
| femtoclaw | c-reference | no | 93 | 315 | 150582 | 99788 | 34.750 | 9.359 | 1534.807 | 694.300 | 650.191 | 2229.107 |
| femtoclaw | cx-old-loop | yes | 0 | | | | | | | | | |
| femtoclaw | cx-old-loop | no | 93 | 315 | 150582 | 99788 | 2867.469 | 2877.970 | 217.164 | 9195.648 | 3450.209 | 9412.812 |
| femtoclaw | cx-wasm | yes | 0 | | | | | | | | | |
| femtoclaw | cx-wasm | no | 93 | 315 | 150582 | 99788 | 21317.000 | 20642.000 | 1283.000 | 71479.000 | 29520.000 | 72762.000 |
| femtoclaw | cx-old-loop (record) | yes | 0 | | | | | | | | | |
| femtoclaw | cx-old-loop (record) | no | 93 | 315 | 150582 | 99788 | 3353.029 | 3387.988 | 667622.847 | 80180.208 | 73439.191 | 747803.055 |
| femtoclaw | pi-cli (record) | yes | 0 | | | | | | | | | |
| femtoclaw | pi-cli (record) | no | 0 | | | | | | | | | |
| mimiclaw | c-reference | yes | 0 | | | | | | | | | |
| mimiclaw | c-reference | no | 93 | 317 | 155710 | 94610 | 31.971 | 9.660 | 1525.682 | 721.518 | 679.887 | 2247.200 |
| mimiclaw | cx-old-loop | yes | 0 | | | | | | | | | |
| mimiclaw | cx-old-loop | no | 93 | 317 | 155710 | 94610 | 2503.294 | 2777.682 | 210.590 | 8569.151 | 3288.175 | 8779.741 |
| mimiclaw | cx-wasm | yes | 0 | | | | | | | | | |
| mimiclaw | cx-wasm | no | 93 | 317 | 155710 | 94610 | 20250.000 | 21765.000 | 1407.000 | 73644.000 | 31629.000 | 75051.000 |
| mimiclaw | cx-old-loop (record) | yes | 0 | | | | | | | | | |
| mimiclaw | cx-old-loop (record) | no | 93 | 317 | 155710 | 94610 | 3217.316 | 3697.946 | 664982.248 | 74597.578 | 67682.316 | 739579.826 |
| mimiclaw | pi-cli (record) | yes | 0 | | | | | | | | | |
| mimiclaw | pi-cli (record) | no | 0 | | | | | | | | | |

### Per task, agent, run and harness

| Task | Network tag | Agent | Run | Harness | Solved | Rounds | Tokens in | Tokens out | Encode ms | Decode ms | Network ms | Non-network ms | Other ms | Total ms |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| fix-bug-compile-error-in-three-files | no | femtoclaw | 1 | c-reference | yes | 4 | 1765 | 859 | 0.458 | 0.100 | 18.520 | 9.311 | 8.753 | 27.831 |
| fix-bug-compile-error-in-three-files | no | femtoclaw | 1 | cx-old-loop | yes | 4 | 1765 | 859 | 38.206 | 30.678 | 2.144 | 95.491 | 26.607 | 97.635 |
| fix-bug-compile-error-in-three-files | no | femtoclaw | 1 | cx-wasm | yes | 4 | 1765 | 859 | 228.000 | 168.000 | 9.000 | 595.000 | 199.000 | 604.000 |
| fix-bug-compile-error-in-three-files | no | femtoclaw | 1 | cx-old-loop (record) | yes | 4 | 1765 | 859 | 50.517 | 42.467 | 5890.578 | 852.618 | 759.634 | 6743.196 |
| fix-bug-compile-error-in-three-files | no | femtoclaw | 2 | c-reference | yes | 4 | 1736 | 925 | 0.414 | 0.113 | 20.022 | 10.759 | 10.232 | 30.781 |
| fix-bug-compile-error-in-three-files | no | femtoclaw | 2 | cx-old-loop | yes | 4 | 1736 | 925 | 35.184 | 28.292 | 2.235 | 90.071 | 26.595 | 92.306 |
| fix-bug-compile-error-in-three-files | no | femtoclaw | 2 | cx-wasm | yes | 4 | 1736 | 925 | 212.000 | 182.000 | 11.000 | 591.000 | 197.000 | 602.000 |
| fix-bug-compile-error-in-three-files | no | femtoclaw | 2 | cx-old-loop (record) | yes | 4 | 1736 | 925 | 45.003 | 33.336 | 5594.937 | 848.818 | 770.479 | 6443.755 |
| fix-bug-compile-error-in-three-files | no | femtoclaw | 3 | c-reference | yes | 4 | 1749 | 773 | 0.404 | 0.103 | 19.539 | 9.162 | 8.655 | 28.701 |
| fix-bug-compile-error-in-three-files | no | femtoclaw | 3 | cx-old-loop | yes | 4 | 1749 | 773 | 34.876 | 26.937 | 2.101 | 89.411 | 27.598 | 91.512 |
| fix-bug-compile-error-in-three-files | no | femtoclaw | 3 | cx-wasm | yes | 4 | 1749 | 773 | 227.000 | 172.000 | 8.000 | 605.000 | 206.000 | 613.000 |
| fix-bug-compile-error-in-three-files | no | femtoclaw | 3 | cx-old-loop (record) | yes | 4 | 1749 | 773 | 42.441 | 26.917 | 5217.754 | 798.711 | 729.353 | 6016.465 |
| fix-bug-compile-error-in-three-files | no | mimiclaw | 1 | c-reference | yes | 4 | 1755 | 908 | 0.421 | 0.110 | 18.051 | 9.664 | 9.133 | 27.715 |
| fix-bug-compile-error-in-three-files | no | mimiclaw | 1 | cx-old-loop | yes | 4 | 1755 | 908 | 30.022 | 29.159 | 2.027 | 86.118 | 26.937 | 88.145 |
| fix-bug-compile-error-in-three-files | no | mimiclaw | 1 | cx-wasm | yes | 4 | 1755 | 908 | 203.000 | 166.000 | 12.000 | 602.000 | 233.000 | 614.000 |
| fix-bug-compile-error-in-three-files | no | mimiclaw | 1 | cx-old-loop (record) | yes | 4 | 1755 | 908 | 36.201 | 36.984 | 6008.457 | 746.359 | 673.174 | 6754.816 |
| fix-bug-compile-error-in-three-files | no | mimiclaw | 2 | c-reference | yes | 4 | 1753 | 828 | 0.364 | 0.106 | 19.394 | 9.283 | 8.813 | 28.677 |
| fix-bug-compile-error-in-three-files | no | mimiclaw | 2 | cx-old-loop | yes | 4 | 1753 | 828 | 31.865 | 28.179 | 2.175 | 84.925 | 24.881 | 87.100 |
| fix-bug-compile-error-in-three-files | no | mimiclaw | 2 | cx-wasm | yes | 4 | 1753 | 828 | 215.000 | 185.000 | 11.000 | 592.000 | 192.000 | 603.000 |
| fix-bug-compile-error-in-three-files | no | mimiclaw | 2 | cx-old-loop (record) | yes | 4 | 1753 | 828 | 37.865 | 34.755 | 5887.023 | 723.480 | 650.860 | 6610.503 |
| fix-bug-compile-error-in-three-files | no | mimiclaw | 3 | c-reference | yes | 4 | 1750 | 828 | 0.387 | 0.139 | 19.201 | 10.625 | 10.099 | 29.826 |
| fix-bug-compile-error-in-three-files | no | mimiclaw | 3 | cx-old-loop | yes | 4 | 1750 | 828 | 30.890 | 26.591 | 1.960 | 82.075 | 24.594 | 84.035 |
| fix-bug-compile-error-in-three-files | no | mimiclaw | 3 | cx-wasm | yes | 4 | 1750 | 828 | 193.000 | 163.000 | 11.000 | 553.000 | 197.000 | 564.000 |
| fix-bug-compile-error-in-three-files | no | mimiclaw | 3 | cx-old-loop (record) | yes | 4 | 1750 | 828 | 33.230 | 29.145 | 5408.742 | 783.920 | 721.545 | 6192.662 |
| fix-bug-compile-error-in-three-files | no | pi | 1 | pi-cli (record) | yes | 5 | 12 | 928 | 0.000 | 0.000 | 5584.576 | 4141.936 | 4141.936 | 9726.512 |
| fix-bug-compile-error-in-three-files | no | pi | 2 | pi-cli (record) | yes | 5 | 12 | 926 | 0.000 | 0.000 | 5142.686 | 1197.291 | 1197.291 | 6339.977 |
| fix-bug-compile-error-in-three-files | no | pi | 3 | pi-cli (record) | yes | 4 | 10 | 891 | 0.000 | 0.000 | 4704.597 | 788.655 | 788.655 | 5493.252 |
| fix-bug-greeting-typo | no | femtoclaw | 1 | c-reference | yes | 3 | 683 | 239 | 0.294 | 0.057 | 13.952 | 5.676 | 5.325 | 19.628 |
| fix-bug-greeting-typo | no | femtoclaw | 1 | cx-old-loop | yes | 3 | 683 | 239 | 25.467 | 12.361 | 1.604 | 54.687 | 16.859 | 56.291 |
| fix-bug-greeting-typo | no | femtoclaw | 1 | cx-wasm | yes | 3 | 683 | 239 | 193.000 | 86.000 | 8.000 | 420.000 | 141.000 | 428.000 |
| fix-bug-greeting-typo | no | femtoclaw | 1 | cx-old-loop (record) | yes | 3 | 683 | 239 | 35.782 | 15.853 | 4109.938 | 568.496 | 516.861 | 4678.434 |
| fix-bug-greeting-typo | no | femtoclaw | 2 | c-reference | yes | 3 | 683 | 236 | 0.306 | 0.093 | 15.619 | 4.888 | 4.489 | 20.507 |
| fix-bug-greeting-typo | no | femtoclaw | 2 | cx-old-loop | yes | 3 | 683 | 236 | 28.414 | 16.174 | 1.738 | 61.737 | 17.149 | 63.475 |
| fix-bug-greeting-typo | no | femtoclaw | 2 | cx-wasm | yes | 3 | 683 | 236 | 167.000 | 82.000 | 9.000 | 397.000 | 148.000 | 406.000 |
| fix-bug-greeting-typo | no | femtoclaw | 2 | cx-old-loop (record) | yes | 3 | 683 | 236 | 36.932 | 12.730 | 4838.356 | 556.286 | 506.624 | 5394.642 |
| fix-bug-greeting-typo | no | femtoclaw | 3 | c-reference | yes | 3 | 683 | 244 | 0.312 | 0.085 | 14.353 | 5.591 | 5.194 | 19.944 |
| fix-bug-greeting-typo | no | femtoclaw | 3 | cx-old-loop | yes | 3 | 683 | 244 | 25.828 | 12.209 | 1.760 | 55.806 | 17.769 | 57.566 |
| fix-bug-greeting-typo | no | femtoclaw | 3 | cx-wasm | yes | 3 | 683 | 244 | 158.000 | 79.000 | 8.000 | 379.000 | 142.000 | 387.000 |
| fix-bug-greeting-typo | no | femtoclaw | 3 | cx-old-loop (record) | yes | 3 | 683 | 244 | 27.837 | 12.873 | 4064.663 | 545.924 | 505.214 | 4610.587 |
| fix-bug-greeting-typo | no | mimiclaw | 1 | c-reference | yes | 3 | 683 | 257 | 0.259 | 0.070 | 13.608 | 6.676 | 6.347 | 20.284 |
| fix-bug-greeting-typo | no | mimiclaw | 1 | cx-old-loop | yes | 3 | 683 | 257 | 22.312 | 12.702 | 1.566 | 51.557 | 16.543 | 53.123 |
| fix-bug-greeting-typo | no | mimiclaw | 1 | cx-wasm | yes | 3 | 683 | 257 | 177.000 | 82.000 | 9.000 | 430.000 | 171.000 | 439.000 |
| fix-bug-greeting-typo | no | mimiclaw | 1 | cx-old-loop (record) | yes | 3 | 683 | 257 | 25.688 | 12.821 | 3490.613 | 471.854 | 433.345 | 3962.467 |
| fix-bug-greeting-typo | no | mimiclaw | 2 | c-reference | yes | 3 | 683 | 249 | 0.264 | 0.077 | 13.593 | 4.701 | 4.360 | 18.294 |
| fix-bug-greeting-typo | no | mimiclaw | 2 | cx-old-loop | yes | 3 | 683 | 249 | 22.602 | 12.516 | 1.665 | 50.939 | 15.821 | 52.604 |
| fix-bug-greeting-typo | no | mimiclaw | 2 | cx-wasm | yes | 3 | 683 | 249 | 155.000 | 83.000 | 8.000 | 375.000 | 137.000 | 383.000 |
| fix-bug-greeting-typo | no | mimiclaw | 2 | cx-old-loop (record) | yes | 3 | 683 | 249 | 23.569 | 13.149 | 3639.466 | 465.934 | 429.216 | 4105.400 |
| fix-bug-greeting-typo | no | mimiclaw | 3 | c-reference | yes | 3 | 683 | 247 | 0.385 | 0.081 | 15.922 | 5.874 | 5.408 | 21.796 |
| fix-bug-greeting-typo | no | mimiclaw | 3 | cx-old-loop | yes | 3 | 683 | 247 | 24.900 | 12.567 | 1.856 | 54.531 | 17.064 | 56.387 |
| fix-bug-greeting-typo | no | mimiclaw | 3 | cx-wasm | yes | 3 | 683 | 247 | 195.000 | 100.000 | 11.000 | 459.000 | 164.000 | 470.000 |
| fix-bug-greeting-typo | no | mimiclaw | 3 | cx-old-loop (record) | yes | 3 | 683 | 247 | 23.656 | 12.644 | 3481.240 | 494.719 | 458.419 | 3975.959 |
| fix-bug-greeting-typo | no | pi | 1 | pi-cli (record) | yes | 4 | 10 | 331 | 0.000 | 0.000 | 9081.034 | 847.958 | 847.958 | 9928.992 |
| fix-bug-greeting-typo | no | pi | 2 | pi-cli (record) | yes | 3 | 8 | 230 | 0.000 | 0.000 | 4801.354 | 839.970 | 839.970 | 5641.324 |
| fix-bug-greeting-typo | no | pi | 3 | pi-cli (record) | yes | 3 | 8 | 219 | 0.000 | 0.000 | 2990.465 | 830.014 | 830.014 | 3820.479 |
| fix-bug-max-of-negatives | no | femtoclaw | 1 | c-reference | yes | 3 | 1076 | 868 | 0.293 | 0.076 | 14.897 | 5.098 | 4.729 | 19.995 |
| fix-bug-max-of-negatives | no | femtoclaw | 1 | cx-old-loop | yes | 3 | 1076 | 868 | 25.745 | 25.220 | 2.339 | 88.637 | 37.672 | 90.976 |
| fix-bug-max-of-negatives | no | femtoclaw | 1 | cx-wasm | yes | 3 | 1076 | 868 | 178.000 | 165.000 | 12.000 | 611.000 | 268.000 | 623.000 |
| fix-bug-max-of-negatives | no | femtoclaw | 1 | cx-old-loop (record) | yes | 3 | 1076 | 868 | 26.694 | 29.973 | 5643.085 | 667.651 | 610.984 | 6310.736 |
| fix-bug-max-of-negatives | no | femtoclaw | 2 | c-reference | yes | 3 | 1069 | 596 | 0.439 | 0.097 | 18.471 | 8.117 | 7.581 | 26.588 |
| fix-bug-max-of-negatives | no | femtoclaw | 2 | cx-old-loop | yes | 3 | 1069 | 596 | 33.745 | 22.322 | 1.859 | 87.807 | 31.740 | 89.666 |
| fix-bug-max-of-negatives | no | femtoclaw | 2 | cx-wasm | yes | 3 | 1069 | 596 | 171.000 | 140.000 | 10.000 | 533.000 | 222.000 | 543.000 |
| fix-bug-max-of-negatives | no | femtoclaw | 2 | cx-old-loop (record) | yes | 3 | 1069 | 596 | 27.222 | 22.553 | 4684.176 | 627.646 | 577.871 | 5311.822 |
| fix-bug-max-of-negatives | no | femtoclaw | 3 | c-reference | yes | 3 | 1141 | 805 | 0.281 | 0.075 | 14.390 | 6.018 | 5.662 | 20.408 |
| fix-bug-max-of-negatives | no | femtoclaw | 3 | cx-old-loop | yes | 3 | 1141 | 805 | 28.101 | 24.450 | 2.253 | 84.529 | 31.978 | 86.782 |
| fix-bug-max-of-negatives | no | femtoclaw | 3 | cx-wasm | yes | 3 | 1141 | 805 | 165.000 | 169.000 | 11.000 | 560.000 | 226.000 | 571.000 |
| fix-bug-max-of-negatives | no | femtoclaw | 3 | cx-old-loop (record) | yes | 3 | 1141 | 805 | 26.861 | 25.847 | 5599.104 | 662.870 | 610.162 | 6261.974 |
| fix-bug-max-of-negatives | no | mimiclaw | 1 | c-reference | yes | 3 | 1020 | 788 | 0.384 | 0.106 | 14.843 | 5.736 | 5.246 | 20.579 |
| fix-bug-max-of-negatives | no | mimiclaw | 1 | cx-old-loop | yes | 3 | 1020 | 788 | 23.025 | 24.421 | 1.873 | 78.428 | 30.982 | 80.301 |
| fix-bug-max-of-negatives | no | mimiclaw | 1 | cx-wasm | yes | 3 | 1020 | 788 | 179.000 | 167.000 | 12.000 | 605.000 | 259.000 | 617.000 |
| fix-bug-max-of-negatives | no | mimiclaw | 1 | cx-old-loop (record) | yes | 3 | 1020 | 788 | 26.887 | 27.107 | 5227.541 | 848.176 | 794.182 | 6075.717 |
| fix-bug-max-of-negatives | no | mimiclaw | 2 | c-reference | yes | 3 | 1062 | 534 | 0.279 | 0.091 | 13.700 | 4.706 | 4.336 | 18.406 |
| fix-bug-max-of-negatives | no | mimiclaw | 2 | cx-old-loop | yes | 3 | 1062 | 534 | 24.330 | 20.589 | 1.874 | 75.132 | 30.213 | 77.006 |
| fix-bug-max-of-negatives | no | mimiclaw | 2 | cx-wasm | yes | 3 | 1062 | 534 | 198.000 | 187.000 | 13.000 | 702.000 | 317.000 | 715.000 |
| fix-bug-max-of-negatives | no | mimiclaw | 2 | cx-old-loop (record) | yes | 3 | 1062 | 534 | 24.927 | 22.414 | 3974.996 | 602.291 | 554.950 | 4577.287 |
| fix-bug-max-of-negatives | no | mimiclaw | 3 | c-reference | yes | 3 | 1070 | 731 | 0.281 | 0.086 | 13.369 | 4.955 | 4.588 | 18.324 |
| fix-bug-max-of-negatives | no | mimiclaw | 3 | cx-old-loop | yes | 3 | 1070 | 731 | 22.707 | 23.158 | 1.852 | 78.385 | 32.520 | 80.237 |
| fix-bug-max-of-negatives | no | mimiclaw | 3 | cx-wasm | yes | 3 | 1070 | 731 | 146.000 | 148.000 | 11.000 | 541.000 | 247.000 | 552.000 |
| fix-bug-max-of-negatives | no | mimiclaw | 3 | cx-old-loop (record) | yes | 3 | 1070 | 731 | 45.207 | 52.804 | 5107.235 | 1214.487 | 1116.476 | 6321.722 |
| fix-bug-max-of-negatives | no | pi | 1 | pi-cli (record) | yes | 4 | 10 | 580 | 0.000 | 0.000 | 4581.363 | 1261.332 | 1261.332 | 5842.695 |
| fix-bug-max-of-negatives | no | pi | 2 | pi-cli (record) | yes | 3 | 8 | 401 | 0.000 | 0.000 | 4254.545 | 3248.616 | 3248.616 | 7503.161 |
| fix-bug-max-of-negatives | no | pi | 3 | pi-cli (record) | yes | 4 | 10 | 661 | 0.000 | 0.000 | 5674.920 | 2436.256 | 2436.256 | 8111.176 |
| fix-bug-remove-debug-print | no | femtoclaw | 1 | c-reference | yes | 3 | 753 | 227 | 0.328 | 0.072 | 14.908 | 5.962 | 5.562 | 20.870 |
| fix-bug-remove-debug-print | no | femtoclaw | 1 | cx-old-loop | yes | 3 | 753 | 227 | 33.463 | 14.108 | 1.932 | 65.861 | 18.290 | 67.793 |
| fix-bug-remove-debug-print | no | femtoclaw | 1 | cx-wasm | yes | 3 | 753 | 227 | 164.000 | 81.000 | 10.000 | 397.000 | 152.000 | 407.000 |
| fix-bug-remove-debug-print | no | femtoclaw | 1 | cx-old-loop (record) | yes | 3 | 753 | 227 | 43.435 | 28.485 | 2879.987 | 767.196 | 695.276 | 3647.183 |
| fix-bug-remove-debug-print | no | femtoclaw | 2 | c-reference | yes | 3 | 753 | 218 | 0.417 | 0.101 | 14.591 | 6.499 | 5.981 | 21.090 |
| fix-bug-remove-debug-print | no | femtoclaw | 2 | cx-old-loop | yes | 3 | 753 | 218 | 25.883 | 13.198 | 1.815 | 55.365 | 16.284 | 57.180 |
| fix-bug-remove-debug-print | no | femtoclaw | 2 | cx-wasm | yes | 3 | 753 | 218 | 169.000 | 93.000 | 8.000 | 400.000 | 138.000 | 408.000 |
| fix-bug-remove-debug-print | no | femtoclaw | 2 | cx-old-loop (record) | yes | 3 | 753 | 218 | 40.130 | 26.912 | 2716.832 | 779.426 | 712.384 | 3496.258 |
| fix-bug-remove-debug-print | no | femtoclaw | 3 | c-reference | yes | 3 | 753 | 227 | 0.293 | 0.107 | 16.026 | 5.603 | 5.203 | 21.629 |
| fix-bug-remove-debug-print | no | femtoclaw | 3 | cx-old-loop | yes | 3 | 753 | 227 | 25.544 | 11.947 | 1.630 | 53.603 | 16.112 | 55.233 |
| fix-bug-remove-debug-print | no | femtoclaw | 3 | cx-wasm | yes | 3 | 753 | 227 | 176.000 | 80.000 | 9.000 | 407.000 | 151.000 | 416.000 |
| fix-bug-remove-debug-print | no | femtoclaw | 3 | cx-old-loop (record) | yes | 3 | 753 | 227 | 32.562 | 18.913 | 2652.291 | 566.410 | 514.935 | 3218.701 |
| fix-bug-remove-debug-print | no | mimiclaw | 1 | c-reference | yes | 3 | 753 | 218 | 0.262 | 0.092 | 16.596 | 4.717 | 4.363 | 21.313 |
| fix-bug-remove-debug-print | no | mimiclaw | 1 | cx-old-loop | yes | 3 | 753 | 218 | 23.124 | 12.649 | 1.710 | 51.905 | 16.132 | 53.615 |
| fix-bug-remove-debug-print | no | mimiclaw | 1 | cx-wasm | yes | 3 | 753 | 218 | 156.000 | 90.000 | 9.000 | 389.000 | 143.000 | 398.000 |
| fix-bug-remove-debug-print | no | mimiclaw | 1 | cx-old-loop (record) | yes | 3 | 753 | 218 | 27.326 | 17.624 | 3827.380 | 507.763 | 462.813 | 4335.143 |
| fix-bug-remove-debug-print | no | mimiclaw | 2 | c-reference | yes | 3 | 753 | 229 | 0.289 | 0.087 | 14.240 | 5.686 | 5.310 | 19.926 |
| fix-bug-remove-debug-print | no | mimiclaw | 2 | cx-old-loop | yes | 3 | 753 | 229 | 22.895 | 12.233 | 1.574 | 51.060 | 15.932 | 52.634 |
| fix-bug-remove-debug-print | no | mimiclaw | 2 | cx-wasm | yes | 3 | 753 | 229 | 151.000 | 95.000 | 10.000 | 385.000 | 139.000 | 395.000 |
| fix-bug-remove-debug-print | no | mimiclaw | 2 | cx-old-loop (record) | yes | 3 | 753 | 229 | 25.098 | 15.916 | 3378.798 | 494.892 | 453.878 | 3873.690 |
| fix-bug-remove-debug-print | no | mimiclaw | 3 | c-reference | yes | 3 | 753 | 271 | 0.318 | 0.102 | 21.611 | 6.039 | 5.619 | 27.650 |
| fix-bug-remove-debug-print | no | mimiclaw | 3 | cx-old-loop | yes | 3 | 753 | 271 | 25.388 | 14.812 | 1.675 | 56.699 | 16.499 | 58.374 |
| fix-bug-remove-debug-print | no | mimiclaw | 3 | cx-wasm | yes | 3 | 753 | 271 | 200.000 | 129.000 | 13.000 | 495.000 | 166.000 | 508.000 |
| fix-bug-remove-debug-print | no | mimiclaw | 3 | cx-old-loop (record) | yes | 3 | 753 | 271 | 27.822 | 22.880 | 4002.943 | 521.037 | 470.335 | 4523.980 |
| fix-bug-remove-debug-print | no | pi | 1 | pi-cli (record) | yes | 4 | 10 | 394 | 0.000 | 0.000 | 3884.163 | 1128.512 | 1128.512 | 5012.675 |
| fix-bug-remove-debug-print | no | pi | 2 | pi-cli (record) | yes | 4 | 10 | 375 | 0.000 | 0.000 | 4065.921 | 1127.555 | 1127.555 | 5193.476 |
| fix-bug-remove-debug-print | no | pi | 3 | pi-cli (record) | yes | 4 | 10 | 364 | 0.000 | 0.000 | 4518.807 | 862.640 | 862.640 | 5381.447 |
| fix-bug-sum-off-by-one | no | femtoclaw | 1 | c-reference | yes | 3 | 836 | 379 | 0.321 | 0.107 | 13.461 | 4.855 | 4.427 | 18.316 |
| fix-bug-sum-off-by-one | no | femtoclaw | 1 | cx-old-loop | yes | 3 | 836 | 379 | 26.813 | 16.244 | 1.761 | 63.500 | 20.443 | 65.261 |
| fix-bug-sum-off-by-one | no | femtoclaw | 1 | cx-wasm | yes | 3 | 836 | 379 | 177.000 | 104.000 | 10.000 | 437.000 | 156.000 | 447.000 |
| fix-bug-sum-off-by-one | no | femtoclaw | 1 | cx-old-loop (record) | yes | 3 | 836 | 379 | 30.189 | 32.129 | 3460.565 | 1030.090 | 967.772 | 4490.655 |
| fix-bug-sum-off-by-one | no | femtoclaw | 2 | c-reference | yes | 3 | 838 | 365 | 0.349 | 0.089 | 14.949 | 6.357 | 5.919 | 21.306 |
| fix-bug-sum-off-by-one | no | femtoclaw | 2 | cx-old-loop | yes | 3 | 838 | 365 | 26.591 | 17.251 | 1.760 | 64.727 | 20.885 | 66.487 |
| fix-bug-sum-off-by-one | no | femtoclaw | 2 | cx-wasm | yes | 3 | 838 | 365 | 160.000 | 107.000 | 9.000 | 438.000 | 171.000 | 447.000 |
| fix-bug-sum-off-by-one | no | femtoclaw | 2 | cx-old-loop (record) | yes | 3 | 838 | 365 | 53.528 | 34.045 | 3521.361 | 911.126 | 823.553 | 4432.487 |
| fix-bug-sum-off-by-one | no | femtoclaw | 3 | c-reference | yes | 3 | 836 | 371 | 0.324 | 0.091 | 17.503 | 6.607 | 6.192 | 24.110 |
| fix-bug-sum-off-by-one | no | femtoclaw | 3 | cx-old-loop | yes | 3 | 836 | 371 | 35.356 | 18.148 | 2.267 | 74.936 | 21.432 | 77.203 |
| fix-bug-sum-off-by-one | no | femtoclaw | 3 | cx-wasm | yes | 3 | 836 | 371 | 200.000 | 122.000 | 9.000 | 506.000 | 184.000 | 515.000 |
| fix-bug-sum-off-by-one | no | femtoclaw | 3 | cx-old-loop (record) | yes | 3 | 836 | 371 | 35.507 | 18.597 | 3412.740 | 706.424 | 652.320 | 4119.164 |
| fix-bug-sum-off-by-one | no | mimiclaw | 1 | c-reference | yes | 3 | 838 | 374 | 0.333 | 0.075 | 15.240 | 5.914 | 5.506 | 21.154 |
| fix-bug-sum-off-by-one | no | mimiclaw | 1 | cx-old-loop | yes | 3 | 838 | 374 | 23.286 | 18.793 | 1.538 | 63.009 | 20.930 | 64.547 |
| fix-bug-sum-off-by-one | no | mimiclaw | 1 | cx-wasm | yes | 3 | 838 | 374 | 252.000 | 151.000 | 16.000 | 592.000 | 189.000 | 608.000 |
| fix-bug-sum-off-by-one | no | mimiclaw | 1 | cx-old-loop (record) | yes | 3 | 838 | 374 | 32.730 | 23.351 | 4127.464 | 537.716 | 481.635 | 4665.180 |
| fix-bug-sum-off-by-one | no | mimiclaw | 2 | c-reference | yes | 3 | 838 | 384 | 0.275 | 0.071 | 15.835 | 6.238 | 5.892 | 22.073 |
| fix-bug-sum-off-by-one | no | mimiclaw | 2 | cx-old-loop | yes | 3 | 838 | 384 | 24.569 | 16.916 | 1.571 | 61.879 | 20.394 | 63.450 |
| fix-bug-sum-off-by-one | no | mimiclaw | 2 | cx-wasm | yes | 3 | 838 | 384 | 187.000 | 144.000 | 10.000 | 565.000 | 234.000 | 575.000 |
| fix-bug-sum-off-by-one | no | mimiclaw | 2 | cx-old-loop (record) | yes | 3 | 838 | 384 | 29.105 | 19.047 | 3991.113 | 558.331 | 510.179 | 4549.444 |
| fix-bug-sum-off-by-one | no | mimiclaw | 3 | c-reference | yes | 3 | 838 | 376 | 0.290 | 0.074 | 14.692 | 6.052 | 5.688 | 20.744 |
| fix-bug-sum-off-by-one | no | mimiclaw | 3 | cx-old-loop | yes | 3 | 838 | 376 | 30.036 | 18.938 | 2.068 | 68.732 | 19.758 | 70.800 |
| fix-bug-sum-off-by-one | no | mimiclaw | 3 | cx-wasm | yes | 3 | 838 | 376 | 163.000 | 114.000 | 8.000 | 842.000 | 565.000 | 850.000 |
| fix-bug-sum-off-by-one | no | mimiclaw | 3 | cx-old-loop (record) | yes | 3 | 838 | 376 | 33.294 | 28.844 | 3946.906 | 561.764 | 499.626 | 4508.670 |
| fix-bug-sum-off-by-one | no | pi | 1 | pi-cli (record) | yes | 3 | 8 | 320 | 0.000 | 0.000 | 3510.933 | 875.954 | 875.954 | 4386.887 |
| fix-bug-sum-off-by-one | no | pi | 2 | pi-cli (record) | yes | 3 | 8 | 318 | 0.000 | 0.000 | 3063.267 | 892.755 | 892.755 | 3956.022 |
| fix-bug-sum-off-by-one | no | pi | 3 | pi-cli (record) | yes | 3 | 8 | 307 | 0.000 | 0.000 | 2854.854 | 880.972 | 880.972 | 3735.826 |
| fix-bug-three-bugs-two-files | no | femtoclaw | 1 | c-reference | yes | 3 | 2313 | 1821 | 0.370 | 0.081 | 14.025 | 6.130 | 5.679 | 20.155 |
| fix-bug-three-bugs-two-files | no | femtoclaw | 1 | cx-old-loop | yes | 3 | 2313 | 1821 | 27.668 | 38.566 | 3.089 | 119.901 | 53.667 | 122.990 |
| fix-bug-three-bugs-two-files | no | femtoclaw | 1 | cx-wasm | yes | 3 | 2313 | 1821 | 349.000 | 375.000 | 27.000 | 1403.000 | 679.000 | 1430.000 |
| fix-bug-three-bugs-two-files | no | femtoclaw | 1 | cx-old-loop (record) | yes | 3 | 2313 | 1821 | 37.966 | 51.540 | 8595.018 | 1694.618 | 1605.112 | 10289.636 |
| fix-bug-three-bugs-two-files | no | femtoclaw | 2 | c-reference | yes | 3 | 2251 | 1853 | 0.363 | 0.104 | 14.898 | 6.027 | 5.560 | 20.925 |
| fix-bug-three-bugs-two-files | no | femtoclaw | 2 | cx-old-loop | yes | 3 | 2251 | 1853 | 26.351 | 37.902 | 3.770 | 130.541 | 66.288 | 134.311 |
| fix-bug-three-bugs-two-files | no | femtoclaw | 2 | cx-wasm | yes | 3 | 2251 | 1853 | 184.000 | 273.000 | 14.000 | 927.000 | 470.000 | 941.000 |
| fix-bug-three-bugs-two-files | no | femtoclaw | 2 | cx-old-loop (record) | yes | 3 | 2251 | 1853 | 67.188 | 122.191 | 9929.153 | 2010.322 | 1820.943 | 11939.475 |
| fix-bug-three-bugs-two-files | no | femtoclaw | 3 | c-reference | yes | 3 | 2200 | 1812 | 0.372 | 0.091 | 13.898 | 7.206 | 6.743 | 21.104 |
| fix-bug-three-bugs-two-files | no | femtoclaw | 3 | cx-old-loop | yes | 3 | 2200 | 1812 | 27.951 | 42.004 | 3.199 | 122.101 | 52.146 | 125.300 |
| fix-bug-three-bugs-two-files | no | femtoclaw | 3 | cx-wasm | yes | 3 | 2200 | 1812 | 219.000 | 284.000 | 15.000 | 970.000 | 467.000 | 985.000 |
| fix-bug-three-bugs-two-files | no | femtoclaw | 3 | cx-old-loop (record) | yes | 3 | 2200 | 1812 | 83.773 | 118.076 | 10037.401 | 2099.934 | 1898.085 | 12137.335 |
| fix-bug-three-bugs-two-files | no | mimiclaw | 1 | c-reference | yes | 3 | 2126 | 2021 | 0.296 | 0.099 | 14.252 | 5.698 | 5.303 | 19.950 |
| fix-bug-three-bugs-two-files | no | mimiclaw | 1 | cx-old-loop | yes | 3 | 2126 | 2021 | 22.176 | 40.027 | 3.145 | 117.219 | 55.016 | 120.364 |
| fix-bug-three-bugs-two-files | no | mimiclaw | 1 | cx-wasm | yes | 3 | 2126 | 2021 | 532.000 | 684.000 | 41.000 | 2315.000 | 1099.000 | 2356.000 |
| fix-bug-three-bugs-two-files | no | mimiclaw | 1 | cx-old-loop (record) | yes | 3 | 2126 | 2021 | 93.850 | 161.182 | 11620.120 | 1810.593 | 1555.561 | 13430.713 |
| fix-bug-three-bugs-two-files | no | mimiclaw | 2 | c-reference | yes | 3 | 2241 | 2180 | 0.325 | 0.113 | 15.521 | 5.332 | 4.894 | 20.853 |
| fix-bug-three-bugs-two-files | no | mimiclaw | 2 | cx-old-loop | yes | 3 | 2241 | 2180 | 23.965 | 40.291 | 3.320 | 116.409 | 52.153 | 119.729 |
| fix-bug-three-bugs-two-files | no | mimiclaw | 2 | cx-wasm | yes | 3 | 2241 | 2180 | 206.000 | 430.000 | 23.000 | 1108.000 | 472.000 | 1131.000 |
| fix-bug-three-bugs-two-files | no | mimiclaw | 2 | cx-old-loop (record) | yes | 3 | 2241 | 2180 | 41.023 | 50.280 | 11204.573 | 864.426 | 773.123 | 12068.999 |
| fix-bug-three-bugs-two-files | no | mimiclaw | 3 | c-reference | yes | 3 | 2136 | 1777 | 0.336 | 0.118 | 13.093 | 6.857 | 6.403 | 19.950 |
| fix-bug-three-bugs-two-files | no | mimiclaw | 3 | cx-old-loop | yes | 3 | 2136 | 1777 | 22.948 | 38.338 | 3.488 | 114.474 | 53.188 | 117.962 |
| fix-bug-three-bugs-two-files | no | mimiclaw | 3 | cx-wasm | yes | 3 | 2136 | 1777 | 292.000 | 458.000 | 37.000 | 1309.000 | 559.000 | 1346.000 |
| fix-bug-three-bugs-two-files | no | mimiclaw | 3 | cx-old-loop (record) | yes | 3 | 2136 | 1777 | 40.551 | 47.206 | 9543.799 | 828.252 | 740.495 | 10372.051 |
| fix-bug-three-bugs-two-files | no | pi | 1 | pi-cli (record) | yes | 3 | 8 | 1909 | 0.000 | 0.000 | 10257.828 | 1061.993 | 1061.993 | 11319.821 |
| fix-bug-three-bugs-two-files | no | pi | 2 | pi-cli (record) | yes | 3 | 8 | 1804 | 0.000 | 0.000 | 9294.293 | 871.410 | 871.410 | 10165.703 |
| fix-bug-three-bugs-two-files | no | pi | 3 | pi-cli (record) | yes | 4 | 10 | 2292 | 0.000 | 0.000 | 11674.704 | 905.053 | 905.053 | 12579.757 |
| follow-instructions-aligned-table | no | femtoclaw | 1 | c-reference | no | 5 | 1781 | 1369 | 0.479 | 0.132 | 22.568 | 13.089 | 12.478 | 35.657 |
| follow-instructions-aligned-table | no | femtoclaw | 1 | cx-old-loop | no | 5 | 1781 | 1369 | 43.479 | 44.389 | 2.582 | 123.513 | 35.645 | 126.095 |
| follow-instructions-aligned-table | no | femtoclaw | 1 | cx-wasm | no | 5 | 1781 | 1369 | 358.000 | 341.000 | 18.000 | 1008.000 | 309.000 | 1026.000 |
| follow-instructions-aligned-table | no | femtoclaw | 1 | cx-old-loop (record) | no | 5 | 1781 | 1369 | 45.302 | 46.495 | 8983.451 | 1173.949 | 1082.152 | 10157.400 |
| follow-instructions-aligned-table | no | femtoclaw | 2 | c-reference | no | 4 | 1398 | 1321 | 0.400 | 0.090 | 18.975 | 8.996 | 8.506 | 27.971 |
| follow-instructions-aligned-table | no | femtoclaw | 2 | cx-old-loop | no | 4 | 1398 | 1321 | 34.954 | 38.978 | 1.623 | 106.731 | 32.799 | 108.354 |
| follow-instructions-aligned-table | no | femtoclaw | 2 | cx-wasm | no | 4 | 1398 | 1321 | 233.000 | 270.000 | 8.000 | 771.000 | 268.000 | 779.000 |
| follow-instructions-aligned-table | no | femtoclaw | 2 | cx-old-loop (record) | no | 4 | 1398 | 1321 | 56.719 | 66.261 | 8633.255 | 1022.793 | 899.813 | 9656.048 |
| follow-instructions-aligned-table | no | femtoclaw | 3 | c-reference | no | 3 | 1098 | 925 | 0.355 | 0.096 | 13.699 | 12.830 | 12.379 | 26.529 |
| follow-instructions-aligned-table | no | femtoclaw | 3 | cx-old-loop | no | 3 | 1098 | 925 | 28.410 | 30.234 | 1.647 | 103.124 | 44.480 | 104.771 |
| follow-instructions-aligned-table | no | femtoclaw | 3 | cx-wasm | no | 3 | 1098 | 925 | 178.000 | 194.000 | 10.000 | 658.000 | 286.000 | 668.000 |
| follow-instructions-aligned-table | no | femtoclaw | 3 | cx-old-loop (record) | no | 3 | 1098 | 925 | 27.857 | 31.120 | 5877.373 | 740.355 | 681.378 | 6617.728 |
| follow-instructions-aligned-table | no | mimiclaw | 1 | c-reference | no | 4 | 1346 | 1343 | 0.353 | 0.120 | 17.978 | 9.579 | 9.106 | 27.557 |
| follow-instructions-aligned-table | no | mimiclaw | 1 | cx-old-loop | no | 4 | 1346 | 1343 | 31.109 | 38.094 | 2.159 | 106.756 | 37.553 | 108.915 |
| follow-instructions-aligned-table | no | mimiclaw | 1 | cx-wasm | no | 4 | 1346 | 1343 | 241.000 | 275.000 | 14.000 | 820.000 | 304.000 | 834.000 |
| follow-instructions-aligned-table | no | mimiclaw | 1 | cx-old-loop (record) | no | 4 | 1346 | 1343 | 30.849 | 44.687 | 7824.800 | 891.735 | 816.199 | 8716.535 |
| follow-instructions-aligned-table | no | mimiclaw | 2 | c-reference | no | 5 | 1817 | 1532 | 0.477 | 0.160 | 24.459 | 14.089 | 13.452 | 38.548 |
| follow-instructions-aligned-table | no | mimiclaw | 2 | cx-old-loop | no | 5 | 1817 | 1532 | 38.716 | 47.308 | 2.650 | 124.365 | 38.341 | 127.015 |
| follow-instructions-aligned-table | no | mimiclaw | 2 | cx-wasm | no | 5 | 1817 | 1532 | 247.000 | 323.000 | 13.000 | 870.000 | 300.000 | 883.000 |
| follow-instructions-aligned-table | no | mimiclaw | 2 | cx-old-loop (record) | no | 5 | 1817 | 1532 | 83.933 | 73.400 | 9688.686 | 1202.260 | 1044.927 | 10890.946 |
| follow-instructions-aligned-table | no | mimiclaw | 3 | c-reference | no | 3 | 869 | 969 | 0.290 | 0.084 | 13.649 | 8.138 | 7.764 | 21.787 |
| follow-instructions-aligned-table | no | mimiclaw | 3 | cx-old-loop | no | 3 | 869 | 969 | 24.863 | 34.384 | 2.002 | 92.244 | 32.997 | 94.246 |
| follow-instructions-aligned-table | no | mimiclaw | 3 | cx-wasm | no | 3 | 869 | 969 | 149.000 | 190.000 | 11.000 | 603.000 | 264.000 | 614.000 |
| follow-instructions-aligned-table | no | mimiclaw | 3 | cx-old-loop (record) | no | 3 | 869 | 969 | 24.830 | 31.737 | 6319.517 | 663.791 | 607.224 | 6983.308 |
| follow-instructions-aligned-table | no | pi | 1 | pi-cli (record) | no | 8 | 18 | 2041 | 0.000 | 0.000 | 11376.247 | 925.879 | 925.879 | 12302.126 |
| follow-instructions-aligned-table | no | pi | 2 | pi-cli (record) | no | 6 | 14 | 1229 | 0.000 | 0.000 | 7655.601 | 860.859 | 860.859 | 8516.460 |
| follow-instructions-aligned-table | no | pi | 3 | pi-cli (record) | no | 6 | 14 | 1379 | 0.000 | 0.000 | 7779.822 | 887.453 | 887.453 | 8667.275 |
| follow-instructions-change-version-only | no | femtoclaw | 1 | c-reference | yes | 3 | 837 | 248 | 0.291 | 0.082 | 14.339 | 4.847 | 4.474 | 19.186 |
| follow-instructions-change-version-only | no | femtoclaw | 1 | cx-old-loop | yes | 3 | 837 | 248 | 25.387 | 12.304 | 1.596 | 58.655 | 20.964 | 60.251 |
| follow-instructions-change-version-only | no | femtoclaw | 1 | cx-wasm | yes | 3 | 837 | 248 | 220.000 | 112.000 | 13.000 | 554.000 | 222.000 | 567.000 |
| follow-instructions-change-version-only | no | femtoclaw | 1 | cx-old-loop (record) | yes | 3 | 837 | 248 | 28.676 | 13.905 | 2764.971 | 566.659 | 524.078 | 3331.630 |
| follow-instructions-change-version-only | no | femtoclaw | 2 | c-reference | yes | 3 | 837 | 269 | 0.328 | 0.081 | 14.822 | 5.329 | 4.920 | 20.151 |
| follow-instructions-change-version-only | no | femtoclaw | 2 | cx-old-loop | yes | 3 | 837 | 269 | 32.570 | 21.907 | 2.007 | 76.103 | 21.626 | 78.110 |
| follow-instructions-change-version-only | no | femtoclaw | 2 | cx-wasm | yes | 3 | 837 | 269 | 182.000 | 133.000 | 12.000 | 536.000 | 221.000 | 548.000 |
| follow-instructions-change-version-only | no | femtoclaw | 2 | cx-old-loop (record) | yes | 3 | 837 | 269 | 26.988 | 16.067 | 3089.812 | 568.088 | 525.033 | 3657.900 |
| follow-instructions-change-version-only | no | femtoclaw | 3 | c-reference | yes | 3 | 837 | 295 | 0.391 | 0.090 | 14.197 | 5.895 | 5.414 | 20.092 |
| follow-instructions-change-version-only | no | femtoclaw | 3 | cx-old-loop | yes | 3 | 837 | 295 | 26.200 | 15.790 | 1.700 | 65.209 | 23.219 | 66.909 |
| follow-instructions-change-version-only | no | femtoclaw | 3 | cx-wasm | yes | 3 | 837 | 295 | 199.000 | 150.000 | 12.000 | 575.000 | 226.000 | 587.000 |
| follow-instructions-change-version-only | no | femtoclaw | 3 | cx-old-loop (record) | yes | 3 | 837 | 295 | 26.513 | 16.271 | 2935.103 | 569.004 | 526.220 | 3504.107 |
| follow-instructions-change-version-only | no | mimiclaw | 1 | c-reference | yes | 3 | 837 | 302 | 0.346 | 0.105 | 14.109 | 6.620 | 6.169 | 20.729 |
| follow-instructions-change-version-only | no | mimiclaw | 1 | cx-old-loop | yes | 3 | 837 | 302 | 23.071 | 16.959 | 1.748 | 60.433 | 20.403 | 62.181 |
| follow-instructions-change-version-only | no | mimiclaw | 1 | cx-wasm | yes | 3 | 837 | 302 | 168.000 | 131.000 | 13.000 | 499.000 | 200.000 | 512.000 |
| follow-instructions-change-version-only | no | mimiclaw | 1 | cx-old-loop (record) | yes | 3 | 837 | 302 | 22.945 | 15.587 | 3308.408 | 514.332 | 475.800 | 3822.740 |
| follow-instructions-change-version-only | no | mimiclaw | 2 | c-reference | yes | 3 | 837 | 309 | 0.284 | 0.089 | 16.989 | 6.101 | 5.728 | 23.090 |
| follow-instructions-change-version-only | no | mimiclaw | 2 | cx-old-loop | yes | 3 | 837 | 309 | 29.403 | 15.986 | 1.893 | 69.107 | 23.718 | 71.000 |
| follow-instructions-change-version-only | no | mimiclaw | 2 | cx-wasm | yes | 3 | 837 | 309 | 151.000 | 116.000 | 12.000 | 452.000 | 185.000 | 464.000 |
| follow-instructions-change-version-only | no | mimiclaw | 2 | cx-old-loop (record) | yes | 3 | 837 | 309 | 25.269 | 17.783 | 3173.490 | 496.374 | 453.322 | 3669.864 |
| follow-instructions-change-version-only | no | mimiclaw | 3 | c-reference | yes | 3 | 837 | 318 | 0.286 | 0.065 | 13.936 | 6.851 | 6.500 | 20.787 |
| follow-instructions-change-version-only | no | mimiclaw | 3 | cx-old-loop | yes | 3 | 837 | 318 | 22.829 | 15.964 | 1.655 | 58.967 | 20.174 | 60.622 |
| follow-instructions-change-version-only | no | mimiclaw | 3 | cx-wasm | yes | 3 | 837 | 318 | 151.000 | 101.000 | 9.000 | 418.000 | 166.000 | 427.000 |
| follow-instructions-change-version-only | no | mimiclaw | 3 | cx-old-loop (record) | yes | 3 | 837 | 318 | 24.484 | 18.008 | 3865.811 | 555.468 | 512.976 | 4421.279 |
| follow-instructions-change-version-only | no | pi | 1 | pi-cli (record) | yes | 3 | 8 | 224 | 0.000 | 0.000 | 3226.085 | 838.218 | 838.218 | 4064.303 |
| follow-instructions-change-version-only | no | pi | 2 | pi-cli (record) | yes | 3 | 8 | 228 | 0.000 | 0.000 | 2933.594 | 847.002 | 847.002 | 3780.596 |
| follow-instructions-change-version-only | no | pi | 3 | pi-cli (record) | yes | 3 | 8 | 228 | 0.000 | 0.000 | 2704.972 | 850.346 | 850.346 | 3555.318 |
| follow-instructions-clamp-signature | no | femtoclaw | 1 | c-reference | yes | 3 | 1392 | 1071 | 0.308 | 0.103 | 15.992 | 6.074 | 5.663 | 22.066 |
| follow-instructions-clamp-signature | no | femtoclaw | 1 | cx-old-loop | yes | 3 | 1392 | 1071 | 25.976 | 27.638 | 1.987 | 88.215 | 34.601 | 90.202 |
| follow-instructions-clamp-signature | no | femtoclaw | 1 | cx-wasm | yes | 3 | 1392 | 1071 | 165.000 | 173.000 | 11.000 | 589.000 | 251.000 | 600.000 |
| follow-instructions-clamp-signature | no | femtoclaw | 1 | cx-old-loop (record) | yes | 3 | 1392 | 1071 | 27.707 | 34.474 | 6925.401 | 681.829 | 619.648 | 7607.230 |
| follow-instructions-clamp-signature | no | femtoclaw | 2 | c-reference | yes | 5 | 2898 | 1483 | 0.513 | 0.171 | 24.233 | 13.491 | 12.807 | 37.724 |
| follow-instructions-clamp-signature | no | femtoclaw | 2 | cx-old-loop | yes | 5 | 2898 | 1483 | 44.106 | 45.437 | 3.439 | 127.998 | 38.455 | 131.437 |
| follow-instructions-clamp-signature | no | femtoclaw | 2 | cx-wasm | yes | 5 | 2898 | 1483 | 248.000 | 259.000 | 15.000 | 756.000 | 249.000 | 771.000 |
| follow-instructions-clamp-signature | no | femtoclaw | 2 | cx-old-loop (record) | yes | 5 | 2898 | 1483 | 58.811 | 48.769 | 10947.763 | 1216.731 | 1109.151 | 12164.494 |
| follow-instructions-clamp-signature | no | femtoclaw | 3 | c-reference | yes | 3 | 1638 | 1184 | 0.371 | 0.075 | 15.359 | 6.308 | 5.862 | 21.667 |
| follow-instructions-clamp-signature | no | femtoclaw | 3 | cx-old-loop | yes | 3 | 1638 | 1184 | 26.795 | 31.444 | 2.365 | 96.053 | 37.814 | 98.418 |
| follow-instructions-clamp-signature | no | femtoclaw | 3 | cx-wasm | yes | 3 | 1638 | 1184 | 182.000 | 200.000 | 14.000 | 690.000 | 308.000 | 704.000 |
| follow-instructions-clamp-signature | no | femtoclaw | 3 | cx-old-loop (record) | yes | 3 | 1638 | 1184 | 26.361 | 31.646 | 7664.208 | 949.524 | 891.517 | 8613.732 |
| follow-instructions-clamp-signature | no | mimiclaw | 1 | c-reference | yes | 3 | 1584 | 996 | 0.288 | 0.100 | 13.844 | 4.617 | 4.229 | 18.461 |
| follow-instructions-clamp-signature | no | mimiclaw | 1 | cx-old-loop | yes | 3 | 1584 | 996 | 22.254 | 27.613 | 2.000 | 89.282 | 39.415 | 91.282 |
| follow-instructions-clamp-signature | no | mimiclaw | 1 | cx-wasm | yes | 3 | 1584 | 996 | 151.000 | 175.000 | 9.000 | 632.000 | 306.000 | 641.000 |
| follow-instructions-clamp-signature | no | mimiclaw | 1 | cx-old-loop (record) | yes | 3 | 1584 | 996 | 41.092 | 66.104 | 6332.426 | 1324.904 | 1217.708 | 7657.330 |
| follow-instructions-clamp-signature | no | mimiclaw | 2 | c-reference | yes | 3 | 1592 | 1000 | 0.316 | 0.094 | 15.167 | 7.418 | 7.008 | 22.585 |
| follow-instructions-clamp-signature | no | mimiclaw | 2 | cx-old-loop | yes | 3 | 1592 | 1000 | 23.813 | 28.777 | 2.165 | 89.291 | 36.701 | 91.456 |
| follow-instructions-clamp-signature | no | mimiclaw | 2 | cx-wasm | yes | 3 | 1592 | 1000 | 175.000 | 159.000 | 12.000 | 630.000 | 296.000 | 642.000 |
| follow-instructions-clamp-signature | no | mimiclaw | 2 | cx-old-loop (record) | yes | 3 | 1592 | 1000 | 65.821 | 74.887 | 6454.965 | 1410.698 | 1269.990 | 7865.663 |
| follow-instructions-clamp-signature | no | mimiclaw | 3 | c-reference | yes | 3 | 1392 | 882 | 0.280 | 0.095 | 13.839 | 5.041 | 4.666 | 18.880 |
| follow-instructions-clamp-signature | no | mimiclaw | 3 | cx-old-loop | yes | 3 | 1392 | 882 | 22.958 | 25.843 | 1.986 | 87.390 | 38.589 | 89.376 |
| follow-instructions-clamp-signature | no | mimiclaw | 3 | cx-wasm | yes | 3 | 1392 | 882 | 170.000 | 205.000 | 12.000 | 681.000 | 306.000 | 693.000 |
| follow-instructions-clamp-signature | no | mimiclaw | 3 | cx-old-loop (record) | yes | 3 | 1392 | 882 | 25.264 | 38.639 | 5632.044 | 673.985 | 610.082 | 6306.029 |
| follow-instructions-clamp-signature | no | pi | 1 | pi-cli (record) | yes | 4 | 10 | 784 | 0.000 | 0.000 | 4488.070 | 809.597 | 809.597 | 5297.667 |
| follow-instructions-clamp-signature | no | pi | 2 | pi-cli (record) | yes | 4 | 10 | 808 | 0.000 | 0.000 | 4687.483 | 1721.803 | 1721.803 | 6409.286 |
| follow-instructions-clamp-signature | no | pi | 3 | pi-cli (record) | yes | 4 | 10 | 993 | 0.000 | 0.000 | 5702.697 | 1030.107 | 1030.107 | 6732.804 |
| follow-instructions-report-from-spec | no | femtoclaw | 1 | c-reference | no | 5 | 2553 | 2318 | 0.537 | 0.152 | 23.451 | 8.533 | 7.844 | 31.984 |
| follow-instructions-report-from-spec | no | femtoclaw | 1 | cx-old-loop | no | 5 | 2553 | 2318 | 45.489 | 53.690 | 4.387 | 140.128 | 40.949 | 144.515 |
| follow-instructions-report-from-spec | no | femtoclaw | 1 | cx-wasm | no | 5 | 2553 | 2318 | 310.000 | 347.000 | 17.000 | 1011.000 | 354.000 | 1028.000 |
| follow-instructions-report-from-spec | no | femtoclaw | 1 | cx-old-loop (record) | no | 5 | 2553 | 2318 | 74.108 | 81.765 | 15379.228 | 1209.392 | 1053.519 | 16588.620 |
| follow-instructions-report-from-spec | no | femtoclaw | 2 | c-reference | no | 5 | 2723 | 2130 | 0.610 | 0.146 | 22.858 | 8.778 | 8.022 | 31.636 |
| follow-instructions-report-from-spec | no | femtoclaw | 2 | cx-old-loop | no | 5 | 2723 | 2130 | 43.248 | 50.115 | 3.387 | 137.395 | 44.032 | 140.782 |
| follow-instructions-report-from-spec | no | femtoclaw | 2 | cx-wasm | no | 5 | 2723 | 2130 | 276.000 | 303.000 | 15.000 | 888.000 | 309.000 | 903.000 |
| follow-instructions-report-from-spec | no | femtoclaw | 2 | cx-old-loop (record) | no | 5 | 2723 | 2130 | 55.897 | 54.850 | 13451.335 | 1305.136 | 1194.389 | 14756.471 |
| follow-instructions-report-from-spec | no | femtoclaw | 3 | c-reference | no | 6 | 3765 | 2621 | 0.610 | 0.180 | 28.385 | 14.778 | 13.988 | 43.163 |
| follow-instructions-report-from-spec | no | femtoclaw | 3 | cx-old-loop | no | 6 | 3765 | 2621 | 58.477 | 68.484 | 3.438 | 170.124 | 43.163 | 173.562 |
| follow-instructions-report-from-spec | no | femtoclaw | 3 | cx-wasm | no | 6 | 3765 | 2621 | 304.000 | 357.000 | 15.000 | 950.000 | 289.000 | 965.000 |
| follow-instructions-report-from-spec | no | femtoclaw | 3 | cx-old-loop (record) | no | 6 | 3765 | 2621 | 55.404 | 67.884 | 16759.831 | 1580.893 | 1457.605 | 18340.724 |
| follow-instructions-report-from-spec | no | mimiclaw | 1 | c-reference | no | 6 | 3698 | 1929 | 0.592 | 0.178 | 28.563 | 13.211 | 12.441 | 41.774 |
| follow-instructions-report-from-spec | no | mimiclaw | 1 | cx-old-loop | no | 6 | 3698 | 1929 | 46.336 | 53.175 | 3.560 | 135.553 | 36.042 | 139.113 |
| follow-instructions-report-from-spec | no | mimiclaw | 1 | cx-wasm | no | 6 | 3698 | 1929 | 285.000 | 325.000 | 20.000 | 909.000 | 299.000 | 929.000 |
| follow-instructions-report-from-spec | no | mimiclaw | 1 | cx-old-loop (record) | no | 6 | 3698 | 1929 | 54.559 | 71.842 | 11179.001 | 1254.156 | 1127.755 | 12433.157 |
| follow-instructions-report-from-spec | no | mimiclaw | 2 | c-reference | no | 5 | 2596 | 2161 | 0.464 | 0.146 | 23.041 | 10.392 | 9.782 | 33.433 |
| follow-instructions-report-from-spec | no | mimiclaw | 2 | cx-old-loop | no | 5 | 2596 | 2161 | 40.951 | 53.392 | 2.624 | 131.887 | 37.544 | 134.511 |
| follow-instructions-report-from-spec | no | mimiclaw | 2 | cx-wasm | no | 5 | 2596 | 2161 | 254.000 | 315.000 | 12.000 | 858.000 | 289.000 | 870.000 |
| follow-instructions-report-from-spec | no | mimiclaw | 2 | cx-old-loop (record) | no | 5 | 2596 | 2161 | 40.291 | 54.214 | 11638.974 | 1059.681 | 965.176 | 12698.655 |
| follow-instructions-report-from-spec | no | mimiclaw | 3 | c-reference | no | 5 | 3157 | 1967 | 0.548 | 0.165 | 25.808 | 18.600 | 17.887 | 44.408 |
| follow-instructions-report-from-spec | no | mimiclaw | 3 | cx-old-loop | no | 5 | 3157 | 1967 | 38.158 | 48.419 | 2.763 | 124.268 | 37.691 | 127.031 |
| follow-instructions-report-from-spec | no | mimiclaw | 3 | cx-wasm | no | 5 | 3157 | 1967 | 269.000 | 340.000 | 15.000 | 891.000 | 282.000 | 906.000 |
| follow-instructions-report-from-spec | no | mimiclaw | 3 | cx-old-loop (record) | no | 5 | 3157 | 1967 | 38.651 | 54.280 | 10734.028 | 1054.944 | 962.013 | 11788.972 |
| follow-instructions-report-from-spec | no | pi | 1 | pi-cli (record) | no | 11 | 24 | 2876 | 0.000 | 0.000 | 22644.803 | 1011.134 | 1011.134 | 23655.937 |
| follow-instructions-report-from-spec | no | pi | 2 | pi-cli (record) | no | 12 | 26 | 3237 | 0.000 | 0.000 | 23785.393 | 869.756 | 869.756 | 24655.149 |
| follow-instructions-report-from-spec | no | pi | 3 | pi-cli (record) | no | 11 | 24 | 2255 | 0.000 | 0.000 | 21698.450 | 901.242 | 901.242 | 22599.692 |
| follow-instructions-squares-csv | no | femtoclaw | 1 | c-reference | no | 4 | 1254 | 1139 | 0.389 | 0.118 | 18.264 | 9.448 | 8.941 | 27.712 |
| follow-instructions-squares-csv | no | femtoclaw | 1 | cx-old-loop | no | 4 | 1254 | 1139 | 37.019 | 36.578 | 1.669 | 107.291 | 33.694 | 108.960 |
| follow-instructions-squares-csv | no | femtoclaw | 1 | cx-wasm | no | 4 | 1254 | 1139 | 230.000 | 267.000 | 11.000 | 764.000 | 267.000 | 775.000 |
| follow-instructions-squares-csv | no | femtoclaw | 1 | cx-old-loop (record) | no | 4 | 1254 | 1139 | 39.237 | 37.322 | 8339.031 | 864.947 | 788.388 | 9203.978 |
| follow-instructions-squares-csv | no | femtoclaw | 2 | c-reference | no | 5 | 2063 | 1804 | 0.480 | 0.141 | 23.950 | 9.591 | 8.970 | 33.541 |
| follow-instructions-squares-csv | no | femtoclaw | 2 | cx-old-loop | no | 5 | 2063 | 1804 | 41.833 | 49.814 | 3.045 | 131.758 | 40.111 | 134.803 |
| follow-instructions-squares-csv | no | femtoclaw | 2 | cx-wasm | no | 5 | 2063 | 1804 | 319.000 | 358.000 | 16.000 | 1004.000 | 327.000 | 1020.000 |
| follow-instructions-squares-csv | no | femtoclaw | 2 | cx-old-loop (record) | no | 5 | 2063 | 1804 | 47.718 | 50.656 | 12416.292 | 1141.447 | 1043.073 | 13557.739 |
| follow-instructions-squares-csv | no | femtoclaw | 3 | c-reference | no | 5 | 1911 | 1413 | 0.486 | 0.141 | 22.207 | 9.418 | 8.791 | 31.625 |
| follow-instructions-squares-csv | no | femtoclaw | 3 | cx-old-loop | no | 5 | 1911 | 1413 | 43.116 | 45.140 | 2.403 | 119.222 | 30.966 | 121.625 |
| follow-instructions-squares-csv | no | femtoclaw | 3 | cx-wasm | no | 5 | 1911 | 1413 | 352.000 | 312.000 | 13.000 | 923.000 | 259.000 | 936.000 |
| follow-instructions-squares-csv | no | femtoclaw | 3 | cx-old-loop (record) | no | 5 | 1911 | 1413 | 44.910 | 46.744 | 10145.686 | 1071.867 | 980.213 | 11217.553 |
| follow-instructions-squares-csv | no | mimiclaw | 1 | c-reference | no | 3 | 1246 | 1163 | 0.286 | 0.089 | 13.640 | 10.176 | 9.801 | 23.816 |
| follow-instructions-squares-csv | no | mimiclaw | 1 | cx-old-loop | no | 3 | 1246 | 1163 | 23.695 | 31.531 | 1.930 | 90.610 | 35.384 | 92.540 |
| follow-instructions-squares-csv | no | mimiclaw | 1 | cx-wasm | no | 3 | 1246 | 1163 | 165.000 | 193.000 | 12.000 | 661.000 | 303.000 | 673.000 |
| follow-instructions-squares-csv | no | mimiclaw | 1 | cx-old-loop (record) | no | 3 | 1246 | 1163 | 24.253 | 34.951 | 6885.181 | 632.394 | 573.190 | 7517.575 |
| follow-instructions-squares-csv | no | mimiclaw | 2 | c-reference | no | 5 | 2695 | 1528 | 0.556 | 0.139 | 22.440 | 14.150 | 13.455 | 36.590 |
| follow-instructions-squares-csv | no | mimiclaw | 2 | cx-old-loop | no | 5 | 2695 | 1528 | 40.336 | 46.994 | 2.479 | 126.956 | 39.626 | 129.435 |
| follow-instructions-squares-csv | no | mimiclaw | 2 | cx-wasm | no | 5 | 2695 | 1528 | 286.000 | 313.000 | 14.000 | 910.000 | 311.000 | 924.000 |
| follow-instructions-squares-csv | no | mimiclaw | 2 | cx-old-loop (record) | no | 5 | 2695 | 1528 | 55.100 | 66.088 | 9245.257 | 2137.782 | 2016.594 | 11383.039 |
| follow-instructions-squares-csv | no | mimiclaw | 3 | c-reference | no | 6 | 2554 | 1452 | 0.542 | 0.142 | 27.088 | 14.108 | 13.424 | 41.196 |
| follow-instructions-squares-csv | no | mimiclaw | 3 | cx-old-loop | no | 6 | 2554 | 1452 | 46.604 | 49.286 | 3.092 | 135.847 | 39.957 | 138.939 |
| follow-instructions-squares-csv | no | mimiclaw | 3 | cx-wasm | no | 6 | 2554 | 1452 | 342.000 | 329.000 | 19.000 | 1012.000 | 341.000 | 1031.000 |
| follow-instructions-squares-csv | no | mimiclaw | 3 | cx-old-loop (record) | no | 6 | 2554 | 1452 | 147.435 | 258.080 | 12142.035 | 2102.626 | 1697.111 | 14244.661 |
| follow-instructions-squares-csv | no | pi | 1 | pi-cli (record) | no | 5 | 12 | 1140 | 0.000 | 0.000 | 7961.687 | 1342.892 | 1342.892 | 9304.579 |
| follow-instructions-squares-csv | no | pi | 2 | pi-cli (record) | no | 7 | 16 | 1484 | 0.000 | 0.000 | 10764.191 | 1217.839 | 1217.839 | 11982.030 |
| follow-instructions-squares-csv | no | pi | 3 | pi-cli (record) | no | 6 | 14 | 1239 | 0.000 | 0.000 | 9236.709 | 968.602 | 968.602 | 10205.311 |
| organize-files-change-setting-in-config | no | femtoclaw | 1 | c-reference | yes | 3 | 1059 | 689 | 0.322 | 0.101 | 13.141 | 5.710 | 5.287 | 18.851 |
| organize-files-change-setting-in-config | no | femtoclaw | 1 | cx-old-loop | yes | 3 | 1059 | 689 | 27.543 | 25.562 | 1.983 | 78.800 | 25.695 | 80.783 |
| organize-files-change-setting-in-config | no | femtoclaw | 1 | cx-wasm | yes | 3 | 1059 | 689 | 179.000 | 212.000 | 14.000 | 601.000 | 210.000 | 615.000 |
| organize-files-change-setting-in-config | no | femtoclaw | 1 | cx-old-loop (record) | yes | 3 | 1059 | 689 | 33.042 | 30.745 | 5400.495 | 673.017 | 609.230 | 6073.512 |
| organize-files-change-setting-in-config | no | femtoclaw | 2 | c-reference | yes | 3 | 1059 | 709 | 0.293 | 0.103 | 13.433 | 5.575 | 5.179 | 19.008 |
| organize-files-change-setting-in-config | no | femtoclaw | 2 | cx-old-loop | yes | 3 | 1059 | 709 | 26.204 | 25.818 | 1.747 | 76.601 | 24.579 | 78.348 |
| organize-files-change-setting-in-config | no | femtoclaw | 2 | cx-wasm | yes | 3 | 1059 | 709 | 193.000 | 187.000 | 11.000 | 580.000 | 200.000 | 591.000 |
| organize-files-change-setting-in-config | no | femtoclaw | 2 | cx-old-loop (record) | yes | 3 | 1059 | 709 | 30.589 | 36.460 | 5929.998 | 764.212 | 697.163 | 6694.210 |
| organize-files-change-setting-in-config | no | femtoclaw | 3 | c-reference | yes | 3 | 1059 | 632 | 0.333 | 0.076 | 14.419 | 5.373 | 4.964 | 19.792 |
| organize-files-change-setting-in-config | no | femtoclaw | 3 | cx-old-loop | yes | 3 | 1059 | 632 | 26.125 | 25.349 | 1.644 | 73.172 | 21.698 | 74.816 |
| organize-files-change-setting-in-config | no | femtoclaw | 3 | cx-wasm | yes | 3 | 1059 | 632 | 328.000 | 374.000 | 16.000 | 1099.000 | 397.000 | 1115.000 |
| organize-files-change-setting-in-config | no | femtoclaw | 3 | cx-old-loop (record) | yes | 3 | 1059 | 632 | 30.291 | 28.073 | 5328.634 | 660.403 | 602.039 | 5989.037 |
| organize-files-change-setting-in-config | no | mimiclaw | 1 | c-reference | yes | 3 | 1178 | 673 | 0.366 | 0.079 | 13.642 | 7.477 | 7.032 | 21.119 |
| organize-files-change-setting-in-config | no | mimiclaw | 1 | cx-old-loop | yes | 3 | 1178 | 673 | 22.483 | 24.633 | 1.771 | 68.063 | 20.947 | 69.834 |
| organize-files-change-setting-in-config | no | mimiclaw | 1 | cx-wasm | yes | 3 | 1178 | 673 | 394.000 | 406.000 | 21.000 | 1360.000 | 560.000 | 1381.000 |
| organize-files-change-setting-in-config | no | mimiclaw | 1 | cx-old-loop (record) | yes | 3 | 1178 | 673 | 36.885 | 53.661 | 4711.843 | 943.258 | 852.712 | 5655.101 |
| organize-files-change-setting-in-config | no | mimiclaw | 2 | c-reference | yes | 3 | 1059 | 676 | 0.278 | 0.077 | 13.278 | 5.015 | 4.660 | 18.293 |
| organize-files-change-setting-in-config | no | mimiclaw | 2 | cx-old-loop | yes | 3 | 1059 | 676 | 24.067 | 25.542 | 1.605 | 72.273 | 22.664 | 73.878 |
| organize-files-change-setting-in-config | no | mimiclaw | 2 | cx-wasm | yes | 3 | 1059 | 676 | 340.000 | 378.000 | 17.000 | 1148.000 | 430.000 | 1165.000 |
| organize-files-change-setting-in-config | no | mimiclaw | 2 | cx-old-loop (record) | yes | 3 | 1059 | 676 | 61.986 | 28.444 | 5840.040 | 737.499 | 647.069 | 6577.539 |
| organize-files-change-setting-in-config | no | mimiclaw | 3 | c-reference | yes | 3 | 1059 | 653 | 0.338 | 0.100 | 15.532 | 6.571 | 6.133 | 22.103 |
| organize-files-change-setting-in-config | no | mimiclaw | 3 | cx-old-loop | yes | 3 | 1059 | 653 | 22.656 | 24.550 | 1.629 | 66.189 | 18.983 | 67.818 |
| organize-files-change-setting-in-config | no | mimiclaw | 3 | cx-wasm | yes | 3 | 1059 | 653 | 369.000 | 475.000 | 23.000 | 1223.000 | 379.000 | 1246.000 |
| organize-files-change-setting-in-config | no | mimiclaw | 3 | cx-old-loop (record) | yes | 3 | 1059 | 653 | 32.807 | 36.726 | 6811.128 | 604.913 | 535.380 | 7416.041 |
| organize-files-change-setting-in-config | no | pi | 1 | pi-cli (record) | yes | 3 | 8 | 494 | 0.000 | 0.000 | 2970.244 | 916.025 | 916.025 | 3886.269 |
| organize-files-change-setting-in-config | no | pi | 2 | pi-cli (record) | yes | 3 | 8 | 488 | 0.000 | 0.000 | 2901.096 | 920.998 | 920.998 | 3822.094 |
| organize-files-change-setting-in-config | no | pi | 3 | pi-cli (record) | yes | 3 | 8 | 449 | 0.000 | 0.000 | 2711.170 | 893.229 | 893.229 | 3604.399 |
| organize-files-copy-template | no | femtoclaw | 1 | c-reference | yes | 4 | 1776 | 647 | 0.503 | 0.117 | 31.832 | 6.138 | 5.518 | 37.970 |
| organize-files-copy-template | no | femtoclaw | 1 | cx-old-loop | yes | 4 | 1776 | 647 | 42.567 | 24.492 | 2.391 | 89.950 | 22.891 | 92.341 |
| organize-files-copy-template | no | femtoclaw | 1 | cx-wasm | yes | 4 | 1776 | 647 | 500.000 | 341.000 | 30.000 | 1323.000 | 482.000 | 1353.000 |
| organize-files-copy-template | no | femtoclaw | 1 | cx-old-loop (record) | yes | 4 | 1776 | 647 | 39.752 | 25.800 | 5381.599 | 1161.680 | 1096.128 | 6543.279 |
| organize-files-copy-template | no | femtoclaw | 2 | c-reference | yes | 4 | 1590 | 515 | 0.381 | 0.098 | 18.552 | 5.907 | 5.428 | 24.459 |
| organize-files-copy-template | no | femtoclaw | 2 | cx-old-loop | yes | 4 | 1590 | 515 | 35.804 | 21.813 | 2.720 | 78.916 | 21.299 | 81.636 |
| organize-files-copy-template | no | femtoclaw | 2 | cx-wasm | yes | 4 | 1590 | 515 | 534.000 | 353.000 | 28.000 | 1428.000 | 541.000 | 1456.000 |
| organize-files-copy-template | no | femtoclaw | 2 | cx-old-loop (record) | yes | 4 | 1590 | 515 | 72.417 | 44.751 | 5535.916 | 1873.836 | 1756.668 | 7409.752 |
| organize-files-copy-template | no | femtoclaw | 3 | c-reference | yes | 4 | 1771 | 633 | 0.391 | 0.100 | 18.666 | 5.012 | 4.521 | 23.678 |
| organize-files-copy-template | no | femtoclaw | 3 | cx-old-loop | yes | 4 | 1771 | 633 | 35.556 | 23.483 | 2.378 | 85.277 | 26.238 | 87.655 |
| organize-files-copy-template | no | femtoclaw | 3 | cx-wasm | yes | 4 | 1771 | 633 | 434.000 | 327.000 | 33.000 | 1233.000 | 472.000 | 1266.000 |
| organize-files-copy-template | no | femtoclaw | 3 | cx-old-loop (record) | yes | 4 | 1771 | 633 | 92.821 | 55.280 | 6125.050 | 1500.434 | 1352.333 | 7625.484 |
| organize-files-copy-template | no | mimiclaw | 1 | c-reference | yes | 4 | 1774 | 613 | 0.345 | 0.087 | 19.112 | 6.511 | 6.079 | 25.623 |
| organize-files-copy-template | no | mimiclaw | 1 | cx-old-loop | yes | 4 | 1774 | 613 | 31.202 | 23.563 | 2.510 | 77.704 | 22.939 | 80.214 |
| organize-files-copy-template | no | mimiclaw | 1 | cx-wasm | yes | 4 | 1774 | 613 | 200.000 | 150.000 | 15.000 | 533.000 | 183.000 | 548.000 |
| organize-files-copy-template | no | mimiclaw | 1 | cx-old-loop (record) | yes | 4 | 1774 | 613 | 89.193 | 52.616 | 5371.029 | 1519.205 | 1377.396 | 6890.234 |
| organize-files-copy-template | no | mimiclaw | 2 | c-reference | yes | 4 | 1590 | 530 | 0.381 | 0.116 | 19.146 | 5.133 | 4.636 | 24.279 |
| organize-files-copy-template | no | mimiclaw | 2 | cx-old-loop | yes | 4 | 1590 | 530 | 33.088 | 22.813 | 2.439 | 81.133 | 25.232 | 83.572 |
| organize-files-copy-template | no | mimiclaw | 2 | cx-wasm | yes | 4 | 1590 | 530 | 417.000 | 330.000 | 26.000 | 1147.000 | 400.000 | 1173.000 |
| organize-files-copy-template | no | mimiclaw | 2 | cx-old-loop (record) | yes | 4 | 1590 | 530 | 73.215 | 56.081 | 5077.519 | 1416.768 | 1287.472 | 6494.287 |
| organize-files-copy-template | no | mimiclaw | 3 | c-reference | yes | 4 | 1771 | 597 | 0.452 | 0.122 | 19.463 | 5.642 | 5.068 | 25.105 |
| organize-files-copy-template | no | mimiclaw | 3 | cx-old-loop | yes | 4 | 1771 | 597 | 30.897 | 24.405 | 2.480 | 78.166 | 22.864 | 80.646 |
| organize-files-copy-template | no | mimiclaw | 3 | cx-wasm | yes | 4 | 1771 | 597 | 218.000 | 161.000 | 17.000 | 552.000 | 173.000 | 569.000 |
| organize-files-copy-template | no | mimiclaw | 3 | cx-old-loop (record) | yes | 4 | 1771 | 597 | 68.256 | 51.261 | 5232.267 | 1383.622 | 1264.105 | 6615.889 |
| organize-files-copy-template | no | pi | 1 | pi-cli (record) | yes | 3 | 8 | 234 | 0.000 | 0.000 | 1889.963 | 1372.166 | 1372.166 | 3262.129 |
| organize-files-copy-template | no | pi | 2 | pi-cli (record) | yes | 3 | 8 | 234 | 0.000 | 0.000 | 1932.129 | 1651.685 | 1651.685 | 3583.814 |
| organize-files-copy-template | no | pi | 3 | pi-cli (record) | yes | 3 | 8 | 234 | 0.000 | 0.000 | 1939.496 | 861.588 | 861.588 | 2801.084 |
| organize-files-move-function | no | femtoclaw | 1 | c-reference | yes | 4 | 1803 | 941 | 0.426 | 0.113 | 19.670 | 5.742 | 5.203 | 25.412 |
| organize-files-move-function | no | femtoclaw | 1 | cx-old-loop | yes | 4 | 1803 | 941 | 35.666 | 37.652 | 3.144 | 105.019 | 31.701 | 108.163 |
| organize-files-move-function | no | femtoclaw | 1 | cx-wasm | yes | 4 | 1803 | 941 | 215.000 | 189.000 | 12.000 | 624.000 | 220.000 | 636.000 |
| organize-files-move-function | no | femtoclaw | 1 | cx-old-loop (record) | yes | 4 | 1803 | 941 | 66.968 | 57.296 | 6829.618 | 925.664 | 801.400 | 7755.282 |
| organize-files-move-function | no | femtoclaw | 2 | c-reference | yes | 3 | 1059 | 774 | 0.311 | 0.109 | 14.100 | 6.069 | 5.649 | 20.169 |
| organize-files-move-function | no | femtoclaw | 2 | cx-old-loop | yes | 3 | 1059 | 774 | 25.368 | 24.908 | 1.789 | 79.868 | 29.592 | 81.657 |
| organize-files-move-function | no | femtoclaw | 2 | cx-wasm | yes | 3 | 1059 | 774 | 170.000 | 179.000 | 9.000 | 570.000 | 221.000 | 579.000 |
| organize-files-move-function | no | femtoclaw | 2 | cx-old-loop (record) | yes | 3 | 1059 | 774 | 27.201 | 32.721 | 4766.245 | 683.787 | 623.865 | 5450.032 |
| organize-files-move-function | no | femtoclaw | 3 | c-reference | yes | 3 | 1023 | 641 | 0.286 | 0.090 | 12.975 | 5.264 | 4.888 | 18.239 |
| organize-files-move-function | no | femtoclaw | 3 | cx-old-loop | yes | 3 | 1023 | 641 | 25.900 | 19.384 | 1.880 | 72.831 | 27.547 | 74.711 |
| organize-files-move-function | no | femtoclaw | 3 | cx-wasm | yes | 3 | 1023 | 641 | 188.000 | 119.000 | 9.000 | 558.000 | 251.000 | 567.000 |
| organize-files-move-function | no | femtoclaw | 3 | cx-old-loop (record) | yes | 3 | 1023 | 641 | 36.271 | 24.667 | 4071.368 | 654.620 | 593.682 | 4725.988 |
| organize-files-move-function | no | mimiclaw | 1 | c-reference | yes | 3 | 1182 | 871 | 0.295 | 0.094 | 15.496 | 5.107 | 4.718 | 20.603 |
| organize-files-move-function | no | mimiclaw | 1 | cx-old-loop | yes | 3 | 1182 | 871 | 22.251 | 27.630 | 1.889 | 78.958 | 29.077 | 80.847 |
| organize-files-move-function | no | mimiclaw | 1 | cx-wasm | yes | 3 | 1182 | 871 | 161.000 | 170.000 | 9.000 | 576.000 | 245.000 | 585.000 |
| organize-files-move-function | no | mimiclaw | 1 | cx-old-loop (record) | yes | 3 | 1182 | 871 | 23.270 | 34.241 | 6503.782 | 734.287 | 676.776 | 7238.069 |
| organize-files-move-function | no | mimiclaw | 2 | c-reference | yes | 3 | 1253 | 824 | 0.318 | 0.080 | 13.143 | 9.055 | 8.657 | 22.198 |
| organize-files-move-function | no | mimiclaw | 2 | cx-old-loop | yes | 3 | 1253 | 824 | 23.625 | 25.893 | 1.789 | 79.732 | 30.214 | 81.521 |
| organize-files-move-function | no | mimiclaw | 2 | cx-wasm | yes | 3 | 1253 | 824 | 156.000 | 161.000 | 12.000 | 559.000 | 242.000 | 571.000 |
| organize-files-move-function | no | mimiclaw | 2 | cx-old-loop (record) | yes | 3 | 1253 | 824 | 25.263 | 29.225 | 6100.112 | 683.188 | 628.700 | 6783.300 |
| organize-files-move-function | no | mimiclaw | 3 | c-reference | yes | 4 | 1803 | 873 | 0.460 | 0.126 | 18.953 | 5.489 | 4.903 | 24.442 |
| organize-files-move-function | no | mimiclaw | 3 | cx-old-loop | yes | 4 | 1803 | 873 | 30.019 | 34.529 | 2.718 | 111.561 | 47.013 | 114.279 |
| organize-files-move-function | no | mimiclaw | 3 | cx-wasm | yes | 4 | 1803 | 873 | 194.000 | 213.000 | 11.000 | 637.000 | 230.000 | 648.000 |
| organize-files-move-function | no | mimiclaw | 3 | cx-old-loop (record) | yes | 4 | 1803 | 873 | 38.777 | 36.379 | 6949.168 | 808.090 | 732.934 | 7757.258 |
| organize-files-move-function | no | pi | 1 | pi-cli (record) | yes | 4 | 10 | 787 | 0.000 | 0.000 | 4991.584 | 849.054 | 849.054 | 5840.638 |
| organize-files-move-function | no | pi | 2 | pi-cli (record) | yes | 4 | 10 | 735 | 0.000 | 0.000 | 4839.462 | 802.162 | 802.162 | 5641.624 |
| organize-files-move-function | no | pi | 3 | pi-cli (record) | yes | 5 | 12 | 886 | 0.000 | 0.000 | 5633.260 | 981.242 | 981.242 | 6614.502 |
| organize-files-rename-global | no | femtoclaw | 1 | c-reference | yes | 3 | 1242 | 848 | 0.303 | 0.090 | 14.299 | 5.611 | 5.218 | 19.910 |
| organize-files-rename-global | no | femtoclaw | 1 | cx-old-loop | yes | 3 | 1242 | 848 | 27.793 | 26.969 | 1.856 | 83.429 | 28.667 | 85.285 |
| organize-files-rename-global | no | femtoclaw | 1 | cx-wasm | yes | 3 | 1242 | 848 | 172.000 | 177.000 | 11.000 | 564.000 | 215.000 | 575.000 |
| organize-files-rename-global | no | femtoclaw | 1 | cx-old-loop (record) | yes | 3 | 1242 | 848 | 33.729 | 31.234 | 5119.661 | 750.605 | 685.642 | 5870.266 |
| organize-files-rename-global | no | femtoclaw | 2 | c-reference | yes | 3 | 1242 | 850 | 0.311 | 0.098 | 13.623 | 4.581 | 4.172 | 18.204 |
| organize-files-rename-global | no | femtoclaw | 2 | cx-old-loop | yes | 3 | 1242 | 850 | 26.089 | 27.333 | 1.761 | 82.172 | 28.750 | 83.933 |
| organize-files-rename-global | no | femtoclaw | 2 | cx-wasm | yes | 3 | 1242 | 850 | 178.000 | 177.000 | 10.000 | 585.000 | 230.000 | 595.000 |
| organize-files-rename-global | no | femtoclaw | 2 | cx-old-loop (record) | yes | 3 | 1242 | 850 | 29.428 | 35.009 | 4971.839 | 800.688 | 736.251 | 5772.527 |
| organize-files-rename-global | no | femtoclaw | 3 | c-reference | yes | 3 | 1242 | 828 | 0.300 | 0.098 | 14.176 | 5.744 | 5.346 | 19.920 |
| organize-files-rename-global | no | femtoclaw | 3 | cx-old-loop | yes | 3 | 1242 | 828 | 25.877 | 31.735 | 2.031 | 84.656 | 27.044 | 86.687 |
| organize-files-rename-global | no | femtoclaw | 3 | cx-wasm | yes | 3 | 1242 | 828 | 167.000 | 186.000 | 11.000 | 560.000 | 207.000 | 571.000 |
| organize-files-rename-global | no | femtoclaw | 3 | cx-old-loop (record) | yes | 3 | 1242 | 828 | 28.002 | 35.916 | 6976.750 | 1069.071 | 1005.153 | 8045.821 |
| organize-files-rename-global | no | mimiclaw | 1 | c-reference | yes | 3 | 1242 | 957 | 0.275 | 0.078 | 13.416 | 5.545 | 5.192 | 18.961 |
| organize-files-rename-global | no | mimiclaw | 1 | cx-old-loop | yes | 3 | 1242 | 957 | 24.462 | 29.591 | 1.785 | 84.555 | 30.502 | 86.340 |
| organize-files-rename-global | no | mimiclaw | 1 | cx-wasm | yes | 3 | 1242 | 957 | 168.000 | 213.000 | 15.000 | 651.000 | 270.000 | 666.000 |
| organize-files-rename-global | no | mimiclaw | 1 | cx-old-loop (record) | yes | 3 | 1242 | 957 | 35.200 | 85.373 | 6607.455 | 1283.655 | 1163.082 | 7891.110 |
| organize-files-rename-global | no | mimiclaw | 2 | c-reference | yes | 3 | 1242 | 894 | 0.358 | 0.099 | 15.399 | 5.774 | 5.317 | 21.173 |
| organize-files-rename-global | no | mimiclaw | 2 | cx-old-loop | yes | 3 | 1242 | 894 | 27.536 | 31.555 | 2.200 | 90.850 | 31.759 | 93.050 |
| organize-files-rename-global | no | mimiclaw | 2 | cx-wasm | yes | 3 | 1242 | 894 | 156.000 | 182.000 | 11.000 | 582.000 | 244.000 | 593.000 |
| organize-files-rename-global | no | mimiclaw | 2 | cx-old-loop (record) | yes | 3 | 1242 | 894 | 45.708 | 36.643 | 6065.540 | 665.121 | 582.770 | 6730.661 |
| organize-files-rename-global | no | mimiclaw | 3 | c-reference | yes | 3 | 1242 | 991 | 0.283 | 0.083 | 13.126 | 5.187 | 4.821 | 18.313 |
| organize-files-rename-global | no | mimiclaw | 3 | cx-old-loop | yes | 3 | 1242 | 991 | 25.014 | 30.559 | 1.783 | 82.998 | 27.425 | 84.781 |
| organize-files-rename-global | no | mimiclaw | 3 | cx-wasm | yes | 3 | 1242 | 991 | 164.000 | 176.000 | 10.000 | 548.000 | 208.000 | 558.000 |
| organize-files-rename-global | no | mimiclaw | 3 | cx-old-loop (record) | yes | 3 | 1242 | 991 | 31.261 | 30.215 | 6139.142 | 645.352 | 583.876 | 6784.494 |
| organize-files-rename-global | no | pi | 1 | pi-cli (record) | yes | 3 | 8 | 844 | 0.000 | 0.000 | 4678.522 | 891.371 | 891.371 | 5569.893 |
| organize-files-rename-global | no | pi | 2 | pi-cli (record) | yes | 4 | 10 | 858 | 0.000 | 0.000 | 6599.706 | 828.426 | 828.426 | 7428.132 |
| organize-files-rename-global | no | pi | 3 | pi-cli (record) | yes | 4 | 10 | 946 | 0.000 | 0.000 | 6873.041 | 802.081 | 802.081 | 7675.122 |
| organize-files-split-into-library | no | femtoclaw | 1 | c-reference | yes | 3 | 2363 | 1480 | 0.355 | 0.085 | 14.565 | 9.910 | 9.470 | 24.475 |
| organize-files-split-into-library | no | femtoclaw | 1 | cx-old-loop | yes | 3 | 2363 | 1480 | 27.932 | 35.440 | 2.361 | 113.948 | 50.576 | 116.309 |
| organize-files-split-into-library | no | femtoclaw | 1 | cx-wasm | yes | 3 | 2363 | 1480 | 180.000 | 317.000 | 12.000 | 897.000 | 400.000 | 909.000 |
| organize-files-split-into-library | no | femtoclaw | 1 | cx-old-loop (record) | yes | 3 | 2363 | 1480 | 26.222 | 37.326 | 7023.882 | 812.595 | 749.047 | 7836.477 |
| organize-files-split-into-library | no | femtoclaw | 2 | c-reference | yes | 3 | 2363 | 1301 | 0.331 | 0.101 | 14.917 | 10.896 | 10.464 | 25.813 |
| organize-files-split-into-library | no | femtoclaw | 2 | cx-old-loop | yes | 3 | 2363 | 1301 | 26.018 | 32.937 | 2.312 | 109.908 | 50.953 | 112.220 |
| organize-files-split-into-library | no | femtoclaw | 2 | cx-wasm | yes | 3 | 2363 | 1301 | 160.000 | 192.000 | 14.000 | 706.000 | 354.000 | 720.000 |
| organize-files-split-into-library | no | femtoclaw | 2 | cx-old-loop (record) | yes | 3 | 2363 | 1301 | 26.771 | 33.958 | 6213.812 | 767.749 | 707.020 | 6981.561 |
| organize-files-split-into-library | no | femtoclaw | 3 | c-reference | yes | 3 | 2363 | 1338 | 0.342 | 0.086 | 13.254 | 9.302 | 8.874 | 22.556 |
| organize-files-split-into-library | no | femtoclaw | 3 | cx-old-loop | yes | 3 | 2363 | 1338 | 26.140 | 34.948 | 2.344 | 111.717 | 50.629 | 114.061 |
| organize-files-split-into-library | no | femtoclaw | 3 | cx-wasm | yes | 3 | 2363 | 1338 | 159.000 | 210.000 | 12.000 | 716.000 | 347.000 | 728.000 |
| organize-files-split-into-library | no | femtoclaw | 3 | cx-old-loop (record) | yes | 3 | 2363 | 1338 | 27.028 | 34.547 | 6360.815 | 776.825 | 715.250 | 7137.640 |
| organize-files-split-into-library | no | mimiclaw | 1 | c-reference | yes | 4 | 3833 | 1511 | 0.480 | 0.119 | 18.978 | 13.128 | 12.529 | 32.106 |
| organize-files-split-into-library | no | mimiclaw | 1 | cx-old-loop | yes | 4 | 3833 | 1511 | 32.745 | 41.777 | 3.148 | 125.299 | 50.777 | 128.447 |
| organize-files-split-into-library | no | mimiclaw | 1 | cx-wasm | yes | 4 | 3833 | 1511 | 199.000 | 249.000 | 15.000 | 826.000 | 378.000 | 841.000 |
| organize-files-split-into-library | no | mimiclaw | 1 | cx-old-loop (record) | yes | 4 | 3833 | 1511 | 34.514 | 44.418 | 8434.903 | 940.785 | 861.853 | 9375.688 |
| organize-files-split-into-library | no | mimiclaw | 2 | c-reference | yes | 4 | 3833 | 1460 | 0.412 | 0.117 | 22.211 | 14.331 | 13.802 | 36.542 |
| organize-files-split-into-library | no | mimiclaw | 2 | cx-old-loop | yes | 4 | 3833 | 1460 | 30.827 | 41.742 | 3.375 | 123.880 | 51.311 | 127.255 |
| organize-files-split-into-library | no | mimiclaw | 2 | cx-wasm | yes | 4 | 3833 | 1460 | 216.000 | 300.000 | 14.000 | 928.000 | 412.000 | 942.000 |
| organize-files-split-into-library | no | mimiclaw | 2 | cx-old-loop (record) | yes | 4 | 3833 | 1460 | 32.575 | 44.358 | 8677.002 | 906.906 | 829.973 | 9583.908 |
| organize-files-split-into-library | no | mimiclaw | 3 | c-reference | yes | 4 | 3833 | 1406 | 0.448 | 0.136 | 17.521 | 12.947 | 12.363 | 30.468 |
| organize-files-split-into-library | no | mimiclaw | 3 | cx-old-loop | yes | 4 | 3833 | 1406 | 41.803 | 42.951 | 4.516 | 135.810 | 51.056 | 140.326 |
| organize-files-split-into-library | no | mimiclaw | 3 | cx-wasm | yes | 4 | 3833 | 1406 | 399.000 | 542.000 | 38.000 | 1678.000 | 737.000 | 1716.000 |
| organize-files-split-into-library | no | mimiclaw | 3 | cx-old-loop (record) | yes | 4 | 3833 | 1406 | 31.433 | 44.328 | 7892.386 | 907.029 | 831.268 | 8799.415 |
| organize-files-split-into-library | no | pi | 1 | pi-cli (record) | yes | 4 | 10 | 1378 | 0.000 | 0.000 | 8762.262 | 830.276 | 830.276 | 9592.538 |
| organize-files-split-into-library | no | pi | 2 | pi-cli (record) | yes | 4 | 10 | 1518 | 0.000 | 0.000 | 9398.065 | 846.649 | 846.649 | 10244.714 |
| organize-files-split-into-library | no | pi | 3 | pi-cli (record) | yes | 4 | 10 | 1185 | 0.000 | 0.000 | 8241.553 | 835.020 | 835.020 | 9076.573 |
| report-change-one-setting | no | femtoclaw | 1 | c-reference | yes | 4 | 1983 | 784 | 0.420 | 0.092 | 17.811 | 10.095 | 9.583 | 27.906 |
| report-change-one-setting | no | femtoclaw | 1 | cx-old-loop | yes | 4 | 1983 | 784 | 36.289 | 32.908 | 2.339 | 104.631 | 35.434 | 106.970 |
| report-change-one-setting | no | femtoclaw | 1 | cx-wasm | yes | 4 | 1983 | 784 | 464.000 | 379.000 | 32.000 | 1260.000 | 417.000 | 1292.000 |
| report-change-one-setting | no | femtoclaw | 1 | cx-old-loop (record) | yes | 4 | 1983 | 784 | 36.473 | 39.048 | 5809.542 | 871.515 | 795.994 | 6681.057 |
| report-change-one-setting | no | femtoclaw | 2 | c-reference | yes | 4 | 2098 | 677 | 0.431 | 0.103 | 19.618 | 10.035 | 9.501 | 29.653 |
| report-change-one-setting | no | femtoclaw | 2 | cx-old-loop | yes | 4 | 2098 | 677 | 36.158 | 36.424 | 2.635 | 112.589 | 40.007 | 115.224 |
| report-change-one-setting | no | femtoclaw | 2 | cx-wasm | yes | 4 | 2098 | 677 | 226.000 | 179.000 | 12.000 | 684.000 | 279.000 | 696.000 |
| report-change-one-setting | no | femtoclaw | 2 | cx-old-loop (record) | yes | 4 | 2098 | 677 | 38.074 | 32.631 | 5292.956 | 844.184 | 773.479 | 6137.140 |
| report-change-one-setting | no | femtoclaw | 3 | c-reference | yes | 4 | 2094 | 665 | 0.481 | 0.087 | 18.367 | 9.416 | 8.848 | 27.783 |
| report-change-one-setting | no | femtoclaw | 3 | cx-old-loop | yes | 4 | 2094 | 665 | 34.508 | 28.942 | 2.265 | 97.355 | 33.905 | 99.620 |
| report-change-one-setting | no | femtoclaw | 3 | cx-wasm | yes | 4 | 2094 | 665 | 286.000 | 206.000 | 13.000 | 800.000 | 308.000 | 813.000 |
| report-change-one-setting | no | femtoclaw | 3 | cx-old-loop (record) | yes | 4 | 2094 | 665 | 37.486 | 33.172 | 5270.706 | 837.853 | 767.195 | 6108.559 |
| report-change-one-setting | no | mimiclaw | 1 | c-reference | yes | 4 | 2092 | 665 | 0.385 | 0.110 | 18.204 | 9.232 | 8.737 | 27.436 |
| report-change-one-setting | no | mimiclaw | 1 | cx-old-loop | yes | 4 | 2092 | 665 | 30.921 | 30.090 | 2.876 | 97.203 | 36.192 | 100.079 |
| report-change-one-setting | no | mimiclaw | 1 | cx-wasm | yes | 4 | 2092 | 665 | 217.000 | 201.000 | 11.000 | 721.000 | 303.000 | 732.000 |
| report-change-one-setting | no | mimiclaw | 1 | cx-old-loop (record) | yes | 4 | 2092 | 665 | 30.570 | 29.617 | 5827.129 | 748.102 | 687.915 | 6575.231 |
| report-change-one-setting | no | mimiclaw | 2 | c-reference | yes | 4 | 2238 | 805 | 0.394 | 0.108 | 18.929 | 10.257 | 9.755 | 29.186 |
| report-change-one-setting | no | mimiclaw | 2 | cx-old-loop | yes | 4 | 2238 | 805 | 30.357 | 29.186 | 2.598 | 95.864 | 36.321 | 98.462 |
| report-change-one-setting | no | mimiclaw | 2 | cx-wasm | yes | 4 | 2238 | 805 | 256.000 | 230.000 | 16.000 | 759.000 | 273.000 | 775.000 |
| report-change-one-setting | no | mimiclaw | 2 | cx-old-loop (record) | yes | 4 | 2238 | 805 | 31.610 | 32.462 | 6176.534 | 789.987 | 725.915 | 6966.521 |
| report-change-one-setting | no | mimiclaw | 3 | c-reference | yes | 4 | 2241 | 763 | 0.394 | 0.118 | 18.385 | 8.829 | 8.317 | 27.214 |
| report-change-one-setting | no | mimiclaw | 3 | cx-old-loop | yes | 4 | 2241 | 763 | 31.329 | 30.878 | 2.898 | 98.556 | 36.349 | 101.454 |
| report-change-one-setting | no | mimiclaw | 3 | cx-wasm | yes | 4 | 2241 | 763 | 221.000 | 219.000 | 14.000 | 759.000 | 319.000 | 773.000 |
| report-change-one-setting | no | mimiclaw | 3 | cx-old-loop (record) | yes | 4 | 2241 | 763 | 32.404 | 31.319 | 5641.810 | 796.428 | 732.705 | 6438.238 |
| report-change-one-setting | no | pi | 1 | pi-cli (record) | yes | 4 | 10 | 696 | 0.000 | 0.000 | 3970.556 | 852.174 | 852.174 | 4822.730 |
| report-change-one-setting | no | pi | 2 | pi-cli (record) | yes | 4 | 10 | 692 | 0.000 | 0.000 | 4126.542 | 819.682 | 819.682 | 4946.224 |
| report-change-one-setting | no | pi | 3 | pi-cli (record) | yes | 4 | 10 | 734 | 0.000 | 0.000 | 4320.120 | 832.414 | 832.414 | 5152.534 |
| report-fix-and-changelog | no | femtoclaw | 1 | c-reference | yes | 3 | 2149 | 1153 | 0.405 | 0.087 | 13.520 | 5.934 | 5.442 | 19.454 |
| report-fix-and-changelog | no | femtoclaw | 1 | cx-old-loop | yes | 3 | 2149 | 1153 | 25.900 | 31.030 | 1.640 | 103.951 | 47.021 | 105.591 |
| report-fix-and-changelog | no | femtoclaw | 1 | cx-wasm | yes | 3 | 2149 | 1153 | 224.000 | 285.000 | 10.000 | 1039.000 | 530.000 | 1049.000 |
| report-fix-and-changelog | no | femtoclaw | 1 | cx-old-loop (record) | yes | 3 | 2149 | 1153 | 27.541 | 31.954 | 7665.732 | 797.565 | 738.070 | 8463.297 |
| report-fix-and-changelog | no | femtoclaw | 2 | c-reference | yes | 4 | 3321 | 1498 | 0.500 | 0.126 | 18.909 | 9.706 | 9.080 | 28.615 |
| report-fix-and-changelog | no | femtoclaw | 2 | cx-old-loop | yes | 4 | 3321 | 1498 | 34.795 | 41.185 | 2.873 | 127.731 | 51.751 | 130.604 |
| report-fix-and-changelog | no | femtoclaw | 2 | cx-wasm | yes | 4 | 3321 | 1498 | 510.000 | 518.000 | 29.000 | 1779.000 | 751.000 | 1808.000 |
| report-fix-and-changelog | no | femtoclaw | 2 | cx-old-loop (record) | yes | 4 | 3321 | 1498 | 36.099 | 41.778 | 9814.756 | 979.793 | 901.916 | 10794.549 |
| report-fix-and-changelog | no | femtoclaw | 3 | c-reference | yes | 3 | 2105 | 1129 | 0.331 | 0.094 | 15.832 | 5.826 | 5.401 | 21.658 |
| report-fix-and-changelog | no | femtoclaw | 3 | cx-old-loop | yes | 3 | 2105 | 1129 | 26.118 | 32.898 | 1.658 | 106.240 | 47.224 | 107.898 |
| report-fix-and-changelog | no | femtoclaw | 3 | cx-wasm | yes | 3 | 2105 | 1129 | 337.000 | 404.000 | 19.000 | 1432.000 | 691.000 | 1451.000 |
| report-fix-and-changelog | no | femtoclaw | 3 | cx-old-loop (record) | yes | 3 | 2105 | 1129 | 26.855 | 31.003 | 8759.991 | 755.098 | 697.240 | 9515.089 |
| report-fix-and-changelog | no | mimiclaw | 1 | c-reference | yes | 3 | 2069 | 1320 | 0.296 | 0.115 | 14.614 | 6.417 | 6.006 | 21.031 |
| report-fix-and-changelog | no | mimiclaw | 1 | cx-old-loop | yes | 3 | 2069 | 1320 | 23.108 | 32.342 | 1.958 | 101.756 | 46.306 | 103.714 |
| report-fix-and-changelog | no | mimiclaw | 1 | cx-wasm | yes | 3 | 2069 | 1320 | 316.000 | 438.000 | 22.000 | 1435.000 | 681.000 | 1457.000 |
| report-fix-and-changelog | no | mimiclaw | 1 | cx-old-loop (record) | yes | 3 | 2069 | 1320 | 25.911 | 33.551 | 8944.257 | 684.027 | 624.565 | 9628.284 |
| report-fix-and-changelog | no | mimiclaw | 2 | c-reference | yes | 3 | 2097 | 1102 | 0.397 | 0.124 | 15.379 | 4.848 | 4.327 | 20.227 |
| report-fix-and-changelog | no | mimiclaw | 2 | cx-old-loop | yes | 3 | 2097 | 1102 | 23.123 | 30.284 | 1.938 | 100.833 | 47.426 | 102.771 |
| report-fix-and-changelog | no | mimiclaw | 2 | cx-wasm | yes | 3 | 2097 | 1102 | 303.000 | 438.000 | 25.000 | 1455.000 | 714.000 | 1480.000 |
| report-fix-and-changelog | no | mimiclaw | 2 | cx-old-loop (record) | yes | 3 | 2097 | 1102 | 23.082 | 32.470 | 5508.788 | 689.682 | 634.130 | 6198.470 |
| report-fix-and-changelog | no | mimiclaw | 3 | c-reference | yes | 3 | 2104 | 1143 | 0.284 | 0.117 | 15.243 | 6.299 | 5.898 | 21.542 |
| report-fix-and-changelog | no | mimiclaw | 3 | cx-old-loop | yes | 3 | 2104 | 1143 | 26.926 | 34.386 | 2.306 | 108.930 | 47.618 | 111.236 |
| report-fix-and-changelog | no | mimiclaw | 3 | cx-wasm | yes | 3 | 2104 | 1143 | 294.000 | 393.000 | 29.000 | 1465.000 | 778.000 | 1494.000 |
| report-fix-and-changelog | no | mimiclaw | 3 | cx-old-loop (record) | yes | 3 | 2104 | 1143 | 22.642 | 30.917 | 5844.427 | 689.395 | 635.836 | 6533.822 |
| report-fix-and-changelog | no | pi | 1 | pi-cli (record) | yes | 3 | 8 | 963 | 0.000 | 0.000 | 4861.384 | 826.419 | 826.419 | 5687.803 |
| report-fix-and-changelog | no | pi | 2 | pi-cli (record) | yes | 4 | 10 | 1238 | 0.000 | 0.000 | 5861.706 | 857.830 | 857.830 | 6719.536 |
| report-fix-and-changelog | no | pi | 3 | pi-cli (record) | yes | 3 | 8 | 835 | 0.000 | 0.000 | 4039.116 | 870.464 | 870.464 | 4909.580 |
| report-fix-typo | no | femtoclaw | 1 | c-reference | yes | 4 | 1534 | 408 | 0.418 | 0.089 | 20.169 | 6.505 | 5.998 | 26.674 |
| report-fix-typo | no | femtoclaw | 1 | cx-old-loop | yes | 4 | 1534 | 408 | 34.732 | 20.547 | 2.261 | 84.831 | 29.552 | 87.092 |
| report-fix-typo | no | femtoclaw | 1 | cx-wasm | yes | 4 | 1534 | 408 | 214.000 | 119.000 | 12.000 | 555.000 | 222.000 | 567.000 |
| report-fix-typo | no | femtoclaw | 1 | cx-old-loop (record) | yes | 4 | 1534 | 408 | 40.708 | 24.136 | 3714.317 | 777.911 | 713.067 | 4492.228 |
| report-fix-typo | no | femtoclaw | 2 | c-reference | yes | 4 | 1534 | 507 | 0.419 | 0.102 | 18.374 | 5.397 | 4.876 | 23.771 |
| report-fix-typo | no | femtoclaw | 2 | cx-old-loop | yes | 4 | 1534 | 507 | 34.573 | 22.940 | 2.202 | 85.385 | 27.872 | 87.587 |
| report-fix-typo | no | femtoclaw | 2 | cx-wasm | yes | 4 | 1534 | 507 | 211.000 | 136.000 | 9.000 | 555.000 | 208.000 | 564.000 |
| report-fix-typo | no | femtoclaw | 2 | cx-old-loop (record) | yes | 4 | 1534 | 507 | 36.987 | 24.723 | 4100.806 | 777.278 | 715.568 | 4878.084 |
| report-fix-typo | no | femtoclaw | 3 | c-reference | yes | 3 | 977 | 394 | 0.343 | 0.078 | 15.704 | 5.345 | 4.924 | 21.049 |
| report-fix-typo | no | femtoclaw | 3 | cx-old-loop | yes | 3 | 977 | 394 | 26.959 | 16.643 | 1.707 | 73.073 | 29.471 | 74.780 |
| report-fix-typo | no | femtoclaw | 3 | cx-wasm | yes | 3 | 977 | 394 | 212.000 | 137.000 | 12.000 | 579.000 | 230.000 | 591.000 |
| report-fix-typo | no | femtoclaw | 3 | cx-old-loop (record) | yes | 3 | 977 | 394 | 26.593 | 16.321 | 3140.172 | 572.851 | 529.937 | 3713.023 |
| report-fix-typo | no | mimiclaw | 1 | c-reference | yes | 4 | 1534 | 342 | 0.485 | 0.119 | 18.387 | 5.287 | 4.683 | 23.674 |
| report-fix-typo | no | mimiclaw | 1 | cx-old-loop | yes | 4 | 1534 | 342 | 29.880 | 15.787 | 2.066 | 73.694 | 28.027 | 75.760 |
| report-fix-typo | no | mimiclaw | 1 | cx-wasm | yes | 4 | 1534 | 342 | 421.000 | 232.000 | 25.000 | 1204.000 | 551.000 | 1229.000 |
| report-fix-typo | no | mimiclaw | 1 | cx-old-loop (record) | yes | 4 | 1534 | 342 | 31.515 | 19.215 | 5105.198 | 649.860 | 599.130 | 5755.058 |
| report-fix-typo | no | mimiclaw | 2 | c-reference | yes | 4 | 1534 | 451 | 0.350 | 0.100 | 19.904 | 5.241 | 4.791 | 25.145 |
| report-fix-typo | no | mimiclaw | 2 | cx-old-loop | yes | 4 | 1534 | 451 | 31.077 | 21.666 | 2.479 | 83.970 | 31.227 | 86.449 |
| report-fix-typo | no | mimiclaw | 2 | cx-wasm | yes | 4 | 1534 | 451 | 264.000 | 190.000 | 19.000 | 806.000 | 352.000 | 825.000 |
| report-fix-typo | no | mimiclaw | 2 | cx-old-loop (record) | yes | 4 | 1534 | 451 | 34.886 | 22.825 | 4816.764 | 671.121 | 613.410 | 5487.885 |
| report-fix-typo | no | mimiclaw | 3 | c-reference | yes | 4 | 1534 | 383 | 0.409 | 0.098 | 19.869 | 4.824 | 4.317 | 24.693 |
| report-fix-typo | no | mimiclaw | 3 | cx-old-loop | yes | 4 | 1534 | 383 | 30.911 | 19.462 | 2.291 | 78.761 | 28.388 | 81.052 |
| report-fix-typo | no | mimiclaw | 3 | cx-wasm | yes | 4 | 1534 | 383 | 311.000 | 214.000 | 16.000 | 853.000 | 328.000 | 869.000 |
| report-fix-typo | no | mimiclaw | 3 | cx-old-loop (record) | yes | 4 | 1534 | 383 | 31.188 | 20.520 | 4501.055 | 688.277 | 636.569 | 5189.332 |
| report-fix-typo | no | pi | 1 | pi-cli (record) | yes | 4 | 10 | 370 | 0.000 | 0.000 | 2691.543 | 814.851 | 814.851 | 3506.394 |
| report-fix-typo | no | pi | 2 | pi-cli (record) | yes | 4 | 10 | 369 | 0.000 | 0.000 | 2663.048 | 816.237 | 816.237 | 3479.285 |
| report-fix-typo | no | pi | 3 | pi-cli (record) | yes | 4 | 10 | 381 | 0.000 | 0.000 | 2740.428 | 814.466 | 814.466 | 3554.894 |
| run-and-debug-calendar-tests | no | femtoclaw | 1 | c-reference | yes | 4 | 4887 | 1946 | 0.440 | 0.115 | 18.131 | 5.301 | 4.746 | 23.432 |
| run-and-debug-calendar-tests | no | femtoclaw | 1 | cx-old-loop | yes | 4 | 4887 | 1946 | 40.529 | 52.753 | 5.101 | 153.827 | 60.545 | 158.928 |
| run-and-debug-calendar-tests | no | femtoclaw | 1 | cx-wasm | yes | 4 | 4887 | 1946 | 259.000 | 330.000 | 24.000 | 1007.000 | 418.000 | 1031.000 |
| run-and-debug-calendar-tests | no | femtoclaw | 1 | cx-old-loop (record) | yes | 4 | 4887 | 1946 | 35.308 | 50.622 | 12658.250 | 1121.515 | 1035.585 | 13779.765 |
| run-and-debug-calendar-tests | no | femtoclaw | 2 | c-reference | yes | 3 | 3000 | 1520 | 0.332 | 0.108 | 14.282 | 6.871 | 6.431 | 21.153 |
| run-and-debug-calendar-tests | no | femtoclaw | 2 | cx-old-loop | yes | 3 | 3000 | 1520 | 25.761 | 34.604 | 2.628 | 110.613 | 50.248 | 113.241 |
| run-and-debug-calendar-tests | no | femtoclaw | 2 | cx-wasm | yes | 3 | 3000 | 1520 | 174.000 | 220.000 | 13.000 | 776.000 | 382.000 | 789.000 |
| run-and-debug-calendar-tests | no | femtoclaw | 2 | cx-old-loop (record) | yes | 3 | 3000 | 1520 | 31.929 | 35.257 | 9243.827 | 813.256 | 746.070 | 10057.083 |
| run-and-debug-calendar-tests | no | femtoclaw | 3 | c-reference | yes | 3 | 2996 | 1496 | 0.428 | 0.090 | 13.373 | 5.353 | 4.835 | 18.726 |
| run-and-debug-calendar-tests | no | femtoclaw | 3 | cx-old-loop | yes | 3 | 2996 | 1496 | 38.350 | 47.219 | 4.244 | 144.936 | 59.367 | 149.180 |
| run-and-debug-calendar-tests | no | femtoclaw | 3 | cx-wasm | yes | 3 | 2996 | 1496 | 163.000 | 218.000 | 13.000 | 767.000 | 386.000 | 780.000 |
| run-and-debug-calendar-tests | no | femtoclaw | 3 | cx-old-loop (record) | yes | 3 | 2996 | 1496 | 26.312 | 34.603 | 9153.796 | 811.665 | 750.750 | 9965.461 |
| run-and-debug-calendar-tests | no | mimiclaw | 1 | c-reference | yes | 3 | 2973 | 1669 | 0.307 | 0.100 | 14.129 | 5.637 | 5.230 | 19.766 |
| run-and-debug-calendar-tests | no | mimiclaw | 1 | cx-old-loop | yes | 3 | 2973 | 1669 | 23.347 | 34.833 | 3.228 | 106.716 | 48.536 | 109.944 |
| run-and-debug-calendar-tests | no | mimiclaw | 1 | cx-wasm | yes | 3 | 2973 | 1669 | 178.000 | 250.000 | 20.000 | 829.000 | 401.000 | 849.000 |
| run-and-debug-calendar-tests | no | mimiclaw | 1 | cx-old-loop (record) | yes | 3 | 2973 | 1669 | 23.317 | 41.268 | 11134.129 | 749.834 | 685.249 | 11883.963 |
| run-and-debug-calendar-tests | no | mimiclaw | 2 | c-reference | yes | 4 | 4948 | 1672 | 0.391 | 0.114 | 17.554 | 6.496 | 5.991 | 24.050 |
| run-and-debug-calendar-tests | no | mimiclaw | 2 | cx-old-loop | yes | 4 | 4948 | 1672 | 29.799 | 42.682 | 4.336 | 123.557 | 51.076 | 127.893 |
| run-and-debug-calendar-tests | no | mimiclaw | 2 | cx-wasm | yes | 4 | 4948 | 1672 | 244.000 | 289.000 | 24.000 | 930.000 | 397.000 | 954.000 |
| run-and-debug-calendar-tests | no | mimiclaw | 2 | cx-old-loop (record) | yes | 4 | 4948 | 1672 | 30.983 | 43.039 | 11979.075 | 980.182 | 906.160 | 12959.257 |
| run-and-debug-calendar-tests | no | mimiclaw | 3 | c-reference | yes | 3 | 2822 | 1281 | 0.338 | 0.123 | 14.887 | 5.170 | 4.709 | 20.057 |
| run-and-debug-calendar-tests | no | mimiclaw | 3 | cx-old-loop | yes | 3 | 2822 | 1281 | 22.842 | 39.128 | 3.182 | 110.221 | 48.251 | 113.403 |
| run-and-debug-calendar-tests | no | mimiclaw | 3 | cx-wasm | yes | 3 | 2822 | 1281 | 153.000 | 196.000 | 19.000 | 673.000 | 324.000 | 692.000 |
| run-and-debug-calendar-tests | no | mimiclaw | 3 | cx-old-loop (record) | yes | 3 | 2822 | 1281 | 26.900 | 31.886 | 9476.780 | 710.763 | 651.977 | 10187.543 |
| run-and-debug-calendar-tests | no | pi | 1 | pi-cli (record) | yes | 4 | 10 | 1490 | 0.000 | 0.000 | 7049.214 | 827.777 | 827.777 | 7876.991 |
| run-and-debug-calendar-tests | no | pi | 2 | pi-cli (record) | yes | 4 | 10 | 1244 | 0.000 | 0.000 | 6301.461 | 812.732 | 812.732 | 7114.193 |
| run-and-debug-calendar-tests | no | pi | 3 | pi-cli (record) | yes | 3 | 8 | 1137 | 0.000 | 0.000 | 5517.166 | 822.277 | 822.277 | 6339.443 |
| run-and-debug-compile-error | no | femtoclaw | 1 | c-reference | yes | 4 | 2167 | 863 | 0.581 | 0.145 | 26.412 | 5.280 | 4.554 | 31.692 |
| run-and-debug-compile-error | no | femtoclaw | 1 | cx-old-loop | yes | 4 | 2167 | 863 | 34.972 | 29.892 | 2.583 | 100.966 | 36.102 | 103.549 |
| run-and-debug-compile-error | no | femtoclaw | 1 | cx-wasm | yes | 4 | 2167 | 863 | 278.000 | 258.000 | 17.000 | 879.000 | 343.000 | 896.000 |
| run-and-debug-compile-error | no | femtoclaw | 1 | cx-old-loop (record) | yes | 4 | 2167 | 863 | 35.059 | 29.802 | 6010.429 | 862.487 | 797.626 | 6872.916 |
| run-and-debug-compile-error | no | femtoclaw | 2 | c-reference | yes | 3 | 1327 | 976 | 0.369 | 0.089 | 14.389 | 5.653 | 5.195 | 20.042 |
| run-and-debug-compile-error | no | femtoclaw | 2 | cx-old-loop | yes | 3 | 1327 | 976 | 25.422 | 27.692 | 1.969 | 87.629 | 34.515 | 89.598 |
| run-and-debug-compile-error | no | femtoclaw | 2 | cx-wasm | yes | 3 | 1327 | 976 | 186.000 | 213.000 | 15.000 | 748.000 | 349.000 | 763.000 |
| run-and-debug-compile-error | no | femtoclaw | 2 | cx-old-loop (record) | yes | 3 | 1327 | 976 | 36.767 | 32.311 | 6462.799 | 736.093 | 667.015 | 7198.892 |
| run-and-debug-compile-error | no | femtoclaw | 3 | c-reference | yes | 3 | 1332 | 750 | 0.303 | 0.090 | 13.357 | 5.955 | 5.562 | 19.312 |
| run-and-debug-compile-error | no | femtoclaw | 3 | cx-old-loop | yes | 3 | 1332 | 750 | 25.233 | 23.814 | 1.888 | 80.554 | 31.507 | 82.442 |
| run-and-debug-compile-error | no | femtoclaw | 3 | cx-wasm | yes | 3 | 1332 | 750 | 212.000 | 150.000 | 13.000 | 627.000 | 265.000 | 640.000 |
| run-and-debug-compile-error | no | femtoclaw | 3 | cx-old-loop (record) | yes | 3 | 1332 | 750 | 26.607 | 23.160 | 5436.866 | 634.095 | 584.328 | 6070.961 |
| run-and-debug-compile-error | no | mimiclaw | 1 | c-reference | yes | 3 | 1338 | 686 | 0.287 | 0.090 | 13.474 | 5.367 | 4.990 | 18.841 |
| run-and-debug-compile-error | no | mimiclaw | 1 | cx-old-loop | yes | 3 | 1338 | 686 | 23.880 | 23.984 | 1.771 | 79.782 | 31.918 | 81.553 |
| run-and-debug-compile-error | no | mimiclaw | 1 | cx-wasm | yes | 3 | 1338 | 686 | 153.000 | 152.000 | 12.000 | 578.000 | 273.000 | 590.000 |
| run-and-debug-compile-error | no | mimiclaw | 1 | cx-old-loop (record) | yes | 3 | 1338 | 686 | 22.849 | 28.363 | 6136.562 | 583.158 | 531.946 | 6719.720 |
| run-and-debug-compile-error | no | mimiclaw | 2 | c-reference | yes | 3 | 1318 | 752 | 0.291 | 0.075 | 13.914 | 5.071 | 4.705 | 18.985 |
| run-and-debug-compile-error | no | mimiclaw | 2 | cx-old-loop | yes | 3 | 1318 | 752 | 23.360 | 23.223 | 2.035 | 77.888 | 31.305 | 79.923 |
| run-and-debug-compile-error | no | mimiclaw | 2 | cx-wasm | yes | 3 | 1318 | 752 | 146.000 | 150.000 | 9.000 | 515.000 | 219.000 | 524.000 |
| run-and-debug-compile-error | no | mimiclaw | 2 | cx-old-loop (record) | yes | 3 | 1318 | 752 | 22.989 | 26.322 | 6607.028 | 577.396 | 528.085 | 7184.424 |
| run-and-debug-compile-error | no | mimiclaw | 3 | c-reference | yes | 3 | 1311 | 701 | 0.310 | 0.084 | 13.623 | 4.871 | 4.477 | 18.494 |
| run-and-debug-compile-error | no | mimiclaw | 3 | cx-old-loop | yes | 3 | 1311 | 701 | 23.478 | 22.902 | 2.426 | 78.891 | 32.511 | 81.317 |
| run-and-debug-compile-error | no | mimiclaw | 3 | cx-wasm | yes | 3 | 1311 | 701 | 166.000 | 165.000 | 12.000 | 594.000 | 263.000 | 606.000 |
| run-and-debug-compile-error | no | mimiclaw | 3 | cx-old-loop (record) | yes | 3 | 1311 | 701 | 24.660 | 22.716 | 6991.640 | 576.965 | 529.589 | 7568.605 |
| run-and-debug-compile-error | no | pi | 1 | pi-cli (record) | yes | 3 | 8 | 544 | 0.000 | 0.000 | 3180.185 | 801.484 | 801.484 | 3981.669 |
| run-and-debug-compile-error | no | pi | 2 | pi-cli (record) | yes | 4 | 10 | 612 | 0.000 | 0.000 | 3870.947 | 926.640 | 926.640 | 4797.587 |
| run-and-debug-compile-error | no | pi | 3 | pi-cli (record) | yes | 3 | 8 | 495 | 0.000 | 0.000 | 3025.600 | 860.645 | 860.645 | 3886.245 |
| run-and-debug-failing-self-test | no | femtoclaw | 1 | c-reference | yes | 3 | 1763 | 994 | 0.347 | 0.104 | 14.560 | 4.703 | 4.252 | 19.263 |
| run-and-debug-failing-self-test | no | femtoclaw | 1 | cx-old-loop | yes | 3 | 1763 | 994 | 26.843 | 28.043 | 2.167 | 96.161 | 41.275 | 98.328 |
| run-and-debug-failing-self-test | no | femtoclaw | 1 | cx-wasm | yes | 3 | 1763 | 994 | 185.000 | 207.000 | 15.000 | 704.000 | 312.000 | 719.000 |
| run-and-debug-failing-self-test | no | femtoclaw | 1 | cx-old-loop (record) | yes | 3 | 1763 | 994 | 25.763 | 26.938 | 6851.967 | 710.763 | 658.062 | 7562.730 |
| run-and-debug-failing-self-test | no | femtoclaw | 2 | c-reference | yes | 3 | 1689 | 848 | 0.356 | 0.078 | 12.589 | 5.895 | 5.461 | 18.484 |
| run-and-debug-failing-self-test | no | femtoclaw | 2 | cx-old-loop | yes | 3 | 1689 | 848 | 26.343 | 25.334 | 1.983 | 88.816 | 37.139 | 90.799 |
| run-and-debug-failing-self-test | no | femtoclaw | 2 | cx-wasm | yes | 3 | 1689 | 848 | 218.000 | 182.000 | 14.000 | 726.000 | 326.000 | 740.000 |
| run-and-debug-failing-self-test | no | femtoclaw | 2 | cx-old-loop (record) | yes | 3 | 1689 | 848 | 26.570 | 25.952 | 5671.970 | 739.367 | 686.845 | 6411.337 |
| run-and-debug-failing-self-test | no | femtoclaw | 3 | c-reference | yes | 3 | 1739 | 928 | 0.315 | 0.065 | 13.129 | 5.956 | 5.576 | 19.085 |
| run-and-debug-failing-self-test | no | femtoclaw | 3 | cx-old-loop | yes | 3 | 1739 | 928 | 37.335 | 31.568 | 3.097 | 113.897 | 44.994 | 116.994 |
| run-and-debug-failing-self-test | no | femtoclaw | 3 | cx-wasm | yes | 3 | 1739 | 928 | 178.000 | 182.000 | 14.000 | 675.000 | 315.000 | 689.000 |
| run-and-debug-failing-self-test | no | femtoclaw | 3 | cx-old-loop (record) | yes | 3 | 1739 | 928 | 27.573 | 26.077 | 6449.979 | 693.120 | 639.470 | 7143.099 |
| run-and-debug-failing-self-test | no | mimiclaw | 1 | c-reference | yes | 3 | 1710 | 876 | 0.282 | 0.104 | 17.061 | 7.012 | 6.626 | 24.073 |
| run-and-debug-failing-self-test | no | mimiclaw | 1 | cx-old-loop | yes | 3 | 1710 | 876 | 23.825 | 25.921 | 1.862 | 86.611 | 36.865 | 88.473 |
| run-and-debug-failing-self-test | no | mimiclaw | 1 | cx-wasm | yes | 3 | 1710 | 876 | 145.000 | 168.000 | 10.000 | 569.000 | 256.000 | 579.000 |
| run-and-debug-failing-self-test | no | mimiclaw | 1 | cx-old-loop (record) | yes | 3 | 1710 | 876 | 24.800 | 26.292 | 5342.507 | 663.415 | 612.323 | 6005.922 |
| run-and-debug-failing-self-test | no | mimiclaw | 2 | c-reference | yes | 3 | 1745 | 903 | 0.353 | 0.104 | 17.891 | 5.708 | 5.251 | 23.599 |
| run-and-debug-failing-self-test | no | mimiclaw | 2 | cx-old-loop | yes | 3 | 1745 | 903 | 22.976 | 25.520 | 2.014 | 85.280 | 36.784 | 87.294 |
| run-and-debug-failing-self-test | no | mimiclaw | 2 | cx-wasm | yes | 3 | 1745 | 903 | 146.000 | 171.000 | 10.000 | 581.000 | 264.000 | 591.000 |
| run-and-debug-failing-self-test | no | mimiclaw | 2 | cx-old-loop (record) | yes | 3 | 1745 | 903 | 25.116 | 27.919 | 5778.348 | 633.239 | 580.204 | 6411.587 |
| run-and-debug-failing-self-test | no | mimiclaw | 3 | c-reference | yes | 3 | 1706 | 881 | 0.283 | 0.093 | 13.582 | 4.920 | 4.544 | 18.502 |
| run-and-debug-failing-self-test | no | mimiclaw | 3 | cx-old-loop | yes | 3 | 1706 | 881 | 22.795 | 25.628 | 1.962 | 86.201 | 37.778 | 88.163 |
| run-and-debug-failing-self-test | no | mimiclaw | 3 | cx-wasm | yes | 3 | 1706 | 881 | 144.000 | 151.000 | 11.000 | 564.000 | 269.000 | 575.000 |
| run-and-debug-failing-self-test | no | mimiclaw | 3 | cx-old-loop (record) | yes | 3 | 1706 | 881 | 23.314 | 27.896 | 7316.896 | 628.471 | 577.261 | 7945.367 |
| run-and-debug-failing-self-test | no | pi | 1 | pi-cli (record) | yes | 3 | 8 | 594 | 0.000 | 0.000 | 5366.118 | 826.465 | 826.465 | 6192.583 |
| run-and-debug-failing-self-test | no | pi | 2 | pi-cli (record) | yes | 3 | 8 | 596 | 0.000 | 0.000 | 5813.112 | 908.461 | 908.461 | 6721.573 |
| run-and-debug-failing-self-test | no | pi | 3 | pi-cli (record) | yes | 4 | 10 | 846 | 0.000 | 0.000 | 6805.713 | 1355.242 | 1355.242 | 8160.955 |
| run-and-debug-index-out-of-range | no | femtoclaw | 1 | c-reference | yes | 3 | 1585 | 507 | 0.342 | 0.090 | 14.893 | 6.010 | 5.578 | 20.903 |
| run-and-debug-index-out-of-range | no | femtoclaw | 1 | cx-old-loop | yes | 3 | 1585 | 507 | 27.165 | 20.313 | 1.940 | 78.798 | 31.320 | 80.738 |
| run-and-debug-index-out-of-range | no | femtoclaw | 1 | cx-wasm | yes | 3 | 1585 | 507 | 184.000 | 124.000 | 10.000 | 541.000 | 233.000 | 551.000 |
| run-and-debug-index-out-of-range | no | femtoclaw | 1 | cx-old-loop (record) | yes | 3 | 1585 | 507 | 25.976 | 20.319 | 5109.168 | 643.858 | 597.563 | 5753.026 |
| run-and-debug-index-out-of-range | no | femtoclaw | 2 | c-reference | yes | 3 | 1568 | 472 | 0.323 | 0.088 | 14.606 | 5.769 | 5.358 | 20.375 |
| run-and-debug-index-out-of-range | no | femtoclaw | 2 | cx-old-loop | yes | 3 | 1568 | 472 | 26.503 | 21.030 | 2.955 | 78.369 | 30.836 | 81.324 |
| run-and-debug-index-out-of-range | no | femtoclaw | 2 | cx-wasm | yes | 3 | 1568 | 472 | 176.000 | 153.000 | 11.000 | 561.000 | 232.000 | 572.000 |
| run-and-debug-index-out-of-range | no | femtoclaw | 2 | cx-old-loop (record) | yes | 3 | 1568 | 472 | 27.006 | 21.535 | 4719.221 | 683.005 | 634.464 | 5402.226 |
| run-and-debug-index-out-of-range | no | femtoclaw | 3 | c-reference | yes | 3 | 1591 | 474 | 0.325 | 0.085 | 14.422 | 4.601 | 4.191 | 19.023 |
| run-and-debug-index-out-of-range | no | femtoclaw | 3 | cx-old-loop | yes | 3 | 1591 | 474 | 26.089 | 20.510 | 1.953 | 77.417 | 30.818 | 79.370 |
| run-and-debug-index-out-of-range | no | femtoclaw | 3 | cx-wasm | yes | 3 | 1591 | 474 | 189.000 | 128.000 | 12.000 | 576.000 | 259.000 | 588.000 |
| run-and-debug-index-out-of-range | no | femtoclaw | 3 | cx-old-loop (record) | yes | 3 | 1591 | 474 | 26.904 | 22.014 | 6072.169 | 639.548 | 590.630 | 6711.717 |
| run-and-debug-index-out-of-range | no | mimiclaw | 1 | c-reference | yes | 3 | 1587 | 468 | 0.272 | 0.088 | 14.522 | 5.061 | 4.701 | 19.583 |
| run-and-debug-index-out-of-range | no | mimiclaw | 1 | cx-old-loop | yes | 3 | 1587 | 468 | 23.771 | 20.415 | 2.168 | 73.217 | 29.031 | 75.385 |
| run-and-debug-index-out-of-range | no | mimiclaw | 1 | cx-wasm | yes | 3 | 1587 | 468 | 156.000 | 136.000 | 10.000 | 530.000 | 238.000 | 540.000 |
| run-and-debug-index-out-of-range | no | mimiclaw | 1 | cx-old-loop (record) | yes | 3 | 1587 | 468 | 40.622 | 20.732 | 4160.691 | 578.035 | 516.681 | 4738.726 |
| run-and-debug-index-out-of-range | no | mimiclaw | 2 | c-reference | yes | 3 | 1779 | 647 | 0.293 | 0.084 | 13.605 | 4.655 | 4.278 | 18.260 |
| run-and-debug-index-out-of-range | no | mimiclaw | 2 | cx-old-loop | yes | 3 | 1779 | 647 | 23.050 | 22.429 | 2.360 | 79.882 | 34.403 | 82.242 |
| run-and-debug-index-out-of-range | no | mimiclaw | 2 | cx-wasm | yes | 3 | 1779 | 647 | 170.000 | 176.000 | 14.000 | 661.000 | 315.000 | 675.000 |
| run-and-debug-index-out-of-range | no | mimiclaw | 2 | cx-old-loop (record) | yes | 3 | 1779 | 647 | 28.270 | 27.335 | 4888.027 | 611.930 | 556.325 | 5499.957 |
| run-and-debug-index-out-of-range | no | mimiclaw | 3 | c-reference | yes | 3 | 1592 | 542 | 0.326 | 0.097 | 14.632 | 6.081 | 5.658 | 20.713 |
| run-and-debug-index-out-of-range | no | mimiclaw | 3 | cx-old-loop | yes | 3 | 1592 | 542 | 22.439 | 21.645 | 1.951 | 74.026 | 29.942 | 75.977 |
| run-and-debug-index-out-of-range | no | mimiclaw | 3 | cx-wasm | yes | 3 | 1592 | 542 | 178.000 | 141.000 | 15.000 | 565.000 | 246.000 | 580.000 |
| run-and-debug-index-out-of-range | no | mimiclaw | 3 | cx-old-loop (record) | yes | 3 | 1592 | 542 | 24.838 | 20.656 | 5267.599 | 593.484 | 547.990 | 5861.083 |
| run-and-debug-index-out-of-range | no | pi | 1 | pi-cli (record) | yes | 3 | 8 | 394 | 0.000 | 0.000 | 2512.829 | 885.287 | 885.287 | 3398.116 |
| run-and-debug-index-out-of-range | no | pi | 2 | pi-cli (record) | yes | 3 | 8 | 443 | 0.000 | 0.000 | 2896.277 | 805.392 | 805.392 | 3701.669 |
| run-and-debug-index-out-of-range | no | pi | 3 | pi-cli (record) | yes | 4 | 10 | 563 | 0.000 | 0.000 | 3384.763 | 791.131 | 791.131 | 4175.894 |
| write-program-fizzbuzz | no | femtoclaw | 1 | c-reference | no | 2 | 888 | 827 | 0.222 | 0.064 | 9.752 | 5.133 | 4.847 | 14.885 |
| write-program-fizzbuzz | no | femtoclaw | 1 | cx-old-loop | no | 2 | 888 | 827 | 17.888 | 21.930 | 1.604 | 73.601 | 33.783 | 75.205 |
| write-program-fizzbuzz | no | femtoclaw | 1 | cx-wasm | no | 2 | 888 | 827 | 126.000 | 132.000 | 10.000 | 510.000 | 252.000 | 520.000 |
| write-program-fizzbuzz | no | femtoclaw | 1 | cx-old-loop (record) | no | 2 | 888 | 827 | 19.789 | 21.064 | 5155.004 | 469.672 | 428.819 | 5624.676 |
| write-program-fizzbuzz | no | femtoclaw | 2 | c-reference | no | 2 | 594 | 642 | 0.206 | 0.049 | 9.037 | 5.026 | 4.771 | 14.063 |
| write-program-fizzbuzz | no | femtoclaw | 2 | cx-old-loop | no | 2 | 594 | 642 | 17.102 | 17.854 | 1.479 | 64.903 | 29.947 | 66.382 |
| write-program-fizzbuzz | no | femtoclaw | 2 | cx-wasm | no | 2 | 594 | 642 | 153.000 | 131.000 | 11.000 | 544.000 | 260.000 | 555.000 |
| write-program-fizzbuzz | no | femtoclaw | 2 | cx-old-loop (record) | no | 2 | 594 | 642 | 17.394 | 17.728 | 5090.711 | 434.539 | 399.417 | 5525.250 |
| write-program-fizzbuzz | no | femtoclaw | 3 | c-reference | no | 2 | 563 | 516 | 0.185 | 0.059 | 9.933 | 6.326 | 6.082 | 16.259 |
| write-program-fizzbuzz | no | femtoclaw | 3 | cx-old-loop | no | 2 | 563 | 516 | 18.792 | 16.802 | 2.323 | 61.001 | 25.407 | 63.324 |
| write-program-fizzbuzz | no | femtoclaw | 3 | cx-wasm | no | 2 | 563 | 516 | 137.000 | 119.000 | 9.000 | 477.000 | 221.000 | 486.000 |
| write-program-fizzbuzz | no | femtoclaw | 3 | cx-old-loop (record) | no | 2 | 563 | 516 | 17.472 | 15.133 | 4879.607 | 417.454 | 384.849 | 5297.061 |
| write-program-fizzbuzz | no | mimiclaw | 1 | c-reference | no | 2 | 790 | 647 | 0.199 | 0.070 | 10.971 | 5.347 | 5.078 | 16.318 |
| write-program-fizzbuzz | no | mimiclaw | 1 | cx-old-loop | no | 2 | 790 | 647 | 17.430 | 19.458 | 1.538 | 67.712 | 30.824 | 69.250 |
| write-program-fizzbuzz | no | mimiclaw | 1 | cx-wasm | no | 2 | 790 | 647 | 196.000 | 209.000 | 17.000 | 906.000 | 501.000 | 923.000 |
| write-program-fizzbuzz | no | mimiclaw | 1 | cx-old-loop (record) | no | 2 | 790 | 647 | 16.583 | 16.099 | 3620.538 | 397.408 | 364.726 | 4017.946 |
| write-program-fizzbuzz | no | mimiclaw | 2 | c-reference | no | 2 | 890 | 749 | 0.181 | 0.062 | 11.634 | 5.951 | 5.708 | 17.585 |
| write-program-fizzbuzz | no | mimiclaw | 2 | cx-old-loop | no | 2 | 890 | 749 | 15.962 | 19.533 | 1.505 | 65.691 | 30.196 | 67.196 |
| write-program-fizzbuzz | no | mimiclaw | 2 | cx-wasm | no | 2 | 890 | 749 | 268.000 | 277.000 | 21.000 | 1150.000 | 605.000 | 1171.000 |
| write-program-fizzbuzz | no | mimiclaw | 2 | cx-old-loop (record) | no | 2 | 890 | 749 | 15.667 | 22.626 | 4501.802 | 426.027 | 387.734 | 4927.829 |
| write-program-fizzbuzz | no | mimiclaw | 3 | c-reference | no | 2 | 576 | 567 | 0.171 | 0.076 | 9.183 | 5.152 | 4.905 | 14.335 |
| write-program-fizzbuzz | no | mimiclaw | 3 | cx-old-loop | no | 2 | 576 | 567 | 15.124 | 15.199 | 1.263 | 56.915 | 26.592 | 58.178 |
| write-program-fizzbuzz | no | mimiclaw | 3 | cx-wasm | no | 2 | 576 | 567 | 278.000 | 225.000 | 20.000 | 970.000 | 467.000 | 990.000 |
| write-program-fizzbuzz | no | mimiclaw | 3 | cx-old-loop (record) | no | 2 | 576 | 567 | 15.774 | 16.638 | 3430.625 | 407.715 | 375.303 | 3838.340 |
| write-program-fizzbuzz | no | pi | 1 | pi-cli (record) | no | 3 | 8 | 771 | 0.000 | 0.000 | 4290.340 | 817.803 | 817.803 | 5108.143 |
| write-program-fizzbuzz | no | pi | 2 | pi-cli (record) | no | 3 | 8 | 680 | 0.000 | 0.000 | 3906.289 | 817.097 | 817.097 | 4723.386 |
| write-program-fizzbuzz | no | pi | 3 | pi-cli (record) | no | 3 | 8 | 669 | 0.000 | 0.000 | 3600.351 | 815.166 | 815.166 | 4415.517 |
| write-program-hello | no | femtoclaw | 1 | c-reference | yes | 2 | 373 | 319 | 0.192 | 0.065 | 10.216 | 5.357 | 5.100 | 15.573 |
| write-program-hello | no | femtoclaw | 1 | cx-old-loop | yes | 2 | 373 | 319 | 19.281 | 15.029 | 1.216 | 53.557 | 19.247 | 54.773 |
| write-program-hello | no | femtoclaw | 1 | cx-wasm | yes | 2 | 373 | 319 | 268.000 | 221.000 | 19.000 | 888.000 | 399.000 | 907.000 |
| write-program-hello | no | femtoclaw | 1 | cx-old-loop (record) | yes | 2 | 373 | 319 | 18.279 | 15.913 | 4148.585 | 423.097 | 388.905 | 4571.682 |
| write-program-hello | no | femtoclaw | 2 | c-reference | yes | 2 | 373 | 378 | 0.208 | 0.064 | 9.008 | 4.562 | 4.290 | 13.570 |
| write-program-hello | no | femtoclaw | 2 | cx-old-loop | yes | 2 | 373 | 378 | 19.195 | 13.808 | 1.443 | 51.039 | 18.036 | 52.482 |
| write-program-hello | no | femtoclaw | 2 | cx-wasm | yes | 2 | 373 | 378 | 272.000 | 194.000 | 16.000 | 784.000 | 318.000 | 800.000 |
| write-program-hello | no | femtoclaw | 2 | cx-old-loop (record) | yes | 2 | 373 | 378 | 17.539 | 13.544 | 3252.839 | 384.406 | 353.323 | 3637.245 |
| write-program-hello | no | femtoclaw | 3 | c-reference | yes | 2 | 373 | 350 | 0.247 | 0.072 | 11.478 | 4.774 | 4.455 | 16.252 |
| write-program-hello | no | femtoclaw | 3 | cx-old-loop | yes | 2 | 373 | 350 | 17.528 | 12.999 | 1.307 | 48.723 | 18.196 | 50.030 |
| write-program-hello | no | femtoclaw | 3 | cx-wasm | yes | 2 | 373 | 350 | 247.000 | 199.000 | 19.000 | 894.000 | 448.000 | 913.000 |
| write-program-hello | no | femtoclaw | 3 | cx-old-loop (record) | yes | 2 | 373 | 350 | 18.435 | 13.434 | 2967.236 | 387.226 | 355.357 | 3354.462 |
| write-program-hello | no | mimiclaw | 1 | c-reference | yes | 2 | 373 | 417 | 0.178 | 0.055 | 9.045 | 5.886 | 5.653 | 14.931 |
| write-program-hello | no | mimiclaw | 1 | cx-old-loop | yes | 2 | 373 | 417 | 15.049 | 13.729 | 1.194 | 45.283 | 16.505 | 46.477 |
| write-program-hello | no | mimiclaw | 1 | cx-wasm | yes | 2 | 373 | 417 | 322.000 | 219.000 | 16.000 | 974.000 | 433.000 | 990.000 |
| write-program-hello | no | mimiclaw | 1 | cx-old-loop (record) | yes | 2 | 373 | 417 | 16.589 | 14.909 | 5089.968 | 349.311 | 317.813 | 5439.279 |
| write-program-hello | no | mimiclaw | 2 | c-reference | yes | 2 | 373 | 342 | 0.191 | 0.094 | 8.953 | 5.334 | 5.049 | 14.287 |
| write-program-hello | no | mimiclaw | 2 | cx-old-loop | yes | 2 | 373 | 342 | 15.029 | 12.666 | 0.754 | 44.960 | 17.265 | 45.714 |
| write-program-hello | no | mimiclaw | 2 | cx-wasm | yes | 2 | 373 | 342 | 149.000 | 110.000 | 6.000 | 480.000 | 221.000 | 486.000 |
| write-program-hello | no | mimiclaw | 2 | cx-old-loop (record) | yes | 2 | 373 | 342 | 16.968 | 15.171 | 4121.116 | 365.351 | 333.212 | 4486.467 |
| write-program-hello | no | mimiclaw | 3 | c-reference | yes | 3 | 627 | 557 | 0.307 | 0.108 | 15.297 | 10.336 | 9.921 | 25.633 |
| write-program-hello | no | mimiclaw | 3 | cx-old-loop | yes | 3 | 627 | 557 | 23.144 | 22.124 | 1.843 | 64.768 | 19.500 | 66.611 |
| write-program-hello | no | mimiclaw | 3 | cx-wasm | yes | 3 | 627 | 557 | 183.000 | 161.000 | 10.000 | 528.000 | 184.000 | 538.000 |
| write-program-hello | no | mimiclaw | 3 | cx-old-loop (record) | yes | 3 | 627 | 557 | 23.129 | 22.543 | 4883.087 | 507.160 | 461.488 | 5390.247 |
| write-program-hello | no | pi | 1 | pi-cli (record) | yes | 3 | 8 | 399 | 0.000 | 0.000 | 2782.133 | 812.581 | 812.581 | 3594.714 |
| write-program-hello | no | pi | 2 | pi-cli (record) | yes | 3 | 8 | 377 | 0.000 | 0.000 | 2613.432 | 821.622 | 821.622 | 3435.054 |
| write-program-hello | no | pi | 3 | pi-cli (record) | yes | 3 | 8 | 462 | 0.000 | 0.000 | 2860.584 | 851.756 | 851.756 | 3712.340 |
| write-program-primes-below-30 | no | femtoclaw | 1 | c-reference | no | 3 | 653 | 951 | 0.397 | 0.101 | 13.984 | 10.516 | 10.018 | 24.500 |
| write-program-primes-below-30 | no | femtoclaw | 1 | cx-old-loop | no | 3 | 653 | 951 | 25.565 | 28.321 | 1.512 | 86.153 | 32.267 | 87.665 |
| write-program-primes-below-30 | no | femtoclaw | 1 | cx-wasm | no | 3 | 653 | 951 | 186.000 | 178.000 | 8.000 | 608.000 | 244.000 | 616.000 |
| write-program-primes-below-30 | no | femtoclaw | 1 | cx-old-loop (record) | no | 3 | 653 | 951 | 28.572 | 29.653 | 6260.773 | 660.154 | 601.929 | 6920.927 |
| write-program-primes-below-30 | no | femtoclaw | 2 | c-reference | no | 3 | 1182 | 1414 | 0.305 | 0.123 | 13.850 | 10.088 | 9.660 | 23.938 |
| write-program-primes-below-30 | no | femtoclaw | 2 | cx-old-loop | no | 3 | 1182 | 1414 | 26.605 | 32.855 | 2.024 | 96.405 | 36.945 | 98.429 |
| write-program-primes-below-30 | no | femtoclaw | 2 | cx-wasm | no | 3 | 1182 | 1414 | 374.000 | 406.000 | 19.000 | 1360.000 | 580.000 | 1379.000 |
| write-program-primes-below-30 | no | femtoclaw | 2 | cx-old-loop (record) | no | 3 | 1182 | 1414 | 30.901 | 33.232 | 8153.129 | 724.265 | 660.132 | 8877.394 |
| write-program-primes-below-30 | no | femtoclaw | 3 | c-reference | no | 3 | 663 | 1021 | 0.286 | 0.083 | 13.576 | 9.041 | 8.672 | 22.617 |
| write-program-primes-below-30 | no | femtoclaw | 3 | cx-old-loop | no | 3 | 663 | 1021 | 27.584 | 31.011 | 1.629 | 94.704 | 36.109 | 96.333 |
| write-program-primes-below-30 | no | femtoclaw | 3 | cx-wasm | no | 3 | 663 | 1021 | 182.000 | 184.000 | 8.000 | 637.000 | 271.000 | 645.000 |
| write-program-primes-below-30 | no | femtoclaw | 3 | cx-old-loop (record) | no | 3 | 663 | 1021 | 28.070 | 34.126 | 6710.620 | 742.175 | 679.979 | 7452.795 |
| write-program-primes-below-30 | no | mimiclaw | 1 | c-reference | no | 2 | 507 | 727 | 0.210 | 0.094 | 10.738 | 9.895 | 9.591 | 20.633 |
| write-program-primes-below-30 | no | mimiclaw | 1 | cx-old-loop | no | 2 | 507 | 727 | 20.887 | 24.236 | 0.899 | 78.751 | 33.628 | 79.650 |
| write-program-primes-below-30 | no | mimiclaw | 1 | cx-wasm | no | 2 | 507 | 727 | 97.000 | 123.000 | 4.000 | 472.000 | 252.000 | 476.000 |
| write-program-primes-below-30 | no | mimiclaw | 1 | cx-old-loop (record) | no | 2 | 507 | 727 | 15.337 | 22.057 | 6355.169 | 459.844 | 422.450 | 6815.013 |
| write-program-primes-below-30 | no | mimiclaw | 2 | c-reference | no | 5 | 1967 | 1570 | 0.456 | 0.134 | 21.758 | 9.636 | 9.046 | 31.394 |
| write-program-primes-below-30 | no | mimiclaw | 2 | cx-old-loop | no | 5 | 1967 | 1570 | 39.260 | 47.871 | 2.363 | 124.984 | 37.853 | 127.347 |
| write-program-primes-below-30 | no | mimiclaw | 2 | cx-wasm | no | 5 | 1967 | 1570 | 240.000 | 291.000 | 9.000 | 793.000 | 262.000 | 802.000 |
| write-program-primes-below-30 | no | mimiclaw | 2 | cx-old-loop (record) | no | 5 | 1967 | 1570 | 44.561 | 50.495 | 12159.623 | 1026.313 | 931.257 | 13185.936 |
| write-program-primes-below-30 | no | mimiclaw | 3 | c-reference | no | 3 | 864 | 837 | 0.272 | 0.098 | 13.243 | 12.661 | 12.291 | 25.904 |
| write-program-primes-below-30 | no | mimiclaw | 3 | cx-old-loop | no | 3 | 864 | 837 | 22.741 | 27.229 | 1.446 | 78.512 | 28.542 | 79.958 |
| write-program-primes-below-30 | no | mimiclaw | 3 | cx-wasm | no | 3 | 864 | 837 | 169.000 | 181.000 | 8.000 | 577.000 | 227.000 | 585.000 |
| write-program-primes-below-30 | no | mimiclaw | 3 | cx-old-loop (record) | no | 3 | 864 | 837 | 24.695 | 44.279 | 8077.410 | 665.483 | 596.509 | 8742.893 |
| write-program-primes-below-30 | no | pi | 1 | pi-cli (record) | no | 7 | 16 | 2007 | 0.000 | 0.000 | 19567.797 | 1066.951 | 1066.951 | 20634.748 |
| write-program-primes-below-30 | no | pi | 2 | pi-cli (record) | no | 8 | 18 | 1674 | 0.000 | 0.000 | 14422.977 | 941.355 | 941.355 | 15364.332 |
| write-program-primes-below-30 | no | pi | 3 | pi-cli (record) | no | 8 | 18 | 1714 | 0.000 | 0.000 | 15594.190 | 1153.785 | 1153.785 | 16747.975 |
| write-program-sort-ints | no | femtoclaw | 1 | c-reference | no | 2 | 902 | 1298 | 0.212 | 0.070 | 10.352 | 4.813 | 4.531 | 15.165 |
| write-program-sort-ints | no | femtoclaw | 1 | cx-old-loop | no | 2 | 902 | 1298 | 17.079 | 22.052 | 1.218 | 84.395 | 45.264 | 85.613 |
| write-program-sort-ints | no | femtoclaw | 1 | cx-wasm | no | 2 | 902 | 1298 | 115.000 | 145.000 | 8.000 | 590.000 | 330.000 | 598.000 |
| write-program-sort-ints | no | femtoclaw | 1 | cx-old-loop (record) | no | 2 | 902 | 1298 | 17.979 | 22.699 | 6118.058 | 503.343 | 462.665 | 6621.401 |
| write-program-sort-ints | no | femtoclaw | 2 | c-reference | no | 4 | 1582 | 1822 | 0.425 | 0.114 | 19.835 | 14.223 | 13.684 | 34.058 |
| write-program-sort-ints | no | femtoclaw | 2 | cx-old-loop | no | 4 | 1582 | 1822 | 34.377 | 40.719 | 2.258 | 125.677 | 50.581 | 127.935 |
| write-program-sort-ints | no | femtoclaw | 2 | cx-wasm | no | 4 | 1582 | 1822 | 266.000 | 248.000 | 16.000 | 895.000 | 381.000 | 911.000 |
| write-program-sort-ints | no | femtoclaw | 2 | cx-old-loop (record) | no | 4 | 1582 | 1822 | 35.794 | 44.875 | 9771.382 | 939.165 | 858.496 | 10710.547 |
| write-program-sort-ints | no | femtoclaw | 3 | c-reference | no | 2 | 1405 | 1295 | 0.210 | 0.063 | 8.989 | 5.021 | 4.748 | 14.010 |
| write-program-sort-ints | no | femtoclaw | 3 | cx-old-loop | no | 2 | 1405 | 1295 | 17.248 | 23.689 | 1.596 | 88.000 | 47.063 | 89.596 |
| write-program-sort-ints | no | femtoclaw | 3 | cx-wasm | no | 2 | 1405 | 1295 | 116.000 | 136.000 | 8.000 | 586.000 | 334.000 | 594.000 |
| write-program-sort-ints | no | femtoclaw | 3 | cx-old-loop (record) | no | 2 | 1405 | 1295 | 17.735 | 35.311 | 6558.434 | 577.628 | 524.582 | 7136.062 |
| write-program-sort-ints | no | mimiclaw | 1 | c-reference | no | 3 | 1237 | 1502 | 0.269 | 0.087 | 13.973 | 9.829 | 9.473 | 23.802 |
| write-program-sort-ints | no | mimiclaw | 1 | cx-old-loop | no | 3 | 1237 | 1502 | 22.718 | 29.516 | 1.897 | 99.555 | 47.321 | 101.452 |
| write-program-sort-ints | no | mimiclaw | 1 | cx-wasm | no | 3 | 1237 | 1502 | 148.000 | 192.000 | 13.000 | 683.000 | 343.000 | 696.000 |
| write-program-sort-ints | no | mimiclaw | 1 | cx-old-loop (record) | no | 3 | 1237 | 1502 | 25.162 | 30.358 | 7557.563 | 637.716 | 582.196 | 8195.279 |
| write-program-sort-ints | no | mimiclaw | 2 | c-reference | no | 2 | 1393 | 1408 | 0.206 | 0.087 | 10.551 | 4.911 | 4.618 | 15.462 |
| write-program-sort-ints | no | mimiclaw | 2 | cx-old-loop | no | 2 | 1393 | 1408 | 15.380 | 24.055 | 2.470 | 89.804 | 50.369 | 92.274 |
| write-program-sort-ints | no | mimiclaw | 2 | cx-wasm | no | 2 | 1393 | 1408 | 147.000 | 191.000 | 16.000 | 706.000 | 368.000 | 722.000 |
| write-program-sort-ints | no | mimiclaw | 2 | cx-old-loop (record) | no | 2 | 1393 | 1408 | 16.379 | 26.377 | 7014.619 | 515.435 | 472.679 | 7530.054 |
| write-program-sort-ints | no | mimiclaw | 3 | c-reference | no | 3 | 1276 | 1176 | 0.330 | 0.085 | 14.718 | 9.455 | 9.040 | 24.173 |
| write-program-sort-ints | no | mimiclaw | 3 | cx-old-loop | no | 3 | 1276 | 1176 | 22.327 | 29.168 | 2.558 | 95.231 | 43.736 | 97.789 |
| write-program-sort-ints | no | mimiclaw | 3 | cx-wasm | no | 3 | 1276 | 1176 | 174.000 | 181.000 | 17.000 | 717.000 | 362.000 | 734.000 |
| write-program-sort-ints | no | mimiclaw | 3 | cx-old-loop (record) | no | 3 | 1276 | 1176 | 24.321 | 35.397 | 8665.777 | 646.268 | 586.550 | 9312.045 |
| write-program-sort-ints | no | pi | 1 | pi-cli (record) | no | 3 | 8 | 1588 | 0.000 | 0.000 | 7118.754 | 864.047 | 864.047 | 7982.801 |
| write-program-sort-ints | no | pi | 2 | pi-cli (record) | no | 8 | 18 | 1806 | 0.000 | 0.000 | 9535.559 | 864.265 | 864.265 | 10399.824 |
| write-program-sort-ints | no | pi | 3 | pi-cli (record) | no | 5 | 12 | 1905 | 0.000 | 0.000 | 9129.668 | 864.784 | 864.784 | 9994.452 |
| write-program-square-function | no | femtoclaw | 1 | c-reference | yes | 3 | 1308 | 906 | 0.295 | 0.094 | 14.945 | 5.762 | 5.373 | 20.707 |
| write-program-square-function | no | femtoclaw | 1 | cx-old-loop | yes | 3 | 1308 | 906 | 27.792 | 27.694 | 1.991 | 87.531 | 32.045 | 89.522 |
| write-program-square-function | no | femtoclaw | 1 | cx-wasm | yes | 3 | 1308 | 906 | 205.000 | 228.000 | 12.000 | 716.000 | 283.000 | 728.000 |
| write-program-square-function | no | femtoclaw | 1 | cx-old-loop (record) | yes | 3 | 1308 | 906 | 28.415 | 30.970 | 5116.843 | 661.752 | 602.367 | 5778.595 |
| write-program-square-function | no | femtoclaw | 2 | c-reference | yes | 3 | 1360 | 782 | 0.305 | 0.091 | 17.568 | 4.744 | 4.348 | 22.312 |
| write-program-square-function | no | femtoclaw | 2 | cx-old-loop | yes | 3 | 1360 | 782 | 26.466 | 27.010 | 2.051 | 87.594 | 34.118 | 89.645 |
| write-program-square-function | no | femtoclaw | 2 | cx-wasm | yes | 3 | 1360 | 782 | 219.000 | 175.000 | 11.000 | 634.000 | 240.000 | 645.000 |
| write-program-square-function | no | femtoclaw | 2 | cx-old-loop (record) | yes | 3 | 1360 | 782 | 27.041 | 26.817 | 4809.916 | 650.301 | 596.443 | 5460.217 |
| write-program-square-function | no | femtoclaw | 3 | c-reference | yes | 3 | 1270 | 918 | 0.328 | 0.114 | 14.497 | 5.789 | 5.347 | 20.286 |
| write-program-square-function | no | femtoclaw | 3 | cx-old-loop | yes | 3 | 1270 | 918 | 26.759 | 27.683 | 2.062 | 86.989 | 32.547 | 89.051 |
| write-program-square-function | no | femtoclaw | 3 | cx-wasm | yes | 3 | 1270 | 918 | 183.000 | 193.000 | 15.000 | 631.000 | 255.000 | 646.000 |
| write-program-square-function | no | femtoclaw | 3 | cx-old-loop (record) | yes | 3 | 1270 | 918 | 26.653 | 30.739 | 5414.264 | 681.088 | 623.696 | 6095.352 |
| write-program-square-function | no | mimiclaw | 1 | c-reference | yes | 3 | 1308 | 800 | 0.334 | 0.087 | 13.852 | 6.052 | 5.631 | 19.904 |
| write-program-square-function | no | mimiclaw | 1 | cx-old-loop | yes | 3 | 1308 | 800 | 24.113 | 27.891 | 2.057 | 83.965 | 31.961 | 86.022 |
| write-program-square-function | no | mimiclaw | 1 | cx-wasm | yes | 3 | 1308 | 800 | 163.000 | 175.000 | 10.000 | 574.000 | 236.000 | 584.000 |
| write-program-square-function | no | mimiclaw | 1 | cx-old-loop (record) | yes | 3 | 1308 | 800 | 23.120 | 28.636 | 5542.745 | 573.013 | 521.257 | 6115.758 |
| write-program-square-function | no | mimiclaw | 2 | c-reference | yes | 3 | 1270 | 666 | 0.280 | 0.112 | 14.145 | 5.464 | 5.072 | 19.609 |
| write-program-square-function | no | mimiclaw | 2 | cx-old-loop | yes | 3 | 1270 | 666 | 23.126 | 25.686 | 1.783 | 75.915 | 27.103 | 77.698 |
| write-program-square-function | no | mimiclaw | 2 | cx-wasm | yes | 3 | 1270 | 666 | 158.000 | 216.000 | 11.000 | 599.000 | 225.000 | 610.000 |
| write-program-square-function | no | mimiclaw | 2 | cx-old-loop (record) | yes | 3 | 1270 | 666 | 24.354 | 27.922 | 4977.913 | 567.630 | 515.354 | 5545.543 |
| write-program-square-function | no | mimiclaw | 3 | c-reference | yes | 3 | 1336 | 847 | 0.279 | 0.088 | 15.567 | 5.912 | 5.545 | 21.479 |
| write-program-square-function | no | mimiclaw | 3 | cx-old-loop | yes | 3 | 1336 | 847 | 22.944 | 25.964 | 1.757 | 79.410 | 30.502 | 81.167 |
| write-program-square-function | no | mimiclaw | 3 | cx-wasm | yes | 3 | 1336 | 847 | 153.000 | 177.000 | 10.000 | 552.000 | 222.000 | 562.000 |
| write-program-square-function | no | mimiclaw | 3 | cx-old-loop (record) | yes | 3 | 1336 | 847 | 23.115 | 28.340 | 6355.119 | 571.271 | 519.816 | 6926.390 |
| write-program-square-function | no | pi | 1 | pi-cli (record) | yes | 3 | 8 | 749 | 0.000 | 0.000 | 3707.009 | 875.649 | 875.649 | 4582.658 |
| write-program-square-function | no | pi | 2 | pi-cli (record) | yes | 3 | 8 | 711 | 0.000 | 0.000 | 3481.821 | 825.269 | 825.269 | 4307.090 |
| write-program-square-function | no | pi | 3 | pi-cli (record) | yes | 3 | 8 | 739 | 0.000 | 0.000 | 3645.043 | 813.835 | 813.835 | 4458.878 |
| write-script-count-lines | no | femtoclaw | 1 | c-reference | no | 5 | 2414 | 3114 | 0.598 | 0.165 | 24.327 | 10.338 | 9.575 | 34.665 |
| write-script-count-lines | no | femtoclaw | 1 | cx-old-loop | no | 5 | 2414 | 3114 | 43.329 | 72.717 | 3.390 | 184.941 | 68.895 | 188.331 |
| write-script-count-lines | no | femtoclaw | 1 | cx-wasm | no | 5 | 2414 | 3114 | 281.000 | 411.000 | 16.000 | 1169.000 | 477.000 | 1185.000 |
| write-script-count-lines | no | femtoclaw | 1 | cx-old-loop (record) | no | 5 | 2414 | 3114 | 43.875 | 69.909 | 19037.688 | 1269.217 | 1155.433 | 20306.905 |
| write-script-count-lines | no | femtoclaw | 2 | c-reference | no | 5 | 2008 | 2130 | 0.613 | 0.161 | 26.524 | 14.147 | 13.373 | 40.671 |
| write-script-count-lines | no | femtoclaw | 2 | cx-old-loop | no | 5 | 2008 | 2130 | 44.989 | 56.450 | 3.034 | 155.038 | 53.599 | 158.072 |
| write-script-count-lines | no | femtoclaw | 2 | cx-wasm | no | 5 | 2008 | 2130 | 326.000 | 367.000 | 16.000 | 1072.000 | 379.000 | 1088.000 |
| write-script-count-lines | no | femtoclaw | 2 | cx-old-loop (record) | no | 5 | 2008 | 2130 | 48.084 | 58.737 | 16113.755 | 1165.136 | 1058.315 | 17278.891 |
| write-script-count-lines | no | femtoclaw | 3 | c-reference | no | 4 | 1461 | 1845 | 0.415 | 0.128 | 20.440 | 9.912 | 9.369 | 30.352 |
| write-script-count-lines | no | femtoclaw | 3 | cx-old-loop | no | 4 | 1461 | 1845 | 37.968 | 46.682 | 2.320 | 133.249 | 48.599 | 135.569 |
| write-script-count-lines | no | femtoclaw | 3 | cx-wasm | no | 4 | 1461 | 1845 | 224.000 | 258.000 | 10.000 | 851.000 | 369.000 | 861.000 |
| write-script-count-lines | no | femtoclaw | 3 | cx-old-loop (record) | no | 4 | 1461 | 1845 | 35.576 | 47.451 | 12548.151 | 928.929 | 845.902 | 13477.080 |
| write-script-count-lines | no | mimiclaw | 1 | c-reference | no | 3 | 1324 | 1664 | 0.328 | 0.107 | 14.945 | 9.796 | 9.361 | 24.741 |
| write-script-count-lines | no | mimiclaw | 1 | cx-old-loop | no | 3 | 1324 | 1664 | 24.506 | 38.817 | 1.855 | 113.623 | 50.300 | 115.478 |
| write-script-count-lines | no | mimiclaw | 1 | cx-wasm | no | 3 | 1324 | 1664 | 144.000 | 217.000 | 10.000 | 798.000 | 437.000 | 808.000 |
| write-script-count-lines | no | mimiclaw | 1 | cx-old-loop (record) | no | 3 | 1324 | 1664 | 25.008 | 40.815 | 13380.738 | 681.736 | 615.913 | 14062.474 |
| write-script-count-lines | no | mimiclaw | 2 | c-reference | no | 3 | 1315 | 1497 | 0.350 | 0.097 | 14.496 | 8.793 | 8.346 | 23.289 |
| write-script-count-lines | no | mimiclaw | 2 | cx-old-loop | no | 3 | 1315 | 1497 | 23.885 | 38.014 | 1.897 | 107.890 | 45.991 | 109.787 |
| write-script-count-lines | no | mimiclaw | 2 | cx-wasm | no | 3 | 1315 | 1497 | 252.000 | 300.000 | 24.000 | 957.000 | 405.000 | 981.000 |
| write-script-count-lines | no | mimiclaw | 2 | cx-old-loop (record) | no | 3 | 1315 | 1497 | 25.994 | 34.092 | 9949.731 | 666.266 | 606.180 | 10615.997 |
| write-script-count-lines | no | mimiclaw | 3 | c-reference | no | 5 | 2360 | 2407 | 0.500 | 0.166 | 22.382 | 14.864 | 14.198 | 37.246 |
| write-script-count-lines | no | mimiclaw | 3 | cx-old-loop | no | 5 | 2360 | 2407 | 39.135 | 58.740 | 2.274 | 144.913 | 47.038 | 147.187 |
| write-script-count-lines | no | mimiclaw | 3 | cx-wasm | no | 5 | 2360 | 2407 | 355.000 | 516.000 | 17.000 | 1461.000 | 590.000 | 1478.000 |
| write-script-count-lines | no | mimiclaw | 3 | cx-old-loop (record) | no | 5 | 2360 | 2407 | 38.390 | 57.400 | 21342.364 | 1092.039 | 996.249 | 22434.403 |
| write-script-count-lines | no | pi | 1 | pi-cli (record) | no | 8 | 18 | 2385 | 0.000 | 0.000 | 13265.242 | 869.108 | 869.108 | 14134.350 |
| write-script-count-lines | no | pi | 2 | pi-cli (record) | no | 7 | 16 | 1738 | 0.000 | 0.000 | 10160.563 | 943.878 | 943.878 | 11104.441 |
| write-script-count-lines | no | pi | 3 | pi-cli (record) | no | 6 | 14 | 1303 | 0.000 | 0.000 | 8018.775 | 833.207 | 833.207 | 8851.982 |
| write-script-filter-errors | no | femtoclaw | 1 | c-reference | no | 3 | 1358 | 2039 | 0.302 | 0.084 | 13.774 | 8.099 | 7.713 | 21.873 |
| write-script-filter-errors | no | femtoclaw | 1 | cx-old-loop | no | 3 | 1358 | 2039 | 30.704 | 40.037 | 2.954 | 134.599 | 63.858 | 137.553 |
| write-script-filter-errors | no | femtoclaw | 1 | cx-wasm | no | 3 | 1358 | 2039 | 175.000 | 238.000 | 14.000 | 811.000 | 398.000 | 825.000 |
| write-script-filter-errors | no | femtoclaw | 1 | cx-old-loop (record) | no | 3 | 1358 | 2039 | 34.836 | 43.027 | 13057.710 | 800.476 | 722.613 | 13858.186 |
| write-script-filter-errors | no | femtoclaw | 2 | c-reference | no | 3 | 1397 | 2566 | 0.290 | 0.083 | 13.945 | 10.437 | 10.064 | 24.382 |
| write-script-filter-errors | no | femtoclaw | 2 | cx-old-loop | no | 3 | 1397 | 2566 | 26.972 | 44.817 | 3.099 | 127.705 | 55.916 | 130.804 |
| write-script-filter-errors | no | femtoclaw | 2 | cx-wasm | no | 3 | 1397 | 2566 | 164.000 | 246.000 | 14.000 | 784.000 | 374.000 | 798.000 |
| write-script-filter-errors | no | femtoclaw | 2 | cx-old-loop (record) | no | 3 | 1397 | 2566 | 26.353 | 50.742 | 15124.096 | 1035.260 | 958.165 | 16159.356 |
| write-script-filter-errors | no | femtoclaw | 3 | c-reference | no | 4 | 2371 | 2354 | 0.525 | 0.126 | 17.515 | 12.687 | 12.036 | 30.202 |
| write-script-filter-errors | no | femtoclaw | 3 | cx-old-loop | no | 4 | 2371 | 2354 | 34.626 | 54.719 | 3.085 | 168.494 | 79.149 | 171.579 |
| write-script-filter-errors | no | femtoclaw | 3 | cx-wasm | no | 4 | 2371 | 2354 | 231.000 | 332.000 | 15.000 | 1051.000 | 488.000 | 1066.000 |
| write-script-filter-errors | no | femtoclaw | 3 | cx-old-loop (record) | no | 4 | 2371 | 2354 | 42.795 | 56.683 | 14985.004 | 1053.800 | 954.322 | 16038.804 |
| write-script-filter-errors | no | mimiclaw | 1 | c-reference | no | 5 | 2560 | 2090 | 0.449 | 0.122 | 24.364 | 12.187 | 11.616 | 36.551 |
| write-script-filter-errors | no | mimiclaw | 1 | cx-old-loop | no | 5 | 2560 | 2090 | 37.665 | 53.323 | 3.184 | 144.841 | 53.853 | 148.025 |
| write-script-filter-errors | no | mimiclaw | 1 | cx-wasm | no | 5 | 2560 | 2090 | 234.000 | 330.000 | 16.000 | 951.000 | 387.000 | 967.000 |
| write-script-filter-errors | no | mimiclaw | 1 | cx-old-loop (record) | no | 5 | 2560 | 2090 | 41.973 | 56.887 | 13077.365 | 1055.623 | 956.763 | 14132.988 |
| write-script-filter-errors | no | mimiclaw | 2 | c-reference | no | 5 | 2677 | 2546 | 0.462 | 0.157 | 23.396 | 9.839 | 9.220 | 33.235 |
| write-script-filter-errors | no | mimiclaw | 2 | cx-old-loop | no | 5 | 2677 | 2546 | 38.540 | 60.516 | 3.582 | 161.073 | 62.017 | 164.655 |
| write-script-filter-errors | no | mimiclaw | 2 | cx-wasm | no | 5 | 2677 | 2546 | 224.000 | 327.000 | 16.000 | 964.000 | 413.000 | 980.000 |
| write-script-filter-errors | no | mimiclaw | 2 | cx-old-loop (record) | no | 5 | 2677 | 2546 | 39.441 | 63.429 | 15770.699 | 1120.969 | 1018.099 | 16891.668 |
| write-script-filter-errors | no | mimiclaw | 3 | c-reference | no | 6 | 3930 | 2853 | 0.584 | 0.181 | 26.527 | 14.297 | 13.532 | 40.824 |
| write-script-filter-errors | no | mimiclaw | 3 | cx-old-loop | no | 6 | 3930 | 2853 | 45.644 | 66.116 | 5.477 | 177.758 | 65.998 | 183.235 |
| write-script-filter-errors | no | mimiclaw | 3 | cx-wasm | no | 6 | 3930 | 2853 | 298.000 | 419.000 | 30.000 | 1216.000 | 499.000 | 1246.000 |
| write-script-filter-errors | no | mimiclaw | 3 | cx-old-loop (record) | no | 6 | 3930 | 2853 | 45.785 | 69.696 | 18137.177 | 1345.497 | 1230.016 | 19482.674 |
| write-script-filter-errors | no | pi | 1 | pi-cli (record) | no | 10 | 22 | 2300 | 0.000 | 0.000 | 14051.369 | 1001.937 | 1001.937 | 15053.306 |
| write-script-filter-errors | no | pi | 2 | pi-cli (record) | no | 7 | 16 | 2492 | 0.000 | 0.000 | 13440.789 | 926.299 | 926.299 | 14367.088 |
| write-script-filter-errors | no | pi | 3 | pi-cli (record) | no | 7 | 16 | 2609 | 0.000 | 0.000 | 13911.249 | 916.968 | 916.968 | 14828.217 |
| write-script-sum-by-name | no | femtoclaw | 1 | c-reference | no | 4 | 2729 | 2506 | 0.584 | 0.154 | 20.973 | 9.592 | 8.854 | 30.565 |
| write-script-sum-by-name | no | femtoclaw | 1 | cx-old-loop | no | 4 | 2729 | 2506 | 41.463 | 52.008 | 3.422 | 176.503 | 83.032 | 179.925 |
| write-script-sum-by-name | no | femtoclaw | 1 | cx-wasm | no | 4 | 2729 | 2506 | 243.000 | 388.000 | 16.000 | 1174.000 | 543.000 | 1190.000 |
| write-script-sum-by-name | no | femtoclaw | 1 | cx-old-loop (record) | no | 4 | 2729 | 2506 | 36.592 | 51.478 | 12274.514 | 1074.427 | 986.357 | 13348.941 |
| write-script-sum-by-name | no | femtoclaw | 2 | c-reference | no | 4 | 2983 | 2366 | 0.446 | 0.111 | 18.705 | 14.586 | 14.029 | 33.291 |
| write-script-sum-by-name | no | femtoclaw | 2 | cx-old-loop | no | 4 | 2983 | 2366 | 35.491 | 52.253 | 3.664 | 175.768 | 88.024 | 179.432 |
| write-script-sum-by-name | no | femtoclaw | 2 | cx-wasm | no | 4 | 2983 | 2366 | 206.000 | 303.000 | 18.000 | 1030.000 | 521.000 | 1048.000 |
| write-script-sum-by-name | no | femtoclaw | 2 | cx-old-loop (record) | no | 4 | 2983 | 2366 | 36.149 | 56.211 | 12075.349 | 1096.886 | 1004.526 | 13172.235 |
| write-script-sum-by-name | no | femtoclaw | 3 | c-reference | no | 6 | 4816 | 3206 | 0.671 | 0.211 | 30.194 | 13.616 | 12.734 | 43.810 |
| write-script-sum-by-name | no | femtoclaw | 3 | cx-old-loop | no | 6 | 4816 | 3206 | 53.262 | 74.766 | 5.523 | 204.816 | 76.788 | 210.339 |
| write-script-sum-by-name | no | femtoclaw | 3 | cx-wasm | no | 6 | 4816 | 3206 | 322.000 | 404.000 | 27.000 | 1216.000 | 490.000 | 1243.000 |
| write-script-sum-by-name | no | femtoclaw | 3 | cx-old-loop (record) | no | 6 | 4816 | 3206 | 53.804 | 83.707 | 17393.399 | 1564.626 | 1427.115 | 18958.025 |
| write-script-sum-by-name | no | mimiclaw | 1 | c-reference | no | 4 | 2924 | 1998 | 0.387 | 0.095 | 16.604 | 11.833 | 11.351 | 28.437 |
| write-script-sum-by-name | no | mimiclaw | 1 | cx-old-loop | no | 4 | 2924 | 1998 | 30.333 | 47.272 | 3.156 | 152.826 | 75.221 | 155.982 |
| write-script-sum-by-name | no | mimiclaw | 1 | cx-wasm | no | 4 | 2924 | 1998 | 198.000 | 271.000 | 17.000 | 956.000 | 487.000 | 973.000 |
| write-script-sum-by-name | no | mimiclaw | 1 | cx-old-loop (record) | no | 4 | 2924 | 1998 | 32.690 | 53.160 | 11437.061 | 1039.261 | 953.411 | 12476.322 |
| write-script-sum-by-name | no | mimiclaw | 2 | c-reference | no | 4 | 3077 | 2245 | 0.475 | 0.156 | 21.417 | 13.809 | 13.178 | 35.226 |
| write-script-sum-by-name | no | mimiclaw | 2 | cx-old-loop | no | 4 | 3077 | 2245 | 33.104 | 49.211 | 3.127 | 159.198 | 76.883 | 162.325 |
| write-script-sum-by-name | no | mimiclaw | 2 | cx-wasm | no | 4 | 3077 | 2245 | 196.000 | 279.000 | 12.000 | 948.000 | 473.000 | 960.000 |
| write-script-sum-by-name | no | mimiclaw | 2 | cx-old-loop (record) | no | 4 | 3077 | 2245 | 36.096 | 49.595 | 12547.325 | 971.262 | 885.571 | 13518.587 |
| write-script-sum-by-name | no | mimiclaw | 3 | c-reference | no | 3 | 1798 | 1866 | 0.301 | 0.096 | 14.408 | 10.240 | 9.843 | 24.648 |
| write-script-sum-by-name | no | mimiclaw | 3 | cx-old-loop | no | 3 | 1798 | 1866 | 23.243 | 40.620 | 2.726 | 130.131 | 66.268 | 132.857 |
| write-script-sum-by-name | no | mimiclaw | 3 | cx-wasm | no | 3 | 1798 | 1866 | 167.000 | 306.000 | 18.000 | 1013.000 | 540.000 | 1031.000 |
| write-script-sum-by-name | no | mimiclaw | 3 | cx-old-loop (record) | no | 3 | 1798 | 1866 | 30.571 | 61.296 | 10835.122 | 1024.427 | 932.560 | 11859.549 |
| write-script-sum-by-name | no | pi | 1 | pi-cli (record) | no | 8 | 18 | 2424 | 0.000 | 0.000 | 12769.460 | 990.501 | 990.501 | 13759.961 |
| write-script-sum-by-name | no | pi | 2 | pi-cli (record) | no | 6 | 14 | 3741 | 0.000 | 0.000 | 16421.891 | 922.875 | 922.875 | 17344.766 |
| write-script-sum-by-name | no | pi | 3 | pi-cli (record) | no | 8 | 18 | 3446 | 0.000 | 0.000 | 16806.693 | 929.932 | 929.932 | 17736.625 |
