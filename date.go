package date

import (
	"cmp"
	"database/sql"
	"database/sql/driver"
	"encoding"
	"encoding/gob"
	"encoding/json/v2"
	"errors"
	"fmt"
	"time"
)

// DateTimeNano [time.DateTime] format with nanosecond precision.
const DateTimeNano = time.DateTime + ".999999999"

// binding is a generic interface that defines common methods for binding date types.
type binding[T any] interface {
	json.Marshaler
	json.Unmarshaler
	encoding.TextMarshaler
	encoding.TextUnmarshaler
	encoding.BinaryMarshaler
	encoding.BinaryUnmarshaler
	gob.GobDecoder
	gob.GobEncoder
	driver.Valuer
	sql.Scanner
	UnmarshalParam(string) error

	String() string
	Format(layout string) string
	AppendFormat(b []byte, layout string) []byte

	IsZero() bool
	Before(other T) bool
	After(other T) bool
	Equal(other T) bool
	Compare(other T) int
}

var _ binding[Date] = (*Date)(nil)

// Date represents only date part of the time.
type Date struct {
	year  int
	month uint8
	day   uint8
}

// newDate creates a Date from valid calendar components.
// The zero value represents 0001-01-01, matching [time.Time]'s zero value,
// so that date is stored using the zero representation as well.
func newDate(year int, month time.Month, day int) Date {
	if year == 1 && month == time.January && day == 1 {
		return Date{}
	}
	return Date{
		year:  year,
		month: uint8(month),
		day:   uint8(day),
	}
}

// NewDate creates a [Date] from the year, month, and day,
// clamping invalid values to the valid ranges defined by [ClampDate].
func NewDate(year int, month time.Month, day int) Date {
	year, month, day = ClampDate(year, month, day)
	return newDate(year, month, day)
}

// NewDateChecked creates a [Date] from the year, month, and day,
// returning an error if any component is outside the valid ranges defined by [ClampDate].
func NewDateChecked(year int, month time.Month, day int) (Date, error) {
	cyear, cmonth, cday := ClampDate(year, month, day)
	if cyear != year {
		return Date{}, fmt.Errorf("date.NewDateChecked: invalid year %d (clamped into %d)", year, cyear)
	}
	if cmonth != month {
		return Date{}, fmt.Errorf("date.NewDateChecked: invalid month %d (clamped into %d)", month, cmonth)
	}
	if cday != day {
		return Date{}, fmt.Errorf("date.NewDateChecked: invalid day %d (clamped into %d)", day, cday)
	}
	return newDate(year, month, day), nil
}

// ClampDate clamps the date components to the following inclusive ranges:
//
// - Year: unchanged.
// - Month: [1, 12].
// - Day: [1, the number of days in the clamped month].
func ClampDate(year int, month time.Month, day int) (int, time.Month, int) {
	month = min(max(month, time.January), time.December)
	if day > 28 {
		isLeapYear := year%4 == 0 && (year%100 != 0 || year%400 == 0)
		switch month {
		case time.April, time.June, time.September, time.November:
			day = min(day, 30)
		case time.February:
			if isLeapYear {
				day = min(day, 29)
				break
			}
			day = min(day, 28)
		default:
			day = min(day, 31)
		}
	} else {
		day = max(day, 1)
	}
	return year, month, day
}

// daysFromCivil returns the number of days since 1970-01-01 in the proleptic Gregorian calendar.
// It uses astronomical numbering, so year 0 is 1 BC, as in Go's time package.
func daysFromCivil(year int, month time.Month, day int) int64 {
	mp := (int64(month) + 9) % 12 // 0 = March
	y := int64(year) - mp/10      // Jan and Feb belong to the previous year
	era := floorDiv(y, 400)
	yoe := y - era*400
	doy := (153*mp+2)/5 + int64(day) - 1
	doe := yoe*365 + yoe/4 - yoe/100 + doy
	return era*146097 + doe - 719468
}

// civilFromDays converts a day count since 1970-01-01 to calendar components.
func civilFromDays(z int64) (year int, month time.Month, day int) {
	z += 719468 // shift epoch to 0000-03-01
	era := floorDiv(z, 146097)
	doe := z - era*146097
	yoe := (doe - doe/1460 + doe/36524 - doe/146096) / 365
	doy := doe - (365*yoe + yoe/4 - yoe/100)
	mp := (5*doy + 2) / 153    // 0 = March
	y := yoe + era*400 + mp/10 // Jan and Feb belong to the next year
	return int(y), time.Month((mp+2)%12 + 1), int(doy - (153*mp+2)/5 + 1)
}

// floorDiv returns a/b rounded toward negative infinity.
// b must be positive.
func floorDiv(a, b int64) int64 {
	q := a / b
	if a%b < 0 {
		q--
	}
	return q
}

func (date Date) dayNumber() int64 {
	year, month, day := date.Date()
	return daysFromCivil(year, month, day)
}

// DateOf create [Date] from [time.Time].
func DateOf(t time.Time) Date {
	if t.IsZero() {
		return Date{}
	}
	return NewDate(t.Date())
}

// ParseDate parses a string in full-date format and returns the date value it represents.
// Support [time.DateOnly] and [DateTimeNano] formats, [time.RFC3339Nano] as a fallback format.
func ParseDate(s string) (Date, error) {
	t, err := time.Parse(time.DateOnly, s)
	if err == nil {
		return DateOf(t), nil
	}

	// Not very effective, but people should use the [time.DateOnly] instead.
	// The following block is from the [ParseDateTime] method.
	// We copied it to here so this file can be standalone, copy to anywhere without modification.
	if t, err := time.Parse(DateTimeNano, s); err == nil {
		return DateOf(t), nil
	}
	if len(s) > 10 && (s[10] == 'T' || s[10] == 't') {
		sep := string(s[10])
		if t, err := time.Parse("2006-01-02"+sep+"15:04:05.999999999", s); err == nil {
			return DateOf(t), nil
		}
		if t, err := time.Parse("2006-01-02"+sep+"15:04:05.999999999Z07:00", s); err == nil {
			return DateOf(t), nil
		}
	}
	return Date{}, err
}

// AddDate add years, months, and days to date, using the normalization
// semantics of [time.Time.AddDate].
func (date Date) AddDate(years int, months int, days int) Date {
	year, month, day := date.Date()
	totalMonths := int64(year)*12 + int64(month-1) + int64(years)*12 + int64(months)
	newYear := floorDiv(totalMonths, 12)
	newMonth := time.Month(totalMonths-newYear*12) + 1

	z := daysFromCivil(int(newYear), newMonth, 1) + int64(day) + int64(days) - 1
	return newDate(civilFromDays(z))
}

// AddDays add days to date, using the normalization
// semantics of [time.Time.AddDate].
func (date Date) AddDays(days int) Date {
	z := daysFromCivil(date.Date()) + int64(days)
	return newDate(civilFromDays(z))
}

// DaysSince returns the signed number of days between the date and s, not including the end day.
// This is the inverse operation to AddDays.
func (date Date) DaysSince(other Date) (days int) {
	return int(daysFromCivil(date.Date()) - daysFromCivil(other.Date()))
}

// AddMonths adds months to date, carrying month overflow into the year and
// clamping the day to the last day of the resulting month.
//
// Unlike AddDate(0, months, 0), which normalizes an out-of-range day into the
// following month, AddMonths returns the target month's last valid day. For
// example, January 31 plus one month is February 28, or February 29 in a leap year.
func (date Date) AddMonths(months int) Date {
	year, month, day := date.Date()
	totalMonths := int64(year)*12 + int64(month-1) + int64(months)
	newYear := floorDiv(totalMonths, 12)
	newMonth := time.Month(totalMonths-newYear*12) + 1
	return NewDate(int(newYear), newMonth, day)
}

// AtWeekday returns the date that falls on the given weekday, found by
// first shifting date by offsetDays and then moving to the nearest matching
// weekday in the direction of the shift.
//
// If offsetDays is negative, the result is the closest occurrence of weekday
// on or before the shifted date. If offsetDays is zero or positive, the
// result is the closest occurrence of weekday on or after the shifted date.
//
// If the shifted date already falls on weekday, it is returned unchanged.
//
// For example, given a Wednesday:
//
//	d.AtWeekday(time.Friday, 1)    // the coming Friday (same day not included)
//	d.AtWeekday(time.Monday, -1)   // the previous Monday (same day not included)
//	d.AtWeekday(time.Wednesday, 0) // the same day
//	d.AtWeekday(time.Wednesday, 1) // the next Wednesday (same day not included)
//	d.AtWeekday(time.Wednesday, 7) // still the next Wednesday
//	d.AtWeekday(time.Wednesday, 8) // Wednesday two weeks later
func (date Date) AtWeekday(weekday time.Weekday, offsetDays int) Date {
	d := date.AddDate(0, 0, offsetDays)
	days := 0
	if offsetDays < 0 {
		days = -((int(d.Weekday()) - int(weekday) + 7) % 7)
	} else {
		days = (int(weekday-d.Weekday()) + 7) % 7
	}
	return d.AddDate(0, 0, days)
}

// Sub returns the duration between [Date] and the other [Date].
// See [time.Time.Sub].
func (date Date) Sub(other Date) time.Duration {
	const (
		nanosPerDay = int64(24 * time.Hour)
		maxDuration = time.Duration(1<<63 - 1)
		minDuration = time.Duration(-1 << 63)
	)
	days := daysFromCivil(date.Date()) - daysFromCivil(other.Date())
	if days > int64(maxDuration)/nanosPerDay {
		return maxDuration
	}
	if days < int64(minDuration)/nanosPerDay {
		return minDuration
	}
	return time.Duration(days * nanosPerDay)
}

// Add returns the [Date] after adding the duration d.
// The calculation is floored to day.
// See [time.Time.Add].
func (date Date) Add(dur time.Duration) Date {
	days := floorDiv(int64(dur), int64(24*time.Hour))
	return date.AddDays(int(days))
}

func (date Date) compare(other Date) int {
	year1, month1, day1 := date.Date()
	year2, month2, day2 := other.Date()
	if year1 != year2 {
		return cmp.Compare(year1, year2)
	}
	if month1 != month2 {
		return cmp.Compare(month1, month2)
	}
	return cmp.Compare(day1, day2)
}

// Before reports whether the [Date] is before others [Date].
func (date Date) Before(other Date) bool {
	return date.compare(other) < 0
}

// After reports whether the [Date] is after others [Date].
func (date Date) After(other Date) bool {
	return date.compare(other) > 0
}

// Equal compare 2 date.
func (date Date) Equal(other Date) bool {
	return date == other
}

// Compare compares the date with u. If t is before u, it returns -1;
// if t is after u, it returns +1; if they're the same, it returns 0.
func (date Date) Compare(u Date) int {
	return date.compare(u)
}

// UTC returns [time.Time] at the start of the day in UTC.
func (date Date) UTC() time.Time {
	year, month, day := date.Date()
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}

// In returns [time.Time] at the start of the day in the specified [time.Location].
func (date Date) In(loc *time.Location) time.Time {
	year, month, day := date.Date()
	return time.Date(year, month, day, 0, 0, 0, 0, loc)
}

// Local returns [time.Time] at the start of the day in the local location.
func (date Date) Local() time.Time {
	year, month, day := date.Date()
	return time.Date(year, month, day, 0, 0, 0, 0, time.Local)
}

// IsZero reports whether [Date] represents the zero instant.
//
// Note: a valid year-1 date (January 1, year 1, 00:00:00 UTC) is
// indistinguishable from the unset zero value, matching [time.Time.IsZero].
func (date Date) IsZero() bool {
	return date == Date{}
}

// Day returns the day of the month specified by date.
func (date Date) Day() int {
	if date.month == 0 {
		return 1
	}
	return int(date.day)
}

// Month returns the month of the year specified by date.
func (date Date) Month() time.Month {
	if date.month == 0 {
		return time.January
	}
	return time.Month(date.month)
}

// Year returns the year in which date occurs.
func (date Date) Year() int {
	if date.month == 0 {
		return 1
	}
	return date.year
}

// Date returns the year, month, and day in which date occurs.
func (date Date) Date() (year int, month time.Month, day int) {
	if date.month == 0 {
		return 1, time.January, 1
	}
	return date.year, time.Month(date.month), int(date.day)
}

// Weekday returns the day of the week specified by [Date].
// See [time.Time.Weekday].
func (date Date) Weekday() time.Weekday {
	weekday := (daysFromCivil(date.Date()) + 4) % 7
	if weekday < 0 {
		weekday += 7
	}
	return time.Weekday(weekday)
}

// ISOWeek returns the ISO 8601 year and week number in which t occurs.
// Week ranges from 1 to 53. Jan 01 to Jan 03 of year n might belong to
// week 52 or 53 of year n-1, and Dec 29 to Dec 31 might belong to week 1
// of year n+1.
// See [time.Time.ISOWeek].
func (date Date) ISOWeek() (year, week int) {
	offset := 4 - int(date.Weekday())
	if offset > 3 {
		offset -= 7
	}
	thursday := date.AddDays(offset)
	return thursday.Year(), (thursday.YearDay()-1)/7 + 1
}

// YearDay returns the day of the year specified by t, in the range [1,365] for non-leap years,
// and [1,366] in leap years.
// See [time.Time.YearDay].
func (date Date) YearDay() int {
	year, month, day := date.Date()
	return int(daysFromCivil(year, month, day)-daysFromCivil(year, time.January, 1)) + 1
}

// String returns the time formatted in [time.DateOnly].
func (date Date) String() string {
	return date.UTC().Format(time.DateOnly)
}

// Format returns a textual representation of the time value formatted according
// to the layout defined by the argument.
// The reference time is 00:00:00 UTC.
//
// See [time.Time.Format].
func (date Date) Format(layout string) string {
	return date.UTC().Format(layout)
}

// AppendFormat is like [Date.Format] but appends the textual
// representation to b and returns the extended buffer.
// The reference time is 00:00:00 UTC.
func (date Date) AppendFormat(b []byte, layout string) []byte {
	return date.UTC().AppendFormat(b, layout)
}

// ----------------------------------------------------------------------------
// Data bindings.
// ----------------------------------------------------------------------------

func (date *Date) Scan(value any) error {
	switch src := value.(type) {
	case nil:
		return nil
	case string:
		t, err := ParseDate(src)
		if err != nil {
			return err
		}
		*date = t
	case []byte:
		t, err := ParseDate(string(src))
		if err != nil {
			return err
		}
		*date = t
	case time.Time:
		*date = DateOf(src)
	default:
		return fmt.Errorf("Date.Scan: unsupported type: %T", src)
	}
	return nil
}

func (date Date) Value() (driver.Value, error) {
	if date.IsZero() {
		return nil, nil
	}
	return date.UTC().Format(time.DateOnly), nil
}

func (date Date) GobEncode() ([]byte, error) {
	return date.UTC().GobEncode()
}

func (date *Date) GobDecode(b []byte) error {
	t := time.Time{}
	err := (&t).GobDecode(b)
	if err != nil {
		return err
	}
	*date = DateOf(t)
	return nil
}

func (date Date) MarshalBinary() ([]byte, error) {
	return date.UTC().MarshalBinary()
}

func (date *Date) UnmarshalBinary(b []byte) error {
	t := time.Time{}
	err := (&t).UnmarshalBinary(b)
	if err != nil {
		return err
	}
	*date = DateOf(t)
	return nil
}

func (date Date) MarshalJSON() ([]byte, error) {
	if date.IsZero() {
		return []byte("null"), nil
	}
	b := make([]byte, 0, len(time.DateOnly)+len(`""`))
	b = append(b, '"')
	b = date.UTC().AppendFormat(b, time.DateOnly)
	b = append(b, '"')
	return b, nil
}

func (date *Date) UnmarshalJSON(b []byte) error {
	data := string(b)
	if data == "null" {
		return nil
	}
	// TODO(https://go.dev/issue/47353): Properly unescape a JSON string.
	if len(data) < 2 || data[0] != '"' || data[len(data)-1] != '"' {
		return errors.New("Date.UnmarshalJSON: input is not a JSON string")
	}
	data = data[len(`"`) : len(data)-len(`"`)]
	t, err := ParseDate(data)
	if err != nil {
		return err
	}
	*date = t
	return nil
}

// UnmarshalParam add support for gin param binding.
func (date *Date) UnmarshalParam(param string) error {
	if param == "" {
		return nil
	}
	t, err := ParseDate(param)
	if err != nil {
		return err
	}
	*date = t
	return nil
}

func (date *Date) UnmarshalText(text []byte) error {
	param := string(text)
	if param == "" {
		return nil
	}
	t, err := ParseDate(param)
	if err != nil {
		return err
	}
	*date = t
	return nil
}

func (date Date) MarshalText() ([]byte, error) {
	if date.IsZero() {
		return nil, nil
	}
	return []byte(date.UTC().Format(time.DateOnly)), nil
}
