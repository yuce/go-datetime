# DateTime Package Specification

## Overview

The `datetime` package provides a Go datetime type that wraps `time.Time` and
formats it using C `strftime` directives.

## Install

```
go get -u github.com/yuce/go-datetime
```

## Type Definition

```go
type DateTime time.Time
```

`DateTime` is a **defined type** whose underlying type is `time.Time`. It is not
a type alias, so it does not inherit `time.Time`'s methods. The methods that
matter at API boundaries — `String`, `MarshalJSON`, `UnmarshalJSON`,
`MarshalText`, `UnmarshalText`, `GobEncode`, `GobDecode` — are implemented by
delegation, so a `DateTime` serializes and prints exactly as the `time.Time` it
wraps. Use `Time` to get the underlying value when you need the rest of the
standard library API:

```go
when := dt.Time().Add(-24 * time.Hour)
```

## Example Usage

```go
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/yuce/go-datetime"
)

func main() {
	// Convert from a time.Time. DateTime is a defined type, so convert
	// explicitly rather than using a composite literal.
	dt := datetime.DateTime(time.Now())

	// Format as an ISO 8601 date.
	isoDate := dt.Format("%F") // Output: "2024-01-15"

	// Format with a timezone offset.
	withTz := dt.Format("%Y-%m-%d %H:%M:%S %z") // Output: "2024-01-15 14:30:00 +0000"

	// Format as a human-readable date and time.
	humanReadable := dt.Format("%A, %B %d, %Y at %I:%M %p")
	// Output: "Monday, January 15, 2024 at 02:30 PM"

	// encoding/json renders an RFC 3339 string, as time.Time does, rather
	// than the empty object a bare defined type would produce.
	data, err := json.Marshal(dt)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(data)) // Output: "2024-01-15T14:30:00Z"
}
```

### `Format` is not `time.Format`

`DateTime.Format` interprets **strftime directives**, not a `time.Time` reference
layout. A layout such as `"2006-01-02"` contains no `%` and is therefore emitted
verbatim:

```go
dt.Format("2006-01-02")   // "2006-01-02"  (literal text)
dt.Format("%Y-%m-%d")     // "2024-01-15"
```

## Supported Formatting Directives

| Format | Description |
|--------|-------------|
| `%a` | Abbreviated weekday name (C locale) |
| `%A` | Full weekday name (C locale) |
| `%b` | Abbreviated month name (C locale) |
| `%B` | Full month name (C locale) |
| `%c` | Preferred date and time representation (C locale) |
| `%C` | The century number (year/100), truncated |
| `%d` | Day of the month, zero padded (01 to 31) |
| `%D` | Equivalent to %m/%d/%y (ambiguous in an international context) |
| `%e` | Like %d, but a leading zero is replaced by a space |
| `%E` | Modifier: use the alternative ("era-based") format |
| `%F` | Equivalent to %Y-%m-%d (the ISO 8601 date format) |
| `%G` | ISO 8601 week-based year with century |
| `%g` | Like %G, but without century (2-digit year 00–99) |
| `%h` | Equivalent to %b |
| `%H` | Hour, 24-hour clock, zero padded (00 to 23) |
| `%I` | Hour, 12-hour clock, zero padded (01 to 12) |
| `%j` | Day of the year, zero padded (001 to 366) |
| `%k` | Hour, 24-hour clock, single digits preceded by a space |
| `%l` | Hour, 12-hour clock, single digits preceded by a space |
| `%m` | Month as a number, zero padded (01 to 12) |
| `%M` | Minute (00 to 59) |
| `%n` | A newline character |
| `%O` | Modifier: use alternative numeric symbols |
| `%p` | "AM" or "PM" (C locale) |
| `%P` | Like %p, but lowercase |
| `%r` | Time in a.m. or p.m. notation |
| `%R` | Time in 24-hour notation (%H:%M) |
| `%s` | Seconds since the Epoch (negative before 1970-01-01 UTC) |
| `%S` | Second (00 to 59) |
| `%t` | A tab character |
| `%T` | Time in 24-hour notation (%H:%M:%S) |
| `%u` | Weekday as a number, 1 to 7 (Monday is 1) |
| `%U` | Week number of the year, weeks starting on Sunday |
| `%V` | ISO 8601 week number |
| `%w` | Weekday as a number, 0 to 6 (Sunday is 0) |
| `%W` | Week number of the year, weeks starting on Monday |
| `%x` | Preferred date representation (C locale) |
| `%X` | Preferred time representation (C locale) |
| `%y` | Year without century (00 to 99) |
| `%Y` | Year including century, zero padded to 4 digits |
| `%z` | Numeric timezone offset, ±hhmm |
| `%Z` | Timezone name or abbreviation |
| `%+` | Date and time in date(1) format |
| `%%` | A literal '%' character |

An unrecognised directive is emitted verbatim, including its `%`.

## Behavioural Notes

- **Locale.** Go exposes no locale data, so `%a %A %b %B %c %p %P %x %X` always
  render American English forms.
- **`%E` and `%O`.** POSIX requires these modifiers to be ignored in the C
  locale, with the unmodified conversion used instead. A modifier on something
  that is not a conversion specifier is emitted verbatim.
- **`%S`.** Always 00 to 59. Go never exposes a leap second, so 60 is
  unreachable despite what the man page says.
- **`%z`.** Rendered as ±hhmm. A sub-minute remainder, which occurs only in
  pre-standardisation local mean time zones, is dropped as glibc does.
- **`%Y`, `%G`, `%+`.** `%Y` is zero padded to four digits (glibc does not pad),
  while `%G` and the year in `%+` are not padded.
- **Negative years.** `%C` and `%y` keep a leading minus sign rather than
  padding it, since a padded negative number would misrepresent its digit count.

## Testing

```
go test ./...
go test -cover ./...
go test -run '^$' -bench . ./...
```