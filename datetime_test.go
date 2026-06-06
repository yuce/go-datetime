package datetime_test

import (
	"fmt"
	"testing"
	"time"

	"codeberg.org/yuce/go-datetime"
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
