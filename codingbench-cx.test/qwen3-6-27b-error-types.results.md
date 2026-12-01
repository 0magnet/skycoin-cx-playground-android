# Coding benchmark run

Model: openrouter at https://openrouter.ai/api/v1/chat/completions, model qwen/qwen3.6-27b
Recorded: 2026-12-01 23:40 UTC
Runs per task: 1, a task counts as solved when 1 of them solve it
Cost: $2.1423 from the usage of the replies

| Task | Tier | Category | Network tag | Agent | Run | Solved | Model turns | Tool calls | Bytes sent | Bytes received | Tokens in | Tokens out | Encode ms | Decode ms | Network ms | Other ms | Wall time | Note |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| fix-bug-compile-error-in-three-files | medium | fix-bug | no | femtoclaw | 1 | yes | 5 | 6 | 62046 | 2189 | 17835 | 461 | 44.716 | 18.924 | 8724.944 | 1343.754 | 10.4 s |  |
| fix-bug-compile-error-in-three-files | medium | fix-bug | no | mimiclaw | 1 | yes | 5 | 6 | 54841 | 2064 | 16350 | 484 | 47.079 | 15.419 | 19533.818 | 1145.479 | 20.9 s |  |
| fix-bug-compile-error-in-three-files | medium | fix-bug | no | pi | 1 | yes | 5 | 6 | 45157 | 1972 | 12006 | 420 | 0.000 | 0.000 | 3945.681 | 1190.154 | 5.1 s |  |
| fix-bug-const-not-supported | easy | fix-bug | no | femtoclaw | 1 | yes | 6 | 5 | 77797 | 3016 | 22419 | 1954 | 66.431 | 20.530 | 13607.500 | 1658.583 | 15.5 s |  |
| fix-bug-const-not-supported | easy | fix-bug | no | mimiclaw | 1 | yes | 6 | 5 | 69370 | 2862 | 19857 | 1248 | 65.714 | 23.009 | 8670.510 | 1626.190 | 10.6 s |  |
| fix-bug-const-not-supported | easy | fix-bug | no | pi | 1 | yes | 5 | 4 | 47221 | 2265 | 12580 | 619 | 0.000 | 0.000 | 4059.010 | 1285.946 | 5.3 s |  |
| fix-bug-greeting-typo | easy | fix-bug | no | femtoclaw | 1 | yes | 3 | 2 | 34963 | 997 | 10157 | 228 | 44.593 | 10.438 | 2698.649 | 799.622 | 3.8 s |  |
| fix-bug-greeting-typo | easy | fix-bug | no | mimiclaw | 1 | yes | 4 | 3 | 41697 | 1329 | 12057 | 367 | 47.854 | 15.861 | 7637.571 | 1198.981 | 9.1 s |  |
| fix-bug-greeting-typo | easy | fix-bug | no | pi | 1 | yes | 4 | 3 | 33946 | 1249 | 9296 | 228 | 0.000 | 0.000 | 22189.658 | 1333.238 | 23.5 s |  |
| fix-bug-max-of-negatives | medium | fix-bug | no | femtoclaw | 1 | yes | 4 | 3 | 48799 | 1801 | 14503 | 422 | 49.310 | 12.449 | 12202.099 | 1050.159 | 13.6 s |  |
| fix-bug-max-of-negatives | medium | fix-bug | no | mimiclaw | 1 | yes | 4 | 3 | 43185 | 1698 | 12585 | 512 | 36.955 | 10.672 | 5215.519 | 928.158 | 6.4 s |  |
| fix-bug-max-of-negatives | medium | fix-bug | no | pi | 1 | yes | 4 | 3 | 35686 | 1870 | 9692 | 547 | 0.000 | 0.000 | 4152.220 | 1155.678 | 5.3 s |  |
| fix-bug-off-by-one-edge-cases | medium | fix-bug | no | femtoclaw | 1 | yes | 4 | 3 | 51698 | 2949 | 15281 | 1196 | 40.396 | 19.429 | 8199.384 | 1179.010 | 9.7 s |  |
| fix-bug-off-by-one-edge-cases | medium | fix-bug | no | mimiclaw | 1 | yes | 4 | 3 | 45364 | 2365 | 13425 | 2042 | 42.968 | 14.755 | 9668.256 | 1209.743 | 11.2 s |  |
| fix-bug-off-by-one-edge-cases | medium | fix-bug | no | pi | 1 | yes | 5 | 4 | 47500 | 2343 | 13300 | 3407 | 0.000 | 0.000 | 17420.983 | 1333.775 | 18.7 s |  |
| fix-bug-remove-debug-print | easy | fix-bug | no | femtoclaw | 1 | yes | 4 | 3 | 47618 | 1317 | 13735 | 234 | 37.338 | 9.074 | 4074.046 | 951.724 | 5.2 s |  |
| fix-bug-remove-debug-print | easy | fix-bug | no | mimiclaw | 1 | yes | 4 | 3 | 42284 | 1474 | 12171 | 414 | 34.741 | 10.769 | 5144.156 | 895.501 | 6.3 s |  |
| fix-bug-remove-debug-print | easy | fix-bug | no | pi | 1 | yes | 3 | 2 | 25298 | 1142 | 6812 | 226 | 0.000 | 0.000 | 3660.709 | 1202.662 | 4.8 s |  |
| fix-bug-shared-slice-row | hard | fix-bug | no | femtoclaw | 1 | yes | 5 | 4 | 65529 | 2416 | 19421 | 721 | 45.457 | 14.248 | 9951.802 | 1392.362 | 11.6 s |  |
| fix-bug-shared-slice-row | hard | fix-bug | no | mimiclaw | 1 | yes | 4 | 3 | 45469 | 2022 | 13697 | 663 | 33.099 | 13.181 | 17386.974 | 1039.444 | 18.6 s |  |
| fix-bug-shared-slice-row | hard | fix-bug | no | pi | 1 | yes | 5 | 4 | 48967 | 2448 | 13785 | 775 | 0.000 | 0.000 | 24106.060 | 1241.560 | 25.3 s |  |
| fix-bug-stale-library-names | easy | fix-bug | no | femtoclaw | 1 | yes | 5 | 4 | 61720 | 2168 | 17738 | 435 | 57.536 | 14.190 | 5770.500 | 1270.597 | 7.3 s |  |
| fix-bug-stale-library-names | easy | fix-bug | no | mimiclaw | 1 | yes | 5 | 4 | 54180 | 2110 | 15562 | 556 | 58.345 | 16.101 | 6984.267 | 2024.384 | 9.2 s |  |
| fix-bug-stale-library-names | easy | fix-bug | no | pi | 1 | yes | 4 | 3 | 34768 | 1564 | 9294 | 341 | 0.000 | 0.000 | 2944.161 | 1156.626 | 4.0 s |  |
| fix-bug-sum-off-by-one | easy | fix-bug | no | femtoclaw | 1 | yes | 4 | 3 | 47867 | 1539 | 13980 | 400 | 41.475 | 13.691 | 3991.567 | 1066.829 | 5.3 s |  |
| fix-bug-sum-off-by-one | easy | fix-bug | no | mimiclaw | 1 | yes | 4 | 3 | 42185 | 1543 | 12630 | 424 | 36.709 | 14.718 | 26460.342 | 1022.900 | 27.7 s |  |
| fix-bug-sum-off-by-one | easy | fix-bug | no | pi | 1 | yes | 4 | 3 | 34694 | 1569 | 9390 | 414 | 0.000 | 0.000 | 2953.434 | 1156.550 | 4.1 s |  |
| fix-bug-three-bugs-two-files | hard | fix-bug | no | femtoclaw | 1 | yes | 10 | 15 | 161584 | 7179 | 46210 | 2524 | 114.758 | 62.812 | 16981.563 | 3481.139 | 20.9 s | the agent ended with exit status 1. |
| fix-bug-three-bugs-two-files | hard | fix-bug | no | mimiclaw | 1 | yes | 4 | 7 | 48334 | 3142 | 14013 | 1474 | 89.584 | 28.724 | 8509.291 | 1474.081 | 10.3 s |  |
| fix-bug-three-bugs-two-files | hard | fix-bug | no | pi | 1 | yes | 5 | 6 | 51999 | 3070 | 14292 | 1368 | 0.000 | 0.000 | 32985.990 | 1398.274 | 34.3 s |  |
| follow-instructions-aligned-table | medium | follow-instructions | no | femtoclaw | 1 | yes | 5 | 4 | 65789 | 3384 | 19102 | 1415 | 46.832 | 25.276 | 8108.539 | 1394.078 | 9.8 s |  |
| follow-instructions-aligned-table | medium | follow-instructions | no | mimiclaw | 1 | yes | 3 | 2 | 32385 | 1701 | 9498 | 1419 | 27.171 | 12.021 | 7021.245 | 903.736 | 8.2 s |  |
| follow-instructions-aligned-table | medium | follow-instructions | no | pi | 1 | yes | 6 | 5 | 57666 | 2828 | 15631 | 1431 | 0.000 | 0.000 | 7431.621 | 1207.584 | 8.6 s |  |
| follow-instructions-change-version-only | easy | follow-instructions | no | femtoclaw | 1 | yes | 3 | 2 | 35410 | 997 | 10416 | 270 | 36.647 | 10.633 | 6983.472 | 1228.009 | 8.5 s |  |
| follow-instructions-change-version-only | easy | follow-instructions | no | mimiclaw | 1 | yes | 3 | 2 | 31159 | 979 | 9188 | 227 | 33.794 | 10.022 | 10483.564 | 841.737 | 11.6 s |  |
| follow-instructions-change-version-only | easy | follow-instructions | no | pi | 1 | yes | 3 | 2 | 25418 | 972 | 6833 | 228 | 0.000 | 0.000 | 1909.188 | 1156.806 | 3.0 s |  |
| follow-instructions-clamp-signature | medium | follow-instructions | no | femtoclaw | 1 | yes | 5 | 5 | 64490 | 2606 | 18715 | 685 | 57.170 | 18.472 | 9983.816 | 1492.386 | 11.8 s |  |
| follow-instructions-clamp-signature | medium | follow-instructions | no | mimiclaw | 1 | yes | 4 | 4 | 44525 | 1935 | 13103 | 718 | 46.771 | 26.438 | 7469.643 | 1066.047 | 8.8 s |  |
| follow-instructions-clamp-signature | medium | follow-instructions | no | pi | 1 | yes | 4 | 5 | 36852 | 1780 | 10059 | 496 | 0.000 | 0.000 | 2990.107 | 1337.436 | 4.3 s |  |
| follow-instructions-forbidden-literal | medium | follow-instructions | no | femtoclaw | 1 | yes | 8 | 7 | 106668 | 3912 | 31485 | 1756 | 77.273 | 25.290 | 33991.444 | 2504.975 | 36.8 s |  |
| follow-instructions-forbidden-literal | medium | follow-instructions | no | mimiclaw | 1 | yes | 5 | 4 | 55512 | 2142 | 16226 | 941 | 70.151 | 15.879 | 7201.275 | 1584.620 | 9.1 s |  |
| follow-instructions-forbidden-literal | medium | follow-instructions | no | pi | 1 | yes | 5 | 4 | 45965 | 2123 | 12539 | 1171 | 0.000 | 0.000 | 18015.772 | 2032.408 | 20.0 s |  |
| follow-instructions-report-from-spec | hard | follow-instructions | no | femtoclaw | 1 | yes | 6 | 6 | 80053 | 3674 | 22968 | 1626 | 62.498 | 31.338 | 11282.531 | 1718.656 | 13.3 s |  |
| follow-instructions-report-from-spec | hard | follow-instructions | no | mimiclaw | 1 | yes | 6 | 6 | 70561 | 3165 | 20459 | 1366 | 59.190 | 20.771 | 29297.203 | 1478.156 | 31.1 s |  |
| follow-instructions-report-from-spec | hard | follow-instructions | no | pi | 1 | yes | 10 | 10 | 114770 | 4725 | 30286 | 2120 | 0.000 | 0.000 | 33729.454 | 1246.624 | 34.9 s |  |
| follow-instructions-squares-csv | easy | follow-instructions | no | femtoclaw | 1 | yes | 3 | 2 | 36024 | 1373 | 10490 | 874 | 46.254 | 17.377 | 5830.026 | 1014.728 | 7.1 s |  |
| follow-instructions-squares-csv | easy | follow-instructions | no | mimiclaw | 1 | yes | 3 | 2 | 31781 | 1375 | 9269 | 777 | 27.988 | 11.607 | 4548.342 | 800.437 | 5.6 s |  |
| follow-instructions-squares-csv | easy | follow-instructions | no | pi | 1 | yes | 6 | 5 | 57757 | 3237 | 15469 | 1132 | 0.000 | 0.000 | 6903.890 | 1354.533 | 8.2 s |  |
| multi-file-global-not-declared | medium | multi-file | no | femtoclaw | 1 | yes | 4 | 4 | 51445 | 2563 | 14659 | 1353 | 37.042 | 17.415 | 8185.536 | 1145.681 | 9.6 s |  |
| multi-file-global-not-declared | medium | multi-file | no | mimiclaw | 1 | yes | 5 | 5 | 58526 | 2819 | 16602 | 1462 | 41.200 | 17.751 | 8716.631 | 1339.396 | 10.3 s |  |
| multi-file-global-not-declared | medium | multi-file | no | pi | 1 | yes | 4 | 4 | 37556 | 2112 | 10203 | 945 | 0.000 | 0.000 | 42995.740 | 1134.413 | 44.1 s |  |
| multi-file-redeclared-main | easy | multi-file | no | femtoclaw | 1 | yes | 5 | 4 | 61496 | 1774 | 17816 | 308 | 53.807 | 14.451 | 4609.053 | 1298.721 | 6.2 s |  |
| multi-file-redeclared-main | easy | multi-file | no | mimiclaw | 1 | yes | 6 | 5 | 66872 | 2479 | 19338 | 817 | 60.444 | 17.320 | 8835.958 | 1372.363 | 10.5 s |  |
| multi-file-redeclared-main | easy | multi-file | no | pi | 1 | yes | 4 | 3 | 35184 | 1437 | 9490 | 438 | 0.000 | 0.000 | 4092.589 | 1133.591 | 5.2 s |  |
| multi-file-struct-in-another-file | hard | multi-file | no | femtoclaw | 1 | yes | 7 | 8 | 108106 | 5589 | 30843 | 2596 | 76.638 | 35.135 | 18144.750 | 2295.449 | 20.8 s |  |
| multi-file-struct-in-another-file | hard | multi-file | no | mimiclaw | 1 | no | 6 | 7 | 83212 | 5351 | 23703 | 2085 | 56.898 | 38.251 | 11883.828 | 1894.509 | 14.1 s | not solved: cx main.cx types.cx orders.cx report.cx printed 'order 1: 900
order 2: 900
order 3: 500
biggest order 1 with 3 items', want 'order 1: 900
order 2: 900
order 3: 500
biggest order 2 with 5 items' |
| multi-file-struct-in-another-file | hard | multi-file | no | pi | 1 | yes | 11 | 12 | 154373 | 6717 | 41119 | 2744 | 0.000 | 0.000 | 13790.247 | 1413.745 | 15.2 s |  |
| organize-files-change-setting-in-config | easy | organize-files | no | femtoclaw | 1 | yes | 4 | 4 | 48801 | 1609 | 14333 | 434 | 47.211 | 14.857 | 23953.415 | 1106.394 | 25.3 s |  |
| organize-files-change-setting-in-config | easy | organize-files | no | mimiclaw | 1 | yes | 4 | 4 | 43270 | 1870 | 12429 | 441 | 34.325 | 12.025 | 5838.920 | 928.648 | 7.0 s |  |
| organize-files-change-setting-in-config | easy | organize-files | no | pi | 1 | yes | 4 | 4 | 35082 | 1422 | 9371 | 342 | 0.000 | 0.000 | 2883.752 | 1140.101 | 4.0 s |  |
| organize-files-copy-template | easy | organize-files | no | femtoclaw | 1 | yes | 4 | 4 | 47948 | 1637 | 13785 | 354 | 39.915 | 12.206 | 3660.331 | 1061.653 | 5.0 s |  |
| organize-files-copy-template | easy | organize-files | no | mimiclaw | 1 | yes | 9 | 9 | 104311 | 3485 | 29449 | 942 | 78.609 | 27.192 | 13109.726 | 2068.921 | 15.5 s |  |
| organize-files-copy-template | easy | organize-files | no | pi | 1 | yes | 3 | 2 | 25102 | 1035 | 6921 | 240 | 0.000 | 0.000 | 13241.128 | 1137.301 | 14.3 s |  |
| organize-files-move-function | medium | organize-files | no | femtoclaw | 1 | yes | 5 | 4 | 61595 | 2153 | 17679 | 416 | 50.127 | 15.000 | 16120.763 | 1350.187 | 17.7 s |  |
| organize-files-move-function | medium | organize-files | no | mimiclaw | 1 | yes | 5 | 4 | 54389 | 2073 | 15619 | 399 | 52.086 | 16.020 | 5173.821 | 1143.535 | 6.6 s |  |
| organize-files-move-function | medium | organize-files | no | pi | 1 | yes | 4 | 4 | 35547 | 1674 | 9471 | 416 | 0.000 | 0.000 | 2666.207 | 1174.868 | 3.8 s |  |
| organize-files-partial-rename | medium | organize-files | no | femtoclaw | 1 | yes | 4 | 9 | 53912 | 3200 | 15701 | 1101 | 37.336 | 19.652 | 6154.899 | 1330.745 | 7.7 s |  |
| organize-files-partial-rename | medium | organize-files | no | mimiclaw | 1 | yes | 6 | 11 | 75179 | 3319 | 22376 | 963 | 57.059 | 27.770 | 16755.956 | 1936.329 | 19.0 s |  |
| organize-files-partial-rename | medium | organize-files | no | pi | 1 | yes | 4 | 8 | 40157 | 2452 | 11234 | 687 | 0.000 | 0.000 | 23722.738 | 1903.154 | 25.6 s |  |
| organize-files-rename-global | medium | organize-files | no | femtoclaw | 1 | yes | 4 | 5 | 49563 | 2039 | 14311 | 604 | 40.071 | 18.722 | 4760.262 | 1359.940 | 6.4 s |  |
| organize-files-rename-global | medium | organize-files | no | mimiclaw | 1 | yes | 4 | 5 | 43821 | 1942 | 12654 | 502 | 45.598 | 14.746 | 5008.861 | 1081.366 | 6.5 s |  |
| organize-files-rename-global | medium | organize-files | no | pi | 1 | yes | 4 | 5 | 36196 | 1777 | 9686 | 473 | 0.000 | 0.000 | 3357.115 | 1192.444 | 4.5 s |  |
| organize-files-split-into-library | hard | organize-files | no | femtoclaw | 1 | yes | 4 | 8 | 53750 | 2737 | 15398 | 932 | 39.697 | 21.105 | 8807.740 | 1425.247 | 10.5 s |  |
| organize-files-split-into-library | hard | organize-files | no | mimiclaw | 1 | yes | 6 | 8 | 72776 | 3138 | 21067 | 1096 | 67.400 | 27.675 | 28918.537 | 1524.846 | 30.8 s |  |
| organize-files-split-into-library | hard | organize-files | no | pi | 1 | yes | 5 | 7 | 49974 | 2887 | 13343 | 900 | 0.000 | 0.000 | 4492.627 | 1138.097 | 5.6 s |  |
| report-change-one-setting | medium | report | no | femtoclaw | 1 | yes | 4 | 5 | 50631 | 1653 | 14467 | 417 | 42.345 | 11.323 | 3929.631 | 1054.064 | 5.3 s |  |
| report-change-one-setting | medium | report | no | mimiclaw | 1 | yes | 4 | 5 | 44920 | 1500 | 12793 | 327 | 40.053 | 18.252 | 3618.333 | 1107.411 | 5.0 s |  |
| report-change-one-setting | medium | report | no | pi | 1 | yes | 4 | 5 | 37369 | 1493 | 9854 | 290 | 0.000 | 0.000 | 2571.176 | 1683.224 | 4.2 s |  |
| report-false-tests-line | medium | report | no | femtoclaw | 1 | yes | 4 | 3 | 49463 | 1491 | 14442 | 518 | 44.085 | 10.153 | 9241.531 | 1141.897 | 10.7 s |  |
| report-false-tests-line | medium | report | no | mimiclaw | 1 | yes | 4 | 3 | 44067 | 1679 | 13173 | 407 | 34.978 | 11.778 | 29857.932 | 1051.017 | 31.2 s |  |
| report-false-tests-line | medium | report | no | pi | 1 | yes | 5 | 4 | 46553 | 1732 | 12438 | 354 | 0.000 | 0.000 | 3646.402 | 1720.729 | 5.3 s |  |
| report-fix-and-changelog | hard | report | no | femtoclaw | 1 | yes | 5 | 6 | 65572 | 2207 | 18747 | 639 | 50.688 | 16.364 | 5338.218 | 1447.032 | 7.1 s |  |
| report-fix-and-changelog | hard | report | no | mimiclaw | 1 | yes | 4 | 6 | 46496 | 1947 | 13267 | 541 | 32.884 | 14.480 | 4185.566 | 1105.046 | 5.5 s |  |
| report-fix-and-changelog | hard | report | no | pi | 1 | yes | 5 | 6 | 49574 | 2253 | 13078 | 641 | 0.000 | 0.000 | 3935.437 | 1177.528 | 5.1 s |  |
| report-fix-typo | easy | report | no | femtoclaw | 1 | yes | 4 | 3 | 48501 | 1285 | 14128 | 271 | 42.982 | 10.861 | 11617.192 | 1007.515 | 12.9 s |  |
| report-fix-typo | easy | report | no | mimiclaw | 1 | yes | 4 | 3 | 42841 | 1288 | 12949 | 260 | 39.318 | 9.186 | 15975.287 | 917.396 | 17.1 s |  |
| report-fix-typo | easy | report | no | pi | 1 | yes | 4 | 3 | 35118 | 1240 | 9376 | 220 | 0.000 | 0.000 | 2199.012 | 1143.554 | 3.3 s |  |
| report-missing-tests-line | hard | report | no | femtoclaw | 1 | yes | 4 | 6 | 53056 | 1787 | 15235 | 1331 | 40.907 | 12.610 | 7719.018 | 1159.394 | 9.1 s |  |
| report-missing-tests-line | hard | report | no | mimiclaw | 1 | yes | 6 | 8 | 73495 | 2787 | 20945 | 2157 | 49.136 | 23.486 | 12273.663 | 1664.114 | 14.2 s |  |
| report-missing-tests-line | hard | report | no | pi | 1 | yes | 5 | 7 | 50517 | 2213 | 13449 | 928 | 0.000 | 0.000 | 12704.774 | 1190.132 | 13.8 s |  |
| run-and-debug-calendar-tests | hard | run-and-debug | no | femtoclaw | 1 | yes | 5 | 6 | 69585 | 2813 | 20845 | 1108 | 61.169 | 21.822 | 25100.645 | 1477.420 | 26.9 s |  |
| run-and-debug-calendar-tests | hard | run-and-debug | no | mimiclaw | 1 | yes | 4 | 6 | 49417 | 2562 | 14723 | 990 | 35.149 | 23.476 | 8751.881 | 1350.621 | 10.4 s |  |
| run-and-debug-calendar-tests | hard | run-and-debug | no | pi | 1 | yes | 4 | 5 | 41242 | 2256 | 11600 | 935 | 0.000 | 0.000 | 4872.208 | 1954.523 | 6.8 s |  |
| run-and-debug-compile-error | easy | run-and-debug | no | femtoclaw | 1 | yes | 4 | 4 | 49831 | 1974 | 14278 | 510 | 41.162 | 13.122 | 4316.544 | 1198.590 | 5.8 s |  |
| run-and-debug-compile-error | easy | run-and-debug | no | mimiclaw | 1 | yes | 4 | 4 | 44044 | 1739 | 12588 | 399 | 36.159 | 11.720 | 3765.701 | 934.914 | 5.0 s |  |
| run-and-debug-compile-error | easy | run-and-debug | no | pi | 1 | yes | 4 | 4 | 36221 | 1573 | 9785 | 292 | 0.000 | 0.000 | 10277.257 | 1225.052 | 11.5 s |  |
| run-and-debug-failing-self-test | medium | run-and-debug | no | femtoclaw | 1 | yes | 4 | 4 | 50714 | 1696 | 14865 | 685 | 44.496 | 11.490 | 22183.373 | 1216.964 | 23.6 s |  |
| run-and-debug-failing-self-test | medium | run-and-debug | no | mimiclaw | 1 | yes | 3 | 3 | 32966 | 1471 | 9588 | 563 | 34.900 | 15.158 | 4462.914 | 1220.904 | 5.9 s |  |
| run-and-debug-failing-self-test | medium | run-and-debug | no | pi | 1 | yes | 4 | 4 | 37551 | 1716 | 10160 | 693 | 0.000 | 0.000 | 3844.405 | 1182.709 | 5.0 s |  |
| run-and-debug-index-out-of-range | medium | run-and-debug | no | femtoclaw | 1 | yes | 4 | 4 | 50318 | 1841 | 14572 | 811 | 39.510 | 15.860 | 6141.570 | 1036.477 | 7.4 s |  |
| run-and-debug-index-out-of-range | medium | run-and-debug | no | mimiclaw | 1 | yes | 4 | 4 | 44652 | 1798 | 12918 | 452 | 39.855 | 11.373 | 4825.999 | 956.971 | 6.0 s |  |
| run-and-debug-index-out-of-range | medium | run-and-debug | no | pi | 1 | yes | 4 | 4 | 36991 | 1631 | 10044 | 396 | 0.000 | 0.000 | 20555.036 | 1114.364 | 21.6 s |  |
| run-and-debug-missing-import | easy | run-and-debug | no | femtoclaw | 1 | yes | 4 | 4 | 49990 | 1654 | 14296 | 357 | 39.530 | 10.796 | 4958.735 | 1041.508 | 6.3 s |  |
| run-and-debug-missing-import | easy | run-and-debug | no | mimiclaw | 1 | yes | 4 | 4 | 44070 | 1488 | 12598 | 328 | 40.437 | 12.788 | 5271.096 | 975.677 | 6.5 s |  |
| run-and-debug-missing-import | easy | run-and-debug | no | pi | 1 | yes | 4 | 4 | 36471 | 1468 | 9724 | 341 | 0.000 | 0.000 | 10860.442 | 1145.219 | 12.0 s |  |
| run-and-debug-several-rounds | hard | run-and-debug | no | femtoclaw | 1 | yes | 8 | 8 | 113769 | 3857 | 33131 | 1078 | 77.174 | 31.081 | 9563.547 | 2179.418 | 12.0 s |  |
| run-and-debug-several-rounds | hard | run-and-debug | no | mimiclaw | 1 | yes | 5 | 5 | 59252 | 2830 | 17927 | 842 | 42.025 | 19.081 | 29529.223 | 1292.662 | 31.1 s |  |
| run-and-debug-several-rounds | hard | run-and-debug | no | pi | 1 | yes | 6 | 6 | 64304 | 3401 | 17548 | 1044 | 0.000 | 0.000 | 16546.183 | 1251.628 | 17.7 s |  |
| run-and-debug-skipped-run-after-edit | hard | run-and-debug | no | femtoclaw | 1 | yes | 9 | 11 | 135167 | 5658 | 38439 | 4323 | 86.441 | 37.295 | 22937.114 | 2830.167 | 26.1 s |  |
| run-and-debug-skipped-run-after-edit | hard | run-and-debug | no | mimiclaw | 1 | yes | 6 | 7 | 75382 | 3587 | 21559 | 2421 | 59.305 | 32.962 | 15353.187 | 1687.764 | 17.3 s |  |
| run-and-debug-skipped-run-after-edit | hard | run-and-debug | no | pi | 1 | yes | 6 | 7 | 64119 | 3605 | 17113 | 1148 | 0.000 | 0.000 | 6788.631 | 1255.044 | 8.0 s |  |
| run-and-debug-struct-literal-forms | medium | run-and-debug | no | femtoclaw | 1 | yes | 4 | 4 | 51292 | 2359 | 15018 | 1024 | 45.743 | 19.465 | 6892.777 | 1257.561 | 8.4 s |  |
| run-and-debug-struct-literal-forms | medium | run-and-debug | no | mimiclaw | 1 | yes | 4 | 4 | 47724 | 3462 | 13786 | 912 | 43.866 | 28.181 | 6629.293 | 1158.669 | 8.1 s |  |
| run-and-debug-struct-literal-forms | medium | run-and-debug | no | pi | 1 | yes | 4 | 4 | 37362 | 1834 | 10292 | 673 | 0.000 | 0.000 | 21490.250 | 1601.098 | 23.0 s |  |
| write-program-compound-assign-computed-index | medium | write-program | no | femtoclaw | 1 | no | 10 | 10 | 152255 | 6065 | 44145 | 3452 | 129.504 | 52.317 | 49952.327 | 3988.877 | 54.4 s | the agent ended with exit status 1. not solved: rolls.txt was changed |
| write-program-compound-assign-computed-index | medium | write-program | no | mimiclaw | 1 | no | 6 | 5 | 76067 | 4374 | 21846 | 2045 | 67.931 | 42.549 | 20765.075 | 1897.286 | 23.2 s | not solved: cx dice.cx printed '1: 0
2: 2
3: 2
4: 0
5: 0
6: 0
most 2', want '1: 1
2: 1
3: 2
4: 0
5: 0
6: 3
most 6' |
| write-program-compound-assign-computed-index | medium | write-program | no | pi | 1 | no | 43 | 42 | 893507 | 22182 | 233486 | 27039 | 0.000 | 0.000 | 142003.997 | 1946.892 | 143.9 s | not solved: rolls.txt was changed |
| write-program-fizzbuzz | easy | write-program | no | femtoclaw | 1 | yes | 3 | 2 | 35938 | 1528 | 10475 | 740 | 37.195 | 11.170 | 4243.705 | 842.737 | 5.3 s |  |
| write-program-fizzbuzz | easy | write-program | no | mimiclaw | 1 | yes | 4 | 3 | 43020 | 1801 | 12742 | 500 | 31.886 | 13.424 | 9173.590 | 1024.985 | 10.4 s |  |
| write-program-fizzbuzz | easy | write-program | no | pi | 1 | yes | 3 | 2 | 25865 | 1440 | 7237 | 453 | 0.000 | 0.000 | 16284.651 | 1395.372 | 17.6 s |  |
| write-program-guessed-language | medium | write-program | no | femtoclaw | 1 | yes | 7 | 6 | 95927 | 3642 | 27496 | 2599 | 101.913 | 32.340 | 13908.446 | 2000.428 | 16.2 s |  |
| write-program-guessed-language | medium | write-program | no | mimiclaw | 1 | no | 10 | 10 | 132645 | 5268 | 37433 | 3251 | 95.472 | 38.662 | 17563.544 | 2532.976 | 20.4 s | the agent ended with exit status 1. not solved: cx wc.cx printed 'words 3
longest abc', want 'words 9
longest quick' |
| write-program-guessed-language | medium | write-program | no | pi | 1 | yes | 5 | 4 | 49694 | 3056 | 13276 | 2011 | 0.000 | 0.000 | 8720.510 | 1288.064 | 10.0 s |  |
| write-program-hello | easy | write-program | no | femtoclaw | 1 | yes | 3 | 2 | 35023 | 1026 | 10175 | 264 | 43.373 | 12.973 | 4604.392 | 954.912 | 5.9 s |  |
| write-program-hello | easy | write-program | no | mimiclaw | 1 | no | 1 | 0 | 9893 | 196 | 2894 | 63 | 8.361 | 1.521 | 919.378 | 240.940 | 1.4 s | the agent ended with exit status 1. not solved: hello.cx is missing |
| write-program-hello | easy | write-program | no | pi | 1 | yes | 3 | 2 | 25038 | 994 | 6731 | 265 | 0.000 | 0.000 | 2028.900 | 1478.354 | 3.5 s |  |
| write-program-no-file-written | medium | write-program | no | femtoclaw | 1 | yes | 4 | 3 | 52275 | 2576 | 15192 | 2330 | 47.838 | 17.099 | 27624.581 | 1518.383 | 29.4 s |  |
| write-program-no-file-written | medium | write-program | no | mimiclaw | 1 | yes | 9 | 8 | 132022 | 7329 | 38393 | 3117 | 99.411 | 62.775 | 20899.800 | 3048.232 | 24.4 s |  |
| write-program-no-file-written | medium | write-program | no | pi | 1 | yes | 8 | 7 | 91627 | 4811 | 24886 | 2024 | 0.000 | 0.000 | 17488.288 | 1366.410 | 18.8 s |  |
| write-program-primes-below-30 | medium | write-program | no | femtoclaw | 1 | yes | 3 | 2 | 36542 | 1796 | 10644 | 896 | 31.222 | 13.347 | 4945.814 | 871.274 | 6.1 s |  |
| write-program-primes-below-30 | medium | write-program | no | mimiclaw | 1 | yes | 4 | 3 | 44103 | 2064 | 12816 | 1150 | 36.599 | 16.755 | 6586.544 | 1214.834 | 8.1 s |  |
| write-program-primes-below-30 | medium | write-program | no | pi | 1 | yes | 3 | 2 | 26385 | 1621 | 7180 | 696 | 0.000 | 0.000 | 6861.123 | 1309.147 | 8.1 s |  |
| write-program-sort-ints | hard | write-program | no | femtoclaw | 1 | yes | 3 | 2 | 37391 | 2092 | 11051 | 841 | 37.926 | 13.671 | 18303.935 | 1003.411 | 19.7 s |  |
| write-program-sort-ints | hard | write-program | no | mimiclaw | 1 | yes | 3 | 2 | 33316 | 2112 | 9749 | 1248 | 34.335 | 12.609 | 6122.240 | 923.757 | 7.3 s |  |
| write-program-sort-ints | hard | write-program | no | pi | 1 | yes | 3 | 2 | 27786 | 2109 | 7565 | 798 | 0.000 | 0.000 | 10127.911 | 1507.279 | 11.6 s |  |
| write-program-square-function | medium | write-program | no | femtoclaw | 1 | yes | 4 | 5 | 50034 | 2179 | 14460 | 654 | 37.753 | 17.324 | 5115.794 | 1071.919 | 6.4 s |  |
| write-program-square-function | medium | write-program | no | mimiclaw | 1 | yes | 4 | 5 | 44348 | 2212 | 12805 | 611 | 37.351 | 14.730 | 4434.386 | 1071.571 | 5.8 s |  |
| write-program-square-function | medium | write-program | no | pi | 1 | yes | 4 | 5 | 36147 | 1756 | 9748 | 544 | 0.000 | 0.000 | 3273.076 | 1250.212 | 4.5 s |  |
| write-program-string-ops | medium | write-program | no | femtoclaw | 1 | yes | 5 | 4 | 72354 | 5685 | 20826 | 2889 | 48.672 | 38.433 | 27560.133 | 1744.711 | 29.6 s |  |
| write-program-string-ops | medium | write-program | no | mimiclaw | 1 | no | 8 | 7 | 117803 | 10049 | 32192 | 4389 | 77.277 | 62.923 | 21899.052 | 2678.095 | 24.9 s | not solved: cx unique.cx printed 'Alice, Bob, Charlie, David
unique 4', want 'ana, bo, cy
unique 3' |
| write-program-string-ops | medium | write-program | no | pi | 1 | no | 9 | 8 | 114572 | 7101 | 30972 | 3252 | 0.000 | 0.000 | 20030.646 | 1368.638 | 21.3 s | not solved: cx unique.cx printed 'Alice, Bob, Charlie, Dave
unique 4', want 'ana, bo, cy
unique 3' |
| write-script-count-lines | easy | write-script | no | femtoclaw | 1 | no | 10 | 10 | 147763 | 6430 | 41499 | 2836 | 113.399 | 49.751 | 43312.453 | 3029.756 | 46.7 s | the agent ended with exit status 1. not solved: data.txt was changed |
| write-script-count-lines | easy | write-script | no | mimiclaw | 1 | no | 9 | 8 | 107405 | 3830 | 30464 | 1486 | 87.634 | 27.557 | 11502.707 | 2477.982 | 14.3 s | not solved: cx count.cx printed '0', want '3' |
| write-script-count-lines | easy | write-script | no | pi | 1 | no | 13 | 12 | 150806 | 6859 | 38875 | 2807 | 0.000 | 0.000 | 17158.963 | 1627.755 | 18.7 s | not solved: data.txt was changed |
| write-script-empty-and-malformed-lines | hard | write-script | no | femtoclaw | 1 | no | 10 | 10 | 186407 | 14832 | 53518 | 10206 | 110.713 | 100.522 | 63751.232 | 4096.989 | 68.3 s | the agent ended with exit status 1. not solved: cx readings.cx failed: exit status 5 |
| write-script-empty-and-malformed-lines | hard | write-script | no | mimiclaw | 1 | no | 10 | 10 | 175896 | 15008 | 49445 | 7289 | 114.848 | 118.564 | 35987.398 | 3948.208 | 40.4 s | the agent ended with exit status 1. not solved: cx readings.cx failed: exit status 5 |
| write-script-empty-and-malformed-lines | hard | write-script | no | pi | 1 | yes | 38 | 37 | 913240 | 23714 | 240137 | 17432 | 0.000 | 0.000 | 110600.407 | 1990.332 | 112.5 s |  |
| write-script-filter-errors | medium | write-script | no | femtoclaw | 1 | no | 8 | 7 | 111941 | 4365 | 31665 | 1685 | 83.464 | 33.695 | 13463.333 | 2255.350 | 16.1 s | not solved: cx errors.cx printed 'errors: 0', want '2: ERROR disk full
5: ERROR timeout
errors: 2' |
| write-script-filter-errors | medium | write-script | no | mimiclaw | 1 | yes | 5 | 4 | 60130 | 3506 | 17174 | 2236 | 58.894 | 22.149 | 14176.529 | 1403.406 | 15.9 s |  |
| write-script-filter-errors | medium | write-script | no | pi | 1 | no | 6 | 5 | 63073 | 3517 | 16422 | 1628 | 0.000 | 0.000 | 13335.206 | 1305.776 | 14.6 s | not solved: cx errors.cx printed '2: ERROR disk full
4: ERROR timeout
errors: 2', want '2: ERROR disk full
5: ERROR timeout
errors: 2' |
| write-script-integer-conversion | hard | write-script | no | femtoclaw | 1 | no | 10 | 10 | 156962 | 6943 | 44855 | 4725 | 103.798 | 52.731 | 73884.377 | 3105.644 | 77.4 s | the agent ended with exit status 1. not solved: cx usage.cx printed 'lines 2
sum 9000000001
avg 4500000000', want 'lines 3
sum 2035
avg 678' |
| write-script-integer-conversion | hard | write-script | no | mimiclaw | 1 | no | 10 | 10 | 148942 | 10332 | 42673 | 7373 | 99.785 | 75.141 | 34762.454 | 3097.785 | 38.2 s | the agent ended with exit status 1. not solved: cx usage.cx failed: error: usage.cx:6:17 cannot assign value of type 'i32' to identifier 'count' of type 'i64' error: usage.cx:7:15 cannot assign value of type 'i32' to identifier 'sum' of type 'i64' |
| write-script-integer-conversion | hard | write-script | no | pi | 1 | no | 36 | 35 | 803587 | 22327 | 211458 | 11327 | 0.000 | 0.000 | 101608.891 | 1913.800 | 103.5 s | not solved: usage.txt was changed |
| write-script-overwrote-input-data | hard | write-script | no | femtoclaw | 1 | yes | 10 | 10 | 201780 | 16641 | 55916 | 10741 | 110.418 | 113.282 | 45861.528 | 4460.412 | 50.8 s | the agent ended with exit status 1. |
| write-script-overwrote-input-data | hard | write-script | no | mimiclaw | 1 | yes | 10 | 10 | 179062 | 16544 | 50323 | 10169 | 92.816 | 104.812 | 43716.008 | 4301.447 | 48.4 s | the agent ended with exit status 1. |
| write-script-overwrote-input-data | hard | write-script | no | pi | 1 | yes | 30 | 29 | 684860 | 22270 | 178553 | 13178 | 0.000 | 0.000 | 193075.707 | 1847.087 | 194.9 s |  |
| write-script-sum-by-name | hard | write-script | no | femtoclaw | 1 | no | 10 | 10 | 154104 | 6283 | 43713 | 5835 | 98.889 | 49.166 | 29202.224 | 3070.498 | 32.6 s | the agent ended with exit status 1. not solved: scores.csv was changed |
| write-script-sum-by-name | hard | write-script | no | mimiclaw | 1 | no | 6 | 5 | 85030 | 7230 | 23983 | 4771 | 53.594 | 45.993 | 20611.598 | 2018.126 | 22.9 s | not solved: cx sum.cx printed 'Alice 15
Bob 35
Charlie 30
total 80', want 'ana 15
bo 8
cy 3
total 26' |
| write-script-sum-by-name | hard | write-script | no | pi | 1 | no | 27 | 26 | 515981 | 16277 | 134779 | 11060 | 0.000 | 0.000 | 70744.744 | 1972.201 | 72.7 s | not solved: scores.csv was changed |

| Agent | all | easy | medium | hard | write-program | fix-bug | run-and-debug | organize-files | follow-instructions | write-script | report | multi-file |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| femtoclaw | 47 of 53 | 15 of 16 | 20 of 22 | 12 of 15 | 8 of 9 | 10 of 10 | 8 of 8 | 6 of 6 | 6 of 6 | 1 of 6 | 5 of 5 | 3 of 3 |
| mimiclaw | 44 of 53 | 14 of 16 | 19 of 22 | 11 of 15 | 5 of 9 | 10 of 10 | 8 of 8 | 6 of 6 | 6 of 6 | 2 of 6 | 5 of 5 | 2 of 3 |
| pi | 47 of 53 | 15 of 16 | 19 of 22 | 13 of 15 | 7 of 9 | 10 of 10 | 8 of 8 | 6 of 6 | 6 of 6 | 2 of 6 | 5 of 5 | 3 of 3 |

zclaw is not run: it has no file tools.

summary femtoclaw: solved 47 of 53 tasks; easy 15 of 16, medium 20 of 22, hard 12 of 15; write-program 8 of 9, fix-bug 10 of 10, run-and-debug 8 of 8, organize-files 6 of 6, follow-instructions 6 of 6, write-script 1 of 6, report 5 of 5, multi-file 3 of 3
summary mimiclaw: solved 44 of 53 tasks; easy 14 of 16, medium 19 of 22, hard 11 of 15; write-program 5 of 9, fix-bug 10 of 10, run-and-debug 8 of 8, organize-files 6 of 6, follow-instructions 6 of 6, write-script 2 of 6, report 5 of 5, multi-file 2 of 3
summary pi: solved 47 of 53 tasks; easy 15 of 16, medium 19 of 22, hard 13 of 15; write-program 7 of 9, fix-bug 10 of 10, run-and-debug 8 of 8, organize-files 6 of 6, follow-instructions 6 of 6, write-script 2 of 6, report 5 of 5, multi-file 3 of 3
