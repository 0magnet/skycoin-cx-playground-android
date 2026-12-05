# Date format of the micro agents

femtoclaw, mimiclaw and zclaw write every date and time in one format, in
the C reference (`NAME-c/`) and in the CX port (`NAME-cx/`) alike.

| What | Format | Example |
|---|---|---|
| a date | `yymmdd` | `261123` |
| a timestamp | `yymmdd hhmmss` | `261123 020949` |
| time held by the agent | int32 unix seconds | `1795399789` |

Dates and timestamps are in UTC. The fields always come in this order, year,
month, day, then hour, minute, second, each as two digits. The year is the
year modulo 100, so 1969 is `69` and 2026 is `26`.

## Where the agents use it

| Agent | Place | Before | Now |
|---|---|---|---|
| femtoclaw, mimiclaw | daily note names, `memory/<date>.md` (`get_date_str`) | `%Y-%m-%d` in local time | `yymmdd` |
| femtoclaw, mimiclaw | the system prompt line about daily notes | `<YYYY-MM-DD>` | `<yymmdd>` |
| femtoclaw, mimiclaw | session `ts` (`session_append`) | `time()` as a double | the int32 clock |
| femtoclaw | `get_current_time` with a set clock | `%Y-%m-%d %H:%M:%S %Z (%A) \| epoch=N` | `yymmdd hhmmss \| epoch=N` |
| femtoclaw, mimiclaw | `get_current_time` from the HTTP Date header | sscanf, then `%Y-%m-%d %H:%M:%S %Z (%A)` in PST8PDT | strict parse, then `yymmdd hhmmss` |
| zclaw | the hour and day of the rate limit (`update_time_window`) | `localtime_r` of `time()` | the int32 clock split in UTC |

The C changes are in `NAME-c/main-date_format.h`, one header the same in
all three agents, and in the files that call it. The CX ports hold the
same layer as the `date-` files, the same in each port, which the go test
`TestFunctionalDateLayerIsShared` checks.

## int32 time, before 1970 and past 2038

The agents read the clock as int32 unix seconds. A time before 1970 is
negative and prints as such: -1 is `691231 235959`. The last int32 second,
2147483647, is `380119 031407`. One second later the clock wraps to
-2147483648, `011213 204552`, and from there runs on through 1901. Adding
days, as the daily note names of past days do, wraps the same way.

The split into a date uses floor division, so a time a few hours before or
after 1970 gives the right day and hour, never a negative hour.

## Parsing

The agents write dates and never read one back in this format, so there is
no parser for it. The one date they read is the `Date` header of the HTTP
HEAD request that mimiclaw (and the femtoclaw fallback, which the harness
does not run) uses to learn the time. Servers send it as the IMF-fixdate of
RFC 9110 section 5.6.7, `Sun, 06 Nov 1994 08:49:37 GMT`, and only that form
is read: 29 bytes, a weekday and month name, two digit day, four digit
year, two digit hour, minute and second, and `GMT`. The day must exist in
the month. Anything else, such as a missing zone, a fraction of a second
or a 30 February, fails the tool with `Error: failed to fetch time
(ESP_FAIL)` on both sides, and the port reports why in `port-report.txt`.

## Tests

The `dates` chains of femtoclaw and mimiclaw and the `rate-limit-hourly`
chain of zclaw run on clock values the test gives (`chainclock` in
`tests.table`, `++clock=FILE` of the port) and cover times before 1970,
the int32 limits and the wrap past 2038, and a clock that goes back and
forth and repeats between reads.
