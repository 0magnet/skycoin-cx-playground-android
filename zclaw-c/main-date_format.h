/* One date format for the agent, added to the upstream source: a date is
 * yymmdd and a timestamp yymmdd hhmmss, both in UTC, and time is held as
 * int32 unix seconds that wrap past 2038. See docs/DateFormat.md of
 * skycoin/skycoin-cx-playground-android. */
#ifndef DATE_FORMAT_H
#define DATE_FORMAT_H

#include <stddef.h>
#include <stdint.h>
#include <stdio.h>
#include <string.h>
#include <time.h>

/* date_clock_now reads the clock as int32 unix seconds. */
static inline int32_t date_clock_now(void)
{
    return (int32_t)(uint32_t)(uint64_t)(int64_t)time(NULL);
}

/* date_seconds_add adds seconds to t and wraps the sum to int32. */
static inline int32_t date_seconds_add(int32_t t, int64_t seconds)
{
    return (int32_t)(uint32_t)(uint64_t)((int64_t)t + seconds);
}

/* date_civil splits t into the fields of struct tm in UTC. */
static inline void date_civil(int32_t t, struct tm *tm)
{
    time_t wide = t;
    gmtime_r(&wide, tm);
}

/* date_format writes the date of t as yymmdd. */
static inline void date_format(int32_t t, char *out, size_t size)
{
    struct tm tm;
    date_civil(t, &tm);
    snprintf(out, size, "%02d%02d%02d", tm.tm_year % 100, tm.tm_mon + 1, tm.tm_mday);
}

/* date_format_timestamp writes t as yymmdd hhmmss. */
static inline void date_format_timestamp(int32_t t, char *out, size_t size)
{
    struct tm tm;
    date_civil(t, &tm);
    snprintf(out, size, "%02d%02d%02d %02d%02d%02d", tm.tm_year % 100, tm.tm_mon + 1,
             tm.tm_mday, tm.tm_hour, tm.tm_min, tm.tm_sec);
}

/* date_parse_http reads an HTTP Date header, which must be the IMF-fixdate
 * of RFC 9110 section 5.6.7, "Sun, 06 Nov 1994 08:49:37 GMT", into int32 unix
 * seconds. It is the one other date form the agents read, as servers send it. */
static inline int date_parse_http(const char *text, int32_t *out)
{
    static const char *const days = "SunMonTueWedThuFriSat";
    static const char *const months = "JanFebMarAprMayJunJulAugSepOctNovDec";
    int k;
    for (k = 0; k < 29; k++) {
        if (text[k] == '\0') return 0;
    }
    if (text[29] != '\0') return 0;
    int weekday = -1, month = -1;
    for (k = 0; k < 7; k++) {
        if (strncmp(text, days + 3 * k, 3) == 0) weekday = k;
    }
    for (k = 0; k < 12; k++) {
        if (strncmp(text + 8, months + 3 * k, 3) == 0) month = k + 1;
    }
    static const char *const shape = "www, dd mmm yyyy hh:mm:ss GMT";
    for (k = 0; k < 29; k++) {
        char c = text[k];
        if (shape[k] == 'd' || shape[k] == 'y' || shape[k] == 'h' || shape[k] == 's' || (shape[k] == 'm' && (k == 20 || k == 21))) {
            if (c < '0' || c > '9') return 0;
        } else if (shape[k] != 'w' && shape[k] != 'm' && c != shape[k]) {
            return 0;
        }
    }
    if (weekday < 0 || month < 0) return 0;
    int day = (text[5] - '0') * 10 + (text[6] - '0');
    int year = (text[12] - '0') * 1000 + (text[13] - '0') * 100 + (text[14] - '0') * 10 + (text[15] - '0');
    int hour = (text[17] - '0') * 10 + (text[18] - '0');
    int minute = (text[20] - '0') * 10 + (text[21] - '0');
    int second = (text[23] - '0') * 10 + (text[24] - '0');
    static const int month_days[] = {31, 29, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31};
    if (day < 1 || day > month_days[month - 1] || hour > 23 || minute > 59 || second > 60) return 0;
    /* days_from_civil, https://howardhinnant.github.io/date_algorithms.html */
    int64_t y = year - (month <= 2);
    int64_t era = (y >= 0 ? y : y - 399) / 400;
    int64_t yoe = y - era * 400;
    int64_t doy = (153 * (month + (month > 2 ? -3 : 9)) + 2) / 5 + day - 1;
    int64_t doe = yoe * 365 + yoe / 4 - yoe / 100 + doy;
    int64_t days_since = era * 146097 + doe - 719468;
    if (month == 2 && day == 29 && !((year % 4 == 0 && year % 100 != 0) || year % 400 == 0)) return 0;
    *out = date_seconds_add(0, days_since * 86400 + hour * 3600 + minute * 60 + second);
    return 1;
}

#endif
