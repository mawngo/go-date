package date

import (
	"bytes"
	"encoding/gob"
	"testing"
	"time"
)

func TestYearMonthZeroValueSemantics(t *testing.T) {
	yearOne := NewYearMonth(1, time.January)
	var zero YearMonth

	if !yearOne.IsZero() || !zero.IsZero() {
		t.Fatal("0001-01 and the zero value must both be zero")
	}
	if zero != yearOne || !zero.Equal(yearOne) {
		t.Fatal("0001-01 and the zero value must have the same representation")
	}
	if zero.Year() != 1 || zero.Month() != time.January {
		t.Fatalf("zero components = %d-%d, want 1-1", zero.Year(), zero.Month())
	}
	if zero.String() != "0001-01" {
		t.Fatalf("zero String() = %q", zero.String())
	}
	if !zero.AtStartOfMonth().UTC().IsZero() {
		t.Fatalf("zero AtStartOfMonth() = %v, want zero time.Time", zero.AtStartOfMonth().UTC())
	}

	beforeZero := NewYearMonth(0, time.December)
	afterZero := NewYearMonth(1, time.February)
	if !beforeZero.Before(zero) || !zero.After(beforeZero) || beforeZero.Compare(zero) != -1 {
		t.Fatal("year-months before zero value compare incorrectly")
	}
	if !zero.Before(afterZero) || !afterZero.After(zero) || zero.Compare(afterZero) != -1 {
		t.Fatal("year-months after zero value compare incorrectly")
	}
}

func TestMonthDayZeroValueSemantics(t *testing.T) {
	janFirst := NewMonthDay(time.January, 1)
	var zero MonthDay

	if !zero.IsZero() {
		t.Fatal("zero MonthDay must be zero")
	}
	if janFirst.IsZero() || zero.Equal(janFirst) || zero == janFirst {
		t.Fatal("January 1 must remain distinct from the zero MonthDay")
	}
	if zero.Month() != time.January || zero.Day() != 1 || zero.String() != "01-01" {
		t.Fatalf("zero components = %d-%d (%q), want 1-1 (01-01)", zero.Month(), zero.Day(), zero.String())
	}
	if janFirst.Month() != time.January || janFirst.Day() != 1 || janFirst.String() != "01-01" {
		t.Fatalf("January 1 components = %d-%d (%q)", janFirst.Month(), janFirst.Day(), janFirst.String())
	}
	if zero.Format(time.DateOnly) != "2000-01-01" {
		t.Fatalf("zero Format() = %q, want 2000-01-01", zero.Format(time.DateOnly))
	}
	if janFirst.Format(time.DateOnly) != "2000-01-01" {
		t.Fatalf("January 1 Format() = %q, want 2000-01-01", janFirst.Format(time.DateOnly))
	}

	if !zero.Before(janFirst) || !janFirst.After(zero) || zero.Compare(janFirst) != -1 {
		t.Fatal("zero MonthDay must sort before valid month-days, including January 1")
	}
	if janFirst.Compare(zero) != 1 {
		t.Fatal("January 1 must sort after the zero MonthDay")
	}
}

func TestYearMonthMatchesTime(t *testing.T) {
	years := []int{-400, -1, 0, 1, 4, 1969, 1999, 2000, 2023, 2024, 2100, 2400}
	months := []time.Month{time.January, time.February, time.March, time.June, time.December}
	shifts := []struct {
		years  int
		months int
	}{
		{-25, -13}, {-1, -1}, {0, -13}, {0, -1}, {0, 0}, {0, 1}, {0, 13}, {1, 25}, {-4, 12},
	}

	for _, year := range years {
		for _, month := range months {
			ym := NewYearMonth(year, month)
			base := time.Date(year, month, 1, 0, 0, 0, 0, time.UTC)

			if ym.Year() != base.Year() || ym.Month() != base.Month() {
				t.Fatalf("%s components = %d-%d, want %d-%d", ym, ym.Year(), ym.Month(), base.Year(), base.Month())
			}
			if !ym.AtStartOfMonth().Equal(DateOf(base)) {
				t.Fatalf("%s AtStartOfMonth() = %s, want %s", ym, ym.AtStartOfMonth(), DateOf(base))
			}
			if !ym.AtEndOfMonth().Equal(DateOf(base.AddDate(0, 1, -1))) {
				t.Fatalf("%s AtEndOfMonth() = %s, want %s", ym, ym.AtEndOfMonth(), DateOf(base.AddDate(0, 1, -1)))
			}
			for _, layout := range []string{YearMonthOnly, time.DateOnly, time.RFC3339, time.RFC1123Z} {
				if got := ym.Format(layout); got != base.Format(layout) {
					t.Fatalf("%s Format(%q) = %q, want %q", ym, layout, got, base.Format(layout))
				}
			}

			for _, shift := range shifts {
				want := base.AddDate(shift.years, shift.months, 0)
				got := ym.AddYearMonth(shift.years, shift.months)
				if got.Year() != want.Year() || got.Month() != want.Month() {
					t.Fatalf("%s.AddYearMonth(%d, %d) = %s, want %d-%02d",
						ym, shift.years, shift.months, got, want.Year(), want.Month())
				}
				if got.AddMonths(-shift.months).AddYearMonth(-shift.years, 0) != ym {
					t.Fatalf("%s.AddYearMonth(%d, %d) is not reversible", ym, shift.years, shift.months)
				}
			}

			for _, day := range []int{-10, 0, 1, 28, 29, 30, 31, 32} {
				got := ym.AtDay(day)
				y, m, d := ClampDate(year, month, day)
				if !got.Equal(NewDate(y, m, d)) {
					t.Fatalf("%s.AtDay(%d) = %s, want %d-%02d-%02d", ym, day, got, y, m, d)
				}
				if ym.IsValidDay(day) != (got.Day() == day) {
					t.Fatalf("%s.IsValidDay(%d) disagrees with AtDay", ym, day)
				}
			}
		}
	}

	a := NewYearMonth(2023, time.October)
	b := NewYearMonth(2019, time.January)
	if got, want := a.MonthsSince(b), (2023-2019)*12+int(time.October-time.January); got != want {
		t.Fatalf("MonthsSince() = %d, want %d", got, want)
	}
	if got, want := a.Sub(b), time.Date(2023, 10, 1, 0, 0, 0, 0, time.UTC).Sub(time.Date(2019, 1, 1, 0, 0, 0, 0, time.UTC)); got != want {
		t.Fatalf("Sub() = %v, want %v", got, want)
	}

	farFuture := NewYearMonth(300000, time.January)
	farPast := NewYearMonth(1, time.January)
	if got := farFuture.Sub(farPast); got != time.Duration(1<<63-1) {
		t.Fatalf("forward saturation = %v, want max duration", got)
	}
	if got := farPast.Sub(farFuture); got != time.Duration(-1<<63) {
		t.Fatalf("backward saturation = %v, want min duration", got)
	}
}

func TestMonthDayMatchesTime(t *testing.T) {
	monthDays := []MonthDay{
		NewMonthDay(time.January, 1),
		NewMonthDay(time.February, 28),
		NewMonthDay(time.February, 29),
		NewMonthDay(time.March, 1),
		NewMonthDay(time.December, 31),
	}
	years := []int{-400, -1, 0, 1, 4, 1900, 1999, 2000, 2023, 2024, 2100, 2400}

	for _, md := range monthDays {
		month, day := md.MonthDay()
		base := time.Date(2000, month, day, 0, 0, 0, 0, time.UTC)
		if md.Month() != base.Month() || md.Day() != base.Day() {
			t.Fatalf("%s components = %d-%d, want %d-%d", md, md.Month(), md.Day(), base.Month(), base.Day())
		}
		for _, layout := range []string{MonthDayOnly, time.DateOnly, time.RFC3339, time.RFC1123Z} {
			if got := md.Format(layout); got != base.Format(layout) {
				t.Fatalf("%s Format(%q) = %q, want %q", md, layout, got, base.Format(layout))
			}
		}

		for _, year := range years {
			got := md.AtYear(year)
			y, m, d := ClampDate(year, month, day)
			if !got.Equal(NewDate(y, m, d)) {
				t.Fatalf("%s.AtYear(%d) = %s, want %d-%02d-%02d", md, year, got, y, m, d)
			}
			// time.Date normalizes invalid days, so use the last day of the month
			// to detect February 29 in non-leap years.
			wantValid := time.Date(year, month, 1, 0, 0, 0, 0, time.UTC).AddDate(0, 1, -1).Day() >= day
			if md.IsValidYear(year) != wantValid {
				t.Fatalf("%s.IsValidYear(%d) = %v, want %v", md, year, md.IsValidYear(year), wantValid)
			}
		}
	}

	ordered := []MonthDay{
		NewMonthDay(time.January, 1),
		NewMonthDay(time.January, 2),
		NewMonthDay(time.February, 1),
		NewMonthDay(time.December, 31),
	}
	for i := range ordered {
		for j := range ordered {
			want := 0
			if i < j {
				want = -1
			} else if i > j {
				want = 1
			}
			if got := ordered[i].Compare(ordered[j]); got != want {
				t.Fatalf("%s.Compare(%s) = %d, want %d", ordered[i], ordered[j], got, want)
			}
		}
	}
}

func TestPartialBinaryAndGobCompatibility(t *testing.T) {
	t.Run("YearMonth", func(t *testing.T) {
		yearMonths := []YearMonth{
			{},
			NewYearMonth(1, time.January),
			NewYearMonth(-1, time.December),
			NewYearMonth(1969, time.December),
			NewYearMonth(1970, time.January),
			NewYearMonth(2000, time.February),
			NewYearMonth(2024, time.December),
		}
		for _, ym := range yearMonths {
			legacy, err := ym.AtStartOfMonth().UTC().MarshalBinary()
			if err != nil {
				t.Fatal(err)
			}
			if len(legacy) != 15 {
				t.Fatalf("%s legacy binary length = %d, want 15", ym, len(legacy))
			}

			binaryBytes, err := ym.MarshalBinary()
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(binaryBytes, legacy) {
				t.Fatalf("%s MarshalBinary = %x, want legacy %x", ym, binaryBytes, legacy)
			}

			gobBytes, err := ym.GobEncode()
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(gobBytes, legacy) {
				t.Fatalf("%s GobEncode = %x, want legacy %x", ym, gobBytes, legacy)
			}

			var decodedBinary YearMonth
			if err := decodedBinary.UnmarshalBinary(legacy); err != nil {
				t.Fatal(err)
			}
			if !decodedBinary.Equal(ym) {
				t.Fatalf("UnmarshalBinary decoded %s, want %s", decodedBinary, ym)
			}

			var decodedGob YearMonth
			if err := decodedGob.GobDecode(legacy); err != nil {
				t.Fatal(err)
			}
			if !decodedGob.Equal(ym) {
				t.Fatalf("GobDecode decoded %s, want %s", decodedGob, ym)
			}

			var encoded bytes.Buffer
			if err := gob.NewEncoder(&encoded).Encode(ym); err != nil {
				t.Fatal(err)
			}
			var gobDecoded YearMonth
			if err := gob.NewDecoder(&encoded).Decode(&gobDecoded); err != nil {
				t.Fatal(err)
			}
			if !gobDecoded.Equal(ym) {
				t.Fatalf("gob round trip decoded %s, want %s", gobDecoded, ym)
			}
		}
	})

	t.Run("MonthDay", func(t *testing.T) {
		monthDays := []MonthDay{
			{},
			NewMonthDay(time.January, 1),
			NewMonthDay(time.February, 29),
			NewMonthDay(time.December, 31),
		}
		for _, md := range monthDays {
			reference := time.Time{}
			if !md.IsZero() {
				month, day := md.MonthDay()
				reference = time.Date(2000, month, day, 0, 0, 0, 0, time.UTC)
			}
			legacy, err := reference.MarshalBinary()
			if err != nil {
				t.Fatal(err)
			}
			if len(legacy) != 15 {
				t.Fatalf("%s legacy binary length = %d, want 15", md, len(legacy))
			}

			binaryBytes, err := md.MarshalBinary()
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(binaryBytes, legacy) {
				t.Fatalf("%s MarshalBinary = %x, want legacy %x", md, binaryBytes, legacy)
			}

			gobBytes, err := md.GobEncode()
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(gobBytes, legacy) {
				t.Fatalf("%s GobEncode = %x, want legacy %x", md, gobBytes, legacy)
			}

			var decodedBinary MonthDay
			if err := decodedBinary.UnmarshalBinary(legacy); err != nil {
				t.Fatal(err)
			}
			if !decodedBinary.Equal(md) {
				t.Fatalf("UnmarshalBinary decoded %s, want %s", decodedBinary, md)
			}

			var decodedGob MonthDay
			if err := decodedGob.GobDecode(legacy); err != nil {
				t.Fatal(err)
			}
			if !decodedGob.Equal(md) {
				t.Fatalf("GobDecode decoded %s, want %s", decodedGob, md)
			}

			var encoded bytes.Buffer
			if err := gob.NewEncoder(&encoded).Encode(md); err != nil {
				t.Fatal(err)
			}
			var gobDecoded MonthDay
			if err := gob.NewDecoder(&encoded).Decode(&gobDecoded); err != nil {
				t.Fatal(err)
			}
			if !gobDecoded.Equal(md) {
				t.Fatalf("gob round trip decoded %s, want %s", gobDecoded, md)
			}
		}
	})
}
