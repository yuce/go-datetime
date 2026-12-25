package datetime_test

import (
	"bytes"
	"encoding/gob"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/yuce/go-datetime"
)

// refTime is 2006-01-02 15:04:05 UTC (a Monday).
var refTime = time.Date(2006, time.January, 2, 15, 4, 5, 0, time.UTC)

// amTime is 2006-01-02 09:30:00 UTC — used to test AM and 12-hour clock.
var amTime = time.Date(2006, time.January, 2, 9, 30, 0, 0, time.UTC)

// midnightTime is 2006-01-02 00:00:00 UTC — tests hour=0 edge case for 12-hour clock.
var midnightTime = time.Date(2006, time.January, 2, 0, 0, 0, 0, time.UTC)

// noonTime is 2006-01-02 12:00:00 UTC — tests noon edge case for 12-hour clock.
var noonTime = time.Date(2006, time.January, 2, 12, 0, 0, 0, time.UTC)

// isoEdgeTime is 2005-01-01 — a Saturday that belongs to ISO week 53 of 2004.
var isoEdgeTime = time.Date(2005, time.January, 1, 0, 0, 0, 0, time.UTC)

// tzTime uses a fixed UTC+5:30 offset to test %z and %Z.
var tzTime = time.Date(2006, time.January, 2, 15, 4, 5, 0,
	time.FixedZone("IST", 5*3600+30*60))

// sundayTime is a Sunday used to exercise Sunday-specific weekday paths.
var sundayTime = time.Date(2006, time.January, 1, 0, 0, 0, 0, time.UTC) // Sunday

func TestFormat(t *testing.T) {
	tests := []struct {
		name   string
		t      time.Time
		format string
		want   string
	}{
		// %a — abbreviated weekday
		{"%a monday", refTime, "%a", "Mon"},
		{"%a sunday", sundayTime, "%a", "Sun"},

		// %A — full weekday
		{"%A monday", refTime, "%A", "Monday"},
		{"%A sunday", sundayTime, "%A", "Sunday"},

		// %b — abbreviated month
		{"%b january", refTime, "%b", "Jan"},

		// %B — full month
		{"%B january", refTime, "%B", "January"},

		// %c — preferred date and time
		{"%c", refTime, "%c", "Mon Jan  2 15:04:05 2006"},

		// %C — century
		{"%C", refTime, "%C", "20"},

		// %d — day zero-padded
		{"%d single digit", refTime, "%d", "02"},

		// %D — %m/%d/%y
		{"%D", refTime, "%D", "01/02/06"},

		// %e — day space-padded
		{"%e single digit", refTime, "%e", " 2"},
		{"%e double digit", time.Date(2006, time.January, 15, 0, 0, 0, 0, time.UTC), "%e", "15"},

		// %F — ISO 8601 date
		{"%F", refTime, "%F", "2006-01-02"},

		// %G — ISO week-based year with century
		{"%G ref", refTime, "%G", "2006"},
		{"%G iso edge", isoEdgeTime, "%G", "2004"},

		// %g — ISO week-based year without century
		{"%g ref", refTime, "%g", "06"},
		{"%g iso edge", isoEdgeTime, "%g", "04"},

		// %h — same as %b
		{"%h", refTime, "%h", "Jan"},

		// %H — hour 24-hour clock
		{"%H pm", refTime, "%H", "15"},
		{"%H am", amTime, "%H", "09"},
		{"%H midnight", midnightTime, "%H", "00"},

		// %I — hour 12-hour clock
		{"%I pm", refTime, "%I", "03"},
		{"%I am", amTime, "%I", "09"},
		{"%I midnight", midnightTime, "%I", "12"},
		{"%I noon", noonTime, "%I", "12"},

		// %j — day of year
		{"%j jan2", refTime, "%j", "002"},
		{"%j dec31 leap", time.Date(2004, time.December, 31, 0, 0, 0, 0, time.UTC), "%j", "366"},

		// %k — hour 24-hour space-padded
		{"%k pm", refTime, "%k", "15"},
		{"%k single digit", amTime, "%k", " 9"},
		{"%k midnight", midnightTime, "%k", " 0"},

		// %l — hour 12-hour space-padded
		{"%l pm", refTime, "%l", " 3"},
		{"%l am single", amTime, "%l", " 9"},
		{"%l midnight", midnightTime, "%l", "12"},
		{"%l noon", noonTime, "%l", "12"},

		// %m — month
		{"%m january", refTime, "%m", "01"},
		{"%m december", time.Date(2006, time.December, 1, 0, 0, 0, 0, time.UTC), "%m", "12"},

		// %M — minute
		{"%M", refTime, "%M", "04"},

		// %n — newline
		{"%n", refTime, "%n", "\n"},

		// %p — AM/PM
		{"%p PM", refTime, "%p", "PM"},
		{"%p AM", amTime, "%p", "AM"},
		{"%p noon is PM", noonTime, "%p", "PM"},
		{"%p midnight is AM", midnightTime, "%p", "AM"},

		// %P — am/pm
		{"%P pm", refTime, "%P", "pm"},
		{"%P am", amTime, "%P", "am"},

		// %r — 12-hour time
		{"%r pm", refTime, "%r", "03:04:05 PM"},
		{"%r am", amTime, "%r", "09:30:00 AM"},

		// %R — 24-hour HH:MM
		{"%R", refTime, "%R", "15:04"},

		// %s — Unix timestamp
		{"%s", refTime, "%s", fmt.Sprintf("%d", refTime.Unix())},
		{"%s epoch", time.Date(1970, 1, 1, 0, 0, 0, 0, time.UTC), "%s", "0"},

		// %S — seconds
		{"%S", refTime, "%S", "05"},
		{"%S zero", time.Date(2006, 1, 2, 15, 4, 0, 0, time.UTC), "%S", "00"},

		// %t — tab
		{"%t", refTime, "%t", "\t"},

		// %T — 24-hour HH:MM:SS
		{"%T", refTime, "%T", "15:04:05"},

		// %u — weekday Monday=1
		{"%u monday", refTime, "%u", "1"},
		{"%u sunday", sundayTime, "%u", "7"},

		// %U — week number, first Sunday = week 1
		// Jan 1 2006 is Sunday → week 01; Jan 2 (Monday) is also week 01
		{"%U jan2 monday", refTime, "%U", "01"},
		// Jan 1 is Sunday → week 01
		{"%U jan1 sunday", sundayTime, "%U", "01"},
		// A year where Jan 1 is Monday: days before first Sunday = week 00
		// Jan 1 2007 is Monday; first Sunday is Jan 7
		{"%U jan1 monday week00", time.Date(2007, 1, 1, 0, 0, 0, 0, time.UTC), "%U", "00"},
		{"%U jan7 first sunday", time.Date(2007, 1, 7, 0, 0, 0, 0, time.UTC), "%U", "01"},

		// %V — ISO 8601 week number
		{"%V ref", refTime, "%V", "01"},
		{"%V iso edge", isoEdgeTime, "%V", "53"},

		// %w — weekday Sunday=0
		{"%w monday", refTime, "%w", "1"},
		{"%w sunday", sundayTime, "%w", "0"},

		// %W — week number, first Monday = week 1
		// Jan 1 2006 is Sunday → before first Monday → week 00
		{"%W jan1 sunday week00", sundayTime, "%W", "00"},
		// Jan 2 2006 is Monday → week 01
		{"%W jan2 monday", refTime, "%W", "01"},
		// Jan 1 2007 is Monday → week 01
		{"%W jan1 monday week01", time.Date(2007, 1, 1, 0, 0, 0, 0, time.UTC), "%W", "01"},

		// %x — preferred date (same as %D)
		{"%x", refTime, "%x", "01/02/06"},

		// %X — preferred time (same as %T)
		{"%X", refTime, "%X", "15:04:05"},

		// %y — year without century
		{"%y", refTime, "%y", "06"},

		// %Y — year with century
		{"%Y", refTime, "%Y", "2006"},

		// %z — UTC offset
		{"%z UTC", refTime, "%z", "+0000"},
		{"%z IST", tzTime, "%z", "+0530"},

		// %Z — timezone name
		{"%Z UTC", refTime, "%Z", "UTC"},
		{"%Z IST", tzTime, "%Z", "IST"},

		// %+ — date(1) format
		{"%+", refTime, "%+", "Mon Jan  2 15:04:05 UTC 2006"},

		// %% — literal percent
		{"%%", refTime, "100%%", "100%"},

		// %E modifier — falls back to base specifier
		{"%Ed", refTime, "%Ed", "02"},
		{"%EY", refTime, "%EY", "2006"},

		// %O modifier — falls back to base specifier
		{"%Om", refTime, "%Om", "01"},
		{"%OH", refTime, "%OH", "15"},

		// Unrecognized specifier — passed through unchanged
		{"unrecognized %Q", refTime, "%Q", "%Q"},
		{"unrecognized %q", refTime, "%q", "%q"},

		// Literal text mixed with specifiers
		{"mixed literal", refTime, "Date: %Y-%m-%d, Time: %H:%M:%S", "Date: 2006-01-02, Time: 15:04:05"},

		// Trailing lone percent
		{"trailing percent", refTime, "abc%", "abc%"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := datetime.DateTime(tc.t).Format(tc.format)
			if got != tc.want {
				t.Errorf("Format(%q) = %q, want %q", tc.format, got, tc.want)
			}
		})
	}
}

// --- Additional coverage for previously untested paths ---

// lmtTime has a pre-standardisation local mean time offset with a
// sub-minute remainder.
var lmtTime = time.Date(1900, time.January, 1, 0, 0, 0, 0,
	time.FixedZone("LMT", 5*3600+53*60+17))

// negativeOffsetTime is UTC-8, exercising the sign handling in %z.
var negativeOffsetTime = time.Date(2006, time.January, 2, 15, 4, 5, 0,
	time.FixedZone("PST", -8*3600))

// preEpochTime is before the Unix epoch, so %s must be negative.
var preEpochTime = time.Date(1969, time.June, 15, 0, 0, 0, 0, time.UTC)

// yearOneTime exercises the small-year code paths.
var yearOneTime = time.Date(1, time.January, 1, 0, 0, 0, 0, time.UTC)

func TestFormatAdditionalDirectives(t *testing.T) {
	tests := []struct {
		name   string
		t      time.Time
		format string
		want   string
	}{
		// %z sign and magnitude edge cases.
		{"%z negative offset", negativeOffsetTime, "%z", "-0800"},
		{"%z half-hour offset", tzTime, "%z", "+0530"},
		{"%z drops sub-minute seconds like glibc", lmtTime, "%z", "+0553"},
		{"%Z LMT", lmtTime, "%Z", "LMT"},

		// %s before the epoch.
		{"%s pre-epoch", preEpochTime, "%s", "-17280000"},

		// %+ (date(1) style) with a single-digit day, which is space padded.
		{"%+ single digit day", amTime, "%+", "Mon Jan  2 09:30:00 UTC 2006"},
		{"%+ double digit day", refTime, "%+", "Mon Jan  2 15:04:05 UTC 2006"},
		{"%+ named zone", tzTime, "%+", "Mon Jan  2 15:04:05 IST 2006"},

		// %G is not zero padded by glibc, unlike %Y.
		{"%G year one", yearOneTime, "%G", "1"},
		{"%g year one", yearOneTime, "%g", "01"},
		// %Y is zero padded to four digits by this package, which differs from
		// glibc (which does not pad). Padded output is what the ISO 8601
		// style directives %F and %D rely on for fixed-width columns.
		{"%Y year one is padded", yearOneTime, "%Y", "0001"},

		// %C truncates rather than rounding (verified against glibc).
		{"%C 1969 truncates", time.Date(1969, time.June, 15, 0, 0, 0, 0, time.UTC), "%C", "19"},
		{"%C 1950 truncates", time.Date(1950, time.June, 15, 0, 0, 0, 0, time.UTC), "%C", "19"},
		{"%C 1999", time.Date(1999, time.June, 15, 0, 0, 0, 0, time.UTC), "%C", "19"},
		{"%C 2000", time.Date(2000, time.June, 15, 0, 0, 0, 0, time.UTC), "%C", "20"},
		{"%C 2100", time.Date(2100, time.June, 15, 0, 0, 0, 0, time.UTC), "%C", "21"},

		// %S never reaches 60: Go exposes no leap seconds.
		{"%S max is 59", time.Date(2006, time.January, 2, 15, 4, 59, 0, time.UTC), "%S", "59"},

		// %D and %h are distinct directives.
		{"%D", refTime, "%D", "01/02/06"},
		{"%h equals %b", refTime, "%h", "Jan"},

		// The zero value must format without panicking.
		// The zero time.Time is year 1, January 1.
		{"zero value %F", time.Time{}, "%F", "0001-01-01"},
		{"zero value %Y", time.Time{}, "%Y", "0001"},
		{"zero value %j", time.Time{}, "%j", "001"},

		// A modifier at the end of the format has no operand.
		{"trailing %E", refTime, "%E", "%E"},
		{"trailing %O", refTime, "%O", "%O"},

		// A modifier on something that is not a conversion specifier is
		// emitted verbatim rather than reduced to a bare letter.
		{"%E on non-directive", refTime, "%E5", "%E5"},
		{"%O on non-directive", refTime, "%Oz", "%Oz"},
		{"modifier on modifier", refTime, "%EO", "%EO"},

		// POSIX: in the C locale the E and O modifiers are ignored, so a
		// listed operand renders as its plain conversion.
		{"%O numeric modifiers", refTime, "%OS %Om %OH %Oe %OI", "05 01 15  2 03"},
		{"%O week and year modifiers", refTime, "%OU %OW %Oy %Oj", "01 01 06 002"},
		{"%Ec falls back to %c", refTime, "%Ec", "Mon Jan  2 15:04:05 2006"},
		{"%Ex falls back to %x", refTime, "%Ex", "01/02/06"},
		{"%EX falls back to %X", refTime, "%EX", "15:04:05"},
		{"%Ey falls back to %y", refTime, "%Ey", "06"},
		{"%EY falls back to %Y", refTime, "%EY", "2006"},
		{"%EC falls back to %C", refTime, "%EC", "20"},

		// Every weekday and month name, exercising the stdlib-backed tables.
		{"%A tuesday", time.Date(2006, time.January, 3, 0, 0, 0, 0, time.UTC), "%A", "Tuesday"},
		{"%a tuesday", time.Date(2006, time.January, 3, 0, 0, 0, 0, time.UTC), "%a", "Tue"},
		{"%B february", time.Date(2006, time.February, 1, 0, 0, 0, 0, time.UTC), "%B", "February"},
		{"%b february", time.Date(2006, time.February, 1, 0, 0, 0, 0, time.UTC), "%b", "Feb"},
		{"%B september", time.Date(2006, time.September, 1, 0, 0, 0, 0, time.UTC), "%B", "September"},
		{"%b september", time.Date(2006, time.September, 1, 0, 0, 0, 0, time.UTC), "%b", "Sep"},

		// Mixed and degenerate formats.
		{"empty format", refTime, "", ""},
		{"lone percent sign", refTime, "%", "%"},
		{"percent before percent", refTime, "%%%", "%%"},
		{"adjacent directives", refTime, "%H%M%S", "150405"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := datetime.DateTime(tc.t).Format(tc.format); got != tc.want {
				t.Errorf("Format(%q) = %q, want %q", tc.format, got, tc.want)
			}
		})
	}
}

// TestWeekNumbersExhaustive compares %U and %W against an independent
// integer-arithmetic oracle over a wide range, catching off-by-one errors in
// the week-numbering code.
func TestWeekNumbersExhaustive(t *testing.T) {
	// oracleWeek reports the week of the year counting from firstDay, with
	// week 0 for days preceding the first firstDay.
	oracleWeek := func(t time.Time, firstDay time.Weekday) int {
		jan1 := time.Date(t.Year(), time.January, 1, 0, 0, 0, 0, time.UTC)
		until := (int(firstDay) - int(jan1.Weekday()) + 7) % 7
		since := t.YearDay() - 1 - until
		if since < 0 {
			return 0
		}
		return since/7 + 1
	}

	for year := 1970; year <= 2050; year++ {
		for month := time.January; month <= time.December; month++ {
			days := time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Day()
			for day := 1; day <= days; day++ {
				tt := time.Date(year, month, day, 12, 0, 0, 0, time.UTC)
				dt := datetime.DateTime(tt)

				wantU := fmt.Sprintf("%02d", oracleWeek(tt, time.Sunday))
				if got := dt.Format("%U"); got != wantU {
					t.Fatalf("%s: %%U = %q, want %q", tt.Format("2006-01-02"), got, wantU)
				}

				wantW := fmt.Sprintf("%02d", oracleWeek(tt, time.Monday))
				if got := dt.Format("%W"); got != wantW {
					t.Fatalf("%s: %%W = %q, want %q", tt.Format("2006-01-02"), got, wantW)
				}
			}
		}
	}
}

// TestWeekNumbersKnownValues pins the boundaries that are easy to get wrong.
func TestWeekNumbersKnownValues(t *testing.T) {
	tests := []struct {
		date   string
		format string
		want   string
	}{
		{"2006-01-01", "%U", "01"}, // Sunday: first Sunday, week 01
		{"2007-01-01", "%U", "00"}, // Monday: before the first Sunday
		{"2007-01-07", "%U", "01"},
		{"2006-01-01", "%W", "00"}, // Sunday: before the first Monday
		{"2006-01-02", "%W", "01"},
		{"2007-01-01", "%W", "01"}, // Monday
		{"2010-01-03", "%W", "00"}, // Sunday before the first Monday (Jan 4)
		{"2010-01-04", "%W", "01"},
		{"2020-12-31", "%V", "53"}, // Thursday of the last ISO week of 2020
		{"2021-01-01", "%V", "53"},
		{"2021-01-04", "%V", "01"},
		{"2005-01-01", "%V", "53"},
		{"2005-01-03", "%V", "01"},
	}

	for _, tc := range tests {
		t.Run(tc.date+" "+tc.format, func(t *testing.T) {
			tt, err := time.Parse("2006-01-02", tc.date)
			if err != nil {
				t.Fatal(err)
			}
			if got := datetime.DateTime(tt).Format(tc.format); got != tc.want {
				t.Errorf("Format(%q) = %q, want %q", tc.format, got, tc.want)
			}
		})
	}
}

// TestDelegationMatchesTimeTime verifies that a DateTime serializes, prints,
// and round-trips exactly like the time.Time it wraps. DateTime is a defined
// type, so it inherits none of time.Time's methods; without the delegating
// methods below, encoding/json would render it as "{}" and fmt would print the
// unexported struct fields.
func TestDelegationMatchesTimeTime(t *testing.T) {
	tt := time.Date(2024, time.January, 15, 14, 30, 0, 0, time.UTC)
	dt := datetime.DateTime(tt)

	t.Run("String", func(t *testing.T) {
		if got, want := dt.String(), tt.String(); got != want {
			t.Errorf("String() = %q, want %q", got, want)
		}
	})

	t.Run("Time", func(t *testing.T) {
		if got := dt.Time(); got != tt {
			t.Errorf("Time() = %v, want %v", got, tt)
		}
	})

	t.Run("fmt verb", func(t *testing.T) {
		if got, want := fmt.Sprintf("%v", dt), fmt.Sprintf("%v", tt); got != want {
			t.Errorf("%%v = %q, want %q", got, want)
		}
		if got, want := fmt.Sprintf("%s", dt), fmt.Sprintf("%s", tt); got != want {
			t.Errorf("%%s = %q, want %q", got, want)
		}
	})

	t.Run("json", func(t *testing.T) {
		got, err := json.Marshal(dt)
		if err != nil {
			t.Fatal(err)
		}
		want, err := json.Marshal(tt)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got, want) {
			t.Errorf("json.Marshal = %s, want %s", got, want)
		}
		if string(got) == "{}" {
			t.Error("json.Marshal produced an empty object")
		}
	})

	t.Run("json round trip", func(t *testing.T) {
		data, err := json.Marshal(dt)
		if err != nil {
			t.Fatal(err)
		}
		var back datetime.DateTime
		if err := json.Unmarshal(data, &back); err != nil {
			t.Fatal(err)
		}
		if back.Time() != tt {
			t.Errorf("round trip = %v, want %v", back.Time(), tt)
		}
	})

	t.Run("json unmarshal invalid", func(t *testing.T) {
		var back datetime.DateTime
		if err := json.Unmarshal([]byte(`"not a time"`), &back); err == nil {
			t.Error("expected an error for invalid JSON time")
		}
	})

	t.Run("text", func(t *testing.T) {
		got, err := dt.MarshalText()
		if err != nil {
			t.Fatal(err)
		}
		want, err := tt.MarshalText()
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got, want) {
			t.Errorf("MarshalText = %s, want %s", got, want)
		}

		var back datetime.DateTime
		if err := back.UnmarshalText(got); err != nil {
			t.Fatal(err)
		}
		if back.Time() != tt {
			t.Errorf("text round trip = %v, want %v", back.Time(), tt)
		}
	})

	t.Run("gob", func(t *testing.T) {
		var buf bytes.Buffer
		if err := gob.NewEncoder(&buf).Encode(dt); err != nil {
			t.Fatal(err)
		}
		var back datetime.DateTime
		if err := gob.NewDecoder(&buf).Decode(&back); err != nil {
			t.Fatal(err)
		}
		if back.Time() != tt {
			t.Errorf("gob round trip = %v, want %v", back.Time(), tt)
		}
	})

	t.Run("zero value", func(t *testing.T) {
		var zero datetime.DateTime
		data, err := json.Marshal(zero)
		if err != nil {
			t.Fatal(err)
		}
		want, err := json.Marshal(time.Time{})
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(data, want) {
			t.Errorf("zero json = %s, want %s", data, want)
		}
	})
}

// TestFormatNotReferenceLayout documents the deliberate divergence from
// time.Time.Format: Format interprets strftime directives, not a reference
// layout.
func TestFormatNotReferenceLayout(t *testing.T) {
	tt := time.Date(2024, time.January, 15, 14, 30, 0, 0, time.UTC)
	dt := datetime.DateTime(tt)

	// A Go reference layout contains no '%' directives, so it is literal text.
	if got := dt.Format(time.RFC3339); got != time.RFC3339 {
		t.Errorf("Format(%q) = %q, want the literal layout %q", time.RFC3339, got, time.RFC3339)
	}
	// The equivalent strftime format string does format.
	if got, want := dt.Format("%Y-%m-%dT%H:%M:%S%z"), "2024-01-15T14:30:00+0000"; got != want {
		t.Errorf("Format(strftime) = %q, want %q", got, want)
	}
}

// TestFormatIsPure verifies that Format does not mutate its receiver, which is
// impossible to violate through the value receiver but worth pinning since the
// unmarshaling methods use pointer receivers.
func TestFormatIsPure(t *testing.T) {
	tt := time.Date(2006, time.January, 2, 15, 4, 5, 0, time.UTC)
	dt := datetime.DateTime(tt)

	first := dt.Format("%Y-%m-%d %H:%M:%S")
	second := dt.Format("%Y-%m-%d %H:%M:%S")
	if first != second {
		t.Errorf("Format is not idempotent: %q then %q", first, second)
	}
	if dt.Time() != tt {
		t.Errorf("receiver changed: %v, want %v", dt.Time(), tt)
	}
}

// BenchmarkFormat measures the cost of formatting common strftime formats.
func BenchmarkFormat(b *testing.B) {
	tt := time.Date(2006, time.January, 2, 15, 4, 5, 0, time.UTC)
	dt := datetime.DateTime(tt)

	formats := []struct {
		name   string
		format string
	}{
		{"date", "%Y-%m-%d"},
		{"time", "%H:%M:%S"},
		{"full", "%Y-%m-%d %H:%M:%S %z"},
		{"long", "%A, %B %d, %Y at %I:%M %p"},
		{"iso_week", "%G-W%V-%u"},
		{"literal_only", "no directives here at all"},
	}

	for _, f := range formats {
		b.Run(f.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				_ = dt.Format(f.format)
			}
		})
	}
}

// BenchmarkStdlibLayout is the baseline: a comparable time.Time reference
// layout, which requires no directive parsing.
func BenchmarkStdlibLayout(b *testing.B) {
	tt := time.Date(2006, time.January, 2, 15, 4, 5, 0, time.UTC)

	b.ReportAllocs()
	for b.Loop() {
		_ = tt.Format("2006-01-02 15:04:05")
	}
}
