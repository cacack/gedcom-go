package gedcom

import (
	"fmt"
	"testing"
)

// Regression tests for #1088: Compare places a day or month a calendar does
// not have where it sorts within that calendar, after the last real day
// before it, rather than rolling it over, so it orders the same way against a
// day written in any calendar.

func TestDate_Compare_InvalidDayAcrossCalendars(t *testing.T) {
	tests := []struct {
		name         string
		date1, date2 string
		want         int
	}{
		// The issue's three dates: @#DJULIAN@ 18 FEB 1900 is 2 MAR 1900
		{"invalid day before the next month, Gregorian", "31 FEB 1900", "2 MAR 1900", -1},
		{"invalid day before the next month, Julian", "31 FEB 1900", "@#DJULIAN@ 18 FEB 1900", -1},
		{"the Julian and Gregorian days are one day", "@#DJULIAN@ 18 FEB 1900", "2 MAR 1900", 0},
		// @#DJULIAN@ 16 FEB 1900 is 28 FEB 1900
		{"invalid day after the month's last day, Gregorian", "29 FEB 1900", "28 FEB 1900", 1},
		{"invalid day after the month's last day, Julian", "29 FEB 1900", "@#DJULIAN@ 16 FEB 1900", 1},
		{"Julian invalid day before the next Julian month", "@#DJULIAN@ 30 FEB 1900", "14 MAR 1900", -1},
		{"Julian invalid day after the Julian month's last day", "@#DJULIAN@ 30 FEB 1900", "13 MAR 1900", 1},
		// 5785 is a common Hebrew year: ADS does not exist, and 30 ADR does not
		// either. 1 NSN 5785 is 30 MAR 2025; 29 ADR 5785 is 29 MAR 2025.
		{"missing Hebrew month before the next month", "@#DHEBREW@ 1 ADS 5785", "30 MAR 2025", -1},
		{"missing Hebrew month after the last real day", "@#DHEBREW@ 1 ADS 5785", "29 MAR 2025", 1},
		{"invalid Hebrew day before the missing month", "@#DHEBREW@ 30 ADR 5785", "@#DHEBREW@ 1 ADS 5785", -1},
		{"invalid Hebrew day against a Gregorian day", "@#DHEBREW@ 30 ADR 5785", "30 MAR 2025", -1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d1, err := ParseDate(tt.date1)
			if err != nil {
				t.Fatalf("ParseDate(%q): %v", tt.date1, err)
			}
			d2, err := ParseDate(tt.date2)
			if err != nil {
				t.Fatalf("ParseDate(%q): %v", tt.date2, err)
			}
			if got := d1.Compare(d2); got != tt.want {
				t.Errorf("Compare(%q, %q) = %d, want %d", tt.date1, tt.date2, got, tt.want)
			}
			if got := d2.Compare(d1); got != -tt.want {
				t.Errorf("Compare(%q, %q) = %d, want %d", tt.date2, tt.date1, got, -tt.want)
			}
		})
	}
}

// compareOrderDates generates dates in every calendar Compare places, around
// days where the calendars' months meet: partial dates, real days, and days
// and months the calendar does not have that year.
func compareOrderDates() []*Date {
	type span struct {
		cal    Calendar
		years  []int
		isBC   bool
		months []int
	}
	spans := []span{
		{CalendarGregorian, []int{1899, 1900}, false, []int{0, 1, 2, 3, 12}},
		{CalendarGregorian, []int{1, 2}, true, []int{0, 2, 12}},
		{CalendarJulian, []int{1900}, false, []int{0, 2, 3}},
		{CalendarJulian, []int{1}, true, []int{2, 12}},
		// 5660 is a leap Hebrew year, 5661 a common one (no ADS)
		{CalendarHebrew, []int{5660, 5661}, false, []int{0, 1, 5, 6, 7, 8, 13}},
		// Year 108 runs September 1899 to September 1900; 107 has no 6 COMP
		{CalendarFrenchRepublican, []int{107, 108}, false, []int{0, 5, 6, 12, 13}},
	}
	var dates []*Date
	for _, s := range spans {
		for _, year := range s.years {
			for _, month := range s.months {
				for _, day := range []int{0, 1, 5, 28, 29, 30, 31} {
					if month == 0 && day != 0 {
						continue
					}
					dates = append(dates, &Date{Calendar: s.cal, Year: year, IsBC: s.isBC, Month: month, Day: day})
				}
			}
		}
	}
	return dates
}

func describeDate(d *Date) string {
	era := ""
	if d.IsBC {
		era = " BC"
	}
	return fmt.Sprintf("%s %d-%02d-%02d%s", d.Calendar, d.Year, d.Month, d.Day, era)
}

// TestDate_Compare_TotalOrder checks that Compare is antisymmetric and
// transitive over dates in every calendar it places, invalid days included,
// so sorting with it gives one order whatever calendars the dates mix.
func TestDate_Compare_TotalOrder(t *testing.T) {
	dates := compareOrderDates()
	n := len(dates)
	order := make([][]int, n)
	for i, a := range dates {
		order[i] = make([]int, n)
		for j, b := range dates {
			order[i][j] = a.Compare(b)
		}
	}

	for i := range n {
		for j := range n {
			if order[i][j] != -order[j][i] {
				t.Fatalf("not antisymmetric: Compare(%s, %s) = %d, reversed %d",
					describeDate(dates[i]), describeDate(dates[j]), order[i][j], order[j][i])
			}
		}
	}

	// Dates Bounds places keep the order of their first day, so the order is
	// not trivially consistent (a Compare that always returned 0 would pass
	// the rest).
	for i, a := range dates {
		for j, b := range dates {
			first1, _, ok1 := a.Bounds()
			first2, _, ok2 := b.Bounds()
			if !ok1 || !ok2 {
				continue
			}
			if want := compareInts(first1, first2); order[i][j] != want {
				t.Fatalf("Compare(%s, %s) = %d, want %d by day",
					describeDate(a), describeDate(b), order[i][j], want)
			}
		}
	}

	for i := range n {
		for j := range n {
			ij := order[i][j]
			if ij > 0 {
				continue
			}
			for k := range n {
				jk := order[j][k]
				if jk > 0 {
					continue
				}
				ik := order[i][k]
				strict := ij < 0 || jk < 0
				if ik > 0 || (strict && ik == 0) {
					t.Fatalf("not transitive: %s, %s, %s compare %d, %d, but %d",
						describeDate(dates[i]), describeDate(dates[j]), describeDate(dates[k]), ij, jk, ik)
				}
			}
		}
	}
}
