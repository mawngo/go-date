package date

import (
	"database/sql/driver"
	"fmt"
	"testing"
	"time"
)

type bindingPtr[T any] interface {
	binding[T]
	*T
}

func runBindingTest[T any, P bindingPtr[T]](t *testing.T, init func(time time.Time) T, format string, rfc3339 bool) {
	t.Run("Format/AppendFormat", func(t *testing.T) {
		now := time.Now()
		local := init(now)

		for _, format := range []string{time.RFC3339Nano, time.RFC1123Z, time.RubyDate} {
			expected := P(&local).Format(format)
			if P(&local).Format(format) != expected {
				t.Fatalf("Format mismatch: expected %s, got %s", expected, P(&local).Format(format))
			}

			if b := P(&local).AppendFormat(nil, format); expected != string(b) {
				t.Fatalf("AppendFormat mismatch: expected %s, got %s", expected, b)
			}
		}
	})

	t.Run("Compare", func(t *testing.T) {
		now := init(time.Date(2023, 06, 15, 12, 30, 35, 30, time.UTC))
		before := init(time.Date(2022, 05, 14, 11, 25, 30, 15, time.UTC))
		after := init(time.Date(2024, 07, 18, 14, 40, 45, 60, time.UTC))
		if !P(&now).Equal(init(time.Date(2023, 06, 15, 12, 30, 35, 30, time.UTC))) || P(&now).Equal(after) || P(&now).Equal(before) {
			t.Fatalf("Equally failed")
		}
		if !P(&now).After(before) || P(&now).After(after) || P(&now).After(now) {
			t.Fatalf("After failed")
		}
		if !P(&now).Before(after) || P(&now).Before(before) || P(&now).Before(now) {
			t.Fatalf("Before failed")
		}
		//nolint:gocritic
		if P(&now).Compare(now) != 0 || P(&now).Compare(after) != -1 || P(&now).Compare(before) != 1 {
			t.Fatalf("Compare failed")
		}
		zero := init(time.Time{})
		var zeroT T
		if !P(&zero).Equal(init(time.Time{})) || !P(&zero).IsZero() || !P(&zeroT).IsZero() || !P(&zero).Equal(zeroT) {
			t.Fatalf("Zero failed")
		}
	})

	t.Run("String/Scan/Value", func(t *testing.T) {
		now := time.Now()
		local := init(now)
		expected := now.Format(format)

		if P(&local).String() != expected {
			t.Fatalf("String mismatch: expected %s, got %s", expected, P(&local).String())
		}
		if v, _ := P(&local).Value(); v != driver.Value(expected) {
			t.Fatalf("Value mismatch: expected %s, got %s", expected, P(&local).String())
		}

		for _, v := range []any{expected, []byte(expected), now} {
			var d T
			if err := P(&d).Scan(v); err != nil {
				t.Fatal(err)
			}
			if P(&d).String() != expected {
				t.Fatalf("Scan mismatch: expected %s, got %s", expected, P(&d).String())
			}
		}

		if rfc3339 {
			t.Run("RFC3339", func(t *testing.T) {
				expected = now.Format(time.RFC3339Nano)
				for _, v := range []any{expected, []byte(expected), now} {
					var d T
					if err := P(&d).Scan(v); err != nil {
						t.Fatal(err)
					}
					if P(&d).String() != now.Format(format) {
						t.Fatalf("Scan mismatch")
					}
				}
			})
		}

		t.Run("Zero", func(t *testing.T) {
			zero := init(time.Time{})
			if P(&zero).String() != (time.Time{}).Format(format) {
				t.Fatalf("Zero String mismatch: expected %s, got %s", time.Time{}.Format(format), P(&zero).String())
			}
			if v, _ := P(&zero).Value(); v != nil {
				t.Fatalf("Zero Value mismatch: expected nil, got %v", v)
			}
			var zeroD T
			if err := P(&zeroD).Scan(nil); err != nil {
				t.Fatal(err)
			}
			if !P(&zeroD).IsZero() {
				t.Fatal("Scan nil mismatch: expected zero")
			}
		})
	})

	t.Run("Json Marshal/Unmarshal", func(t *testing.T) {
		now := time.Now()
		expected := fmt.Sprintf("\"%s\"", now.Format(format))

		t.Run("Marshal", func(t *testing.T) {
			local := init(now)
			b, err := P(&local).MarshalJSON()
			if err != nil {
				t.Fatal(err)
			}
			if string(b) != expected {
				t.Fatalf("MarshalJson mismatch: expected %s, got %s", expected, string(b))
			}
		})

		t.Run("Unmarshal", func(t *testing.T) {
			var d T
			if err := P(&d).UnmarshalJSON([]byte(expected)); err != nil {
				t.Fatal(err)
			}
			if P(&d).String() != now.Format(format) {
				t.Fatal("UnmarshalJson mismatch")
			}
		})

		if rfc3339 {
			t.Run("RFC3339", func(t *testing.T) {
				expected := fmt.Sprintf("\"%s\"", now.Format(time.RFC3339Nano))
				var d T
				if err := P(&d).UnmarshalJSON([]byte(expected)); err != nil {
					t.Fatal(err)
				}
				if P(&d).String() != now.Format(format) {
					t.Fatal("UnmarshalJson mismatch")
				}
			})
		}

		t.Run("Zero", func(t *testing.T) {
			zero := init(time.Time{})
			b, err := P(&zero).MarshalJSON()
			if err != nil {
				t.Fatal(err)
			}
			if string(b) != "null" {
				t.Fatalf("Zero MarshalJson mismatch: expected null, got %s", string(b))
			}
			var zeroD T
			if err := P(&zeroD).UnmarshalJSON([]byte("null")); err != nil {
				t.Fatal(err)
			}
			if !P(&zeroD).IsZero() {
				t.Fatal("Zero UnmarshalJson mismatch: expected zero")
			}
		})
	})

	t.Run("Text Marshal/Unmarshal", func(t *testing.T) {
		now := time.Now()
		expected := now.Format(format)

		t.Run("Marshal", func(t *testing.T) {
			local := init(now)
			b, err := P(&local).MarshalText()
			if err != nil {
				t.Fatal(err)
			}
			if string(b) != expected {
				t.Fatalf("MarshalText mismatch: expected %s, got %s", expected, string(b))
			}
		})
		t.Run("Unmarshal", func(t *testing.T) {
			var d T
			if err := P(&d).UnmarshalText([]byte(expected)); err != nil {
				t.Fatal(err)
			}
			if P(&d).String() != expected {
				t.Fatal("UnmarshalText mismatch")
			}
		})

		if rfc3339 {
			t.Run("RFC3339", func(t *testing.T) {
				var d T
				if err := P(&d).UnmarshalText([]byte(now.Format(time.RFC3339Nano))); err != nil {
					t.Fatal(err)
				}
				if P(&d).String() != expected {
					t.Fatal("UnmarshalText mismatch")
				}
			})
		}

		t.Run("Zero", func(t *testing.T) {
			zero := init(time.Time{})
			b, err := P(&zero).MarshalText()
			if err != nil {
				t.Fatal(err)
			}
			if string(b) != "" {
				t.Fatalf("Zero MarshalText mismatch: expected empty, got %s", string(b))
			}
			var zeroD T
			if err := P(&zeroD).UnmarshalText([]byte("")); err != nil {
				t.Fatal(err)
			}
			if !P(&zeroD).IsZero() {
				t.Fatal("Zero UnmarshalText mismatch: expected zero")
			}
		})
	})

	t.Run("UnmarshalParam", func(t *testing.T) {
		now := time.Now()
		expected := now.Format(format)
		t.Run("Unmarshal", func(t *testing.T) {
			var d T
			if err := P(&d).UnmarshalParam(expected); err != nil {
				t.Fatal(err)
			}
			if P(&d).String() != expected {
				t.Fatal("UnmarshalParam mismatch")
			}
		})

		if rfc3339 {
			t.Run("RFC3339", func(t *testing.T) {
				var d T
				if err := P(&d).UnmarshalParam(now.Format(time.RFC3339Nano)); err != nil {
					t.Fatal(err)
				}
				if P(&d).String() != expected {
					t.Fatal("UnmarshalParam mismatch")
				}
			})
		}

		t.Run("Zero", func(t *testing.T) {
			var zeroD T
			if err := P(&zeroD).UnmarshalParam(""); err != nil {
				t.Fatal(err)
			}
			if !P(&zeroD).IsZero() {
				t.Fatal("Zero UnmarshalParam mismatch: expected zero")
			}
		})
	})

	t.Run("Gob Encode/Decode", func(t *testing.T) {
		now := time.Now()
		local := init(now)

		b, err := P(&local).GobEncode()
		if err != nil {
			t.Fatal(err)
		}

		var d T
		if err := P(&d).GobDecode(b); err != nil {
			t.Fatal(err)
		}
		if P(&d).String() != now.Format(format) {
			t.Fatal("Gob Encode/Decode mismatch")
		}

		t.Run("Zero", func(t *testing.T) {
			zero := init(time.Time{})
			zb, err := P(&zero).GobEncode()
			if err != nil {
				t.Fatal(err)
			}
			var zeroD T
			if err := P(&zeroD).GobDecode(zb); err != nil {
				t.Fatal(err)
			}
			if !P(&zeroD).IsZero() {
				t.Fatal("Zero Gob Encode/Decode mismatch: expected zero")
			}
		})
	})

	t.Run("Binary Marshal/Unmarshal", func(t *testing.T) {
		now := time.Now()
		local := init(now)

		b, err := P(&local).MarshalBinary()
		if err != nil {
			t.Fatal(err)
		}

		var d T
		if err := P(&d).UnmarshalBinary(b); err != nil {
			t.Fatal(err)
		}
		if P(&d).String() != now.Format(format) {
			t.Fatal("Binary Marshal/Unmarshal mismatch")
		}

		t.Run("Zero", func(t *testing.T) {
			zero := init(time.Time{})
			if !P(&zero).IsZero() {
				t.Fatalf("Expected zero, got %v", zero)
			}

			zb, err := P(&zero).MarshalBinary()
			if err != nil {
				t.Fatal(err)
			}
			var zeroD T
			if err := P(&zeroD).UnmarshalBinary(zb); err != nil {
				t.Fatal(err)
			}
			if !P(&zeroD).IsZero() {
				t.Fatal("Zero Binary Marshal/Unmarshal mismatch: expected zero")
			}
		})
	})
}

type datePtr[T any] interface {
	localDate[T]
	*T
}

func runDateBasicTest[T any, P datePtr[T]](t *testing.T, init func(time.Time) T) {
	now := time.Now()
	local := init(now)
	t.Run("Test Access Date Properties", func(t *testing.T) {
		local := P(&local)
		if local.Day() != now.Day() {
			t.Fatalf("Day: Expected %d, got %d", now.Day(), local.Day())
		}
		if local.Month() != now.Month() {
			t.Fatalf("Month: Expected %d, got %d", now.Month(), local.Month())
		}
		if local.Year() != now.Year() {
			t.Fatalf("Year: Expected %d, got %d", now.Year(), local.Year())
		}
		if local.Weekday() != now.Weekday() {
			t.Fatalf("Weekday: Expected %d, got %d", now.Weekday(), local.Weekday())
		}
		if local.YearDay() != now.YearDay() {
			t.Fatalf("YearDay: Expected %d, got %d", now.YearDay(), local.YearDay())
		}

		y, w := local.ISOWeek()
		y2, w2 := now.ISOWeek()
		if y != y2 || w != w2 {
			t.Fatalf("ISOWeek mismatch")
		}

		year, m, d := local.Date()
		year2, m2, d2 := now.Date()
		if year != year2 || m != m2 || d != d2 {
			t.Fatalf("Date mismatch")
		}
	})
}

func TestDate(t *testing.T) {
	runBindingTest(t, DateOf, time.DateOnly, true)
	runDateBasicTest(t, DateOf)

	t.Run("Test Construct", func(t *testing.T) {
		now := time.Now()
		local := DateOf(now)
		if !local.Equal(NewDate(now.Year(), now.Month(), now.Day())) {
			t.Fatalf("Expected constructed date give different result")
		}
		t.Run("Checked", func(t *testing.T) {
			if v, err := NewDateChecked(2020, 2, 29); err != nil || !v.Equal(NewDate(2020, 2, 29)) {
				t.Fatalf("NewDateChecked valid: got %v, %v", v, err)
			}
			if _, err := NewDateChecked(2020, 13, 1); err == nil {
				t.Fatalf("NewDateChecked(2020, 13, 1): expected error, got nil")
			}
			if _, err := NewDateChecked(2019, 2, 29); err == nil {
				t.Fatalf("NewDateChecked(2019, 2, 29): expected error, got nil")
			}
		})
	})

	t.Run("Test Date Operations", func(t *testing.T) {
		now := NewDate(2023, 10, 15)
		nextDay := NewDate(2023, 10, 16)
		before := NewDate(2019, time.January, 1)

		if sub := nextDay.Sub(now); sub != 24*time.Hour {
			t.Fatalf("Sub failed: expected 24 hours, got %v", nextDay.Sub(now))
		}
		if add := now.Add(1 * time.Hour); !add.Equal(now) {
			t.Fatalf("Add failed")
		}
		if add := now.Add(24 * time.Hour); !add.Equal(nextDay) {
			t.Fatalf("Add failed")
		}

		if addDays := now.AddDays(1); !addDays.Equal(nextDay) {
			t.Fatalf("AddDays failed")
		}
		if addDays := now.AddMonths(1); !addDays.Equal(NewDate(2023, 11, 15)) {
			t.Fatalf("AddDays failed")
		}
		if addDate := now.AddDate(0, 0, 1); !addDate.Equal(nextDay) {
			t.Fatalf("AddDate failed")
		}
		if days := now.DaysSince(before); days != 1748 {
			t.Fatalf("Sub failed: expected 1748 days, got %v", now.DaysSince(before))
		}

		if dt := now.AtClock(5, 15, 20); !dt.Equal(NewDateTime(now.Year(), now.Month(), now.Day(), 5, 15, 20, 0)) {
			t.Fatalf("AtClock produce wrong DateTime")
		}
		if dt := now.AtClockNano(5, 15, 20, 2); !dt.Equal(NewDateTime(now.Year(), now.Month(), now.Day(), 5, 15, 20, 2)) {
			t.Fatalf("AtClockNano produce wrong DateTime")
		}
		if !now.AtStartOfDay().Equal(NewDateTime(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0)) {
			t.Fatalf("AtStartOfDay produce wrong DateTime")
		}

		if date := NewDate(2025, 1, 1).UTC(); !date.Equal(time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)) {
			t.Fatalf("UTC produce wrong Date")
		}
		if date := NewDate(2025, 1, 1).Local(); !date.Equal(time.Date(2025, 1, 1, 0, 0, 0, 0, time.Local)) {
			t.Fatalf("Local produce wrong Date")
		}

		tz, err := time.LoadLocation("Asia/Ho_Chi_Minh")
		if err != nil {
			t.Fatal(err)
		}
		if date := NewDate(2025, 1, 1).In(tz); !date.Equal(time.Date(2025, 1, 1, 0, 0, 0, 0, tz)) {
			t.Fatalf("In produce wrong Date")
		}

		t.Run("AtWeekday", func(t *testing.T) {
			base := NewDate(2026, 11, 14) // Saturday
			tests := []struct {
				name       string
				base       Date
				weekday    time.Weekday
				offsetDays int
				want       Date
			}{
				{"same day", base, time.Saturday, 0, NewDate(2026, 11, 14)},
				{"next occurrence", base, time.Saturday, 1, NewDate(2026, 11, 21)},
				{"previous occurrence", base, time.Saturday, -1, NewDate(2026, 11, 7)},
				{"one week forward", base, time.Saturday, 7, NewDate(2026, 11, 21)},
				{"one week backward", base, time.Saturday, -7, NewDate(2026, 11, 7)},
				{"offset past occurrence", base, time.Saturday, -8, NewDate(2026, 10, 31)},
				{"coming Monday", base, time.Monday, 0, NewDate(2026, 11, 16)},
				{"next Monday", base, time.Monday, 1, NewDate(2026, 11, 16)},
				{"previous Monday", base, time.Monday, -1, NewDate(2026, 11, 9)},
				{"coming Friday", base, time.Friday, 0, NewDate(2026, 11, 20)},
				{"previous Friday", base, time.Friday, -1, NewDate(2026, 11, 13)},
				{"cross month boundary", NewDate(2026, 11, 2), time.Friday, -1, NewDate(2026, 10, 30)},
				{"cross year boundary", NewDate(2026, 1, 1), time.Wednesday, -1, NewDate(2025, 12, 31)},
			}
			for _, tt := range tests {
				t.Run(tt.name, func(t *testing.T) {
					if got := tt.base.AtWeekday(tt.weekday, tt.offsetDays); !got.Equal(tt.want) {
						t.Fatalf("AtWeekday(%v, %d): expected %v, got %v", tt.weekday, tt.offsetDays, tt.want, got)
					}
				})
			}
		})

		t.Run("AddMonths", func(t *testing.T) {
			tests := []struct {
				name   string
				base   Date
				months int
				want   Date
			}{
				{"non-leap January to February", NewDate(2023, time.January, 31), 1, NewDate(2023, time.February, 28)},
				{"leap January to February", NewDate(2024, time.January, 31), 1, NewDate(2024, time.February, 29)},
				{"October to November", NewDate(2023, time.October, 31), 1, NewDate(2023, time.November, 30)},
				{"March to February non-leap", NewDate(2023, time.March, 31), -1, NewDate(2023, time.February, 28)},
				{"March to February leap", NewDate(2024, time.March, 31), -1, NewDate(2024, time.February, 29)},
				{"May to April", NewDate(2024, time.May, 31), -1, NewDate(2024, time.April, 30)},
				{"December carries into year", NewDate(2023, time.December, 31), 2, NewDate(2024, time.February, 29)},
				{"month carries into year", NewDate(2024, time.December, 31), 2, NewDate(2025, time.February, 28)},
				{"January backwards carries year", NewDate(2023, time.January, 31), -1, NewDate(2022, time.December, 31)},
				{"January backwards clamps day", NewDate(2024, time.January, 31), -2, NewDate(2023, time.November, 30)},
				{"leap day forward one year", NewDate(2024, time.February, 29), 12, NewDate(2025, time.February, 28)},
				{"leap day backward one year", NewDate(2024, time.February, 29), -12, NewDate(2023, time.February, 28)},
				{"leap day to leap year", NewDate(2024, time.February, 29), 48, NewDate(2028, time.February, 29)},
				{"zero months unchanged", NewDate(2024, time.February, 29), 0, NewDate(2024, time.February, 29)},
				{"zero date forward", Date{}, 1, NewDate(1, time.February, 1)},
				{"zero date backward", Date{}, -1, NewDate(0, time.December, 1)},
			}
			for _, tt := range tests {
				t.Run(tt.name, func(t *testing.T) {
					if got := tt.base.AddMonths(tt.months); !got.Equal(tt.want) {
						t.Fatalf("%s.AddMonths(%d) = %s, want %s", tt.base, tt.months, got, tt.want)
					}
				})
			}

			t.Run("Differs from AddDate", func(t *testing.T) {
				base := NewDate(2024, time.January, 31)
				if got, want := base.AddMonths(1), NewDate(2024, time.February, 29); !got.Equal(want) {
					t.Fatalf("AddMonths(1) = %s, want %s", got, want)
				}
				if got, want := base.AddDate(0, 1, 0), NewDate(2024, time.March, 2); !got.Equal(want) {
					t.Fatalf("AddDate(0, 1, 0) = %s, want normalized date %s", got, want)
				}
			})
		})
	})

	t.Run("Test Clamping", func(t *testing.T) {
		if local := NewDate(2020, 2, 31); !local.Equal(NewDate(2020, 2, 29)) {
			t.Fatalf("Clamp mismatch: expected 2020-02-29, got %v", local)
		}
		if local := NewDate(2020, 13, 40); !local.Equal(NewDate(2020, 12, 31)) {
			t.Fatalf("Clamp mismatch: expected 2020-12-31, got %v", local)
		}
		if local := NewDate(2020, 0, 0); !local.Equal(NewDate(2020, 1, 1)) {
			t.Fatalf("Clamp mismatch: expected 2020-01-01, got %v", local)
		}
	})

	t.Run("Test ParseDate", func(t *testing.T) {
		tests := []struct {
			name string
			in   string
			want Date
		}{
			{"date only", "2023-10-15", NewDate(2023, 10, 15)},
			{"space datetime", "2023-10-15 12:10:15", NewDate(2023, 10, 15)},
			{"T datetime", "2023-10-15T12:10:15", NewDate(2023, 10, 15)},
			{"RFC3339Nano", "2023-10-15T12:10:15.123456789Z", NewDate(2023, 10, 15)},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				got, err := ParseDate(tt.in)
				if err != nil {
					t.Fatalf("ParseDate(%q) unexpected error: %v", tt.in, err)
				}
				if !got.Equal(tt.want) {
					t.Fatalf("ParseDate(%q): expected %v, got %v", tt.in, tt.want, got)
				}
			})
		}

		for _, in := range []string{"", "2023", "2023-13-01", "2023-10-15T"} {
			if _, err := ParseDate(in); err == nil {
				t.Fatalf("ParseDate(%q) expected error, got nil", in)
			}
		}
	})
}
