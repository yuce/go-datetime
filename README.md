
# DateTime Package Specification

## Overview

The `datetime` package provides a Go datetime type that wraps `time.Time` and implements a custom `Format` method using `strftime` formatting directives.

## Install

```
go get -u codeberg.org/yuce/go-datetime
```

## Type Definition

```go
type DateTime time.Time
```

The `DateTime` type is a type alias for `time.Time`, providing the same underlying functionality with an additional formatted output capability.

### Supported Formatting Directives

| Format | Description |
|--------|-------------|
| `%a` | The abbreviated name of the day of the week according to the current locale (Calculated from tm_wday) |
| `%A` | The full name of the day of the week according to the current locale (Calculated from tm_wday) |
| `%b` | The abbreviated month name according to the current locale (Calculated from tm_mon) |
| `%B` | The full month name according to the current locale (Calculated from tm_mon) |
| `%c` | The preferred date and time representation for the current locale |
| `%C` | The century number (year/100) as a 2-digit integer |
| `%d` | The day of the month as a decimal number (range 01 to 31) |
| `%D` | Equivalent to %m/%d/%y (Yecch—for Americans only. Ambiguous in international context) |
| `%e` | Like %d, but leading zero is replaced by a space |
| `%E` | Modifier: use alternative ("era-based") format |
| `%F` | Equivalent to %Y-%m-%d (the ISO 8601 date format) |
| `%G` | The ISO 8601 week-based year with century as a decimal number |
| `%g` | Like %G, but without century (2-digit year 00–99) |
| `%h` | Equivalent to %b |
| `%H` | The hour as a decimal number using a 24-hour clock (range 00 to 23) |
| `%I` | The hour as a decimal number using a 12-hour clock (range 01 to 12) |
| `%j` | The day of the year as a decimal number (range 001 to 366) |
| `%k` | The hour (24-hour clock) with single digits preceded by a blank |
| `%l` | The hour (12-hour clock) with single digits preceded by a blank |
| `%m` | The month as a decimal number (range 01 to 12) |
| `%M` | The minute as a decimal number (range 00 to 59) |
| `%n` | A newline character |
| `%O` | Modifier: use alternative numeric symbols |
| `%p` | Either "AM" or "PM" according to the current locale |
| `%P` | Like %p but in lowercase ("am" or "pm") |
| `%r` | The time in a.m. or p.m. notation |
| `%R` | The time in 24-hour notation (%H:%M) |
| `%s` | The number of seconds since the Epoch (1970-01-01 00:00:00 UTC) |
| `%S` | The second as a decimal number (range 00 to 60, up to 60 for leap seconds) |
| `%t` | A tab character |
| `%T` | The time in 24-hour notation (%H:%M:%S) |
| `%u` | The day of the week as a decimal, range 1 to 7 (Monday being 1) |
| `%U` | The week number of the current year, starting with first Sunday as day 01 |
| `%V` | The ISO 8601 week number (week 1 is the first week with at least 4 days in new year) |
| `%w` | The day of the week as a decimal, range 0 to 6 (Sunday being 0) |
| `%W` | The week number of the current year, starting with first Monday as day 01 |
| `%x` | The preferred date representation for the current locale without time |
| `%X` | The preferred time representation for the current locale without date |
| `%y` | The year as a decimal number without century (range 00 to 99) |
| `%Y` | The year as a decimal number including century |
| `%z` | The +hhmm or -hhmm numeric timezone offset from UTC |
| `%Z` | The timezone name or abbreviation |
| `%+` | The date and time in date(1) format (Not supported in glibc2) |
| `%%` | A literal '%' character |

## Example Usage

```go
import "codeberg.org/yuce/go-datetime"

dt := datetime.DateTime{time.Now()}

// Format as ISO 8601 date
isoDate := dt.Format("%F") // Output: "2024-01-15"

// Format with timezone offset
withTz := dt.Format("%Y-%m-%d %H:%M:%S %z") // Output: "2024-01-15 14:30:00 +0000"

// Format as human-readable date and time
humanReadable := dt.Format("%A, %B %d, %Y at %I:%M %p") 
// Output: "Monday, January 15, 2024 at 02:30 PM"
```
