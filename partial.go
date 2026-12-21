package date

import (
	"cmp"
	"database/sql/driver"
	"errors"
	"fmt"
	"strconv"
	"time"
)

const (
	// YearMonthOnly is the layout used to format and parse [YearMonth] in year-month format.
	YearMonthOnly = "2006-01"
	// MonthDayOnly is the layout used to format and parse [MonthDay] in month-day format.
	MonthDayOnly = "01-02"
)

var _ binding[YearMonth] = (*YearMonth)(nil)
var _ binding[MonthDay] = (*MonthDay)(nil)

// YearMonth represents only the year and month part of the time.
type YearMonth struct {
	year  int
	month time.Month // 0 is the zero-value sentinel and represents January.
}

// newYearMonth creates a YearMonth from valid calendar components.
// The zero value represents 0001-01, matching [time.Time]'s zero value,
// so that value is stored using the zero representation as well.
func newYearMonth(year int, month time.Month) YearMonth {
	if year == 1 && month == time.January {
		return YearMonth{}
	}
	return YearMonth{
		year:  year,
		month: month,
	}
}

// NewYearMonth creates a [YearMonth] from the year and month,
// clamping invalid values to the valid ranges defined by [ClampDate].
func NewYearMonth(year int, month time.Month) YearMonth {
	year, month, _ = ClampDate(year, month, 1)
	return newYearMonth(year, month)
}

// NewYearMonthChecked creates a [YearMonth] from the year and month,
// returning an error if any component is outside the valid ranges defined by [ClampDate].
func NewYearMonthChecked(year int, month time.Month) (YearMonth, error) {
	cyear, cmonth, _ := ClampDate(year, month, 1)
	if cyear != year {
		return YearMonth{}, fmt.Errorf("date.NewYearMonthChecked: invalid year %d (clamped into %d)", year, cyear)
	}
	if cmonth != month {
		return YearMonth{}, fmt.Errorf("date.NewYearMonthChecked: invalid month %d (clamped into %d)", month, cmonth)
	}
	return newYearMonth(year, month), nil
}

// YearMonthOf create [YearMonth] from [time.Time].
func YearMonthOf(t time.Time) YearMonth {
	if t.IsZero() {
		return YearMonth{}
	}
	return NewYearMonth(t.Year(), t.Month())
}

// ParseYearMonth parses a string in [YearMonthOnly] format and returns the [YearMonth] it represents.
// Support [time.DateOnly] as a fallback format.
func ParseYearMonth(s string) (YearMonth, error) {
	t, err := time.Parse(YearMonthOnly, s)
	if err == nil {
		return YearMonthOf(t), nil
	}
	if t, err := time.Parse(time.DateOnly, s); err == nil {
		return YearMonthOf(t), nil
	}
	return YearMonth{}, err
}

// AddYearMonth add years and months to the [YearMonth].
// See [time.Time.AddDate].
func (ym YearMonth) AddYearMonth(years int, months int) YearMonth {
	year, month := ym.YearMonth()
	date := NewDate(year, month, 1).AddDate(years, months, 0)
	return NewYearMonth(date.Year(), date.Month())
}

// AddMonths add months to the YearMonth.
func (ym YearMonth) AddMonths(months int) YearMonth {
	return ym.AddYearMonth(0, months)
}

// MonthsSince returns the signed number of months between the [YearMonth] and other,
// This is the inverse operation to AddMonths.
func (ym YearMonth) MonthsSince(other YearMonth) (months int) {
	year, month := ym.YearMonth()
	otherYear, otherMonth := other.YearMonth()
	yearDiff := year - otherYear
	monthDiff := int(month) - int(otherMonth)
	return yearDiff*12 + monthDiff
}

// Sub returns the duration between [YearMonth] and the other [YearMonth].
// See [time.Time.Sub].
func (ym YearMonth) Sub(other YearMonth) time.Duration {
	return ym.AtStartOfMonth().Sub(other.AtStartOfMonth())
}

// Year returns the year in which [YearMonth] occurs.
func (ym YearMonth) Year() int {
	if ym.month == 0 {
		return 1
	}
	return ym.year
}

// Month returns the month of the year specified by [YearMonth].
func (ym YearMonth) Month() time.Month {
	if ym.month == 0 {
		return time.January
	}
	return ym.month
}

// YearMonth returns the year and month in which [YearMonth] occurs.
func (ym YearMonth) YearMonth() (year int, month time.Month) {
	if ym.month == 0 {
		return 1, time.January
	}
	return ym.year, ym.month
}

// AtDay returns a new [Date] with the same year and month  as the [YearMonth] value on the given day,
// clamping the date components to the valid ranges defined by [ClampDate].
func (ym YearMonth) AtDay(day int) Date {
	year, month := ym.YearMonth()
	return NewDate(year, month, day)
}

// IsValidDay returns true if the given day is valid for [YearMonth].
func (ym YearMonth) IsValidDay(day int) bool {
	year, month := ym.YearMonth()
	y, m, d := ClampDate(year, month, day)
	return y == year && m == month && d == day
}

// AtStartOfMonth returns a [Date] with the same year and month as [YearMonth] on the first day of the month.
func (ym YearMonth) AtStartOfMonth() Date {
	year, month := ym.YearMonth()
	return NewDate(year, month, 1)
}

// AtEndOfMonth returns a [Date] with the same year and month as [YearMonth] on the last day of the month.
func (ym YearMonth) AtEndOfMonth() Date {
	year, month := ym.YearMonth()
	return NewDate(year, month, 31)
}

// String returns the year-month formatted in [YearMonthOnly].
func (ym YearMonth) String() string {
	return ym.AtStartOfMonth().Format(YearMonthOnly)
}

// Format returns a textual representation of the year-month value formatted according
// to the layout defined by the argument.
// The reference time is 00:00:00 UTC at the beginning of the month.
//
// See [time.Time.Format].
func (ym YearMonth) Format(layout string) string {
	return ym.AtStartOfMonth().Format(layout)
}

// AppendFormat is like [YearMonth.Format] but appends the textual
// representation to b and returns the extended buffer.
// The reference time is 00:00:00 UTC at the beginning of the month.
func (ym YearMonth) AppendFormat(b []byte, layout string) []byte {
	return ym.AtStartOfMonth().AppendFormat(b, layout)
}

// IsZero reports whether yearMonth represents the zero instant, January 1, year 1, 00:00:00 UTC.
// This matches [time.Time.IsZero]: a valid year-1 month is indistinguishable from the unset zero value.
func (ym YearMonth) IsZero() bool {
	return ym.month == 0
}

// Before reports whether the [YearMonth] is before other [YearMonth].
func (ym YearMonth) Before(other YearMonth) bool {
	return ym.compare(other) < 0
}

// After reports whether the [YearMonth] is after other [YearMonth].
func (ym YearMonth) After(other YearMonth) bool {
	return ym.compare(other) > 0
}

// Equal compare 2 year-month.
func (ym YearMonth) Equal(other YearMonth) bool {
	return ym == other
}

// Compare compares the year-month with others. If ym is before other, it returns -1;
// if ym is after other, it returns +1; if they're the same, it returns 0.
func (ym YearMonth) Compare(other YearMonth) int {
	return ym.compare(other)
}

func (ym YearMonth) compare(other YearMonth) int {
	year, month := ym.YearMonth()
	otherYear, otherMonth := other.YearMonth()
	if year != otherYear {
		return cmp.Compare(year, otherYear)
	}
	return cmp.Compare(month, otherMonth)
}

// ----------------------------------------------------------------------------
// Data bindings.
// ----------------------------------------------------------------------------

func (ym YearMonth) MarshalJSON() ([]byte, error) {
	if ym.IsZero() {
		return []byte("null"), nil
	}
	b := make([]byte, 0, len(YearMonthOnly)+len(`""`))
	b = append(b, '"')
	b = ym.AtStartOfMonth().AppendFormat(b, YearMonthOnly)
	b = append(b, '"')
	return b, nil
}

func (ym *YearMonth) UnmarshalJSON(b []byte) error {
	data := string(b)
	if data == "null" {
		return nil
	}
	// TODO(https://go.dev/issue/47353): Properly unescape a JSON string.
	if len(data) < 2 || data[0] != '"' || data[len(data)-1] != '"' {
		return errors.New("YearMonth.UnmarshalJSON: input is not a JSON string")
	}
	data = data[len(`"`) : len(data)-len(`"`)]
	t, err := ParseYearMonth(data)
	if err != nil {
		return err
	}
	*ym = t
	return nil
}

func (ym YearMonth) MarshalText() ([]byte, error) {
	if ym.IsZero() {
		return nil, nil
	}
	return []byte(ym.AtStartOfMonth().Format(YearMonthOnly)), nil
}

func (ym *YearMonth) UnmarshalText(text []byte) error {
	param := string(text)
	if param == "" {
		return nil
	}
	t, err := ParseYearMonth(param)
	if err != nil {
		return err
	}
	*ym = t
	return nil
}

func (ym YearMonth) MarshalBinary() ([]byte, error) {
	return ym.AtStartOfMonth().MarshalBinary()
}

func (ym *YearMonth) UnmarshalBinary(b []byte) error {
	var d Date
	err := d.UnmarshalBinary(b)
	if err != nil {
		return err
	}
	t := d.UTC()
	*ym = YearMonthOf(t)
	return nil
}

func (ym YearMonth) GobEncode() ([]byte, error) {
	return ym.AtStartOfMonth().GobEncode()
}

func (ym *YearMonth) GobDecode(b []byte) error {
	var d Date
	err := d.GobDecode(b)
	if err != nil {
		return err
	}
	t := d.UTC()
	*ym = YearMonthOf(t)
	return nil
}

func (ym YearMonth) Value() (driver.Value, error) {
	if ym.IsZero() {
		return nil, nil
	}
	return ym.AtStartOfMonth().Format(YearMonthOnly), nil
}

func (ym *YearMonth) Scan(value any) error {
	switch src := value.(type) {
	case nil:
		return nil
	case string:
		t, err := ParseYearMonth(src)
		if err != nil {
			return err
		}
		*ym = t
	case []byte:
		t, err := ParseYearMonth(string(src))
		if err != nil {
			return err
		}
		*ym = t
	case time.Time:
		*ym = YearMonthOf(src)
	default:
		return fmt.Errorf("YearMonth.Scan: unsupported type: %T", src)
	}
	return nil
}

// UnmarshalParam add support for gin param binding.
func (ym *YearMonth) UnmarshalParam(param string) error {
	if param == "" {
		return nil
	}
	t, err := ParseYearMonth(param)
	if err != nil {
		return err
	}
	*ym = t
	return nil
}

// ----------------------------------------------------------------------------
// Month Day.
// ----------------------------------------------------------------------------

// MonthDay represents only the month and day part of the time.
type MonthDay struct {
	month time.Month // 0 is the zero-value sentinel and represents January.
	day   int
}

// NewMonthDay creates a [MonthDay] from the month and day,
// clamping invalid values to the valid ranges defined by [ClampDate].
func NewMonthDay(month time.Month, day int) MonthDay {
	_, month, day = ClampDate(2000, month, day)
	return MonthDay{
		month: month,
		day:   day,
	}
}

// NewMonthDayChecked creates a [MonthDay] from the month and day,
// returning an error if any component is outside the valid ranges defined by [ClampDate].
func NewMonthDayChecked(month time.Month, day int) (MonthDay, error) {
	_, cmonth, cday := ClampDate(2000, month, day)
	if cmonth != month {
		return MonthDay{}, fmt.Errorf("date.NewMonthDayChecked: invalid month %d (clamped into %d)", month, cmonth)
	}
	if cday != day {
		return MonthDay{}, fmt.Errorf("date.NewMonthDayChecked: invalid day %d (clamped into %d)", day, cday)
	}
	return MonthDay{
		month: month,
		day:   day,
	}, nil
}

// MonthDayOf create [MonthDay] from [time.Time].
func MonthDayOf(t time.Time) MonthDay {
	if t.IsZero() {
		return MonthDay{}
	}
	return NewMonthDay(t.Month(), t.Day())
}

// ParseMonthDay parses a string in [MonthDayOnly] format and returns the [MonthDay] it represents.
// Support [time.DateOnly] as a fallback format.
func ParseMonthDay(s string) (MonthDay, error) {
	t, err := time.Parse(MonthDayOnly, s)
	if err == nil {
		return MonthDayOf(t), nil
	}
	if t, err := time.Parse(time.DateOnly, s); err == nil {
		return MonthDayOf(t), nil
	}
	return MonthDay{}, err
}

func (md MonthDay) referenceDate() Date {
	month, day := md.MonthDay()
	return NewDate(2000, month, day)
}

// Month returns the month of the year specified by [MonthDay].
func (md MonthDay) Month() time.Month {
	if md.month == 0 {
		return time.January
	}
	return md.month
}

// Day returns the day of the month specified by [MonthDay].
func (md MonthDay) Day() int {
	if md.month == 0 {
		return 1
	}
	return md.day
}

// MonthDay returns the month and day in which [MonthDay] occurs.
func (md MonthDay) MonthDay() (month time.Month, day int) {
	if md.month == 0 {
		return time.January, 1
	}
	return md.month, md.day
}

// AtYear returns a [Date] with the given year and the month and day from [MonthDay],
// clamping the date components to the valid ranges defined by [ClampDate].
//
// If the resulting date is invalid (for example, February 29 in a non-leap year), the date will be clamped.
func (md MonthDay) AtYear(year int) Date {
	month, day := md.MonthDay()
	return NewDate(year, month, day)
}

// IsValidYear returns true if the given year is valid for [MonthDay].
func (md MonthDay) IsValidYear(year int) bool {
	month, day := md.MonthDay()
	y, m, d := ClampDate(year, month, day)
	return y == year && m == month && d == day
}

// String returns the month-day formatted in [MonthDayOnly].
func (md MonthDay) String() string {
	return string(md.appendMonthDay(make([]byte, 0, 5)))
}

func (md MonthDay) appendMonthDay(b []byte) []byte {
	month, day := md.MonthDay()
	if month < 10 {
		b = append(b, '0')
	}
	b = strconv.AppendInt(b, int64(month), 10)
	b = append(b, '-')
	if day < 10 {
		b = append(b, '0')
	}
	return strconv.AppendInt(b, int64(day), 10)
}

// Format returns a textual representation of the month-day value formatted according
// to the layout defined by the argument.
// The reference time is 00:00:00 UTC in the year 2000.
//
// See [time.Time.Format].
func (md MonthDay) Format(layout string) string {
	return md.referenceDate().Format(layout)
}

// AppendFormat is like [MonthDay.Format] but appends the textual
// representation to b and returns the extended buffer.
// The reference time is 00:00:00 UTC in the year 2000.
func (md MonthDay) AppendFormat(b []byte, layout string) []byte {
	return md.referenceDate().AppendFormat(b, layout)
}

// IsZero reports whether monthDay represents the zero instant.
func (md MonthDay) IsZero() bool {
	return md.month == 0
}

// Before reports whether the [MonthDay] is before other [MonthDay].
func (md MonthDay) Before(other MonthDay) bool {
	return md.compare(other) < 0
}

// After reports whether the [MonthDay] is after other [MonthDay].
func (md MonthDay) After(other MonthDay) bool {
	return md.compare(other) > 0
}

// Equal compare 2 month-day.
func (md MonthDay) Equal(other MonthDay) bool {
	return md == other
}

// Compare compares the month-day with other. If md is before other, it returns -1;
// if md is after other, it returns +1; if they're the same, it returns 0.
func (md MonthDay) Compare(other MonthDay) int {
	return md.compare(other)
}

func (md MonthDay) compare(other MonthDay) int {
	if md.month == 0 {
		if other.month == 0 {
			return 0
		}
		return -1
	}
	if other.month == 0 {
		return 1
	}
	if md.month != other.month {
		return cmp.Compare(md.month, other.month)
	}
	return cmp.Compare(md.day, other.day)
}

// ----------------------------------------------------------------------------
// Data bindings.
// ----------------------------------------------------------------------------

func (md MonthDay) MarshalJSON() ([]byte, error) {
	if md.IsZero() {
		return []byte("null"), nil
	}
	b := make([]byte, 0, len(MonthDayOnly)+len(`""`))
	b = append(b, '"')
	b = md.appendMonthDay(b)
	b = append(b, '"')
	return b, nil
}

func (md *MonthDay) UnmarshalJSON(b []byte) error {
	data := string(b)
	if data == "null" {
		return nil
	}
	// TODO(https://go.dev/issue/47353): Properly unescape a JSON string.
	if len(data) < 2 || data[0] != '"' || data[len(data)-1] != '"' {
		return errors.New("MonthDay.UnmarshalJSON: input is not a JSON string")
	}
	data = data[len(`"`) : len(data)-len(`"`)]
	t, err := ParseMonthDay(data)
	if err != nil {
		return err
	}
	*md = t
	return nil
}

func (md MonthDay) MarshalText() ([]byte, error) {
	if md.IsZero() {
		return nil, nil
	}
	return []byte(md.String()), nil
}

func (md *MonthDay) UnmarshalText(text []byte) error {
	param := string(text)
	if param == "" {
		return nil
	}
	t, err := ParseMonthDay(param)
	if err != nil {
		return err
	}
	*md = t
	return nil
}

func (md MonthDay) MarshalBinary() ([]byte, error) {
	if md.IsZero() {
		return Date{}.MarshalBinary()
	}
	return md.referenceDate().MarshalBinary()
}

func (md *MonthDay) UnmarshalBinary(b []byte) error {
	var d Date
	err := d.UnmarshalBinary(b)
	if err != nil {
		return err
	}
	t := d.UTC()
	*md = MonthDayOf(t)
	return nil
}

func (md MonthDay) GobEncode() ([]byte, error) {
	if md.IsZero() {
		return Date{}.GobEncode()
	}
	return md.referenceDate().GobEncode()
}

func (md *MonthDay) GobDecode(b []byte) error {
	var d Date
	err := d.GobDecode(b)
	if err != nil {
		return err
	}
	t := d.UTC()
	*md = MonthDayOf(t)
	return nil
}

func (md MonthDay) Value() (driver.Value, error) {
	if md.IsZero() {
		return nil, nil
	}
	return md.String(), nil
}

func (md *MonthDay) Scan(value any) error {
	switch src := value.(type) {
	case nil:
		return nil
	case string:
		t, err := ParseMonthDay(src)
		if err != nil {
			return err
		}
		*md = t
	case []byte:
		t, err := ParseMonthDay(string(src))
		if err != nil {
			return err
		}
		*md = t
	case time.Time:
		*md = MonthDayOf(src)
	default:
		return fmt.Errorf("MonthDay.Scan: unsupported type: %T", src)
	}
	return nil
}

// UnmarshalParam add support for gin param binding.
func (md *MonthDay) UnmarshalParam(param string) error {
	if param == "" {
		return nil
	}
	t, err := ParseMonthDay(param)
	if err != nil {
		return err
	}
	*md = t
	return nil
}
