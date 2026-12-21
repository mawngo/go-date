package date

import (
	"bytes"
	"encoding/gob"
	"testing"
	"time"
)

func TestDateZeroValueSemantics(t *testing.T) {
	yearOne := NewDate(1, time.January, 1)
	var zero Date

	if !yearOne.IsZero() || !zero.IsZero() {
		t.Fatal("0001-01-01 and the zero value must both be zero")
	}
	if zero != yearOne || !zero.Equal(yearOne) {
		t.Fatal("0001-01-01 and the zero value must have the same representation")
	}
	if zero.Year() != 1 || zero.Month() != time.January || zero.Day() != 1 {
		t.Fatalf("zero components = %d-%d-%d, want 1-1-1", zero.Year(), zero.Month(), zero.Day())
	}
	if zero.String() != "0001-01-01" {
		t.Fatalf("zero String() = %q", zero.String())
	}
	if !zero.UTC().IsZero() {
		t.Fatalf("zero UTC() = %v, want zero time.Time", zero.UTC())
	}
	if zero.Weekday() != time.Monday || zero.YearDay() != 1 {
		t.Fatalf("zero weekday/year day = %v/%d", zero.Weekday(), zero.YearDay())
	}
	if y, w := zero.ISOWeek(); y != 1 || w != 1 {
		t.Fatalf("zero ISOWeek() = %d-%d, want 1-1", y, w)
	}

	beforeZero := NewDate(0, time.December, 31)
	afterZero := NewDate(1, time.January, 2)
	if !beforeZero.Before(zero) || !zero.After(beforeZero) || beforeZero.Compare(zero) != -1 {
		t.Fatal("dates before zero value compare incorrectly")
	}
	if !zero.Before(afterZero) || !afterZero.After(zero) || zero.Compare(afterZero) != -1 {
		t.Fatal("dates after zero value compare incorrectly")
	}
}

func TestDateCalendarMatchesTime(t *testing.T) {
	check := func(date Date, tm time.Time) {
		t.Helper()
		if date.Year() != tm.Year() || date.Month() != tm.Month() || date.Day() != tm.Day() {
			t.Fatalf("Date = %d-%d-%d, want %d-%d-%d",
				date.Year(), date.Month(), date.Day(), tm.Year(), tm.Month(), tm.Day())
		}
		if date.Weekday() != tm.Weekday() {
			t.Fatalf("%s weekday = %v, want %v", date, date.Weekday(), tm.Weekday())
		}
		if date.YearDay() != tm.YearDay() {
			t.Fatalf("%s year day = %d, want %d", date, date.YearDay(), tm.YearDay())
		}
		gotYear, gotWeek := date.ISOWeek()
		wantYear, wantWeek := tm.ISOWeek()
		if gotYear != wantYear || gotWeek != wantWeek {
			t.Fatalf("%s ISO week = %d-%d, want %d-%d",
				date, gotYear, gotWeek, wantYear, wantWeek)
		}
		if !date.UTC().Equal(tm) {
			t.Fatalf("UTC = %v, want %v", date.UTC(), tm)
		}
	}

	for _, year := range []int{-400, -100, -4, -1, 0, 1, 4, 100, 400, 1582, 1900, 1969, 1970, 1999, 2000, 2004, 2023, 2024, 2100, 2400} {
		for _, month := range []time.Month{1, 2, 3, 6, 12} {
			for _, day := range []int{1, 28, 29, 30, 31} {
				y, m, d := ClampDate(year, month, day)
				tm := time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
				date := NewDate(year, month, day)
				if date.String() != tm.Format(time.DateOnly) {
					t.Fatalf("NewDate(%d, %d, %d) = %s, want %s",
						year, month, day, date, tm.Format(time.DateOnly))
				}
				if !DateOf(tm).Equal(date) {
					t.Fatalf("DateOf(%v) != %s", tm, date)
				}
				check(date, tm)
			}
		}
	}

	start := time.Date(1899, time.December, 1, 0, 0, 0, 0, time.UTC)
	for range 37000 {
		check(DateOf(start), start)
		start = start.AddDate(0, 0, 1)
	}
}

func TestDateArithmeticMatchesTime(t *testing.T) {
	bases := []Date{
		NewDate(1, time.January, 1),
		NewDate(0, time.February, 29),
		NewDate(-1, time.December, 31),
		NewDate(1582, time.October, 15),
		NewDate(1899, time.December, 31),
		NewDate(1900, time.February, 28),
		NewDate(1969, time.December, 31),
		NewDate(1970, time.January, 1),
		NewDate(1999, time.December, 31),
		NewDate(2000, time.February, 29),
		NewDate(2023, time.January, 31),
		NewDate(2023, time.March, 31),
		NewDate(2024, time.February, 29),
		NewDate(2100, time.February, 28),
		NewDate(2400, time.February, 29),
	}
	years := []int{-400, -100, -1, 0, 1, 4, 100, 400}
	months := []int{-25, -13, -12, -1, 0, 1, 2, 12, 25}
	days := []int{-800, -366, -31, -1, 0, 1, 28, 31, 366, 800}

	for _, base := range bases {
		baseTime := base.UTC()
		for _, y := range years {
			for _, m := range months {
				for _, d := range days {
					wantTime := baseTime.AddDate(y, m, d)
					want := DateOf(wantTime)
					got := base.AddDate(y, m, d)
					if !got.Equal(want) || got.String() != want.String() {
						t.Fatalf("%s.AddDate(%d, %d, %d) = %s, want %s",
							base, y, m, d, got, want)
					}
				}
			}
		}

		for _, d := range []int{-10000, -800, -366, -1, 0, 1, 366, 10000} {
			want := DateOf(baseTime.AddDate(0, 0, d))
			got := base.AddDays(d)
			if !got.Equal(want) {
				t.Fatalf("%s.AddDays(%d) = %s, want %s", base, d, got, want)
			}
			if back := got.AddDays(-d); !back.Equal(base) {
				t.Fatalf("%s.AddDays(%d).AddDays(%d) = %s, want %s", base, d, -d, back, base)
			}
			if got.DaysSince(base) != d {
				t.Fatalf("%s.DaysSince(%s) = %d, want %d", got, base, got.DaysSince(base), d)
			}
		}

		for _, weekday := range []time.Weekday{time.Sunday, time.Wednesday, time.Saturday} {
			for _, offset := range []int{-8, -7, -1, 0, 1, 7, 8} {
				got := base.AtWeekday(weekday, offset)
				shifted := baseTime.AddDate(0, 0, offset)
				delta := 0
				if offset < 0 {
					delta = -((int(shifted.Weekday()) - int(weekday) + 7) % 7)
				} else {
					delta = (int(weekday-shifted.Weekday()) + 7) % 7
				}
				want := DateOf(shifted.AddDate(0, 0, delta))
				if !got.Equal(want) {
					t.Fatalf("%s.AtWeekday(%v, %d) = %s, want %s",
						base, weekday, offset, got, want)
				}
			}
		}
	}
}

func TestDateAddDurationFlooring(t *testing.T) {
	base := NewDate(2024, time.March, 1)
	tests := []struct {
		name string
		dur  time.Duration
		want Date
	}{
		{"zero", 0, NewDate(2024, time.March, 1)},
		{"positive sub-day", 23*time.Hour + 59*time.Minute, NewDate(2024, time.March, 1)},
		{"positive day", 24 * time.Hour, NewDate(2024, time.March, 2)},
		{"negative nanosecond", -time.Nanosecond, NewDate(2024, time.February, 29)},
		{"negative day", -24 * time.Hour, NewDate(2024, time.February, 29)},
		{"negative past day", -24*time.Hour - time.Nanosecond, NewDate(2024, time.February, 28)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := base.Add(tt.dur); !got.Equal(tt.want) {
				t.Fatalf("%s.Add(%v) = %s, want %s", base, tt.dur, got, tt.want)
			}
		})
	}
}

func TestDateSubSaturation(t *testing.T) {
	farFuture := NewDate(300000, time.January, 1)
	farPast := NewDate(1, time.January, 1)

	if got := farFuture.Sub(farPast); got != time.Duration(1<<63-1) {
		t.Fatalf("forward saturation = %v, want max duration", got)
	}
	if got := farPast.Sub(farFuture); got != time.Duration(-1<<63) {
		t.Fatalf("backward saturation = %v, want min duration", got)
	}
}

func TestDateBinaryAndGobCompatibility(t *testing.T) {
	dates := []Date{
		{},
		NewDate(1, time.January, 1),
		NewDate(1, time.January, 2),
		NewDate(1969, time.December, 31),
		NewDate(1970, time.January, 1),
		NewDate(2000, time.February, 29),
		NewDate(2024, time.December, 31),
	}
	for _, date := range dates {
		legacy, err := date.UTC().MarshalBinary()
		if err != nil {
			t.Fatal(err)
		}
		if len(legacy) != 15 {
			t.Fatalf("%s legacy binary length = %d, want 15", date, len(legacy))
		}
		if legacy[0] != 1 || !bytes.Equal(legacy[13:], []byte{0xff, 0xff}) {
			t.Fatalf("%s legacy binary header/footer changed: %x", date, legacy)
		}

		binaryBytes, err := date.MarshalBinary()
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(binaryBytes, legacy) {
			t.Fatalf("%s MarshalBinary = %x, want legacy %x", date, binaryBytes, legacy)
		}

		gobBytes, err := date.GobEncode()
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(gobBytes, legacy) {
			t.Fatalf("%s GobEncode = %x, want legacy %x", date, gobBytes, legacy)
		}

		var decodedBinary Date
		if err := decodedBinary.UnmarshalBinary(legacy); err != nil {
			t.Fatal(err)
		}
		if !decodedBinary.Equal(date) {
			t.Fatalf("UnmarshalBinary decoded %s, want %s", decodedBinary, date)
		}

		var decodedGob Date
		if err := decodedGob.GobDecode(legacy); err != nil {
			t.Fatal(err)
		}
		if !decodedGob.Equal(date) {
			t.Fatalf("GobDecode decoded %s, want %s", decodedGob, date)
		}

		var encoded bytes.Buffer
		if err := gob.NewEncoder(&encoded).Encode(date); err != nil {
			t.Fatal(err)
		}
		var gobDecoded Date
		if err := gob.NewDecoder(&encoded).Decode(&gobDecoded); err != nil {
			t.Fatal(err)
		}
		if !gobDecoded.Equal(date) {
			t.Fatalf("gob round trip decoded %s, want %s", gobDecoded, date)
		}
	}
}
