package datetime

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

type DateTime time.Time

// Format formats a DateTime value according to the specified format string,
// which uses C strftime formatting directives as documented in the spec.
func (dt DateTime) Format(format string) string {
	var result strings.Builder

	i := 0
	for i < len(format) {
		if format[i] == '%' && i+1 < len(format) {
			switch format[i+1] {
			case 'a':
				result.WriteString(shortWeekday(dt.timeTime().Weekday()))
				i += 2
			case 'A':
				result.WriteString(longWeekday(dt.timeTime().Weekday()))
				i += 2
			case 'b':
				result.WriteString(shortMonth(dt.timeTime().Month()))
				i += 2
			case 'B':
				result.WriteString(longMonth(dt.timeTime().Month()))
				i += 2
			case 'c':
				result.WriteString(dt.formatLocaleString())
				i += 2
			case 'C':
				year := dt.timeTime().Year()
				Century := year / 100
				if Century < 0 {
					Century = -Century + 1
				}
				result.WriteString(fmt.Sprintf("%02d", Century))
				i += 2
			case 'd':
				day := dt.timeTime().Day()
				result.WriteString(fmt.Sprintf("%02d", day))
				i += 2
			case 'D':
				fmt.Fprintf(&result, "%02d/%02d/%02d",
					dt.timeTime().Month(),
					dt.timeTime().Day(),
					dt.timeTime().Year()%100)
				i += 2
			case 'e':
				day := dt.timeTime().Day()
				if day < 10 {
					result.WriteByte(' ')
				}
				result.WriteString(strconv.Itoa(day))
				i += 2
			case 'E', 'O':
				// Skip modifier flags and process the next character as the actual directive
				if i+2 < len(format) {
					switch format[i+2] {
					case 'd':
						day := dt.timeTime().Day()
						result.WriteString(fmt.Sprintf("%02d", day))
						i += 3
					case 'Y':
						result.WriteString(fmt.Sprintf("%04d", dt.timeTime().Year()))
						i += 3
					case 'm':
						month := dt.timeTime().Month()
						result.WriteString(fmt.Sprintf("%02d", month))
						i += 3
					case 'H':
						hour := dt.timeTime().Hour()
						result.WriteString(fmt.Sprintf("%02d", hour))
						i += 3
					default:
						// Unknown modifier, just skip %E or %O
						i += 2
					}
				} else {
					// End of string after modifier
					i++
				}
			case 'F':
				fmt.Fprintf(&result, "%04d-%02d-%02d",
					dt.timeTime().Year(),
					dt.timeTime().Month(),
					dt.timeTime().Day())
				i += 2
			case 'G':
				isoYear, _ := dt.timeTime().ISOWeek()
				result.WriteString(strconv.Itoa(isoYear))
				i += 2
			case 'g':
				isoYear, _ := dt.timeTime().ISOWeek()
				result.WriteString(fmt.Sprintf("%02d", isoYear%100))
				i += 2
			case 'h':
				result.WriteString(shortMonth(dt.timeTime().Month()))
				i += 2
			case 'H':
				hour := dt.timeTime().Hour()
				result.WriteString(fmt.Sprintf("%02d", hour))
				i += 2
			case 'I':
				hour := dt.timeTime().Hour()
				if hour == 0 {
					hour = 12
				} else if hour > 12 {
					hour -= 12
				}
				result.WriteString(fmt.Sprintf("%02d", hour))
				i += 2
			case 'j':
				result.WriteString(fmt.Sprintf("%03d", dt.timeTime().YearDay()))
				i += 2
			case 'k':
				hour := dt.timeTime().Hour()
				if hour < 10 {
					result.WriteByte(' ')
				}
				result.WriteString(strconv.Itoa(hour))
				i += 2
			case 'l':
				hour := dt.timeTime().Hour()
				if hour == 0 {
					hour = 12
				} else if hour > 12 {
					hour -= 12
				}
				if hour < 10 {
					result.WriteByte(' ')
				}
				result.WriteString(strconv.Itoa(hour))
				i += 2
			case 'm':
				month := dt.timeTime().Month()
				result.WriteString(fmt.Sprintf("%02d", month))
				i += 2
			case 'M':
				minute := dt.timeTime().Minute()
				result.WriteString(fmt.Sprintf("%02d", minute))
				i += 2
			case 'n':
				result.WriteByte('\n')
				i += 2
			case 'p':
				result.WriteString(ampm(dt.timeTime().Hour()))
				i += 2
			case 'P':
				result.WriteString(strings.ToLower(ampm(dt.timeTime().Hour())))
				i += 2
			case 'r':
				hour := dt.timeTime().Hour()
				var ampmStr string
				if hour < 12 {
					ampmStr = "AM"
				} else {
					ampmStr = "PM"
				}
				if hour == 0 {
					hour = 12
				} else if hour > 12 {
					hour -= 12
				}
				fmt.Fprintf(&result, "%02d:%02d:%02d %s",
					hour, dt.timeTime().Minute(), dt.timeTime().Second(), ampmStr)
				i += 2
			case 'R':
				fmt.Fprintf(&result, "%02d:%02d",
					dt.timeTime().Hour(), dt.timeTime().Minute())
				i += 2
			case 's':
				t := time.Time(dt)
				result.WriteString(strconv.FormatInt(t.Unix(), 10))
				i += 2
			case 'S':
				second := dt.timeTime().Second()
				result.WriteString(fmt.Sprintf("%02d", second))
				i += 2
			case 't':
				result.WriteByte('\t')
				i += 2
			case 'T':
				fmt.Fprintf(&result, "%02d:%02d:%02d",
					dt.timeTime().Hour(), dt.timeTime().Minute(), dt.timeTime().Second())
				i += 2
			case 'u':
				day := int(dt.timeTime().Weekday())
				if day == 0 {
					day = 7
				}
				result.WriteString(strconv.Itoa(day))
				i += 2
			case 'U':
				result.WriteString(formatWeekNumberSunday(dt.timeTime().Year(), dt.timeTime().Month(), dt.timeTime().Day()))
				i += 2
			case 'V':
				_, isoWeek := dt.timeTime().ISOWeek()
				result.WriteString(fmt.Sprintf("%02d", isoWeek))
				i += 2
			case 'w':
				day := int(dt.timeTime().Weekday())
				result.WriteString(strconv.Itoa(day))
				i += 2
			case 'W':
				result.WriteString(formatWeekNumberMonday(dt.timeTime().Year(), dt.timeTime().Month(), dt.timeTime().Day()))
				i += 2
			case 'x':
				result.WriteString(dt.formatLocaleDateString())
				i += 2
			case 'X':
				result.WriteString(dt.formatLocaleTimeString())
				i += 2
			case 'y':
				year := dt.timeTime().Year()
				result.WriteString(fmt.Sprintf("%02d", year%100))
				i += 2
			case 'Y':
				result.WriteString(fmt.Sprintf("%04d", dt.timeTime().Year()))
				i += 2
			case 'z':
				_, offset := dt.timeTime().Zone()
				// Always output offset in ±HHMM format, even for UTC
				result.WriteString(formatOffset(offset))
				i += 2
			case 'Z':
				name, _ := dt.timeTime().Zone()
				result.WriteString(name)
				i += 2
			case '+':
				// date(1) format alternative - not supported in glibc2
				name, _ := dt.timeTime().Zone()
				fmt.Fprintf(&result, "%s %s %2d %02d:%02d:%02d %s %d",
					shortWeekday(dt.timeTime().Weekday()),
					shortMonth(dt.timeTime().Month()),
					dt.timeTime().Day(),
					dt.timeTime().Hour(),
					dt.timeTime().Minute(),
					dt.timeTime().Second(),
					name,
					dt.timeTime().Year())
				i += 2
			case '%':
				result.WriteByte('%')
				i += 2
			default:
				// Invalid directive or end of string, keep the '%' as is
				result.WriteByte('%')
				i++
			}
		} else {
			result.WriteByte(format[i])
			i++
		}
	}

	return result.String()
}

func (dt DateTime) timeTime() time.Time {
	return time.Time(dt)
}

func shortWeekday(wd time.Weekday) string {
	switch wd {
	case time.Monday:
		return "Mon"
	case time.Tuesday:
		return "Tue"
	case time.Wednesday:
		return "Wed"
	case time.Thursday:
		return "Thu"
	case time.Friday:
		return "Fri"
	case time.Saturday:
		return "Sat"
	case time.Sunday:
		return "Sun"
	default:
		return ""
	}
}

func longWeekday(wd time.Weekday) string {
	switch wd {
	case time.Monday:
		return "Monday"
	case time.Tuesday:
		return "Tuesday"
	case time.Wednesday:
		return "Wednesday"
	case time.Thursday:
		return "Thursday"
	case time.Friday:
		return "Friday"
	case time.Saturday:
		return "Saturday"
	case time.Sunday:
		return "Sunday"
	default:
		return ""
	}
}

func shortMonth(m time.Month) string {
	switch m {
	case time.January:
		return "Jan"
	case time.February:
		return "Feb"
	case time.March:
		return "Mar"
	case time.April:
		return "Apr"
	case time.May:
		return "May"
	case time.June:
		return "Jun"
	case time.July:
		return "Jul"
	case time.August:
		return "Aug"
	case time.September:
		return "Sep"
	case time.October:
		return "Oct"
	case time.November:
		return "Nov"
	case time.December:
		return "Dec"
	default:
		return ""
	}
}

func longMonth(m time.Month) string {
	switch m {
	case time.January:
		return "January"
	case time.February:
		return "February"
	case time.March:
		return "March"
	case time.April:
		return "April"
	case time.May:
		return "May"
	case time.June:
		return "June"
	case time.July:
		return "July"
	case time.August:
		return "August"
	case time.September:
		return "September"
	case time.October:
		return "October"
	case time.November:
		return "November"
	case time.December:
		return "December"
	default:
		return ""
	}
}

func ampm(hour int) string {
	if hour < 12 {
		return "AM"
	}
	return "PM"
}

func formatOffset(offset int) string {
	sign := "+"
	if offset < 0 {
		offset = -offset
		sign = "-"
	}
	hour := offset / 3600
	minute := (offset % 3600) / 60
	return fmt.Sprintf("%s%02d%02d", sign, hour, minute)
}

// Format week number starting with Sunday as day 01.
// Week 00 contains dates before the first Sunday of the year.
func formatWeekNumberSunday(year int, month time.Month, day int) string {
	t := time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
	jan1 := time.Date(year, time.January, 1, 0, 0, 0, 0, time.UTC)

	// Find the first Sunday of this year
	var firstSunday time.Time
	daysToFirstSunday := (int(time.Sunday) - int(jan1.Weekday()) + 7) % 7
	firstSunday = jan1.AddDate(0, 0, daysToFirstSunday)

	// If date is before first Sunday, it's week 00
	if t.Before(firstSunday) {
		return "00"
	}

	// Calculate weeks from first Sunday (inclusive)
	// Day of first Sunday is day 1 of week 1
	daysFromFirstSunday := int(t.Sub(firstSunday).Hours()/24) + 1

	// Week number: days_from_first_sunday starts at 1 for first Sunday
	// Week 1 = days 1-7, Week 2 = days 8-14, etc.
	weekNum := (daysFromFirstSunday + 6) / 7
	return fmt.Sprintf("%02d", weekNum)
}

// Format week number starting with Monday as day 01.
// Week 00 contains dates before the first Monday of the year.
func formatWeekNumberMonday(year int, month time.Month, day int) string {
	t := time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
	jan1 := time.Date(year, time.January, 1, 0, 0, 0, 0, time.UTC)

	// Find the first Monday of this year
	var firstMonday time.Time
	daysToFirstMonday := (int(time.Monday) - int(jan1.Weekday()) + 7) % 7
	firstMonday = jan1.AddDate(0, 0, daysToFirstMonday)

	// If date is before first Monday, it's week 00
	if t.Before(firstMonday) {
		return "00"
	}

	// Calculate weeks from first Monday (inclusive)
	// Day of first Monday is day 1 of week 1
	daysFromFirstMonday := int(t.Sub(firstMonday).Hours()/24) + 1

	// Week number: days_from_first_monday starts at 1 for first Monday
	// Week 1 = days 1-7, Week 2 = days 8-14, etc.
	weekNum := (daysFromFirstMonday + 6) / 7
	return fmt.Sprintf("%02d", weekNum)
}

// formatLocaleString returns the preferred date and time representation for the current locale
func (dt DateTime) formatLocaleString() string {
	// Use Go's default locale formatting
	t := dt.timeTime()
	return t.Format("Mon Jan _2 15:04:05 2006")
}

// formatLocaleDateString returns the preferred date representation without time
func (dt DateTime) formatLocaleDateString() string {
	t := dt.timeTime()
	return t.Format("01/02/06")
}

// formatLocaleTimeString returns the preferred time representation without date
func (dt DateTime) formatLocaleTimeString() string {
	t := dt.timeTime()
	return t.Format("15:04:05")
}
