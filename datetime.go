// Package datetime provides a DateTime type that formats time values using
// C strftime(3) conversion specifications.
//
// DateTime is a defined type whose underlying type is time.Time. Because it is
// defined rather than an alias, it does not inherit time.Time's methods; the
// standard library interfaces that matter at API boundaries (encoding/json,
// encoding/text, encoding/gob, fmt) are implemented by delegation so that a
// DateTime serializes and prints exactly as the time.Time it wraps.
//
// DateTime.Format takes strftime directives rather than a time.Time reference
// layout, so it is deliberately not compatible with time.Format:
//
//	datetime.DateTime(t).Format("2006-01-02")  // "2006-01-02"  (no directives)
//	datetime.DateTime(t).Format("%Y-%m-%d")    // "2024-01-15"
//
// Only the C locale is supported: Go does not expose locale data, so the
// locale-sensitive directives (%a %A %b %B %c %p %x %X) always render American
// English forms.
package datetime

import (
	"strconv"
	"strings"
	"time"
)

// DateTime is a time.Time that formats itself with strftime directives.
//
// See Format for the supported conversion specifications.
type DateTime time.Time

// time extracts the underlying time.Time.
func (dt DateTime) time() time.Time {
	return time.Time(dt)
}

// Time returns the underlying time.Time, for code that needs the full
// time.Time API (arithmetic, comparison, Location, and so on).
func (dt DateTime) Time() time.Time {
	return time.Time(dt)
}

// String returns the time in ISO 8601 RFC 3339 form, matching time.Time.String.
func (dt DateTime) String() string {
	return dt.time().String()
}

// Format returns the time formatted according to format, a string containing
// C strftime(3) conversion specifications. Directives are introduced by '%';
// an unrecognised directive is emitted verbatim, including its '%'.
//
// Unlike time.Time.Format, format uses strftime directives and not a reference
// layout. The supported specifications are listed in the package README.
func (dt DateTime) Format(format string) string {
	t := dt.time()

	var b strings.Builder
	b.Grow(len(format) + 16)

	for i := 0; i < len(format); {
		c := format[i]
		if c != '%' || i+1 >= len(format) {
			b.WriteByte(c)
			i++
			continue
		}
		directive := format[i+1]

		switch directive {
		// Locale-dependent directives. Go provides no locale data, so these
		// always render the C locale. See writeCLocale.
		case 'a', 'A', 'b', 'B', 'c', 'p', 'P', 'x', 'X':
			writeCLocale(&b, t, directive)
			i += 2

		case 'C':
			writePadded(&b, century(t.Year()), 2)
			i += 2

		case 'd':
			writePadded(&b, t.Day(), 2)
			i += 2

		case 'e':
			writeSpacePadded(&b, t.Day())
			i += 2

		case 'E', 'O':
			// A modifier, which qualifies the directive that follows it.
			// The loop is positioned at the '%', so let the helper own it.
			i += writeModifier(&b, t, format, i)

		case 'F':
			writePadded(&b, t.Year(), 4)
			b.WriteByte('-')
			writePadded(&b, int(t.Month()), 2)
			b.WriteByte('-')
			writePadded(&b, t.Day(), 2)
			i += 2

		case 'G', 'g':
			writeISOYear(&b, t, directive)
			i += 2

		case 'H', 'k', 'I', 'l':
			writeHour(&b, t, directive)
			i += 2

		case 'j':
			writePadded(&b, t.YearDay(), 3)
			i += 2

		case 'D':
			// %m/%d/%y
			writePadded(&b, int(t.Month()), 2)
			b.WriteByte('/')
			writePadded(&b, t.Day(), 2)
			b.WriteByte('/')
			writePadded(&b, t.Year()%100, 2)
			i += 2

		case 'h':
			b.WriteString(t.Month().String()[:3])
			i += 2

		case 'm':
			writePadded(&b, int(t.Month()), 2)
			i += 2

		case 'M':
			writePadded(&b, t.Minute(), 2)
			i += 2

		case 'n':
			b.WriteByte('\n')
			i += 2

		case 'r':
			writePadded(&b, hour12(t.Hour()), 2)
			b.WriteByte(':')
			writePadded(&b, t.Minute(), 2)
			b.WriteByte(':')
			writePadded(&b, t.Second(), 2)
			b.WriteByte(' ')
			b.WriteString(ampm(t.Hour()))
			i += 2

		case 'R':
			writePadded(&b, t.Hour(), 2)
			b.WriteByte(':')
			writePadded(&b, t.Minute(), 2)
			i += 2

		case 's':
			b.WriteString(strconv.FormatInt(t.Unix(), 10))
			i += 2

		case 'S':
			// Always 00-59: Go never exposes a leap second.
			writePadded(&b, t.Second(), 2)
			i += 2

		case 't':
			b.WriteByte('\t')
			i += 2

		case 'T':
			writePadded(&b, t.Hour(), 2)
			b.WriteByte(':')
			writePadded(&b, t.Minute(), 2)
			b.WriteByte(':')
			writePadded(&b, t.Second(), 2)
			i += 2

		case 'u':
			writePadded(&b, sundayBasedWeekday(t), 0)
			i += 2

		case 'w':
			writePadded(&b, int(t.Weekday()), 0)
			i += 2

		case 'U':
			writePadded(&b, weekNumber(t, time.Sunday), 2)
			i += 2

		case 'V':
			_, isoWeek := t.ISOWeek()
			writePadded(&b, isoWeek, 2)
			i += 2

		case 'W':
			writePadded(&b, weekNumber(t, time.Monday), 2)
			i += 2

		case 'y':
			writePadded(&b, t.Year()%100, 2)
			i += 2

		case 'Y':
			writePadded(&b, t.Year(), 4)
			i += 2

		case 'z':
			writeZoneOffset(&b, t)
			i += 2

		case 'Z':
			name, _ := t.Zone()
			b.WriteString(name)
			i += 2

		case '+':
			// date(1) style; not supported by glibc2 strftime.
			writePlus(&b, t)
			i += 2

		case '%':
			b.WriteByte('%')
			i += 2

		default:
			// Unrecognised directive: emit it verbatim so that it stays
			// visible rather than silently vanishing.
			b.WriteByte('%')
			b.WriteByte(directive)
			i += 2
		}
	}

	return b.String()
}

// writeCLocale renders the locale-dependent directives using C locale forms.
func writeCLocale(b *strings.Builder, t time.Time, directive byte) {
	switch directive {
	case 'a':
		b.WriteString(t.Weekday().String()[:3])
	case 'A':
		b.WriteString(t.Weekday().String())
	case 'b':
		b.WriteString(t.Month().String()[:3])
	case 'B':
		b.WriteString(t.Month().String())
	case 'c':
		b.WriteString(t.Format("Mon Jan _2 15:04:05 2006"))
	case 'p':
		b.WriteString(ampm(t.Hour()))
	case 'P':
		b.WriteString(strings.ToLower(ampm(t.Hour())))
	case 'x':
		b.WriteString(t.Format("01/02/06"))
	case 'X':
		b.WriteString(t.Format("15:04:05"))
	}
}

// writePlus renders the date(1) format used by the %+ directive:
// "%a %b %e %T %Z %Y".
func writePlus(b *strings.Builder, t time.Time) {
	b.WriteString(t.Weekday().String()[:3])
	b.WriteByte(' ')
	b.WriteString(t.Month().String()[:3])
	b.WriteByte(' ')
	writeSpacePadded(b, t.Day())
	b.WriteByte(' ')
	writePadded(b, t.Hour(), 2)
	b.WriteByte(':')
	writePadded(b, t.Minute(), 2)
	b.WriteByte(':')
	writePadded(b, t.Second(), 2)
	b.WriteByte(' ')
	name, _ := t.Zone()
	b.WriteString(name)
	b.WriteByte(' ')
	writePadded(b, t.Year(), 0)
}

// writeHour renders the hour for %H and %I (zero padded, 24- and 12-hour
// clock) and for %k and %l (space padded, 24- and 12-hour clock).
func writeHour(b *strings.Builder, t time.Time, directive byte) {
	hour := t.Hour()
	if directive == 'I' || directive == 'l' {
		hour = hour12(hour)
	}
	if directive == 'k' || directive == 'l' {
		writeSpacePadded(b, hour)
		return
	}
	writePadded(b, hour, 2)
}

// writeISOYear renders the ISO 8601 week-based year for %G (with century) and
// %g (without century, zero padded to two digits). glibc does not pad %G.
func writeISOYear(b *strings.Builder, t time.Time, directive byte) {
	isoYear, _ := t.ISOWeek()
	if directive == 'g' {
		writePadded(b, isoYear%100, 2)
		return
	}
	writePadded(b, isoYear, 0)
}

// writeZoneOffset renders the UTC offset as ±hhmm, as the %z directive does.
func writeZoneOffset(b *strings.Builder, t time.Time) {
	_, offset := t.Zone()

	sign := byte('+')
	if offset < 0 {
		offset, sign = -offset, '-'
	}

	// glibc renders plain %z as ±hhmm and drops any sub-minute remainder, which
	// only occurs in pre-standardisation local mean time zones.
	hours, minutes := offset/3600, (offset%3600)/60
	b.WriteByte(sign)
	writePadded(b, hours, 2)
	writePadded(b, minutes, 2)
}

// writeModifier consumes a %E or %O modifier together with the directive that
// follows it, writes the result, and returns the number of bytes consumed.
//
// POSIX requires the E and O modifiers to be ignored in the C or POSIX locale,
// with the unmodified conversion used instead. Go exposes no locale data, so
// that is what happens here: the modifier is dropped and the operand renders in
// its plain form.
//
// POSIX leaves a modifier on an unlisted conversion undefined, so an operand
// that is not a conversion specification at all is emitted verbatim rather than
// being silently dropped or reduced to a bare letter.
func writeModifier(b *strings.Builder, t time.Time, format string, i int) int {
	// i is the index of the '%', so the modifier is at i+1 and its operand at
	// i+2. A modifier at the very end of the format has no operand.
	modifier := format[i+1]
	if i+2 >= len(format) {
		b.WriteByte('%')
		b.WriteByte(modifier)
		return 2
	}
	operand := format[i+2]

	if !isDirective(operand) {
		b.WriteByte('%')
		b.WriteByte(modifier)
		b.WriteByte(operand)
		return 3
	}

	writeOperand(b, t, operand)
	return 3
}

// isDirective reports whether operand names a conversion specification that an
// %E or %O modifier may qualify.
func isDirective(operand byte) bool {
	switch operand {
	case 'C', 'c', 'd', 'e', 'H', 'I', 'j', 'm', 'M', 'S', 'u', 'U', 'V', 'w', 'W', 'x', 'X', 'y', 'Y':
		return true
	default:
		return false
	}
}

// writeOperand renders a conversion whose preceding %E or %O modifier is being
// ignored, which is equivalent to rendering the bare directive.
func writeOperand(b *strings.Builder, t time.Time, operand byte) {
	switch operand {
	case 'C':
		writePadded(b, century(t.Year()), 2)
	case 'H':
		writePadded(b, t.Hour(), 2)
	case 'I':
		writePadded(b, hour12(t.Hour()), 2)
	case 'Y':
		writePadded(b, t.Year(), 4)
	case 'j':
		writePadded(b, t.YearDay(), 3)
	case 'm':
		writePadded(b, int(t.Month()), 2)
	case 'M':
		writePadded(b, t.Minute(), 2)
	case 'S':
		writePadded(b, t.Second(), 2)
	case 'd':
		writePadded(b, t.Day(), 2)
	case 'e':
		writeSpacePadded(b, t.Day())
	case 'u':
		writePadded(b, sundayBasedWeekday(t), 0)
	case 'w':
		writePadded(b, int(t.Weekday()), 0)
	case 'U':
		writePadded(b, weekNumber(t, time.Sunday), 2)
	case 'V':
		_, isoWeek := t.ISOWeek()
		writePadded(b, isoWeek, 2)
	case 'W':
		writePadded(b, weekNumber(t, time.Monday), 2)
	case 'y':
		writePadded(b, t.Year()%100, 2)
	case 'c':
		b.WriteString(t.Format("Mon Jan _2 15:04:05 2006"))
	case 'x':
		b.WriteString(t.Format("01/02/06"))
	case 'X':
		b.WriteString(t.Format("15:04:05"))
	}
}

// sundayBasedWeekday returns the weekday for the %u directive (Monday=1 ..
// Sunday=7).
func sundayBasedWeekday(t time.Time) int {
	if w := int(t.Weekday()); w != 0 {
		return w
	}
	return 7
}

// hour12 converts an hour on a 24-hour clock into 12-hour clock form.
func hour12(hour int) int {
	switch {
	case hour == 0:
		return 12
	case hour > 12:
		return hour - 12
	default:
		return hour
	}
}

// ampm returns "AM" or "PM" for an hour on a 24-hour clock.
func ampm(hour int) string {
	if hour < 12 {
		return "AM"
	}
	return "PM"
}

// century returns the value that strftime(3) renders for the %C (century)
// directive: the year divided by 100, truncated. Verified against glibc, which
// reports year 1969 as 19 and year 2100 as 21.
func century(year int) int {
	return year / 100
}

// weekNumber returns the week of the year counted from firstDay. Days
// preceding the first firstDay of the year belong to week 0.
func weekNumber(t time.Time, firstDay time.Weekday) int {
	jan1 := time.Date(t.Year(), time.January, 1, 0, 0, 0, 0, time.UTC)
	// Days between Jan 1 and the first firstDay of the year.
	until := (int(firstDay) - int(jan1.Weekday()) + 7) % 7

	// Days elapsed since that firstDay, counting the firstDay itself as day 1.
	since := t.YearDay() - until
	if since < 1 {
		return 0
	}
	return (since + 6) / 7
}

// writePadded writes v as a decimal number, zero padded on the left to at
// least width digits. A width of 0 means no padding. Negative values keep
// their sign and are not padded, since a leading zero would misrepresent the
// digit count.
func writePadded(b *strings.Builder, v, width int) {
	digits := strconv.Itoa(v)
	if v < 0 || width <= len(digits) {
		b.WriteString(digits)
		return
	}
	b.Grow(width)
	for range width - len(digits) {
		b.WriteByte('0')
	}
	b.WriteString(digits)
}

// writeSpacePadded writes v as a decimal number, space padded on the left to
// at least two characters.
func writeSpacePadded(b *strings.Builder, v int) {
	if v >= 0 && v < 10 {
		b.WriteByte(' ')
		b.WriteByte(byte('0' + v))
		return
	}
	b.WriteString(strconv.Itoa(v))
}

// MarshalJSON implements json.Marshaler by delegating to the underlying
// time.Time, so a DateTime serializes as an RFC 3339 string rather than as a
// JSON object.
func (dt DateTime) MarshalJSON() ([]byte, error) {
	return dt.time().MarshalJSON()
}

// UnmarshalJSON implements json.Unmarshaler by delegating to the underlying
// time.Time.
func (dt *DateTime) UnmarshalJSON(data []byte) error {
	var t time.Time
	if err := t.UnmarshalJSON(data); err != nil {
		return err
	}
	*dt = DateTime(t)
	return nil
}

// MarshalText implements encoding.TextMarshaler by delegating to the
// underlying time.Time, which encodes as RFC 3339.
func (dt DateTime) MarshalText() ([]byte, error) {
	return dt.time().MarshalText()
}

// UnmarshalText implements encoding.TextUnmarshaler by delegating to the
// underlying time.Time.
func (dt *DateTime) UnmarshalText(data []byte) error {
	var t time.Time
	if err := t.UnmarshalText(data); err != nil {
		return err
	}
	*dt = DateTime(t)
	return nil
}

// GobEncode implements gob.GobEncoder by delegating to the underlying
// time.Time.
func (dt DateTime) GobEncode() ([]byte, error) {
	return dt.time().GobEncode()
}

// GobDecode implements gob.GobDecoder by delegating to the underlying
// time.Time.
func (dt *DateTime) GobDecode(data []byte) error {
	var t time.Time
	if err := t.GobDecode(data); err != nil {
		return err
	}
	*dt = DateTime(t)
	return nil
}
