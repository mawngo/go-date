package date

import (
	"database/sql/driver"
	"errors"
	"fmt"
	"time"
)

// localDate is a generic interface that defines common methods for date types.
type localDate[T any] interface {
	binding[T]

	AddDate(years int, months int, days int) T
	AddDays(days int) T
	AddMonths(months int) T
	DaysSince(other T) int
	Sub(other T) time.Duration
	Add(d time.Duration) T

	Day() int
	Month() time.Month
	Year() int
	Weekday() time.Weekday

	Date() (year int, month time.Month, day int)
	ISOWeek() (year, week int)
	YearDay() int

	AtClockNano(hour, minute, second, nsec int) DateTime
	AtClock(hour, minute, second int) DateTime
	AtStartOfDay() DateTime
	AtWeekday(weekday time.Weekday, offsetDays int) T

	In(loc *time.Location) time.Time
	UTC() time.Time
	Local() time.Time
}

var _ localDate[Date] = (*Date)(nil)
var _ localDate[DateTime] = (*DateTime)(nil)

// AtClockNano returns a new [DateTime] with the same date as the [Date] value at the given time,
// clamping the time components to the valid ranges defined by [ClampTime].
func (date Date) AtClockNano(hour, minute, sec, nsec int) DateTime {
	year, month, day := date.Date()
	return NewDateTime(year, month, day, hour, minute, sec, nsec)
}

// AtClock returns a new [DateTime] with the same date as the [Date] value at the given time,
// without a nanosecond argument, clamping the time components to the valid ranges defined by [ClampTime].
func (date Date) AtClock(hour, minute, sec int) DateTime {
	year, month, day := date.Date()
	return NewDateTime(year, month, day, hour, minute, sec, 0)
}

// AtStartOfDay returns a new [DateTime] at the start of the day.
func (date Date) AtStartOfDay() DateTime {
	year, month, day := date.Date()
	return NewDateTime(year, month, day, 0, 0, 0, 0)
}

// ----------------------------------------------------------------------------
// DateTime type.
// ----------------------------------------------------------------------------

// DateTime represents a local date time without zone.
type DateTime struct {
	t time.Time
}

// NewDateTime create [DateTime].
// Invalid values are clamped into valid range as defined by [ClampDate] and [ClampTime].
func NewDateTime(year int, month time.Month, day int, hour int, min int, sec int, nsec int) DateTime {
	year, month, day = ClampDate(year, month, day)
	hour, min, sec, nsec = ClampTime(hour, min, sec, nsec)
	return DateTime{
		t: time.Date(year, month, day, hour, min, sec, nsec, time.UTC),
	}
}

// NewDateTimeChecked create [DateTime] from year, month, day, hour, minute, second, and nanosecond,
// returning an error if any component is outside the valid ranges defined by [ClampDate] and [ClampTime].
func NewDateTimeChecked(year int, month time.Month, day int, hour int, min int, sec int, nsec int) (DateTime, error) {
	cyear, cmonth, cday := ClampDate(year, month, day)
	if cyear != year {
		return DateTime{}, fmt.Errorf("date.NewDateTimeChecked: invalid year %d (clamped into %d)", year, cyear)
	}
	if cmonth != month {
		return DateTime{}, fmt.Errorf("date.NewDateTimeChecked: invalid month %d (clamped into %d)", month, cmonth)
	}
	if cday != day {
		return DateTime{}, fmt.Errorf("date.NewDateTimeChecked: invalid day %d (clamped into %d)", day, cday)
	}

	chour, cmin, csec, cnsec := ClampTime(hour, min, sec, nsec)
	if chour != hour {
		return DateTime{}, fmt.Errorf("date.NewDateTimeChecked: invalid hour %d (clamped into %d)", hour, chour)
	}
	if cmin != min {
		return DateTime{}, fmt.Errorf("date.NewDateTimeChecked: invalid minute %d (clamped into %d)", min, cmin)
	}
	if csec != sec {
		return DateTime{}, fmt.Errorf("date.NewDateTimeChecked: invalid second %d (clamped into %d)", sec, csec)
	}
	if cnsec != nsec {
		return DateTime{}, fmt.Errorf("date.NewDateTimeChecked: invalid nanosecond %d (clamped into %d)", nsec, cnsec)
	}
	return NewDateTime(year, month, day, hour, min, sec, nsec), nil
}

// ClampTime clamps the time components into the inclusive range:
//
// - Hour: [0, 23].
// - Minute and second: [0, 59].
// - Nanosecond: [0, 999999999].
func ClampTime(hour, minute, sec, nsec int) (int, int, int, int) {
	hour = min(max(hour, 0), 23)
	minute = min(max(minute, 0), 59)
	sec = min(max(sec, 0), 59)
	nsec = min(max(nsec, 0), 999999999)
	return hour, minute, sec, nsec
}

// DateTimeOf create [DateTime] from [time.Time].
func DateTimeOf(t time.Time) DateTime {
	if t.IsZero() {
		return DateTime{}
	}
	return NewDateTime(t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute(), t.Second(), t.Nanosecond())
}

// ParseDateTime parses a string and returns the DateTime it represents.
// Support [DateTimeNano] format, [time.RFC3339Nano] as a fallback format.
func ParseDateTime(s string) (DateTime, error) {
	t, err := time.Parse(DateTimeNano, s)
	if err == nil {
		return DateTimeOf(t), nil
	}
	if len(s) > 10 && (s[10] == 'T' || s[10] == 't') {
		sep := string(s[10])
		if t, err := time.Parse("2006-01-02"+sep+"15:04:05.999999999", s); err == nil {
			return DateTimeOf(t), nil
		}
		if t, err := time.Parse("2006-01-02"+sep+"15:04:05.999999999Z07:00", s); err == nil {
			return DateTimeOf(t), nil
		}
	}
	return DateTime{}, err
}

// Add returns the [DateTime] after adding the duration d.
// See [time.Time.Add].
func (dt DateTime) Add(d time.Duration) DateTime {
	t := dt.t.Add(d)
	return DateTimeOf(t)
}

// Sub returns the duration between [DateTime] and the other [DateTime].
// See [time.Time.Sub].
func (dt DateTime) Sub(other DateTime) time.Duration {
	return dt.t.Sub(other.t)
}

// Round returns the result of rounding t to the nearest multiple of d (since the zero time).
// The rounding behavior for halfway values is to round up.
// If d <= 0, Round returns t stripped of any monotonic clock reading but otherwise unchanged.
// See [time.Time.Round].
func (dt DateTime) Round(dur time.Duration) DateTime {
	return DateTimeOf(dt.t.Round(dur))
}

// Truncate returns the result of rounding t down to a multiple of d (since the zero time).
// If d <= 0, Truncate returns t stripped of any monotonic clock reading but otherwise unchanged.
// See [time.Time.Truncate].
func (dt DateTime) Truncate(dur time.Duration) DateTime {
	return DateTimeOf(dt.t.Truncate(dur))
}

// Before reports whether the [DateTime] is before others [DateTime].
func (dt DateTime) Before(other DateTime) bool {
	return dt.t.Before(other.t)
}

// After reports whether the [DateTime] is after others [DateTime].
func (dt DateTime) After(other DateTime) bool {
	return dt.t.After(other.t)
}

// Equal compare 2 datetime.
func (dt DateTime) Equal(other DateTime) bool {
	return dt.t.Equal(other.t)
}

// Compare compares the datetime with u. If t is before u, it returns -1;
// if t is after u, it returns +1; if they're the same, it returns 0.
func (dt DateTime) Compare(other DateTime) int {
	return dt.t.Compare(other.t)
}

// Hour returns the hour component of the time, in the range [0, 23].
func (dt DateTime) Hour() int {
	return dt.t.Hour()
}

// Minute returns the minute component of the time, in the range [0, 59].
func (dt DateTime) Minute() int {
	return dt.t.Minute()
}

// Second returns the second component of the time, in the range [0, 59].
func (dt DateTime) Second() int {
	return dt.t.Second()
}

// Nanosecond returns the nanosecond component of the datetime.
func (dt DateTime) Nanosecond() int {
	return dt.t.Nanosecond()
}

// Clock returns the time components of clock as hour, minute, second.
func (dt DateTime) Clock() (hour, minute, second int) {
	return dt.t.Clock()
}

// ClockNano returns the time components of clock as hour, minute, second, and nanosecond.
func (dt DateTime) ClockNano() (hour, minute, second, nsec int) {
	hour, minute, second = dt.t.Clock()
	return hour, minute, second, dt.Nanosecond()
}

// AtDate returns a new [DateTime] with the same time as the [DateTime] value at the given date,
// clamping the date components to the valid ranges defined by [ClampDate].
func (dt DateTime) AtDate(year int, month time.Month, day int) DateTime {
	return NewDateTime(year, month, day, dt.Hour(), dt.Minute(), dt.Second(), dt.Nanosecond())
}

// AddDate add years, months, and days to date, using the normalization
// semantics of [time.Time.AddDate].
func (dt DateTime) AddDate(years int, months int, days int) DateTime {
	date := dt.t.AddDate(years, months, days)
	return NewDateTime(date.Year(), date.Month(), date.Day(), dt.Hour(), dt.Minute(), dt.Second(), dt.Nanosecond())
}

// AddDays add days to date, using the normalization
// semantics of [time.Time.AddDate].
func (dt DateTime) AddDays(days int) DateTime {
	return dt.AddDate(0, 0, days)
}

// DaysSince returns the signed number of days between the date and s, not including the end day.
// This is the inverse operation to AddDays.
func (dt DateTime) DaysSince(other DateTime) int {
	// Convert to start of day before calculating the difference - we only count the days difference.
	// After that, we convert to Unix time so we do not have to worry about leap seconds:
	// Unix time increases by exactly 86400 seconds per day.
	deltaUnix := dt.AtStartOfDay().t.Unix() - other.AtStartOfDay().t.Unix()
	return int(deltaUnix / 86400)
}

// AddMonths adds months to datetime, carrying month overflow into the year and
// clamping the day to the last day of the resulting month.
//
// Unlike AddDate(0, months, 0), which normalizes an out-of-range day into the
// following month, AddMonths returns the target month's last valid day.
func (dt DateTime) AddMonths(months int) DateTime {
	return DateOf(dt.t).AddMonths(months).AtClockNano(dt.ClockNano())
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
func (dt DateTime) AtWeekday(weekday time.Weekday, offsetDays int) DateTime {
	return DateOf(dt.t).AtWeekday(weekday, offsetDays).AtClockNano(dt.ClockNano())
}

// IsZero reports whether [DateTime] represents the zero instant.
//
// Note: this method delegate to [time.Time.IsZero], so a valid year-1 date (January 1, year 1, 00:00:00 UTC) is
// indistinguishable from the unset zero value.
// See [time.Time.IsZero].
func (dt DateTime) IsZero() bool {
	return dt.t.IsZero()
}

// Day returns the day of the month specified by date.
func (dt DateTime) Day() int {
	return dt.t.Day()
}

// Month returns the month of the year specified by date.
func (dt DateTime) Month() time.Month {
	return dt.t.Month()
}

// Year returns the year in which date occurs.
func (dt DateTime) Year() int {
	return dt.t.Year()
}

// Weekday returns the day of the week specified by [Date].
// See [time.Time.Weekday].
func (dt DateTime) Weekday() time.Weekday {
	return dt.t.Weekday()
}

func (dt DateTime) Date() (year int, month time.Month, day int) {
	return dt.t.Date()
}

// ISOWeek returns the ISO 8601 year and week number in which t occurs.
// Week ranges from 1 to 53. Jan 01 to Jan 03 of year n might belong to
// week 52 or 53 of year n-1, and Dec 29 to Dec 31 might belong to week 1
// of year n+1.
// See [time.Time.ISOWeek].
func (dt DateTime) ISOWeek() (year, week int) {
	return dt.t.ISOWeek()
}

// YearDay returns the day of the year specified by t, in the range [1,365] for non-leap years,
// and [1,366] in leap years.
// See [time.Time.YearDay].
func (dt DateTime) YearDay() int {
	return dt.t.YearDay()
}

// AtClockNano returns a new [DateTime] with the same date as the [DateTime] value at the given time,
// clamping the time components to the valid ranges defined by [ClampTime].
func (dt DateTime) AtClockNano(hour, minute, second, nsec int) DateTime {
	return NewDateTime(dt.Year(), dt.Month(), dt.Day(), hour, minute, second, nsec)
}

// AtClock returns a new [DateTime] with the same date as the [DateTime] value at the given time,
// without a nanosecond argument, clamping the time components to the valid ranges defined by [ClampTime].
func (dt DateTime) AtClock(hour, minute, second int) DateTime {
	return NewDateTime(dt.Year(), dt.Month(), dt.Day(), hour, minute, second, 0)
}

// AtStartOfDay returns a new [DateTime] at the start of day.
func (dt DateTime) AtStartOfDay() DateTime {
	return NewDateTime(dt.Year(), dt.Month(), dt.Day(), 0, 0, 0, 0)
}

// In returns [time.Time] in the given location.
func (dt DateTime) In(loc *time.Location) time.Time {
	return time.Date(dt.t.Year(), dt.t.Month(), dt.t.Day(), dt.t.Hour(), dt.t.Minute(), dt.t.Second(), dt.t.Nanosecond(), loc)
}

// UTC returns [time.Time] in UTC.
func (dt DateTime) UTC() time.Time {
	return dt.t
}

// Local returns [time.Time] in the local location.
func (dt DateTime) Local() time.Time {
	return time.Date(dt.t.Year(), dt.t.Month(), dt.t.Day(), dt.t.Hour(), dt.t.Minute(), dt.t.Second(), dt.t.Nanosecond(), time.Local)
}

// String returns the time formatted in [DateTimeNano].
func (dt DateTime) String() string {
	return dt.t.Format(DateTimeNano)
}

// Format returns a textual representation of the time value formatted according
// to the layout defined by the argument.
// The reference time zone is UTC.
//
// See [time.Time.Format].
func (dt DateTime) Format(layout string) string {
	return dt.t.Format(layout)
}

// AppendFormat is like [Date.Format] but appends the textual
// representation to b and returns the extended buffer.
// The reference time zone is UTC.
func (dt DateTime) AppendFormat(b []byte, layout string) []byte {
	return dt.t.AppendFormat(b, layout)
}

// ----------------------------------------------------------------------------
// Data bindings.
// ----------------------------------------------------------------------------

func (dt DateTime) MarshalJSON() ([]byte, error) {
	if dt.IsZero() {
		return []byte("null"), nil
	}
	b := make([]byte, 0, len(DateTimeNano)+len(`""`))
	b = append(b, '"')
	b = dt.t.AppendFormat(b, DateTimeNano)
	b = append(b, '"')
	return b, nil
}

func (dt *DateTime) UnmarshalJSON(b []byte) error {
	data := string(b)
	if data == "null" {
		return nil
	}
	// TODO(https://go.dev/issue/47353): Properly unescape a JSON string.
	if len(data) < 2 || data[0] != '"' || data[len(data)-1] != '"' {
		return errors.New("DateTime.UnmarshalJSON: input is not a JSON string")
	}
	data = data[len(`"`) : len(data)-len(`"`)]
	t, err := ParseDateTime(data)
	if err != nil {
		return err
	}
	*dt = t
	return nil
}

func (dt DateTime) MarshalText() (text []byte, err error) {
	if dt.IsZero() {
		return nil, nil
	}
	return []byte(dt.t.Format(DateTimeNano)), nil
}

func (dt *DateTime) UnmarshalText(text []byte) error {
	param := string(text)
	if param == "" {
		return nil
	}
	t, err := ParseDateTime(param)
	if err != nil {
		return err
	}
	*dt = t
	return nil
}

func (dt DateTime) MarshalBinary() ([]byte, error) {
	return dt.t.MarshalBinary()
}

func (dt *DateTime) UnmarshalBinary(b []byte) error {
	t := time.Time{}
	err := (&t).UnmarshalBinary(b)
	if err != nil {
		return err
	}
	*dt = DateTimeOf(t)
	return nil
}

func (dt *DateTime) GobDecode(b []byte) error {
	t := time.Time{}
	err := (&t).GobDecode(b)
	if err != nil {
		return err
	}
	*dt = DateTimeOf(t)
	return nil
}

func (dt DateTime) GobEncode() ([]byte, error) {
	return dt.t.GobEncode()
}

func (dt DateTime) Value() (driver.Value, error) {
	if dt.IsZero() {
		return nil, nil
	}
	return dt.t.Format(DateTimeNano), nil
}

func (dt *DateTime) Scan(value any) error {
	switch src := value.(type) {
	case nil:
		return nil
	case string:
		t, err := ParseDateTime(src)
		if err != nil {
			return err
		}
		*dt = t
	case []byte:
		t, err := ParseDateTime(string(src))
		if err != nil {
			return err
		}
		*dt = t
	case time.Time:
		*dt = DateTimeOf(src)
	default:
		return fmt.Errorf("DateTime.Scan: unsupported type: %T", src)
	}
	return nil
}

func (dt *DateTime) UnmarshalParam(param string) error {
	if param == "" {
		return nil
	}
	t, err := ParseDateTime(param)
	if err != nil {
		return err
	}
	*dt = t
	return nil
}
