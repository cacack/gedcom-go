package gedcom

import (
	"errors"
	"math"
	"strings"
	"testing"
	"time"
)

func TestParseDate_ExactDates(t *testing.T) {
	tests := []struct {
		input     string
		wantDay   int
		wantMonth int
		wantYear  int
	}{
		{"25 DEC 2020", 25, 12, 2020},
		{"1 JAN 1900", 1, 1, 1900},
		{"14 FEB 1890", 14, 2, 1890},
		{"31 MAR 2000", 31, 3, 2000},
		{"15 APR 1950", 15, 4, 1950},
		{"1 MAY 1975", 1, 5, 1975},
		{"30 JUN 1985", 30, 6, 1985},
		{"4 JUL 1776", 4, 7, 1776},
		{"15 AUG 2010", 15, 8, 2010},
		{"11 SEP 2001", 11, 9, 2001},
		{"31 OCT 1999", 31, 10, 1999},
		{"11 NOV 1918", 11, 11, 1918},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			date, err := ParseDate(tt.input)
			if err != nil {
				t.Fatalf("ParseDate(%q) error = %v", tt.input, err)
			}

			if date.Day != tt.wantDay {
				t.Errorf("Day = %d, want %d", date.Day, tt.wantDay)
			}
			if date.Month != tt.wantMonth {
				t.Errorf("Month = %d, want %d", date.Month, tt.wantMonth)
			}
			if date.Year != tt.wantYear {
				t.Errorf("Year = %d, want %d", date.Year, tt.wantYear)
			}
			if date.Modifier != ModifierNone {
				t.Errorf("Modifier = %v, want ModifierNone", date.Modifier)
			}
			if date.Calendar != CalendarGregorian {
				t.Errorf("Calendar = %v, want CalendarGregorian", date.Calendar)
			}
			if date.Original != tt.input {
				t.Errorf("Original = %q, want %q", date.Original, tt.input)
			}
		})
	}
}

func TestParseDate_PartialDates(t *testing.T) {
	tests := []struct {
		input     string
		wantDay   int
		wantMonth int
		wantYear  int
	}{
		{"1850", 0, 0, 1850},
		{"2000", 0, 0, 2000},
		{"1920", 0, 0, 1920},
		{"JAN 1900", 0, 1, 1900},
		{"FEB 1802", 0, 2, 1802},
		{"DEC 2020", 0, 12, 2020},
		{"MAR 1950", 0, 3, 1950},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			date, err := ParseDate(tt.input)
			if err != nil {
				t.Fatalf("ParseDate(%q) error = %v", tt.input, err)
			}

			if date.Day != tt.wantDay {
				t.Errorf("Day = %d, want %d", date.Day, tt.wantDay)
			}
			if date.Month != tt.wantMonth {
				t.Errorf("Month = %d, want %d", date.Month, tt.wantMonth)
			}
			if date.Year != tt.wantYear {
				t.Errorf("Year = %d, want %d", date.Year, tt.wantYear)
			}
		})
	}
}

func TestParseDate_CaseInsensitiveMonths(t *testing.T) {
	tests := []string{
		"25 DEC 2020",
		"25 Dec 2020",
		"25 dec 2020",
		"25 dEc 2020",
	}

	for _, input := range tests {
		t.Run(input, func(t *testing.T) {
			date, err := ParseDate(input)
			if err != nil {
				t.Fatalf("ParseDate(%q) error = %v", input, err)
			}

			if date.Month != 12 {
				t.Errorf("Month = %d, want 12", date.Month)
			}
		})
	}
}

func TestParseDate_Modifiers(t *testing.T) {
	tests := []struct {
		input        string
		wantModifier DateModifier
		wantYear     int
	}{
		{"ABT 1850", ModifierAbout, 1850},
		{"CAL 1875", ModifierCalculated, 1875},
		{"EST 1820", ModifierEstimated, 1820},
		{"BEF 1900", ModifierBefore, 1900},
		{"AFT 1850", ModifierAfter, 1850},
		{"ABT 12 MAY 1875", ModifierAbout, 1875},
		{"BEF 15 JUN 1850", ModifierBefore, 1850},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			date, err := ParseDate(tt.input)
			if err != nil {
				t.Fatalf("ParseDate(%q) error = %v", tt.input, err)
			}

			if date.Modifier != tt.wantModifier {
				t.Errorf("Modifier = %v, want %v", date.Modifier, tt.wantModifier)
			}
			if date.Year != tt.wantYear {
				t.Errorf("Year = %d, want %d", date.Year, tt.wantYear)
			}
		})
	}
}

func TestParseDate_Ranges(t *testing.T) {
	tests := []struct {
		input          string
		wantStartYear  int
		wantEndYear    int
		wantStartMonth int
		wantEndMonth   int
		wantStartDay   int
		wantEndDay     int
	}{
		{"BET 1850 AND 1860", 1850, 1860, 0, 0, 0, 0},
		{"BET 1 JAN 1900 AND 31 DEC 1900", 1900, 1900, 1, 12, 1, 31},
		{"BET FEB 1920 AND MAR 1920", 1920, 1920, 2, 3, 0, 0},
		{"BET 1848 AND 1852", 1848, 1852, 0, 0, 0, 0},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			date, err := ParseDate(tt.input)
			if err != nil {
				t.Fatalf("ParseDate(%q) error = %v", tt.input, err)
			}

			if date.Modifier != ModifierBetween {
				t.Errorf("Modifier = %v, want ModifierBetween", date.Modifier)
			}
			if date.Year != tt.wantStartYear {
				t.Errorf("Start Year = %d, want %d", date.Year, tt.wantStartYear)
			}
			if date.Month != tt.wantStartMonth {
				t.Errorf("Start Month = %d, want %d", date.Month, tt.wantStartMonth)
			}
			if date.Day != tt.wantStartDay {
				t.Errorf("Start Day = %d, want %d", date.Day, tt.wantStartDay)
			}

			if date.EndDate == nil {
				t.Fatal("EndDate is nil, want non-nil")
			}
			if date.EndDate.Year != tt.wantEndYear {
				t.Errorf("End Year = %d, want %d", date.EndDate.Year, tt.wantEndYear)
			}
			if date.EndDate.Month != tt.wantEndMonth {
				t.Errorf("End Month = %d, want %d", date.EndDate.Month, tt.wantEndMonth)
			}
			if date.EndDate.Day != tt.wantEndDay {
				t.Errorf("End Day = %d, want %d", date.EndDate.Day, tt.wantEndDay)
			}
		})
	}
}

func TestParseDate_Periods(t *testing.T) {
	tests := []struct {
		input        string
		wantModifier DateModifier
		wantYear     int
		wantEndYear  int
		hasEndDate   bool
	}{
		{"FROM 1880", ModifierFrom, 1880, 0, false},
		{"TO 1920", ModifierTo, 1920, 0, false},
		{"FROM 1880 TO 1920", ModifierFromTo, 1880, 1920, true},
		{"FROM JAN 1900 TO DEC 1905", ModifierFromTo, 1900, 1905, true},
		{"FROM 1 JAN 1900 TO 31 DEC 1910", ModifierFromTo, 1900, 1910, true},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			date, err := ParseDate(tt.input)
			if err != nil {
				t.Fatalf("ParseDate(%q) error = %v", tt.input, err)
			}

			if date.Modifier != tt.wantModifier {
				t.Errorf("Modifier = %v, want %v", date.Modifier, tt.wantModifier)
			}
			if date.Year != tt.wantYear {
				t.Errorf("Year = %d, want %d", date.Year, tt.wantYear)
			}

			if tt.hasEndDate {
				if date.EndDate == nil {
					t.Fatal("EndDate is nil, want non-nil")
				}
				if date.EndDate.Year != tt.wantEndYear {
					t.Errorf("End Year = %d, want %d", date.EndDate.Year, tt.wantEndYear)
				}
			} else if date.EndDate != nil {
				t.Errorf("EndDate is non-nil, want nil")
			}
		})
	}
}

func TestParseDate_WhitespaceTolerance(t *testing.T) {
	tests := []struct {
		input    string
		wantYear int
	}{
		{" 25 DEC 2020 ", 2020},
		{"25  DEC  2020", 2020},
		{"  1850  ", 1850},
		{"ABT  1850", 1850},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			date, err := ParseDate(tt.input)
			if err != nil {
				t.Fatalf("ParseDate(%q) error = %v", tt.input, err)
			}

			if date.Year != tt.wantYear {
				t.Errorf("Year = %d, want %d", date.Year, tt.wantYear)
			}
		})
	}
}

// TestParseDate_EpochOnlyGregorianJulian pins that only the Gregorian and
// Julian calendars take a B.C. epoch, in either calendar form.
func TestParseDate_EpochOnlyGregorianJulian(t *testing.T) {
	for _, s := range []string{"44 BCE", "JULIAN 44 BCE", "@#DJULIAN@ 44 B.C.", "BET 50 BC AND JULIAN 44 BCE"} {
		if d, err := ParseDate(s); err != nil || !d.IsBC {
			t.Errorf("ParseDate(%q) = %+v, %v; want a B.C. date", s, d, err)
		}
	}
	for _, s := range []string{"HEBREW 5000 BCE", "@#DHEBREW@ 1 TSH 5000 B.C.", "FRENCH_R 2 BCE", "ABT @#DFRENCH R@ 2 BC", "BET 1 AND HEBREW 2 BCE"} {
		if _, err := ParseDate(s); !errors.Is(err, ErrInvalidDate) {
			t.Errorf("ParseDate(%q) error = %v, want ErrInvalidDate", s, err)
		}
	}
}

func TestParseDate_CalendarEscapes(t *testing.T) {
	tests := []struct {
		input        string
		wantErr      bool
		wantCalendar Calendar
	}{
		{"@#DGREGORIAN@ 25 DEC 2020", false, CalendarGregorian},
		{"@#DJULIAN@ 25 DEC 1700", false, CalendarJulian},
		{"@#DHEBREW@ 13 CSH 5760", false, CalendarHebrew},
		{"@#DFRENCH R@ 15 VEND 3", false, CalendarFrenchRepublican},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			date, err := ParseDate(tt.input)

			if tt.wantErr {
				if err == nil {
					t.Fatalf("ParseDate(%q) expected error, got nil", tt.input)
				}
			} else {
				if err != nil {
					t.Fatalf("ParseDate(%q) unexpected error = %v", tt.input, err)
				}
				if date.Calendar != tt.wantCalendar {
					t.Errorf("Calendar = %v, want %v", date.Calendar, tt.wantCalendar)
				}
			}
		})
	}
}

func TestParseDate_InvalidDates(t *testing.T) {
	tests := []string{
		"",
		"XYZ 2020",
		"INVALID",
		"25 XYZ 2020",
	}

	for _, input := range tests {
		t.Run(input, func(t *testing.T) {
			_, err := ParseDate(input)
			if err == nil {
				t.Errorf("ParseDate(%q) expected error, got nil", input)
			}
		})
	}
}

// Note: ParseDate does not validate semantic correctness (e.g., day 32, Feb 30).
// That would be handled by a separate validation function in future phases.

func TestDate_Compare(t *testing.T) {
	tests := []struct {
		date1   string
		date2   string
		wantCmp int
	}{
		// Exact dates
		{"25 DEC 2020", "25 DEC 2020", 0},
		{"25 DEC 2020", "26 DEC 2020", -1},
		{"26 DEC 2020", "25 DEC 2020", 1},
		{"25 DEC 2019", "25 DEC 2020", -1},
		{"25 DEC 2020", "25 DEC 2019", 1},

		// Partial dates (year only)
		{"1850", "1850", 0},
		{"1850", "1851", -1},
		{"1851", "1850", 1},

		// Partial dates (month and year) - missing day treated as 1
		{"JAN 1920", "JAN 1920", 0},
		{"JAN 1920", "FEB 1920", -1},
		{"FEB 1920", "JAN 1920", 1},

		// Mix of partial and complete dates
		{"1920", "1 JAN 1920", 0},     // 1920 treated as 1 JAN 1920
		{"JAN 1920", "1 JAN 1920", 0}, // JAN 1920 treated as 1 JAN 1920
		{"1920", "2 JAN 1920", -1},
		{"JAN 1920", "2 JAN 1920", -1},
	}

	for _, tt := range tests {
		t.Run(tt.date1+" vs "+tt.date2, func(t *testing.T) {
			d1, err := ParseDate(tt.date1)
			if err != nil {
				t.Fatalf("ParseDate(%q) error = %v", tt.date1, err)
			}
			d2, err := ParseDate(tt.date2)
			if err != nil {
				t.Fatalf("ParseDate(%q) error = %v", tt.date2, err)
			}

			got := d1.Compare(d2)
			if got != tt.wantCmp {
				t.Errorf("Compare() = %d, want %d", got, tt.wantCmp)
			}
		})
	}
}

func TestDate_ToTime(t *testing.T) {
	tests := []struct {
		input    string
		wantTime time.Time
		wantErr  bool
	}{
		{"25 DEC 2020", time.Date(2020, 12, 25, 0, 0, 0, 0, time.UTC), false},
		{"1 JAN 1900", time.Date(1900, 1, 1, 0, 0, 0, 0, time.UTC), false},
		{"1850", time.Time{}, true},     // Incomplete: no month/day
		{"JAN 1900", time.Time{}, true}, // Incomplete: no day
		// BCE dates use astronomical years (1 BCE = year 0, 44 BCE = year -43)
		{"1 JAN 1 BCE", time.Date(0, 1, 1, 0, 0, 0, 0, time.UTC), false},
		{"15 MAR 44 BCE", time.Date(-43, 3, 15, 0, 0, 0, 0, time.UTC), false},
		{"29 FEB 1 BCE", time.Date(0, 2, 29, 0, 0, 0, 0, time.UTC), false}, // Year 0 is a leap year
		{"29 FEB 2000", time.Date(2000, 2, 29, 0, 0, 0, 0, time.UTC), false},
		// Nonexistent days error instead of rolling over into the next month
		{"31 FEB 1900", time.Time{}, true},
		{"29 FEB 1900", time.Time{}, true},  // Century not divisible by 400
		{"29 FEB 4 BCE", time.Time{}, true}, // Astronomical year -3 is not a leap year
		{"31 APR 2020", time.Time{}, true},
		// A dual date is read in New Style, as Bounds reads it (#1085)
		{"15 FEB 1731/32", time.Date(1732, 2, 15, 0, 0, 0, 0, time.UTC), false},
		{"24 MAR 1731/32", time.Date(1732, 3, 24, 0, 0, 0, 0, time.UTC), false},
		{"25 MAR 1731/32", time.Date(1731, 3, 25, 0, 0, 0, 0, time.UTC), false},
		{"15 DEC 1731/32", time.Date(1731, 12, 15, 0, 0, 0, 0, time.UTC), false},
		{"29 FEB 1731/32", time.Date(1732, 2, 29, 0, 0, 0, 0, time.UTC), false}, // 1732 is a leap year
		{"29 FEB 1699/00", time.Time{}, true},                                   // Gregorian 1700 is not
		{"15 FEB 45/44 BC", time.Date(-43, 2, 15, 0, 0, 0, 0, time.UTC), false},
		// A dual year that does not follow Year leaves no New Style year: Year
		{"15 FEB 1750/53", time.Date(1750, 2, 15, 0, 0, 0, 0, time.UTC), false},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			date, err := ParseDate(tt.input)
			if err != nil {
				t.Fatalf("ParseDate(%q) error = %v", tt.input, err)
			}

			gotTime, err := date.ToTime()
			if tt.wantErr {
				if err == nil {
					t.Errorf("ToTime() expected error, got nil")
				}
			} else {
				if err != nil {
					t.Errorf("ToTime() unexpected error = %v", err)
				}
				if !gotTime.Equal(tt.wantTime) {
					t.Errorf("ToTime() = %v, want %v", gotTime, tt.wantTime)
				}
			}
		})
	}
}

func TestDate_String(t *testing.T) {
	tests := []string{
		"25 DEC 2020",
		"JAN 1900",
		"1850",
		"ABT 1850",
		"BET 1850 AND 1860",
		"FROM 1880 TO 1920",
	}

	for _, input := range tests {
		t.Run(input, func(t *testing.T) {
			date, err := ParseDate(input)
			if err != nil {
				t.Fatalf("ParseDate(%q) error = %v", input, err)
			}

			if date.String() != input {
				t.Errorf("String() = %q, want %q", date.String(), input)
			}
		})
	}
}

func TestCalendar_String(t *testing.T) {
	tests := []struct {
		calendar Calendar
		want     string
	}{
		{CalendarGregorian, "Gregorian"},
		{CalendarJulian, "Julian"},
		{CalendarHebrew, "Hebrew"},
		{CalendarFrenchRepublican, "French Republican"},
		{Calendar(999), "Unknown"}, // Unknown calendar type
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			got := tt.calendar.String()
			if got != tt.want {
				t.Errorf("String() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestDateModifier_String(t *testing.T) {
	tests := []struct {
		modifier DateModifier
		want     string
	}{
		{ModifierNone, ""},
		{ModifierAbout, "ABT"},
		{ModifierCalculated, "CAL"},
		{ModifierEstimated, "EST"},
		{ModifierBefore, "BEF"},
		{ModifierAfter, "AFT"},
		{ModifierBetween, "BET"},
		{ModifierFrom, "FROM"},
		{ModifierTo, "TO"},
		{ModifierFromTo, "FROM TO"},
		{ModifierInterpreted, "INT"},
		{DateModifier(999), "Unknown"}, // Unknown modifier type
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			got := tt.modifier.String()
			if got != tt.want {
				t.Errorf("String() = %q, want %q", got, tt.want)
			}
		})
	}
}

// TestParseDate_RangeErrors tests error cases for date ranges
func TestParseDate_RangeErrors(t *testing.T) {
	tests := []struct {
		input   string
		wantErr string
	}{
		{"BET 1850", "missing AND keyword"},
		{"BET INVALID AND 1860", "invalid start date"},
		{"BET 1850 AND INVALID", "invalid end date"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			_, err := ParseDate(tt.input)
			if err == nil {
				t.Fatalf("ParseDate(%q) expected error, got nil", tt.input)
			}
			if tt.wantErr != "" && !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("Error message = %q, want substring %q", err.Error(), tt.wantErr)
			}
		})
	}
}

// TestParseDate_PeriodErrors tests error cases for date periods
func TestParseDate_PeriodErrors(t *testing.T) {
	tests := []struct {
		input   string
		wantErr string
	}{
		{"FROM INVALID", "invalid"},
		{"TO INVALID", "invalid"},
		{"FROM INVALID TO 1920", "invalid start date"},
		{"FROM 1880 TO INVALID", "invalid end date"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			_, err := ParseDate(tt.input)
			if err == nil {
				t.Fatalf("ParseDate(%q) expected error, got nil", tt.input)
			}
			if tt.wantErr != "" && !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("Error message = %q, want substring %q", err.Error(), tt.wantErr)
			}
		})
	}
}

// TestParseDate_TooManyComponents tests dates with too many components
func TestParseDate_TooManyComponents(t *testing.T) {
	tests := []string{
		"1 2 3 4 5",
		"1 JAN 2020 EXTRA",
	}

	for _, input := range tests {
		t.Run(input, func(t *testing.T) {
			_, err := ParseDate(input)
			if err == nil {
				t.Fatalf("ParseDate(%q) expected error, got nil", input)
			}
			if !strings.Contains(err.Error(), "too many components") {
				t.Errorf("Error message = %q, want substring 'too many components'", err.Error())
			}
		})
	}
}

// TestDate_ToTime_NonGregorian tests ToTime with non-Gregorian calendar
func TestDate_ToTime_NonGregorian(t *testing.T) {
	date := &Date{
		Day:      25,
		Month:    12,
		Year:     1700,
		Calendar: CalendarJulian,
	}

	_, err := date.ToTime()
	if err == nil {
		t.Fatal("ToTime() expected error for Julian calendar, got nil")
	}
	if !strings.Contains(err.Error(), "Gregorian") {
		t.Errorf("Error message = %q, want substring 'Gregorian'", err.Error())
	}
}

// TestDate_Compare_NilDates tests Compare with nil dates
func TestDate_Compare_NilDates(t *testing.T) {
	tests := []struct {
		name    string
		d1      *Date
		d2      *Date
		wantCmp int
	}{
		{"both nil", nil, nil, 0},
		{"first nil", nil, &Date{Year: 2020}, -1},
		{"second nil", &Date{Year: 2020}, nil, 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.d1.Compare(tt.d2)
			if got != tt.wantCmp {
				t.Errorf("Compare() = %d, want %d", got, tt.wantCmp)
			}
		})
	}
}

// TestParseDate_GEDCOM7CalendarKeywords covers #581: GEDCOM 7 names the
// calendar with a bare keyword inside each date production, where 5.5.x used
// an @#D escape. Keywords are case-sensitive per the 7.0 grammar.
func TestParseDate_GEDCOM7CalendarKeywords(t *testing.T) {
	tests := []struct {
		input       string
		wantCal     Calendar
		wantDay     int
		wantMonth   int
		wantYear    int
		wantMod     DateModifier
		wantEndCal  Calendar
		wantEndYear int
		wantBC      bool
	}{
		{input: "GREGORIAN 1 JAN 1900", wantCal: CalendarGregorian, wantDay: 1, wantMonth: 1, wantYear: 1900},
		{input: "JULIAN 1 JAN 1750", wantCal: CalendarJulian, wantDay: 1, wantMonth: 1, wantYear: 1750},
		{input: "HEBREW 1 TSH 5785", wantCal: CalendarHebrew, wantDay: 1, wantMonth: 1, wantYear: 5785},
		{input: "FRENCH_R 1 VEND 1", wantCal: CalendarFrenchRepublican, wantDay: 1, wantMonth: 1, wantYear: 1},
		{input: "JULIAN 44 BCE", wantCal: CalendarJulian, wantYear: 44, wantBC: true},
		{input: "ABT JULIAN MAR 1066", wantCal: CalendarJulian, wantMonth: 3, wantYear: 1066, wantMod: ModifierAbout},
		{
			input: "BET JULIAN 1 JAN 1700 AND GREGORIAN 1 JAN 1800", wantCal: CalendarJulian,
			wantDay: 1, wantMonth: 1, wantYear: 1700, wantMod: ModifierBetween,
			wantEndCal: CalendarGregorian, wantEndYear: 1800,
		},
		{
			input: "FROM HEBREW 1 TSH 5785 TO HEBREW 1 NSN 5785", wantCal: CalendarHebrew,
			wantDay: 1, wantMonth: 1, wantYear: 5785, wantMod: ModifierFromTo,
			wantEndCal: CalendarHebrew, wantEndYear: 5785,
		},
		{
			// A calendar applies only to the date it precedes (#965), so the
			// unmarked second date is Gregorian.
			input: "BET JULIAN 1 JAN 1700 AND 1 JAN 1800", wantCal: CalendarJulian,
			wantDay: 1, wantMonth: 1, wantYear: 1700, wantMod: ModifierBetween,
			wantEndCal: CalendarGregorian, wantEndYear: 1800,
		},
		{
			input: "FROM JULIAN 1 JAN 1700 TO 1 JAN 1800", wantCal: CalendarJulian,
			wantDay: 1, wantMonth: 1, wantYear: 1700, wantMod: ModifierFromTo,
			wantEndCal: CalendarGregorian, wantEndYear: 1800,
		},
		{
			// JAN is not a Hebrew month, so the Gregorian end now parses.
			input: "BET HEBREW 1 TSH 5000 AND 1 JAN 2000", wantCal: CalendarHebrew,
			wantDay: 1, wantMonth: 1, wantYear: 5000, wantMod: ModifierBetween,
			wantEndCal: CalendarGregorian, wantEndYear: 2000,
		},
		{
			input: "BET JULIAN 1 JAN 1700 AND JULIAN 1 JAN 1800", wantCal: CalendarJulian,
			wantDay: 1, wantMonth: 1, wantYear: 1700, wantMod: ModifierBetween,
			wantEndCal: CalendarJulian, wantEndYear: 1800,
		},
		{
			input: "FROM GREGORIAN 1 JAN 1700 TO FRENCH_R 1 VEND 1", wantCal: CalendarGregorian,
			wantDay: 1, wantMonth: 1, wantYear: 1700, wantMod: ModifierFromTo,
			wantEndCal: CalendarFrenchRepublican, wantEndYear: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			date, err := ParseDate(tt.input)
			if err != nil {
				t.Fatalf("ParseDate(%q) unexpected error = %v", tt.input, err)
			}
			if date.Calendar != tt.wantCal || date.Day != tt.wantDay || date.Month != tt.wantMonth ||
				date.Year != tt.wantYear || date.Modifier != tt.wantMod || date.IsBC != tt.wantBC {
				t.Errorf("ParseDate(%q) = %+v", tt.input, date)
			}
			if tt.wantEndYear != 0 {
				if date.EndDate == nil {
					t.Fatal("EndDate = nil")
				}
				if date.EndDate.Calendar != tt.wantEndCal || date.EndDate.Year != tt.wantEndYear {
					t.Errorf("EndDate = %+v, want calendar %v year %d", date.EndDate, tt.wantEndCal, tt.wantEndYear)
				}
			}
		})
	}

	// Lowercase or misspelled keywords are not GEDCOM 7 calendars and stay invalid.
	// A bare keyword has no date to parse.
	for _, input := range []string{"julian 1 JAN 1750", "Gregorian 1 JAN 1900", "FRENCH R 1 VEND 1", "JULIAN"} {
		if _, err := ParseDate(input); err == nil {
			t.Errorf("ParseDate(%q) expected error, got nil", input)
		}
	}
}

// TestParseDate_CalendarEscapeEdgeCases tests edge cases for calendar escape parsing
func TestParseDate_CalendarEscapeEdgeCases(t *testing.T) {
	tests := []struct {
		input   string
		wantErr bool
	}{
		{"@#D", true},                     // Missing closing @
		{"@#DUNKNOWN@ 25 DEC 2020", true}, // Unknown calendar (treated as no escape, then invalid)
		{"@#D@ 25 DEC 2020", true},        // Empty calendar name
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			_, err := ParseDate(tt.input)
			if tt.wantErr && err == nil {
				t.Fatalf("ParseDate(%q) expected error, got nil", tt.input)
			}
		})
	}
}

// TestParseDate_CaseInsensitiveModifiers tests that modifiers are case-insensitive
func TestParseDate_CaseInsensitiveModifiers(t *testing.T) {
	tests := []struct {
		input        string
		wantModifier DateModifier
	}{
		{"abt 1850", ModifierAbout},
		{"Abt 1850", ModifierAbout},
		{"ABT 1850", ModifierAbout},
		{"bef 1900", ModifierBefore},
		{"aft 1850", ModifierAfter},
		{"cal 1875", ModifierCalculated},
		{"est 1820", ModifierEstimated},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			date, err := ParseDate(tt.input)
			if err != nil {
				t.Fatalf("ParseDate(%q) error = %v", tt.input, err)
			}
			if date.Modifier != tt.wantModifier {
				t.Errorf("Modifier = %v, want %v", date.Modifier, tt.wantModifier)
			}
		})
	}
}

// TestParseDate_InvalidDayNumbers tests dates with invalid day numbers (syntactically valid, but semantically questionable)
func TestParseDate_InvalidDayNumbers(t *testing.T) {
	// Note: The parser does not validate semantic correctness (e.g., Feb 30, day 32)
	// These are syntactically valid and will parse successfully
	tests := []string{
		"32 JAN 2020", // Day 32 doesn't exist
		"40 DEC 2020", // Day 40 doesn't exist
		"99 MAR 2020", // Day 99 doesn't exist
	}

	for _, input := range tests {
		t.Run(input, func(t *testing.T) {
			date, err := ParseDate(input)
			if err != nil {
				t.Fatalf("ParseDate(%q) error = %v (parser doesn't validate semantic correctness)", input, err)
			}
			// Just verify it parsed, even though the date is semantically invalid
			if date.Day == 0 {
				t.Errorf("Day = 0, expected non-zero value")
			}
		})
	}
}

// TestDate_ToTime_IncompleteDates tests ToTime with incomplete dates (missing year, month, or day)
func TestDate_ToTime_IncompleteDates(t *testing.T) {
	tests := []struct {
		name    string
		date    *Date
		wantErr string
	}{
		{
			name:    "missing year",
			date:    &Date{Day: 25, Month: 12, Year: 0, Calendar: CalendarGregorian},
			wantErr: "year is missing",
		},
		{
			name:    "missing month",
			date:    &Date{Day: 25, Month: 0, Year: 2020, Calendar: CalendarGregorian},
			wantErr: "month is missing",
		},
		{
			name:    "missing day",
			date:    &Date{Day: 0, Month: 12, Year: 2020, Calendar: CalendarGregorian},
			wantErr: "day is missing",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := tt.date.ToTime()
			if err == nil {
				t.Fatal("ToTime() expected error, got nil")
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("Error message = %q, want substring %q", err.Error(), tt.wantErr)
			}
		})
	}
}

// TestParseDate_InvalidYear tests dates with invalid year values
func TestParseDate_InvalidYear(t *testing.T) {
	tests := []string{
		"ABC",       // Invalid year only
		"JAN ABC",   // Invalid year with month
		"1 JAN ABC", // Invalid year with day and month
	}

	for _, input := range tests {
		t.Run(input, func(t *testing.T) {
			_, err := ParseDate(input)
			if err == nil {
				t.Fatalf("ParseDate(%q) expected error, got nil", input)
			}
			if !strings.Contains(err.Error(), "invalid year") {
				t.Errorf("Error message = %q, want substring 'invalid year'", err.Error())
			}
		})
	}
}

// TestParseDate_InvalidDay tests dates with invalid day values
func TestParseDate_InvalidDay(t *testing.T) {
	tests := []string{
		"ABC JAN 2020", // Invalid day
	}

	for _, input := range tests {
		t.Run(input, func(t *testing.T) {
			_, err := ParseDate(input)
			if err == nil {
				t.Fatalf("ParseDate(%q) expected error, got nil", input)
			}
			if !strings.Contains(err.Error(), "invalid day") {
				t.Errorf("Error message = %q, want substring 'invalid day'", err.Error())
			}
		})
	}
}

// TestParseDate_ModifierWithoutDate tests modifiers with no date following
func TestParseDate_ModifierWithoutDate(t *testing.T) {
	tests := []string{
		"ABT",
		"BEF",
		"AFT",
		"CAL",
		"EST",
	}

	for _, input := range tests {
		t.Run(input, func(t *testing.T) {
			_, err := ParseDate(input)
			if err == nil {
				t.Fatalf("ParseDate(%q) expected error for modifier without date, got nil", input)
			}
		})
	}
}

// TestParseDate_CalendarWithoutDate tests calendar escape with no date following
func TestParseDate_CalendarWithoutDate(t *testing.T) {
	_, err := ParseDate("@#DGREGORIAN@")
	if err == nil {
		t.Fatal("ParseDate('@#DGREGORIAN@') expected error for calendar without date, got nil")
	}
}

// TestParseDate_CalendarWithWhitespaceOnly tests calendar escape with only whitespace following
func TestParseDate_CalendarWithWhitespaceOnly(t *testing.T) {
	_, err := ParseDate("@#DGREGORIAN@   ")
	if err == nil {
		t.Fatal("ParseDate('@#DGREGORIAN@   ') expected error for calendar with whitespace only, got nil")
	}
}

// TestDate_Validate tests date validation
func TestDate_Validate(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
		errMsg  string
	}{
		// Valid dates
		{"valid complete date", "25 DEC 2020", false, ""},
		{"valid leap year", "29 FEB 2000", false, ""},
		{"valid leap year 2", "29 FEB 2020", false, ""},
		{"valid Jan 31", "31 JAN 2020", false, ""},
		{"valid Mar 31", "31 MAR 2020", false, ""},
		{"valid May 31", "31 MAY 2020", false, ""},
		{"valid Jul 31", "31 JUL 2020", false, ""},
		{"valid Aug 31", "31 AUG 2020", false, ""},
		{"valid Oct 31", "31 OCT 2020", false, ""},
		{"valid Dec 31", "31 DEC 2020", false, ""},

		// Partial dates (should not error)
		{"partial year only", "1850", false, ""},
		{"partial month year", "JAN 1900", false, ""},

		// Invalid dates - day overflow
		{"invalid Feb 30", "30 FEB 2023", true, "February has 28 days"},
		{"invalid Feb 29 non-leap", "29 FEB 1900", true, "February has 28 days"},
		{"invalid Jun 31", "31 JUN 2020", true, "June has 30 days"},
		{"invalid Apr 31", "31 APR 2020", true, "April has 30 days"},
		{"invalid Sep 31", "31 SEP 2020", true, "September has 30 days"},
		{"invalid Nov 31", "31 NOV 2020", true, "November has 30 days"},

		// BCE dates use astronomical years (1 BCE = 0, 4 BCE = -3)
		{"valid Feb 29 1 BCE", "29 FEB 1 BCE", false, ""},
		{"invalid Feb 29 4 BCE", "29 FEB 4 BCE", true, "February has 28 days in 4"},
		{"valid Feb 29 5 BCE", "29 FEB 5 BCE", false, ""},

		// Ranges and periods validate both endpoints
		{"valid range", "BET 1 JAN 1900 AND 28 FEB 1901", false, ""},
		{"invalid range end", "BET 1 JAN 1900 AND 31 FEB 1901", true, "invalid end date"},
		{"invalid period end", "FROM 1 JAN 1900 TO 31 FEB 1901", true, "invalid end date"},
		{"invalid range end with partial start", "BET 1900 AND 31 FEB 1901", true, "February has 28 days in 1901"},
		{"invalid range start", "BET 31 FEB 1900 AND 1 JAN 1901", true, "February has 28 days in 1900"},

		// A dual year must be the year following the primary year
		{"valid dual year", "1750/51", false, ""},
		{"valid dual year across century", "1 JAN 1699/00", false, ""},
		{"valid dual year BC", "21 FEB 45/44 BC", false, ""},
		{"dual year 2-digit not following", "1750/53", true, "dual year 1753 does not follow 1750"},
		{"dual year 4-digit not following", "1750/1749", true, "dual year 1749 does not follow 1750"},
		{"dual year BC not following", "45/46 BC", true, "dual year 46 does not follow 45"},
		{"dual year not following in range end", "BET 1750/51 AND 1760/53", true, "invalid end date"},
		{"dual year BC suffix with no earlier year", "100/00 BC", true, "dual year 100 does not follow 100"},
		{"dual year checked on non-Gregorian partial", "@#DJULIAN@ MAR 1750/53", true, "dual year 1753 does not follow 1750"},
		{"dual year checked before day", "31 FEB 1750/53", true, "dual year 1753 does not follow 1750"},
		// A dual date's day is checked in its New Style year (#1085)
		{"dual date leap day in New Style year", "29 FEB 1723/24", false, ""},
		{"dual date leap day not in New Style year", "29 FEB 1722/23", true, "February has 28 days in 1723"},
		{"dual date leap day in Gregorian 1700", "29 FEB 1699/00", true, "February has 28 days in 1700"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			date, err := ParseDate(tt.input)
			if err != nil {
				t.Fatalf("ParseDate(%q) error = %v", tt.input, err)
			}

			err = date.Validate()
			if tt.wantErr {
				if err == nil {
					t.Errorf("Validate() expected error, got nil")
				} else if tt.errMsg != "" && !strings.Contains(err.Error(), tt.errMsg) {
					t.Errorf("Validate() error = %q, want substring %q", err.Error(), tt.errMsg)
				}
			} else {
				if err != nil {
					t.Errorf("Validate() unexpected error = %v", err)
				}
			}
		})
	}
}

// TestParseDate_DualDating tests dual year format parsing
func TestParseDate_DualDating(t *testing.T) {
	tests := []struct {
		name         string
		input        string
		wantYear     int
		wantDualYear int
		wantMonth    int
		wantDay      int
	}{
		{"dual year 2-digit", "21 FEB 1750/51", 1750, 1751, 2, 21},
		{"dual year 4-digit", "21 FEB 1750/1751", 1750, 1751, 2, 21},
		{"dual year month only", "FEB 1750/51", 1750, 1751, 2, 0},
		{"dual year only", "1750/51", 1750, 1751, 0, 0},
		{"dual year 2-digit 1600s", "15 MAR 1640/41", 1640, 1641, 3, 15},
		{"dual year 4-digit 1600s", "15 MAR 1640/1641", 1640, 1641, 3, 15},
		{"dual year 2-digit decade", "1709/10", 1709, 1710, 0, 0},
		{"dual year 2-digit crosses century", "1699/00", 1699, 1700, 0, 0},
		{"dual year 2-digit crosses century full date", "1 JAN 1699/00", 1699, 1700, 1, 1},
		{"dual year 2-digit crosses 1600", "1599/00", 1599, 1600, 0, 0},
		{"dual year 4-digit crosses century", "1799/1800", 1799, 1800, 0, 0},
		{"dual year 1-digit crosses decade", "1759/0", 1759, 1760, 0, 0},
		// A suffix that is not the following year is kept as written (resolved
		// forward for two digits) and reported by Validate, not ParseDate.
		{"dual year 2-digit not following", "1750/53", 1750, 1753, 0, 0},
		{"dual year 4-digit not following", "1750/1749", 1750, 1749, 0, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			date, err := ParseDate(tt.input)
			if err != nil {
				t.Fatalf("ParseDate(%q) error = %v", tt.input, err)
			}

			if date.Year != tt.wantYear {
				t.Errorf("Year = %d, want %d", date.Year, tt.wantYear)
			}
			if date.DualYear != tt.wantDualYear {
				t.Errorf("DualYear = %d, want %d", date.DualYear, tt.wantDualYear)
			}
			if date.Month != tt.wantMonth {
				t.Errorf("Month = %d, want %d", date.Month, tt.wantMonth)
			}
			if date.Day != tt.wantDay {
				t.Errorf("Day = %d, want %d", date.Day, tt.wantDay)
			}
		})
	}
}

// TestParseDate_BCDates tests B.C./BCE date parsing
func TestParseDate_BCDates(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		wantYear  int
		wantMonth int
		wantDay   int
		wantIsBC  bool
	}{
		{"BC uppercase", "44 BC", 44, 0, 0, true},
		{"BC with periods", "44 B.C.", 44, 0, 0, true},
		{"BCE uppercase", "44 BCE", 44, 0, 0, true},
		{"BCE with periods", "44 B.C.E.", 44, 0, 0, true},
		{"BC lowercase", "44 bc", 44, 0, 0, true},
		{"BC mixed case", "44 Bc", 44, 0, 0, true},
		{"BC with month", "JAN 100 BC", 100, 1, 0, true},
		{"BC with day and month", "15 MAR 44 BC", 44, 3, 15, true},
		{"BCE with month", "JAN 500 BCE", 500, 1, 0, true},
		{"regular AD date", "2020", 2020, 0, 0, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			date, err := ParseDate(tt.input)
			if err != nil {
				t.Fatalf("ParseDate(%q) error = %v", tt.input, err)
			}

			if date.Year != tt.wantYear {
				t.Errorf("Year = %d, want %d", date.Year, tt.wantYear)
			}
			if date.Month != tt.wantMonth {
				t.Errorf("Month = %d, want %d", date.Month, tt.wantMonth)
			}
			if date.Day != tt.wantDay {
				t.Errorf("Day = %d, want %d", date.Day, tt.wantDay)
			}
			if date.IsBC != tt.wantIsBC {
				t.Errorf("IsBC = %v, want %v", date.IsBC, tt.wantIsBC)
			}
		})
	}
}

// TestDate_Compare_BCDates tests comparison of B.C. dates
func TestDate_Compare_BCDates(t *testing.T) {
	tests := []struct {
		date1   string
		date2   string
		wantCmp int
	}{
		// BC vs AD
		{"100 BC", "2020", -1},
		{"2020", "100 BC", 1},

		// BC vs BC (remember: 100 BC > 200 BC in time)
		{"100 BC", "100 BC", 0},
		{"100 BC", "200 BC", 1},  // 100 BC is later (closer to present)
		{"200 BC", "100 BC", -1}, // 200 BC is earlier
		{"44 BC", "100 BC", 1},   // 44 BC is later
		{"500 BC", "44 BC", -1},  // 500 BC is earlier

		// BC dates with months
		{"JAN 100 BC", "FEB 100 BC", -1},
		{"FEB 100 BC", "JAN 100 BC", 1},

		// BC dates with days
		{"15 MAR 44 BC", "15 MAR 44 BC", 0},
		{"14 MAR 44 BC", "15 MAR 44 BC", -1},
		{"16 MAR 44 BC", "15 MAR 44 BC", 1},
	}

	for _, tt := range tests {
		t.Run(tt.date1+" vs "+tt.date2, func(t *testing.T) {
			d1, err := ParseDate(tt.date1)
			if err != nil {
				t.Fatalf("ParseDate(%q) error = %v", tt.date1, err)
			}
			d2, err := ParseDate(tt.date2)
			if err != nil {
				t.Fatalf("ParseDate(%q) error = %v", tt.date2, err)
			}

			got := d1.Compare(d2)
			if got != tt.wantCmp {
				t.Errorf("Compare() = %d, want %d", got, tt.wantCmp)
			}
		})
	}
}

// TestParseDate_Phrases tests date phrase parsing
func TestParseDate_Phrases(t *testing.T) {
	tests := []struct {
		name         string
		input        string
		wantPhrase   string
		wantIsPhrase bool
	}{
		{"simple phrase", "(unknown)", "unknown", true},
		{"phrase with spaces", "(about 1850)", "about 1850", true},
		{"phrase with text", "(before the war)", "before the war", true},
		{"phrase empty", "()", "", true},
		{"phrase with punctuation", "(c. 1850)", "c. 1850", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			date, err := ParseDate(tt.input)
			if err != nil {
				t.Fatalf("ParseDate(%q) error = %v", tt.input, err)
			}

			if date.IsPhrase != tt.wantIsPhrase {
				t.Errorf("IsPhrase = %v, want %v", date.IsPhrase, tt.wantIsPhrase)
			}
			if date.Phrase != tt.wantPhrase {
				t.Errorf("Phrase = %q, want %q", date.Phrase, tt.wantPhrase)
			}
			// Phrase dates should have no date components
			if date.Year != 0 || date.Month != 0 || date.Day != 0 {
				t.Errorf("Phrase date has non-zero date components: Year=%d, Month=%d, Day=%d",
					date.Year, date.Month, date.Day)
			}
		})
	}
}

// TestParseDate_PhraseNotParsed tests that phrase content is not parsed
func TestParseDate_PhraseNotParsed(t *testing.T) {
	// A phrase that looks like a date should not be parsed as a date
	date, err := ParseDate("(25 DEC 2020)")
	if err != nil {
		t.Fatalf("ParseDate error = %v", err)
	}

	if !date.IsPhrase {
		t.Error("IsPhrase = false, want true")
	}
	if date.Phrase != "25 DEC 2020" {
		t.Errorf("Phrase = %q, want %q", date.Phrase, "25 DEC 2020")
	}
	// Should not have parsed the date inside
	if date.Year != 0 || date.Month != 0 || date.Day != 0 {
		t.Errorf("Phrase should not be parsed: Year=%d, Month=%d, Day=%d",
			date.Year, date.Month, date.Day)
	}
}

// TestParseDate_InvalidDualYear tests invalid dual year formats
func TestParseDate_InvalidDualYear(t *testing.T) {
	tests := []string{
		"1750/51/52", // Too many parts
		"1750/ABC",   // Invalid secondary year
		"ABC/51",     // Invalid primary year
	}

	for _, input := range tests {
		t.Run(input, func(t *testing.T) {
			_, err := ParseDate(input)
			if err == nil {
				t.Errorf("ParseDate(%q) expected error, got nil", input)
			}
		})
	}
}

// TestParseDate_BCWithModifier tests B.C. dates with modifiers
func TestParseDate_BCWithModifier(t *testing.T) {
	tests := []struct {
		name         string
		input        string
		wantModifier DateModifier
		wantYear     int
		wantIsBC     bool
	}{
		{"ABT with BC", "ABT 100 BC", ModifierAbout, 100, true},
		{"BEF with BC", "BEF 44 BC", ModifierBefore, 44, true},
		{"AFT with BCE", "AFT 500 BCE", ModifierAfter, 500, true},
		{"CAL with BC", "CAL 200 B.C.", ModifierCalculated, 200, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			date, err := ParseDate(tt.input)
			if err != nil {
				t.Fatalf("ParseDate(%q) error = %v", tt.input, err)
			}

			if date.Modifier != tt.wantModifier {
				t.Errorf("Modifier = %v, want %v", date.Modifier, tt.wantModifier)
			}
			if date.Year != tt.wantYear {
				t.Errorf("Year = %d, want %d", date.Year, tt.wantYear)
			}
			if date.IsBC != tt.wantIsBC {
				t.Errorf("IsBC = %v, want %v", date.IsBC, tt.wantIsBC)
			}
		})
	}
}

// TestParseDate_DualYearWithBC tests dual dating with B.C. dates
func TestParseDate_DualYearWithBC(t *testing.T) {
	date, err := ParseDate("21 FEB 45/44 BC")
	if err != nil {
		t.Fatalf("ParseDate error = %v", err)
	}

	if date.Year != 45 {
		t.Errorf("Year = %d, want 45", date.Year)
	}
	if date.DualYear != 44 {
		t.Errorf("DualYear = %d, want 44", date.DualYear)
	}
	if !date.IsBC {
		t.Error("IsBC = false, want true")
	}
}

// TestParseDate_DualYearWithBC_Suffix tests that a two-digit dual suffix on a
// B.C. date resolves to the following year, which is the smaller number.
func TestParseDate_DualYearWithBC_Suffix(t *testing.T) {
	tests := []struct {
		input        string
		wantYear     int
		wantDualYear int
	}{
		{"45/44 BC", 45, 44},
		{"100/99 BC", 100, 99},
		{"101/00 BC", 101, 100},
		{"145/44 BC", 145, 144},
		{"45/0044 BC", 45, 44},
		// No year above 0 ends in the suffix, so primary's leading digits are
		// kept (not 0, which would read as no dual year) and Validate reports it.
		{"100/00 BC", 100, 100},
		{"10/0 BC", 10, 10},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			date, err := ParseDate(tt.input)
			if err != nil {
				t.Fatalf("ParseDate(%q) error = %v", tt.input, err)
			}
			if date.Year != tt.wantYear || date.DualYear != tt.wantDualYear || !date.IsBC {
				t.Errorf("Year, DualYear, IsBC = %d, %d, %v, want %d, %d, true",
					date.Year, date.DualYear, date.IsBC, tt.wantYear, tt.wantDualYear)
			}
		})
	}
}

// TestDate_Validate_PartialSkipsDay pins the contract validator.endpointError
// relies on: clearing Day leaves only the dual-year check.
func TestDate_Validate_PartialSkipsDay(t *testing.T) {
	full := &Date{Calendar: CalendarGregorian, Year: 1723, DualYear: 1724, Month: 2, Day: 30}
	if err := full.Validate(); err == nil {
		t.Fatal("30 FEB 1723/24 should fail the Gregorian day check")
	}
	partial := *full
	partial.Day = 0
	if err := partial.Validate(); err != nil {
		t.Errorf("Validate() with Day cleared = %v, want nil", err)
	}
	partial.DualYear = 1725
	if err := partial.Validate(); err == nil {
		t.Error("Validate() with Day cleared should still report dual year 1725")
	}
}

// TestDate_ToGregorian_DualYearCleared pins that ToGregorian reads a dual date
// in its New Style year and clears DualYear, so the result passes Validate and
// orders as the source does (#631).
func TestDate_ToGregorian_DualYearCleared(t *testing.T) {
	tests := []struct {
		input                  string
		wantYear, wantM, wantD int
	}{
		{"@#DJULIAN@ 25 DEC 1750/51", 1751, 1, 5},
		{"@#DJULIAN@ 11 FEB 1731/32", 1732, 2, 22},
		{"@#DJULIAN@ FEB 1731/32", 1732, 2, 0},
		{"@#DJULIAN@ 1750/51", 1750, 0, 0},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			date, err := ParseDate(tt.input)
			if err != nil {
				t.Fatalf("ParseDate error = %v", err)
			}
			if err := date.Validate(); err != nil {
				t.Fatalf("Validate() on source = %v, want nil", err)
			}
			greg, err := date.ToGregorian()
			if err != nil {
				t.Fatalf("ToGregorian error = %v", err)
			}
			if greg.Year != tt.wantYear || greg.Month != tt.wantM || greg.Day != tt.wantD || greg.DualYear != 0 {
				t.Errorf("Year, Month, Day, DualYear = %d, %d, %d, %d, want %d, %d, %d, 0",
					greg.Year, greg.Month, greg.Day, greg.DualYear, tt.wantYear, tt.wantM, tt.wantD)
			}
			if err := greg.Validate(); err != nil {
				t.Errorf("Validate() on converted date = %v, want nil", err)
			}
		})
	}
}

// TestDate_ToGregorian_DualYearUnknownNewStyle pins that a dual date whose New
// Style year is unknown, including a non-Julian one, converts from Year and
// still loses DualYear, even an invalid one only the source reports (#631).
func TestDate_ToGregorian_DualYearUnknownNewStyle(t *testing.T) {
	tests := []struct {
		input       string
		wantYear    int
		sourceValid bool
	}{
		{"@#DJULIAN@ MAR 1731/32", 1731, true},
		{"@#DJULIAN@ 5 JUN 1750/53", 1750, false},
		{"@#DHEBREW@ 1 TSH 5660/61", 1899, true},
		{"@#DFRENCH R@ 1 VEND 5/6", 1796, true},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			date, err := ParseDate(tt.input)
			if err != nil {
				t.Fatalf("ParseDate error = %v", err)
			}
			if err := date.Validate(); (err == nil) != tt.sourceValid {
				t.Fatalf("Validate() on source = %v, want valid %v", err, tt.sourceValid)
			}
			greg, err := date.ToGregorian()
			if err != nil {
				t.Fatalf("ToGregorian error = %v", err)
			}
			if greg.Year != tt.wantYear || greg.DualYear != 0 {
				t.Errorf("Year, DualYear = %d, %d, want %d, 0", greg.Year, greg.DualYear, tt.wantYear)
			}
			if err := greg.Validate(); err != nil {
				t.Errorf("Validate() on converted date = %v, want nil", err)
			}
		})
	}
}

// TestDate_ToGregorian_DualYearOrdering checks that converting a dual date
// leaves its Bounds and Compare ordering against other dates unchanged.
func TestDate_ToGregorian_DualYearOrdering(t *testing.T) {
	others := []string{"1 DEC 1731", "20 FEB 1732", "1 MAR 1732", "1 JAN 1751", "10 JAN 1751"}
	for _, input := range []string{"@#DJULIAN@ 25 DEC 1750/51", "@#DJULIAN@ 11 FEB 1731/32"} {
		t.Run(input, func(t *testing.T) {
			date, err := ParseDate(input)
			if err != nil {
				t.Fatalf("ParseDate error = %v", err)
			}
			greg, err := date.ToGregorian()
			if err != nil {
				t.Fatalf("ToGregorian error = %v", err)
			}
			if c := date.Compare(greg); c != 0 {
				t.Errorf("Compare(source, converted) = %d, want 0", c)
			}
			e1, l1, ok1 := date.Bounds()
			e2, l2, ok2 := greg.Bounds()
			if e1 != e2 || l1 != l2 || ok1 != ok2 {
				t.Errorf("Bounds converted = %d, %d, %v, want %d, %d, %v", e2, l2, ok2, e1, l1, ok1)
			}
			for _, o := range others {
				other, err := ParseDate(o)
				if err != nil {
					t.Fatalf("ParseDate(%q) error = %v", o, err)
				}
				if before, after := date.Compare(other), greg.Compare(other); before != after {
					t.Errorf("Compare with %q = %d after conversion, want %d", o, after, before)
				}
			}
		})
	}
}

// TestDate_ToGregorian_GregorianDualYearKept pins that a date already in the
// Gregorian calendar is returned as a copy, its DualYear unchanged.
func TestDate_ToGregorian_GregorianDualYearKept(t *testing.T) {
	date, err := ParseDate("11 FEB 1731/32")
	if err != nil {
		t.Fatalf("ParseDate error = %v", err)
	}
	greg, err := date.ToGregorian()
	if err != nil {
		t.Fatalf("ToGregorian error = %v", err)
	}
	if greg.Year != 1731 || greg.DualYear != 1732 {
		t.Errorf("Year, DualYear = %d, %d, want 1731, 1732", greg.Year, greg.DualYear)
	}
}

// TestDate_Validate_NonGregorian pins issue #727: Julian, Hebrew and French
// Republican days the calendar does not have fail Validate with an error
// naming the date and calendar, and ToGregorian refuses them instead of
// rolling them over; the days next to them still pass and convert.
func TestDate_Validate_NonGregorian(t *testing.T) {
	invalid := []struct {
		value, want string
	}{
		{"@#DJULIAN@ 30 FEB 1700", "30 FEB 1700 does not exist on the Julian calendar"},
		{"JULIAN 30 FEB 1700", "30 FEB 1700 does not exist on the Julian calendar"},
		{"@#DJULIAN@ 29 FEB 1723", "29 FEB 1723 does not exist on the Julian calendar"},
		{"@#DJULIAN@ 31 FEB 1900", "31 FEB 1900 does not exist on the Julian calendar"},
		{"@#DJULIAN@ 30 FEB 1723/24", "30 FEB 1723/1724 does not exist on the Julian calendar"},
		{"@#DJULIAN@ 29 FEB 2 BC", "29 FEB 2 BCE does not exist on the Julian calendar"},
		{"@#DHEBREW@ 30 ADR 5785", "30 ADR 5785 does not exist on the Hebrew calendar"},
		{"@#DHEBREW@ 1 ADS 5785", "1 ADS 5785 does not exist on the Hebrew calendar"},
		{"@#DFRENCH R@ 31 VEND 8", "31 VEND 8 does not exist on the French Republican calendar"},
		{"@#DFRENCH R@ 6 COMP 5", "6 COMP 5 does not exist on the French Republican calendar"},
		{"BET @#DJULIAN@ 1 JAN 1700 AND @#DJULIAN@ 30 FEB 1700", "invalid date: 30 FEB 1700 does not exist on the Julian calendar"},
	}
	for _, tt := range invalid {
		t.Run(tt.value, func(t *testing.T) {
			date, err := ParseDate(tt.value)
			if err != nil {
				t.Fatalf("ParseDate error = %v", err)
			}
			if err := date.Validate(); err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("Validate() = %v, want error containing %q", err, tt.want)
			}
			if greg, err := date.ToGregorian(); err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("ToGregorian() = %+v, %v, want error containing %q", greg, err, tt.want)
			}
			if _, err := date.ToTime(); err == nil {
				t.Error("ToTime() error = nil, want an error")
			}
		})
	}

	valid := []struct {
		value                  string
		wantYear, wantM, wantD int
	}{
		{"@#DJULIAN@ 29 FEB 1700", 1700, 3, 11},
		{"@#DJULIAN@ 29 FEB 1723/24", 1724, 3, 11},
		{"@#DHEBREW@ 29 ADR 5785", 2025, 3, 29},
		{"@#DHEBREW@ 1 ADS 5784", 2024, 3, 11},
		// Years 1-3 avoid the sextile-year question of #720.
		{"@#DFRENCH R@ 30 VEND 1", 1792, 10, 21},
		{"@#DFRENCH R@ 5 COMP 3", 1795, 9, 21},
	}
	for _, tt := range valid {
		t.Run(tt.value, func(t *testing.T) {
			date, err := ParseDate(tt.value)
			if err != nil {
				t.Fatalf("ParseDate error = %v", err)
			}
			if err := date.Validate(); err != nil {
				t.Errorf("Validate() = %v, want nil", err)
			}
			greg, err := date.ToGregorian()
			if err != nil {
				t.Fatalf("ToGregorian() error = %v", err)
			}
			if greg.Year != tt.wantYear || greg.Month != tt.wantM || greg.Day != tt.wantD {
				t.Errorf("ToGregorian() = %d-%d-%d, want %d-%d-%d", greg.Year, greg.Month, greg.Day, tt.wantYear, tt.wantM, tt.wantD)
			}
		})
	}

	// A hand-built Julian date with a month the calendar lacks fails too.
	date := &Date{Day: 1, Month: 13, Year: 2020, Calendar: CalendarJulian}
	if err := date.Validate(); err == nil || !strings.Contains(err.Error(), "1 13 2020 does not exist on the Julian calendar") {
		t.Errorf("Validate() = %v, want an error naming 1 13 2020 on the Julian calendar", err)
	}

	// The historical sextile years III, VII and XI had a 6 COMP, though the
	// Romme rule Bounds uses does not (#720): it must not be reported.
	for _, value := range []string{"@#DFRENCH R@ 6 COMP 3", "@#DFRENCH R@ 6 COMP 7", "@#DFRENCH R@ 6 COMP 11"} {
		date, err := ParseDate(value)
		if err != nil {
			t.Fatalf("ParseDate(%q) error = %v", value, err)
		}
		if err := date.Validate(); err != nil {
			t.Errorf("Validate(%q) = %v, want nil", value, err)
		}
		if _, err := date.ToGregorian(); err != nil {
			t.Errorf("ToGregorian(%q) error = %v, want nil", value, err)
		}
	}

	// A month-only date naming a month the year lacks is invalid, as Bounds
	// places no day for it (#1107), and ToGregorian must not roll it into the
	// next month. Adar II exists only in a leap year: 5785 is common, 5784 leap.
	adarII, err := ParseDate("@#DHEBREW@ ADS 5785")
	if err != nil {
		t.Fatalf("ParseDate error = %v", err)
	}
	if err := adarII.Validate(); err == nil || !strings.Contains(err.Error(), "invalid date: ADS 5785 does not exist on the Hebrew calendar") {
		t.Errorf("Validate() = %v, want error naming ADS 5785 on the Hebrew calendar", err)
	}
	if greg, err := adarII.ToGregorian(); err == nil || !strings.Contains(err.Error(), "ADS 5785 does not exist on the Hebrew calendar") {
		t.Errorf("ToGregorian() = %+v, %v, want error naming ADS 5785 on the Hebrew calendar", greg, err)
	}
	adarII5784, err := ParseDate("@#DHEBREW@ ADS 5784")
	if err != nil {
		t.Fatalf("ParseDate error = %v", err)
	}
	if err := adarII5784.Validate(); err != nil {
		t.Errorf("Validate(ADS 5784) = %v, want nil", err)
	}
	if greg, err := adarII5784.ToGregorian(); err != nil || greg.Year != 2024 || greg.Month != 3 || greg.Day != 0 {
		t.Errorf("ToGregorian(ADS 5784) = %+v, %v, want MAR 2024", greg, err)
	}

	// Across calendars YearsBetween converts through ToGregorian, so an
	// impossible day is an error rather than a rolled-over count.
	julian, err := ParseDate("@#DJULIAN@ 30 FEB 1700")
	if err != nil {
		t.Fatalf("ParseDate error = %v", err)
	}
	if _, _, err := YearsBetween(julian, &Date{Day: 1, Month: 1, Year: 1800}); err == nil || !strings.Contains(err.Error(), "30 FEB 1700 does not exist on the Julian calendar") {
		t.Errorf("YearsBetween() error = %v, want error naming 30 FEB 1700 on the Julian calendar", err)
	}
}

// TestParseDate_JulianCalendar tests Julian calendar date parsing
func TestParseDate_JulianCalendar(t *testing.T) {
	tests := []struct {
		name         string
		input        string
		wantDay      int
		wantMonth    int
		wantYear     int
		wantCalendar Calendar
		wantModifier DateModifier
		wantIsBC     bool
		wantDualYear int
	}{
		{
			name:         "full date",
			input:        "@#DJULIAN@ 25 DEC 1700",
			wantDay:      25,
			wantMonth:    12,
			wantYear:     1700,
			wantCalendar: CalendarJulian,
		},
		{
			name:         "partial month-year",
			input:        "@#DJULIAN@ MAR 1582",
			wantDay:      0,
			wantMonth:    3,
			wantYear:     1582,
			wantCalendar: CalendarJulian,
		},
		{
			name:         "partial year only",
			input:        "@#DJULIAN@ 1492",
			wantDay:      0,
			wantMonth:    0,
			wantYear:     1492,
			wantCalendar: CalendarJulian,
		},
		{
			name:         "with modifier ABT",
			input:        "@#DJULIAN@ ABT 15 MAR 44 BC",
			wantDay:      15,
			wantMonth:    3,
			wantYear:     44,
			wantCalendar: CalendarJulian,
			wantModifier: ModifierAbout,
			wantIsBC:     true,
		},
		{
			name:         "BC date",
			input:        "@#DJULIAN@ 15 MAR 44 BC",
			wantDay:      15,
			wantMonth:    3,
			wantYear:     44,
			wantCalendar: CalendarJulian,
			wantIsBC:     true,
		},
		{
			name:         "dual dating",
			input:        "@#DJULIAN@ 21 FEB 1750/51",
			wantDay:      21,
			wantMonth:    2,
			wantYear:     1750,
			wantCalendar: CalendarJulian,
			wantDualYear: 1751,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			date, err := ParseDate(tt.input)
			if err != nil {
				t.Fatalf("ParseDate(%q) error = %v", tt.input, err)
			}

			if date.Day != tt.wantDay {
				t.Errorf("Day = %d, want %d", date.Day, tt.wantDay)
			}
			if date.Month != tt.wantMonth {
				t.Errorf("Month = %d, want %d", date.Month, tt.wantMonth)
			}
			if date.Year != tt.wantYear {
				t.Errorf("Year = %d, want %d", date.Year, tt.wantYear)
			}
			if date.Calendar != tt.wantCalendar {
				t.Errorf("Calendar = %v, want %v", date.Calendar, tt.wantCalendar)
			}
			if date.Modifier != tt.wantModifier {
				t.Errorf("Modifier = %v, want %v", date.Modifier, tt.wantModifier)
			}
			if date.IsBC != tt.wantIsBC {
				t.Errorf("IsBC = %v, want %v", date.IsBC, tt.wantIsBC)
			}
			if date.DualYear != tt.wantDualYear {
				t.Errorf("DualYear = %d, want %d", date.DualYear, tt.wantDualYear)
			}
			if date.Original != tt.input {
				t.Errorf("Original = %q, want %q", date.Original, tt.input)
			}
		})
	}
}

// TestParseDate_HebrewCalendar tests Hebrew calendar date parsing for all 13 months
func TestParseDate_HebrewCalendar(t *testing.T) {
	tests := []struct {
		name         string
		input        string
		wantDay      int
		wantMonth    int
		wantYear     int
		wantCalendar Calendar
	}{
		// All 13 Hebrew months
		{
			name:         "Tishrei",
			input:        "@#DHEBREW@ 10 TSH 5780",
			wantDay:      10,
			wantMonth:    1,
			wantYear:     5780,
			wantCalendar: CalendarHebrew,
		},
		{
			name:         "Cheshvan",
			input:        "@#DHEBREW@ 15 CSH 5785",
			wantDay:      15,
			wantMonth:    2,
			wantYear:     5785,
			wantCalendar: CalendarHebrew,
		},
		{
			name:         "Kislev (Chanukah)",
			input:        "@#DHEBREW@ 25 KSL 5785",
			wantDay:      25,
			wantMonth:    3,
			wantYear:     5785,
			wantCalendar: CalendarHebrew,
		},
		{
			name:         "Tevet",
			input:        "@#DHEBREW@ 10 TVT 5785",
			wantDay:      10,
			wantMonth:    4,
			wantYear:     5785,
			wantCalendar: CalendarHebrew,
		},
		{
			name:         "Shevat (Tu B'Shevat)",
			input:        "@#DHEBREW@ 15 SHV 5785",
			wantDay:      15,
			wantMonth:    5,
			wantYear:     5785,
			wantCalendar: CalendarHebrew,
		},
		{
			name:         "Adar (Purim)",
			input:        "@#DHEBREW@ 14 ADR 5785",
			wantDay:      14,
			wantMonth:    6,
			wantYear:     5785,
			wantCalendar: CalendarHebrew,
		},
		{
			name:         "Adar II (leap year)",
			input:        "@#DHEBREW@ 14 ADS 5784",
			wantDay:      14,
			wantMonth:    7,
			wantYear:     5784,
			wantCalendar: CalendarHebrew,
		},
		{
			name:         "Nisan (Passover)",
			input:        "@#DHEBREW@ 15 NSN 5785",
			wantDay:      15,
			wantMonth:    8,
			wantYear:     5785,
			wantCalendar: CalendarHebrew,
		},
		{
			name:         "Iyar",
			input:        "@#DHEBREW@ 5 IYR 5785",
			wantDay:      5,
			wantMonth:    9,
			wantYear:     5785,
			wantCalendar: CalendarHebrew,
		},
		{
			name:         "Sivan (Shavuot)",
			input:        "@#DHEBREW@ 6 SVN 5785",
			wantDay:      6,
			wantMonth:    10,
			wantYear:     5785,
			wantCalendar: CalendarHebrew,
		},
		{
			name:         "Tammuz",
			input:        "@#DHEBREW@ 17 TMZ 5785",
			wantDay:      17,
			wantMonth:    11,
			wantYear:     5785,
			wantCalendar: CalendarHebrew,
		},
		{
			name:         "Av (Tisha B'Av)",
			input:        "@#DHEBREW@ 9 AAV 5785",
			wantDay:      9,
			wantMonth:    12,
			wantYear:     5785,
			wantCalendar: CalendarHebrew,
		},
		{
			name:         "Elul",
			input:        "@#DHEBREW@ 1 ELL 5785",
			wantDay:      1,
			wantMonth:    13,
			wantYear:     5785,
			wantCalendar: CalendarHebrew,
		},
		// Partial dates
		{
			name:         "month-year only",
			input:        "@#DHEBREW@ NSN 5785",
			wantDay:      0,
			wantMonth:    8,
			wantYear:     5785,
			wantCalendar: CalendarHebrew,
		},
		{
			name:         "year only",
			input:        "@#DHEBREW@ 5765",
			wantDay:      0,
			wantMonth:    0,
			wantYear:     5765,
			wantCalendar: CalendarHebrew,
		},
		// Case insensitivity
		{
			name:         "lowercase month code",
			input:        "@#DHEBREW@ 15 nsn 5785",
			wantDay:      15,
			wantMonth:    8,
			wantYear:     5785,
			wantCalendar: CalendarHebrew,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			date, err := ParseDate(tt.input)
			if err != nil {
				t.Fatalf("ParseDate(%q) error = %v", tt.input, err)
			}

			if date.Day != tt.wantDay {
				t.Errorf("Day = %d, want %d", date.Day, tt.wantDay)
			}
			if date.Month != tt.wantMonth {
				t.Errorf("Month = %d, want %d", date.Month, tt.wantMonth)
			}
			if date.Year != tt.wantYear {
				t.Errorf("Year = %d, want %d", date.Year, tt.wantYear)
			}
			if date.Calendar != tt.wantCalendar {
				t.Errorf("Calendar = %v, want %v", date.Calendar, tt.wantCalendar)
			}
			if date.Original != tt.input {
				t.Errorf("Original = %q, want %q", date.Original, tt.input)
			}
		})
	}
}

// TestParseDate_FrenchRepublicanCalendar tests French Republican calendar date parsing for all 13 months
func TestParseDate_FrenchRepublicanCalendar(t *testing.T) {
	tests := []struct {
		name         string
		input        string
		wantDay      int
		wantMonth    int
		wantYear     int
		wantCalendar Calendar
	}{
		// All 13 French Republican months
		{
			name:         "Vendémiaire (start of Republic)",
			input:        "@#DFRENCH R@ 1 VEND 1",
			wantDay:      1,
			wantMonth:    1,
			wantYear:     1,
			wantCalendar: CalendarFrenchRepublican,
		},
		{
			name:         "Brumaire (Napoleon's coup)",
			input:        "@#DFRENCH R@ 18 BRUM 8",
			wantDay:      18,
			wantMonth:    2,
			wantYear:     8,
			wantCalendar: CalendarFrenchRepublican,
		},
		{
			name:         "Frimaire",
			input:        "@#DFRENCH R@ 15 FRIM 3",
			wantDay:      15,
			wantMonth:    3,
			wantYear:     3,
			wantCalendar: CalendarFrenchRepublican,
		},
		{
			name:         "Nivôse",
			input:        "@#DFRENCH R@ 20 NIVO 5",
			wantDay:      20,
			wantMonth:    4,
			wantYear:     5,
			wantCalendar: CalendarFrenchRepublican,
		},
		{
			name:         "Pluviôse",
			input:        "@#DFRENCH R@ 10 PLUV 7",
			wantDay:      10,
			wantMonth:    5,
			wantYear:     7,
			wantCalendar: CalendarFrenchRepublican,
		},
		{
			name:         "Ventôse",
			input:        "@#DFRENCH R@ 25 VENT 4",
			wantDay:      25,
			wantMonth:    6,
			wantYear:     4,
			wantCalendar: CalendarFrenchRepublican,
		},
		{
			name:         "Germinal",
			input:        "@#DFRENCH R@ 12 GERM 6",
			wantDay:      12,
			wantMonth:    7,
			wantYear:     6,
			wantCalendar: CalendarFrenchRepublican,
		},
		{
			name:         "Floréal",
			input:        "@#DFRENCH R@ 5 FLOR 9",
			wantDay:      5,
			wantMonth:    8,
			wantYear:     9,
			wantCalendar: CalendarFrenchRepublican,
		},
		{
			name:         "Prairial",
			input:        "@#DFRENCH R@ 30 PRAI 2",
			wantDay:      30,
			wantMonth:    9,
			wantYear:     2,
			wantCalendar: CalendarFrenchRepublican,
		},
		{
			name:         "Messidor",
			input:        "@#DFRENCH R@ 14 MESS 10",
			wantDay:      14,
			wantMonth:    10,
			wantYear:     10,
			wantCalendar: CalendarFrenchRepublican,
		},
		{
			name:         "Thermidor",
			input:        "@#DFRENCH R@ 9 THER 11", //nolint:misspell // THER is GEDCOM code for Thermidor
			wantDay:      9,
			wantMonth:    11,
			wantYear:     11,
			wantCalendar: CalendarFrenchRepublican,
		},
		{
			name:         "Fructidor",
			input:        "@#DFRENCH R@ 22 FRUC 12",
			wantDay:      22,
			wantMonth:    12,
			wantYear:     12,
			wantCalendar: CalendarFrenchRepublican,
		},
		{
			name:         "Complementary days",
			input:        "@#DFRENCH R@ 1 COMP 3",
			wantDay:      1,
			wantMonth:    13,
			wantYear:     3,
			wantCalendar: CalendarFrenchRepublican,
		},
		// Partial dates
		{
			name:         "month-year only",
			input:        "@#DFRENCH R@ VEND 3",
			wantDay:      0,
			wantMonth:    1,
			wantYear:     3,
			wantCalendar: CalendarFrenchRepublican,
		},
		{
			name:         "year only",
			input:        "@#DFRENCH R@ 12",
			wantDay:      0,
			wantMonth:    0,
			wantYear:     12,
			wantCalendar: CalendarFrenchRepublican,
		},
		// Case insensitivity
		{
			name:         "lowercase month code",
			input:        "@#DFRENCH R@ 15 vend 3",
			wantDay:      15,
			wantMonth:    1,
			wantYear:     3,
			wantCalendar: CalendarFrenchRepublican,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			date, err := ParseDate(tt.input)
			if err != nil {
				t.Fatalf("ParseDate(%q) error = %v", tt.input, err)
			}

			if date.Day != tt.wantDay {
				t.Errorf("Day = %d, want %d", date.Day, tt.wantDay)
			}
			if date.Month != tt.wantMonth {
				t.Errorf("Month = %d, want %d", date.Month, tt.wantMonth)
			}
			if date.Year != tt.wantYear {
				t.Errorf("Year = %d, want %d", date.Year, tt.wantYear)
			}
			if date.Calendar != tt.wantCalendar {
				t.Errorf("Calendar = %v, want %v", date.Calendar, tt.wantCalendar)
			}
			if date.Original != tt.input {
				t.Errorf("Original = %q, want %q", date.Original, tt.input)
			}
		})
	}
}

// TestParseDate_CalendarWithModifiers tests calendar dates combined with modifiers
func TestParseDate_CalendarWithModifiers(t *testing.T) {
	tests := []struct {
		name         string
		input        string
		wantModifier DateModifier
		wantCalendar Calendar
		wantYear     int
		wantMonth    int
		wantDay      int
		wantIsBC     bool
	}{
		{
			name:         "ABT with Hebrew",
			input:        "@#DHEBREW@ ABT 15 NSN 5785",
			wantModifier: ModifierAbout,
			wantCalendar: CalendarHebrew,
			wantYear:     5785,
			wantMonth:    8,
			wantDay:      15,
		},
		{
			name:         "BEF with Julian",
			input:        "@#DJULIAN@ BEF 25 DEC 1700",
			wantModifier: ModifierBefore,
			wantCalendar: CalendarJulian,
			wantYear:     1700,
			wantMonth:    12,
			wantDay:      25,
		},
		// Spec order (5.5.1): the escape lives inside <date>, so it follows the
		// modifier keyword. The two cases above are the vendor-emitted reverse
		// order and are kept as regression guards.
		{
			name:         "ABT then Julian month-year",
			input:        "ABT @#DJULIAN@ MAR 1066",
			wantModifier: ModifierAbout,
			wantCalendar: CalendarJulian,
			wantYear:     1066,
			wantMonth:    3,
		},
		{
			name:         "CAL then Julian day-month-year",
			input:        "CAL @#DJULIAN@ 12 MAY 1675",
			wantModifier: ModifierCalculated,
			wantCalendar: CalendarJulian,
			wantYear:     1675,
			wantMonth:    5,
			wantDay:      12,
		},
		{
			name:         "EST then Julian year only",
			input:        "EST @#DJULIAN@ 1200",
			wantModifier: ModifierEstimated,
			wantCalendar: CalendarJulian,
			wantYear:     1200,
		},
		{
			name:         "BEF then Hebrew",
			input:        "BEF @#DHEBREW@ 1 TSH 5000",
			wantModifier: ModifierBefore,
			wantCalendar: CalendarHebrew,
			wantYear:     5000,
			wantMonth:    1,
			wantDay:      1,
		},
		{
			// "@#DFRENCH R@" contains a space, so the escape must be stripped
			// before the payload is split into fields.
			name:         "AFT then French Republican",
			input:        "AFT @#DFRENCH R@ 1 VEND 1",
			wantModifier: ModifierAfter,
			wantCalendar: CalendarFrenchRepublican,
			wantYear:     1,
			wantMonth:    1,
			wantDay:      1,
		},
		{
			name:         "modifier then escape then dual year",
			input:        "ABT @#DJULIAN@ 21 FEB 1750/51",
			wantModifier: ModifierAbout,
			wantCalendar: CalendarJulian,
			wantYear:     1750,
			wantMonth:    2,
			wantDay:      21,
		},
		{
			name:         "modifier then escape then BC suffix",
			input:        "BEF @#DJULIAN@ 15 MAR 44 BC",
			wantModifier: ModifierBefore,
			wantCalendar: CalendarJulian,
			wantYear:     44,
			wantMonth:    3,
			wantDay:      15,
			wantIsBC:     true,
		},
		{
			name:         "modifier then escape with extra whitespace",
			input:        "ABT   @#DJULIAN@   MAR 1066",
			wantModifier: ModifierAbout,
			wantCalendar: CalendarJulian,
			wantYear:     1066,
			wantMonth:    3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			date, err := ParseDate(tt.input)
			if err != nil {
				t.Fatalf("ParseDate(%q) error = %v", tt.input, err)
			}

			if date.Modifier != tt.wantModifier {
				t.Errorf("Modifier = %v, want %v", date.Modifier, tt.wantModifier)
			}
			if date.Calendar != tt.wantCalendar {
				t.Errorf("Calendar = %v, want %v", date.Calendar, tt.wantCalendar)
			}
			if date.Year != tt.wantYear {
				t.Errorf("Year = %d, want %d", date.Year, tt.wantYear)
			}
			if date.Month != tt.wantMonth {
				t.Errorf("Month = %d, want %d", date.Month, tt.wantMonth)
			}
			if date.Day != tt.wantDay {
				t.Errorf("Day = %d, want %d", date.Day, tt.wantDay)
			}
			if date.IsBC != tt.wantIsBC {
				t.Errorf("IsBC = %v, want %v", date.IsBC, tt.wantIsBC)
			}
		})
	}
}

// TestParseDate_CalendarWithRanges tests calendar dates in ranges. The escape is
// a property of each <date> in "BET <date> AND <date>", so it may appear on the
// leading escape-first form, on either date, or on both, and each date keeps its
// own calendar.
func TestParseDate_CalendarWithRanges(t *testing.T) {
	tests := []struct {
		name          string
		input         string
		wantCalendar  Calendar
		wantYear      int
		wantEndCal    Calendar
		wantEndYear   int
		wantEndMonth  int
		wantMonth     int
		wantDay       int
		wantEndDay    int
		wantModifier  DateModifier
		wantNoEndDate bool
	}{
		{
			// Vendor escape-first order: both dates take the leading calendar.
			name:         "escape before BET",
			input:        "@#DJULIAN@ BET 1700 AND 1750",
			wantCalendar: CalendarJulian,
			wantYear:     1700,
			wantEndCal:   CalendarJulian,
			wantEndYear:  1750,
			wantModifier: ModifierBetween,
		},
		{
			// Escape on the first date only: the second is Gregorian (#965).
			name:         "escape on first date",
			input:        "BET @#DJULIAN@ 1700 AND 1750",
			wantCalendar: CalendarJulian,
			wantYear:     1700,
			wantEndCal:   CalendarGregorian,
			wantEndYear:  1750,
			wantModifier: ModifierBetween,
		},
		{
			// Escape on the second date only: the first must stay Gregorian.
			// Guards against hoisting any escape found anywhere to the parent.
			name:         "escape on second date only",
			input:        "BET 1700 AND @#DJULIAN@ 1750",
			wantCalendar: CalendarGregorian,
			wantYear:     1700,
			wantEndCal:   CalendarJulian,
			wantEndYear:  1750,
			wantModifier: ModifierBetween,
		},
		{
			name:         "escape on both dates",
			input:        "BET @#DHEBREW@ 1 NSN 5700 AND @#DHEBREW@ 30 ELL 5700",
			wantCalendar: CalendarHebrew,
			wantYear:     5700,
			wantMonth:    8,
			wantDay:      1,
			wantEndCal:   CalendarHebrew,
			wantEndYear:  5700,
			wantEndMonth: 13,
			wantEndDay:   30,
			wantModifier: ModifierBetween,
		},
		{
			name:         "different escapes on each date",
			input:        "BET @#DJULIAN@ 1700 AND @#DHEBREW@ 5500",
			wantCalendar: CalendarJulian,
			wantYear:     1700,
			wantEndCal:   CalendarHebrew,
			wantEndYear:  5500,
			wantModifier: ModifierBetween,
		},
		{
			name:         "FROM escape TO escape",
			input:        "FROM @#DJULIAN@ 1700 TO @#DJULIAN@ 1750",
			wantCalendar: CalendarJulian,
			wantYear:     1700,
			wantEndCal:   CalendarJulian,
			wantEndYear:  1750,
			wantModifier: ModifierFromTo,
		},
		{
			name:         "FROM plain TO escape",
			input:        "FROM 1700 TO @#DJULIAN@ 1750",
			wantCalendar: CalendarGregorian,
			wantYear:     1700,
			wantEndCal:   CalendarJulian,
			wantEndYear:  1750,
			wantModifier: ModifierFromTo,
		},
		{
			name:          "simple FROM with escape",
			input:         "FROM @#DJULIAN@ 1700",
			wantCalendar:  CalendarJulian,
			wantYear:      1700,
			wantModifier:  ModifierFrom,
			wantNoEndDate: true,
		},
		{
			name:          "simple TO with escape",
			input:         "TO @#DHEBREW@ 5500",
			wantCalendar:  CalendarHebrew,
			wantYear:      5500,
			wantModifier:  ModifierTo,
			wantNoEndDate: true,
		},
		{
			name:          "INT with escape",
			input:         "INT @#DJULIAN@ 1700 (about seventeen hundred)",
			wantCalendar:  CalendarJulian,
			wantYear:      1700,
			wantModifier:  ModifierInterpreted,
			wantNoEndDate: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			date, err := ParseDate(tt.input)
			if err != nil {
				t.Fatalf("ParseDate(%q) error = %v", tt.input, err)
			}

			if date.Modifier != tt.wantModifier {
				t.Errorf("Modifier = %v, want %v", date.Modifier, tt.wantModifier)
			}
			if date.Calendar != tt.wantCalendar {
				t.Errorf("Calendar = %v, want %v", date.Calendar, tt.wantCalendar)
			}
			if date.Year != tt.wantYear {
				t.Errorf("Year = %d, want %d", date.Year, tt.wantYear)
			}
			if date.Month != tt.wantMonth {
				t.Errorf("Month = %d, want %d", date.Month, tt.wantMonth)
			}
			if date.Day != tt.wantDay {
				t.Errorf("Day = %d, want %d", date.Day, tt.wantDay)
			}

			if tt.wantNoEndDate {
				if date.EndDate != nil {
					t.Fatalf("EndDate = %+v, want nil", date.EndDate)
				}
				return
			}
			if date.EndDate == nil {
				t.Fatal("EndDate is nil, want non-nil")
			}
			if date.EndDate.Calendar != tt.wantEndCal {
				t.Errorf("EndDate.Calendar = %v, want %v", date.EndDate.Calendar, tt.wantEndCal)
			}
			if date.EndDate.Year != tt.wantEndYear {
				t.Errorf("EndDate.Year = %d, want %d", date.EndDate.Year, tt.wantEndYear)
			}
			if date.EndDate.Month != tt.wantEndMonth {
				t.Errorf("EndDate.Month = %d, want %d", date.EndDate.Month, tt.wantEndMonth)
			}
			if date.EndDate.Day != tt.wantEndDay {
				t.Errorf("EndDate.Day = %d, want %d", date.EndDate.Day, tt.wantEndDay)
			}
		})
	}
}

// TestParseDate_UnmappedCalendarWithModifier pins that escape names the library
// does not map (@#DROMAN@, @#DUNKNOWN@ — reserved or undefined in 5.5.1) stay
// parse errors under a modifier, exactly as they do bare. Composing a modifier
// with an escape does not widen the set of recognized calendars. Leaving them
// unmapped is deliberate (#401); docs/reference/gedcom-date-formats.md says why.
func TestParseDate_UnmappedCalendarWithModifier(t *testing.T) {
	inputs := []string{
		"ABT @#DROMAN@ 1700",
		"ABT @#DUNKNOWN@ 25 DEC 2020",
		"BET @#DROMAN@ 1700 AND @#DROMAN@ 1750",
		"ABT @#DGREGORIAN@",
	}

	for _, input := range inputs {
		t.Run(input, func(t *testing.T) {
			if _, err := ParseDate(input); err == nil {
				t.Fatalf("ParseDate(%q) expected error, got nil", input)
			}
		})
	}
}

// TestParseDate_UninterpretedCalendar pins that a date in the @#DROMAN@ or
// @#DUNKNOWN@ calendar fails with an error matching both ErrInvalidDate and
// ErrUninterpretedCalendar, so a caller can tell valid 5.x it does not
// interpret from a malformed date (#1032), and that no other error matches.
func TestParseDate_UninterpretedCalendar(t *testing.T) {
	for _, input := range []string{
		"@#DROMAN@ 1860",
		"@#DUNKNOWN@ 1871",
		"ABT @#droman@ 1700",
		"BET 1700 AND @#DUNKNOWN@ 1750",
		"INT @#DROMAN@ 1700 (as written)",
	} {
		_, err := ParseDate(input)
		if !errors.Is(err, ErrUninterpretedCalendar) || !errors.Is(err, ErrInvalidDate) {
			t.Errorf("ParseDate(%q) error = %v, want ErrUninterpretedCalendar and ErrInvalidDate", input, err)
		}
	}
	for _, input := range []string{"FOO BAR", "@#DMAYAN@ 1700", "ABT @#DGREGORIAN@", "(@#DROMAN@ 1860)",
		"INT 1700 (in the @#DROMAN@ calendar)", "INT 1700 (@#dunknown@)"} {
		if _, err := ParseDate(input); errors.Is(err, ErrUninterpretedCalendar) {
			t.Errorf("ParseDate(%q) error = %v, want no ErrUninterpretedCalendar", input, err)
		}
	}
	// An INT phrase that names an escape is a phrase, not a calendar: the
	// date before it still parses.
	for _, input := range []string{"INT 1700 (in the @#DROMAN@ calendar)", "INT 1700 (@#dunknown@)"} {
		if d, err := ParseDate(input); err != nil || d == nil || d.Year != 1700 {
			t.Errorf("ParseDate(%q) = %v, %v, want year 1700 and no error", input, d, err)
		}
	}
}

// TestParseDate_CalendarMonthErrors tests invalid month codes for calendars
func TestParseDate_CalendarMonthErrors(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{
			name:  "invalid Hebrew month",
			input: "@#DHEBREW@ 15 XYZ 5785",
		},
		{
			name:  "invalid French Republican month",
			input: "@#DFRENCH R@ 15 XYZ 3",
		},
		{
			name:  "invalid Julian month",
			input: "@#DJULIAN@ 15 XYZ 1700",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ParseDate(tt.input)
			if err == nil {
				t.Errorf("ParseDate(%q) expected error for invalid month code, got nil", tt.input)
			}
			if !strings.Contains(err.Error(), "invalid month") && !strings.Contains(err.Error(), "unknown month") {
				t.Errorf("Error message = %q, want substring 'invalid month' or 'unknown month'", err.Error())
			}
		})
	}
}

// TestDate_ToGregorian tests calendar conversion to Gregorian
func TestDate_ToGregorian(t *testing.T) {
	tests := []struct {
		name         string
		input        string
		wantDay      int
		wantMonth    int
		wantYear     int
		wantIsBC     bool
		wantOriginal string
		wantErr      bool
	}{
		// Julian to Gregorian
		{
			name:         "Julian to Gregorian complete date",
			input:        "@#DJULIAN@ 4 OCT 1582",
			wantDay:      14,
			wantMonth:    10,
			wantYear:     1582,
			wantIsBC:     false,
			wantOriginal: "@#DJULIAN@ 4 OCT 1582",
		},
		{
			name:         "Julian to Gregorian BC date",
			input:        "@#DJULIAN@ 15 MAR 44 BC",
			wantDay:      13,
			wantMonth:    3,
			wantYear:     44,
			wantIsBC:     true,
			wantOriginal: "@#DJULIAN@ 15 MAR 44 BC",
		},
		{
			name:         "Julian year only",
			input:        "@#DJULIAN@ 1700",
			wantDay:      0,
			wantMonth:    0,
			wantYear:     1700,
			wantIsBC:     false,
			wantOriginal: "@#DJULIAN@ 1700",
		},
		{
			name:         "Julian month+year",
			input:        "@#DJULIAN@ MAR 1582",
			wantDay:      0,
			wantMonth:    3,
			wantYear:     1582,
			wantIsBC:     false,
			wantOriginal: "@#DJULIAN@ MAR 1582",
		},

		// Hebrew to Gregorian
		{
			name:         "Hebrew to Gregorian complete date",
			input:        "@#DHEBREW@ 15 NSN 5785",
			wantDay:      13,
			wantMonth:    4,
			wantYear:     2025,
			wantIsBC:     false,
			wantOriginal: "@#DHEBREW@ 15 NSN 5785",
		},
		{
			name:         "Hebrew Rosh Hashanah",
			input:        "@#DHEBREW@ 1 TSH 5785",
			wantDay:      3,
			wantMonth:    10,
			wantYear:     2024,
			wantIsBC:     false,
			wantOriginal: "@#DHEBREW@ 1 TSH 5785",
		},
		{
			name:         "Hebrew year only",
			input:        "@#DHEBREW@ 5785",
			wantDay:      0,
			wantMonth:    0,
			wantYear:     2024,
			wantIsBC:     false,
			wantOriginal: "@#DHEBREW@ 5785",
		},
		{
			name:         "Hebrew month+year",
			input:        "@#DHEBREW@ NSN 5785",
			wantDay:      0,
			wantMonth:    3,
			wantYear:     2025,
			wantIsBC:     false,
			wantOriginal: "@#DHEBREW@ NSN 5785",
		},

		// French Republican to Gregorian
		{
			name:         "French to Gregorian complete date",
			input:        "@#DFRENCH R@ 1 VEND 1",
			wantDay:      22,
			wantMonth:    9,
			wantYear:     1792,
			wantIsBC:     false,
			wantOriginal: "@#DFRENCH R@ 1 VEND 1",
		},
		{
			name:         "French year only",
			input:        "@#DFRENCH R@ 8",
			wantDay:      0,
			wantMonth:    0,
			wantYear:     1799,
			wantIsBC:     false,
			wantOriginal: "@#DFRENCH R@ 8",
		},

		// Already Gregorian - should return copy of self
		{
			name:         "Gregorian to Gregorian (copy)",
			input:        "25 DEC 2020",
			wantDay:      25,
			wantMonth:    12,
			wantYear:     2020,
			wantIsBC:     false,
			wantOriginal: "25 DEC 2020",
		},
		{
			name:         "Gregorian year only (copy)",
			input:        "1850",
			wantDay:      0,
			wantMonth:    0,
			wantYear:     1850,
			wantIsBC:     false,
			wantOriginal: "1850",
		},

		// Error cases - phrases can't be converted
		// Note: Phrases have year=0, so ToGregorian should fail
		// This is actually handled correctly by the implementation
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			date, err := ParseDate(tt.input)
			if err != nil {
				t.Fatalf("ParseDate(%q) error = %v", tt.input, err)
			}

			greg, err := date.ToGregorian()
			if tt.wantErr {
				if err == nil {
					t.Errorf("ToGregorian() expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("ToGregorian() error = %v", err)
			}

			if greg.Day != tt.wantDay {
				t.Errorf("ToGregorian().Day = %d, want %d", greg.Day, tt.wantDay)
			}
			if greg.Month != tt.wantMonth {
				t.Errorf("ToGregorian().Month = %d, want %d", greg.Month, tt.wantMonth)
			}
			if greg.Year != tt.wantYear {
				t.Errorf("ToGregorian().Year = %d, want %d", greg.Year, tt.wantYear)
			}
			if greg.IsBC != tt.wantIsBC {
				t.Errorf("ToGregorian().IsBC = %v, want %v", greg.IsBC, tt.wantIsBC)
			}
			if greg.Calendar != CalendarGregorian {
				t.Errorf("ToGregorian().Calendar = %v, want CalendarGregorian", greg.Calendar)
			}
			if greg.Original != tt.wantOriginal {
				t.Errorf("ToGregorian().Original = %q, want %q", greg.Original, tt.wantOriginal)
			}
		})
	}
}

// TestDate_ToGregorian_StructuralFields verifies that converting a date to
// Gregorian keeps everything the calendar conversion does not touch: the
// modifier, the interpreted-date fields, and the EndDate of a range or period
// (converted in its own right, not carried over unconverted).
func TestDate_ToGregorian_StructuralFields(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		wantMod     DateModifier
		wantDay     int
		wantMonth   int
		wantYear    int
		wantEnd     bool
		wantEndDay  int
		wantEndMon  int
		wantEndYear int
		wantIsInt   bool
		wantIntFrom string
	}{
		{
			name:        "Julian range keeps modifier and converts end date",
			input:       "@#DJULIAN@ BET 1 JAN 1700 AND 1 JAN 1750",
			wantMod:     ModifierBetween,
			wantDay:     11, // Julian 1 JAN 1700 -> Gregorian 11 JAN 1700 (10-day gap until 28 FEB 1700)
			wantMonth:   1,
			wantYear:    1700,
			wantEnd:     true,
			wantEndDay:  12, // Julian 1 JAN 1750 -> Gregorian 12 JAN 1750
			wantEndMon:  1,
			wantEndYear: 1750,
		},
		{
			name:        "Julian period keeps FROM..TO and converts end date",
			input:       "@#DJULIAN@ FROM 1700 TO 1750",
			wantMod:     ModifierFromTo,
			wantYear:    1700,
			wantEnd:     true,
			wantEndYear: 1750,
		},
		{
			name:        "Julian interpreted date keeps interpretation",
			input:       "@#DJULIAN@ INT 1700 (about seventeen hundred)",
			wantMod:     ModifierInterpreted,
			wantYear:    1700,
			wantIsInt:   true,
			wantIntFrom: "about seventeen hundred",
		},
		{
			// Start already Gregorian, so only the end date needs converting.
			name:        "Gregorian start with Julian end converts the end date",
			input:       "BET 1 JAN 1700 AND @#DJULIAN@ 1 JAN 1750",
			wantMod:     ModifierBetween,
			wantDay:     1,
			wantMonth:   1,
			wantYear:    1700,
			wantEnd:     true,
			wantEndDay:  12,
			wantEndMon:  1,
			wantEndYear: 1750,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			date, err := ParseDate(tt.input)
			if err != nil {
				t.Fatalf("ParseDate(%q) error = %v", tt.input, err)
			}

			greg, err := date.ToGregorian()
			if err != nil {
				t.Fatalf("ToGregorian() error = %v", err)
			}

			if greg.Modifier != tt.wantMod {
				t.Errorf("ToGregorian().Modifier = %v, want %v", greg.Modifier, tt.wantMod)
			}
			if greg.Day != tt.wantDay || greg.Month != tt.wantMonth || greg.Year != tt.wantYear {
				t.Errorf("ToGregorian() = %d/%d/%d, want %d/%d/%d",
					greg.Day, greg.Month, greg.Year, tt.wantDay, tt.wantMonth, tt.wantYear)
			}
			if greg.IsInterpreted != tt.wantIsInt {
				t.Errorf("ToGregorian().IsInterpreted = %v, want %v", greg.IsInterpreted, tt.wantIsInt)
			}
			if greg.InterpretedFrom != tt.wantIntFrom {
				t.Errorf("ToGregorian().InterpretedFrom = %q, want %q", greg.InterpretedFrom, tt.wantIntFrom)
			}

			if !tt.wantEnd {
				if greg.EndDate != nil {
					t.Errorf("ToGregorian().EndDate = %+v, want nil", greg.EndDate)
				}
				return
			}
			if greg.EndDate == nil {
				t.Fatal("ToGregorian().EndDate = nil, want converted end date")
			}
			if greg.EndDate == date.EndDate {
				t.Error("ToGregorian().EndDate aliases the source EndDate, want an independent value")
			}
			if greg.EndDate.Calendar != CalendarGregorian {
				t.Errorf("ToGregorian().EndDate.Calendar = %v, want CalendarGregorian", greg.EndDate.Calendar)
			}
			if greg.EndDate.Day != tt.wantEndDay || greg.EndDate.Month != tt.wantEndMon || greg.EndDate.Year != tt.wantEndYear {
				t.Errorf("ToGregorian().EndDate = %d/%d/%d, want %d/%d/%d",
					greg.EndDate.Day, greg.EndDate.Month, greg.EndDate.Year,
					tt.wantEndDay, tt.wantEndMon, tt.wantEndYear)
			}
		})
	}
}

// TestDate_ToGregorian_EndDateError verifies that an unconvertible end date
// fails the whole conversion instead of yielding a range that quietly lost its
// endpoint (ADR 0007: never a silently wrong result).
func TestDate_ToGregorian_EndDateError(t *testing.T) {
	// ParseDate rejects a written year 0, so clear the end year by hand.
	date, err := ParseDate("@#DJULIAN@ BET 1700 AND 1750")
	if err != nil {
		t.Fatalf("ParseDate() error = %v", err)
	}
	date.EndDate.Year = 0

	greg, err := date.ToGregorian()
	if err == nil {
		t.Fatalf("ToGregorian() error = nil, want end date error; got %+v", greg)
	}
	if greg != nil {
		t.Errorf("ToGregorian() date = %+v, want nil on error", greg)
	}
	if !strings.Contains(err.Error(), "end date") {
		t.Errorf("ToGregorian() error = %q, want substring 'end date'", err.Error())
	}
}

// TestDate_Compare_CrossCalendar tests cross-calendar comparison
func TestDate_Compare_CrossCalendar(t *testing.T) {
	tests := []struct {
		name    string
		date1   string
		date2   string
		wantCmp int
	}{
		// Same date in different calendars should compare equal (same JDN)
		{
			name:    "Julian Oct 4, 1582 vs Gregorian Oct 14, 1582 (same JDN)",
			date1:   "@#DJULIAN@ 4 OCT 1582",
			date2:   "14 OCT 1582",
			wantCmp: 0, // Julian Oct 4 = Gregorian Oct 14 (both JDN 2299160)
		},
		{
			name:    "Julian Oct 5, 1582 vs Gregorian Oct 15, 1582 (same JDN)",
			date1:   "@#DJULIAN@ 5 OCT 1582",
			date2:   "15 OCT 1582",
			wantCmp: 0, // Same JDN (2299161)
		},
		{
			name:    "Hebrew Rosh Hashanah 5785 vs Gregorian Oct 3, 2024",
			date1:   "@#DHEBREW@ 1 TSH 5785",
			date2:   "3 OCT 2024",
			wantCmp: 0, // Same day
		},
		{
			name:    "French Republican epoch vs Gregorian Sept 22, 1792",
			date1:   "@#DFRENCH R@ 1 VEND 1",
			date2:   "22 SEP 1792",
			wantCmp: 0, // Same day
		},

		// Different dates across calendars
		{
			name:    "Hebrew date before Gregorian date",
			date1:   "@#DHEBREW@ 1 TSH 5785",
			date2:   "4 OCT 2024",
			wantCmp: -1,
		},
		{
			name:    "Hebrew date after Gregorian date",
			date1:   "@#DHEBREW@ 2 TSH 5785",
			date2:   "3 OCT 2024",
			wantCmp: 1,
		},
		{
			name:    "Julian before Gregorian",
			date1:   "@#DJULIAN@ 1 JAN 1700",
			date2:   "12 JAN 1700",
			wantCmp: -1,
		},
		{
			name:    "Julian after Gregorian",
			date1:   "@#DJULIAN@ 15 JAN 1700",
			date2:   "1 JAN 1700",
			wantCmp: 1,
		},

		// Partial dates across calendars
		{
			name:    "Julian year only vs Gregorian year only (different JDN)",
			date1:   "@#DJULIAN@ 1700",
			date2:   "1700",
			wantCmp: 1, // Julian 1/1/1700 is 10 days after Gregorian 1/1/1700 (JDN 2341983 vs 2341973)
		},
		{
			name:    "Hebrew year only vs Gregorian date",
			date1:   "@#DHEBREW@ 5785",
			date2:   "1 JAN 2025",
			wantCmp: -1, // Hebrew 1 TSH 5785 (Oct 3, 2024) is before Jan 1, 2025
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d1, err := ParseDate(tt.date1)
			if err != nil {
				t.Fatalf("ParseDate(%q) error = %v", tt.date1, err)
			}
			d2, err := ParseDate(tt.date2)
			if err != nil {
				t.Fatalf("ParseDate(%q) error = %v", tt.date2, err)
			}

			got := d1.Compare(d2)
			if got != tt.wantCmp {
				t.Errorf("Compare() = %d, want %d", got, tt.wantCmp)
			}
		})
	}
}

// TestDate_IsAfter tests the IsAfter convenience method
func TestDate_IsAfter(t *testing.T) {
	tests := []struct {
		name  string
		date1 string
		date2 string
		want  bool
	}{
		// Complete dates
		{"same date", "25 DEC 2020", "25 DEC 2020", false},
		{"later date", "26 DEC 2020", "25 DEC 2020", true},
		{"earlier date", "25 DEC 2020", "26 DEC 2020", false},
		{"later year", "1 JAN 2021", "31 DEC 2020", true},
		{"earlier year", "31 DEC 2019", "1 JAN 2020", false},

		// Partial dates
		{"partial year after", "1851", "1850", true},
		{"partial year before", "1850", "1851", false},
		{"partial year same", "1850", "1850", false},

		// Mix of complete and partial
		{"year vs complete (same)", "1920", "1 JAN 1920", false},
		{"year vs complete (after)", "1920", "31 DEC 1919", true},

		// BC dates
		{"BC later than BC", "44 BC", "100 BC", true},
		{"BC earlier than BC", "100 BC", "44 BC", false},
		{"AD after BC", "100", "100 BC", true},
		{"BC before AD", "100 BC", "100", false},

		// Cross-calendar
		{"Julian after Gregorian", "@#DJULIAN@ 15 JAN 1700", "1 JAN 1700", true},
		{"Julian before Gregorian", "@#DJULIAN@ 1 JAN 1700", "12 JAN 1700", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d1, err := ParseDate(tt.date1)
			if err != nil {
				t.Fatalf("ParseDate(%q) error = %v", tt.date1, err)
			}
			d2, err := ParseDate(tt.date2)
			if err != nil {
				t.Fatalf("ParseDate(%q) error = %v", tt.date2, err)
			}

			got := d1.IsAfter(d2)
			if got != tt.want {
				t.Errorf("IsAfter() = %v, want %v", got, tt.want)
			}
		})
	}
}

// TestDate_IsAfter_Nil tests nil handling for IsAfter
func TestDate_IsAfter_Nil(t *testing.T) {
	d1, _ := ParseDate("25 DEC 2020")

	tests := []struct {
		name string
		d1   *Date
		d2   *Date
		want bool
	}{
		{"both nil", nil, nil, false},
		{"first nil", nil, d1, false},
		{"second nil", d1, nil, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.d1.IsAfter(tt.d2)
			if got != tt.want {
				t.Errorf("IsAfter() = %v, want %v", got, tt.want)
			}
		})
	}
}

// TestDate_IsBefore tests the IsBefore convenience method
func TestDate_IsBefore(t *testing.T) {
	tests := []struct {
		name  string
		date1 string
		date2 string
		want  bool
	}{
		// Complete dates
		{"same date", "25 DEC 2020", "25 DEC 2020", false},
		{"later date", "26 DEC 2020", "25 DEC 2020", false},
		{"earlier date", "25 DEC 2020", "26 DEC 2020", true},
		{"later year", "1 JAN 2021", "31 DEC 2020", false},
		{"earlier year", "31 DEC 2019", "1 JAN 2020", true},

		// Partial dates
		{"partial year after", "1851", "1850", false},
		{"partial year before", "1850", "1851", true},
		{"partial year same", "1850", "1850", false},

		// Mix of complete and partial
		{"year vs complete (same)", "1920", "1 JAN 1920", false},
		{"year vs complete (before)", "1919", "1 JAN 1920", true},

		// BC dates
		{"BC later than BC", "44 BC", "100 BC", false},
		{"BC earlier than BC", "100 BC", "44 BC", true},
		{"AD after BC", "100", "100 BC", false},
		{"BC before AD", "100 BC", "100", true},

		// Cross-calendar
		{"Julian after Gregorian", "@#DJULIAN@ 15 JAN 1700", "1 JAN 1700", false},
		{"Julian before Gregorian", "@#DJULIAN@ 1 JAN 1700", "12 JAN 1700", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d1, err := ParseDate(tt.date1)
			if err != nil {
				t.Fatalf("ParseDate(%q) error = %v", tt.date1, err)
			}
			d2, err := ParseDate(tt.date2)
			if err != nil {
				t.Fatalf("ParseDate(%q) error = %v", tt.date2, err)
			}

			got := d1.IsBefore(d2)
			if got != tt.want {
				t.Errorf("IsBefore() = %v, want %v", got, tt.want)
			}
		})
	}
}

// TestDate_IsBefore_Nil tests nil handling for IsBefore
func TestDate_IsBefore_Nil(t *testing.T) {
	d1, _ := ParseDate("25 DEC 2020")

	tests := []struct {
		name string
		d1   *Date
		d2   *Date
		want bool
	}{
		{"both nil", nil, nil, false},
		{"first nil", nil, d1, false},
		{"second nil", d1, nil, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.d1.IsBefore(tt.d2)
			if got != tt.want {
				t.Errorf("IsBefore() = %v, want %v", got, tt.want)
			}
		})
	}
}

// TestDate_IsEqual tests the IsEqual convenience method
func TestDate_IsEqual(t *testing.T) {
	tests := []struct {
		name  string
		date1 string
		date2 string
		want  bool
	}{
		// Complete dates
		{"same date", "25 DEC 2020", "25 DEC 2020", true},
		{"different day", "25 DEC 2020", "26 DEC 2020", false},
		{"different month", "25 DEC 2020", "25 NOV 2020", false},
		{"different year", "25 DEC 2020", "25 DEC 2019", false},

		// Partial dates
		{"partial year equal", "1850", "1850", true},
		{"partial year different", "1850", "1851", false},
		{"partial month-year equal", "JAN 1920", "JAN 1920", true},
		{"partial month-year different month", "JAN 1920", "FEB 1920", false},

		// Mix of complete and partial
		{"year vs complete (same)", "1920", "1 JAN 1920", true},
		{"year vs complete (different)", "1920", "2 JAN 1920", false},
		{"month-year vs complete (same)", "JAN 1920", "1 JAN 1920", true},

		// BC dates
		{"BC equal", "44 BC", "44 BC", true},
		{"BC different", "44 BC", "100 BC", false},
		{"BC vs AD", "100 BC", "100", false},

		// Cross-calendar - same JDN
		{"Julian equals Gregorian (same JDN)", "@#DJULIAN@ 4 OCT 1582", "14 OCT 1582", true},
		{"Hebrew equals Gregorian (same JDN)", "@#DHEBREW@ 1 TSH 5785", "3 OCT 2024", true},
		{"French equals Gregorian (same JDN)", "@#DFRENCH R@ 1 VEND 1", "22 SEP 1792", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d1, err := ParseDate(tt.date1)
			if err != nil {
				t.Fatalf("ParseDate(%q) error = %v", tt.date1, err)
			}
			d2, err := ParseDate(tt.date2)
			if err != nil {
				t.Fatalf("ParseDate(%q) error = %v", tt.date2, err)
			}

			got := d1.IsEqual(d2)
			if got != tt.want {
				t.Errorf("IsEqual() = %v, want %v", got, tt.want)
			}
		})
	}
}

// TestDate_IsEqual_Nil tests nil handling for IsEqual
func TestDate_IsEqual_Nil(t *testing.T) {
	d1, _ := ParseDate("25 DEC 2020")

	tests := []struct {
		name string
		d1   *Date
		d2   *Date
		want bool
	}{
		{"both nil", nil, nil, true},
		{"first nil", nil, d1, false},
		{"second nil", d1, nil, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.d1.IsEqual(tt.d2)
			if got != tt.want {
				t.Errorf("IsEqual() = %v, want %v", got, tt.want)
			}
		})
	}
}

// TestYearsBetween tests the YearsBetween function
func TestYearsBetween(t *testing.T) {
	tests := []struct {
		name      string
		date1     string
		date2     string
		wantYears int
		wantExact bool
		wantErr   bool
	}{
		// Complete Gregorian dates - exact calculation
		{
			name:      "same date",
			date1:     "25 DEC 2020",
			date2:     "25 DEC 2020",
			wantYears: 0,
			wantExact: true,
		},
		{
			// No year 0 between 44 BCE and 1 CE: 44 years, not 43
			name:      "BCE to CE across year zero",
			date1:     "15 MAR 44 BCE",
			date2:     "15 MAR 1",
			wantYears: 44,
			wantExact: true,
		},
		{
			name:      "partial BCE to CE across year zero",
			date1:     "44 BCE",
			date2:     "1",
			wantYears: 44,
			wantExact: false,
		},
		{
			name:      "partial BCE to later CE",
			date1:     "44 BCE",
			date2:     "10",
			wantYears: 53,
			wantExact: false,
		},
		{
			name:      "partial BCE to BCE",
			date1:     "44 BCE",
			date2:     "10 BCE",
			wantYears: 34,
			wantExact: false,
		},
		{
			name:      "exactly 10 years",
			date1:     "1 JAN 2010",
			date2:     "1 JAN 2020",
			wantYears: 10,
			wantExact: true,
		},
		{
			name:      "birthday not yet occurred",
			date1:     "25 DEC 2020",
			date2:     "24 DEC 2030",
			wantYears: 9,
			wantExact: true,
		},
		{
			name:      "birthday just occurred",
			date1:     "25 DEC 2020",
			date2:     "25 DEC 2030",
			wantYears: 10,
			wantExact: true,
		},
		{
			name:      "birthday passed",
			date1:     "25 DEC 2020",
			date2:     "26 DEC 2030",
			wantYears: 10,
			wantExact: true,
		},
		{
			name:      "leap year consideration",
			date1:     "29 FEB 2000",
			date2:     "28 FEB 2004",
			wantYears: 3,
			wantExact: true,
		},
		{
			name:      "reverse order (absolute value)",
			date1:     "1 JAN 2020",
			date2:     "1 JAN 2010",
			wantYears: 10,
			wantExact: true,
		},

		// Partial dates - year subtraction
		{
			name:      "year only - same",
			date1:     "1850",
			date2:     "1850",
			wantYears: 0,
			wantExact: false,
		},
		{
			name:      "year only - different",
			date1:     "1850",
			date2:     "1900",
			wantYears: 50,
			wantExact: false,
		},
		{
			name:      "month-year only",
			date1:     "JAN 1920",
			date2:     "DEC 1930",
			wantYears: 10,
			wantExact: false,
		},
		{
			name:      "mix complete and partial",
			date1:     "25 DEC 2020",
			date2:     "1900",
			wantYears: 120,
			wantExact: false,
		},

		// Non-Gregorian calendars - year subtraction
		{
			name:      "Julian calendar",
			date1:     "@#DJULIAN@ 25 DEC 1700",
			date2:     "@#DJULIAN@ 25 DEC 1750",
			wantYears: 50,
			wantExact: false,
		},
		{
			name:      "Hebrew calendar",
			date1:     "@#DHEBREW@ 1 TSH 5785",
			date2:     "@#DHEBREW@ 1 TSH 5795",
			wantYears: 10,
			wantExact: false,
		},
		{
			name:      "French Republican calendar",
			date1:     "@#DFRENCH R@ 1 VEND 1",
			date2:     "@#DFRENCH R@ 1 VEND 10",
			wantYears: 9,
			wantExact: false,
		},

		// Cross-calendar - converted to Gregorian first (#618):
		// 25 DEC 1700 Julian is 5 JAN 1701 Gregorian
		{
			name:      "Julian vs Gregorian",
			date1:     "@#DJULIAN@ 25 DEC 1700",
			date2:     "25 DEC 1750",
			wantYears: 49,
			wantExact: true,
		},

		// BC dates
		{
			name:      "BC dates",
			date1:     "100 BC",
			date2:     "44 BC",
			wantYears: 56,
			wantExact: false,
		},

		// Error cases
		{
			name:    "missing year in first date",
			date1:   "(unknown)",
			date2:   "2020",
			wantErr: true,
		},
		{
			name:    "missing year in second date",
			date1:   "2020",
			date2:   "(unknown)",
			wantErr: true,
		}, {
			// A nonexistent day cannot convert exactly, so fall back to years
			name:      "nonexistent day falls back to year subtraction",
			date1:     "31 FEB 1900",
			date2:     "1 MAR 1950",
			wantYears: 50,
			wantExact: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d1, err := ParseDate(tt.date1)
			if err != nil {
				t.Fatalf("ParseDate(%q) error = %v", tt.date1, err)
			}
			d2, err := ParseDate(tt.date2)
			if err != nil {
				t.Fatalf("ParseDate(%q) error = %v", tt.date2, err)
			}

			years, exact, err := YearsBetween(d1, d2)
			if tt.wantErr {
				if err == nil {
					t.Errorf("YearsBetween() expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("YearsBetween() error = %v", err)
			}
			if years != tt.wantYears {
				t.Errorf("YearsBetween() years = %d, want %d", years, tt.wantYears)
			}
			if exact != tt.wantExact {
				t.Errorf("YearsBetween() exact = %v, want %v", exact, tt.wantExact)
			}
		})
	}
}

// TestYearsBetween_Nil tests nil handling for YearsBetween
func TestYearsBetween_Nil(t *testing.T) {
	d1, _ := ParseDate("25 DEC 2020")

	tests := []struct {
		name string
		d1   *Date
		d2   *Date
	}{
		{"both nil", nil, nil},
		{"first nil", nil, d1},
		{"second nil", d1, nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, _, err := YearsBetween(tt.d1, tt.d2)
			if err == nil {
				t.Errorf("YearsBetween() expected error for nil dates, got nil")
			}
		})
	}
}

// TestDate_toJDN tests the internal JDN conversion helper
func TestDate_toJDN(t *testing.T) {
	tests := []struct {
		name    string
		date    *Date
		wantJDN int
		wantErr bool
	}{
		{
			name: "Gregorian date",
			date: &Date{
				Year:     2000,
				Month:    1,
				Day:      1,
				Calendar: CalendarGregorian,
			},
			wantJDN: 2451545,
		},
		{
			name: "Gregorian BC date",
			date: &Date{
				Year:     44,
				Month:    3,
				Day:      15,
				IsBC:     true,
				Calendar: CalendarGregorian,
			},
			wantJDN: 1705428,
		},
		{
			name: "Julian date",
			date: &Date{
				Year:     1582,
				Month:    10,
				Day:      4,
				Calendar: CalendarJulian,
			},
			wantJDN: 2299160,
		},
		{
			name: "Hebrew date",
			date: &Date{
				Year:     5785,
				Month:    1,
				Day:      1,
				Calendar: CalendarHebrew,
			},
			wantJDN: 2460587,
		},
		{
			name: "French Republican date",
			date: &Date{
				Year:     1,
				Month:    1,
				Day:      1,
				Calendar: CalendarFrenchRepublican,
			},
			wantJDN: 2375840,
		},
		{
			name: "Partial date (year only)",
			date: &Date{
				Year:     2000,
				Month:    0,
				Day:      0,
				Calendar: CalendarGregorian,
			},
			wantJDN: 2451545, // Defaults to Jan 1
		},
		{
			name: "Partial date (month+year)",
			date: &Date{
				Year:     2000,
				Month:    6,
				Day:      0,
				Calendar: CalendarGregorian,
			},
			wantJDN: 2451697, // June 1, 2000
		},
		{
			name: "Missing year",
			date: &Date{
				Year:     0,
				Month:    1,
				Day:      1,
				Calendar: CalendarGregorian,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			jdn, err := tt.date.toJDN()
			if tt.wantErr {
				if err == nil {
					t.Errorf("toJDN() expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("toJDN() error = %v", err)
			}
			if jdn != tt.wantJDN {
				t.Errorf("toJDN() = %d, want %d", jdn, tt.wantJDN)
			}
		})
	}
}

// TestParseDate_Interpreted tests the INT (interpreted) date modifier parsing
func TestParseDate_Interpreted(t *testing.T) {
	tests := []struct {
		name              string
		input             string
		wantYear          int
		wantMonth         int
		wantDay           int
		wantModifier      DateModifier
		wantIsInterpreted bool
		wantInterpFrom    string
		wantOriginal      string
	}{
		{
			name:              "basic INT with phrase",
			input:             "INT 1850 (about eighteen fifty)",
			wantYear:          1850,
			wantMonth:         0,
			wantDay:           0,
			wantModifier:      ModifierInterpreted,
			wantIsInterpreted: true,
			wantInterpFrom:    "about eighteen fifty",
			wantOriginal:      "INT 1850 (about eighteen fifty)",
		},
		{
			name:              "INT with full date and phrase",
			input:             "INT 25 DEC 1850 (Christmas day)",
			wantYear:          1850,
			wantMonth:         12,
			wantDay:           25,
			wantModifier:      ModifierInterpreted,
			wantIsInterpreted: true,
			wantInterpFrom:    "Christmas day",
			wantOriginal:      "INT 25 DEC 1850 (Christmas day)",
		},
		{
			name:              "INT with month and year",
			input:             "INT JAN 1900 (early in the new century)",
			wantYear:          1900,
			wantMonth:         1,
			wantDay:           0,
			wantModifier:      ModifierInterpreted,
			wantIsInterpreted: true,
			wantInterpFrom:    "early in the new century",
			wantOriginal:      "INT JAN 1900 (early in the new century)",
		},
		{
			name:              "INT without phrase (valid)",
			input:             "INT 1850",
			wantYear:          1850,
			wantMonth:         0,
			wantDay:           0,
			wantModifier:      ModifierInterpreted,
			wantIsInterpreted: true,
			wantInterpFrom:    "",
			wantOriginal:      "INT 1850",
		},
		{
			name:              "INT with nested parentheses",
			input:             "INT 1850 (he said (about) fifty)",
			wantYear:          1850,
			wantMonth:         0,
			wantDay:           0,
			wantModifier:      ModifierInterpreted,
			wantIsInterpreted: true,
			wantInterpFrom:    "he said (about) fifty",
			wantOriginal:      "INT 1850 (he said (about) fifty)",
		},
		{
			name:              "INT with empty phrase",
			input:             "INT 1850 ()",
			wantYear:          1850,
			wantMonth:         0,
			wantDay:           0,
			wantModifier:      ModifierInterpreted,
			wantIsInterpreted: true,
			wantInterpFrom:    "",
			wantOriginal:      "INT 1850 ()",
		},
		{
			name:              "INT with missing closing paren",
			input:             "INT 1850 (no closing",
			wantYear:          1850,
			wantMonth:         0,
			wantDay:           0,
			wantModifier:      ModifierInterpreted,
			wantIsInterpreted: true,
			wantInterpFrom:    "no closing",
			wantOriginal:      "INT 1850 (no closing",
		},
		{
			name:              "INT lowercase modifier",
			input:             "int 1850 (lowercase)",
			wantYear:          1850,
			wantMonth:         0,
			wantDay:           0,
			wantModifier:      ModifierInterpreted,
			wantIsInterpreted: true,
			wantInterpFrom:    "lowercase",
			wantOriginal:      "int 1850 (lowercase)",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			date, err := ParseDate(tt.input)
			if err != nil {
				t.Fatalf("ParseDate(%q) error = %v", tt.input, err)
			}

			if date.Year != tt.wantYear {
				t.Errorf("Year = %d, want %d", date.Year, tt.wantYear)
			}
			if date.Month != tt.wantMonth {
				t.Errorf("Month = %d, want %d", date.Month, tt.wantMonth)
			}
			if date.Day != tt.wantDay {
				t.Errorf("Day = %d, want %d", date.Day, tt.wantDay)
			}
			if date.Modifier != tt.wantModifier {
				t.Errorf("Modifier = %v, want %v", date.Modifier, tt.wantModifier)
			}
			if date.IsInterpreted != tt.wantIsInterpreted {
				t.Errorf("IsInterpreted = %v, want %v", date.IsInterpreted, tt.wantIsInterpreted)
			}
			if date.InterpretedFrom != tt.wantInterpFrom {
				t.Errorf("InterpretedFrom = %q, want %q", date.InterpretedFrom, tt.wantInterpFrom)
			}
			if date.Original != tt.wantOriginal {
				t.Errorf("Original = %q, want %q", date.Original, tt.wantOriginal)
			}
		})
	}
}

// TestParseDate_InterpretedRoundtrip tests that INT dates preserve their original string
func TestParseDate_InterpretedRoundtrip(t *testing.T) {
	tests := []string{
		"INT 1850 (about eighteen fifty)",
		"INT 25 DEC 1850 (Christmas day)",
		"INT JAN 1900 (early in the new century)",
		"INT 1850",
	}

	for _, input := range tests {
		t.Run(input, func(t *testing.T) {
			date, err := ParseDate(input)
			if err != nil {
				t.Fatalf("ParseDate(%q) error = %v", input, err)
			}

			if date.String() != input {
				t.Errorf("String() = %q, want %q", date.String(), input)
			}
		})
	}
}

// TestParseDate_InterpretedErrors tests error cases for INT dates
func TestParseDate_InterpretedErrors(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr string
	}{
		{
			name:    "INT with empty date",
			input:   "INT (only phrase)",
			wantErr: "empty date",
		},
		{
			name:    "INT with invalid date",
			input:   "INT INVALID (phrase)",
			wantErr: "invalid",
		},
		{
			name:    "INT with only modifier",
			input:   "INT",
			wantErr: "empty date",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ParseDate(tt.input)
			if err == nil {
				t.Fatalf("ParseDate(%q) expected error, got nil", tt.input)
			}
			if tt.wantErr != "" && !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("Error message = %q, want substring %q", err.Error(), tt.wantErr)
			}
		})
	}
}

// TestParseDate_InterpretedWithBC tests INT dates with B.C. suffix
func TestParseDate_InterpretedWithBC(t *testing.T) {
	tests := []struct {
		name           string
		input          string
		wantYear       int
		wantIsBC       bool
		wantInterpFrom string
	}{
		{
			name:           "INT with BC",
			input:          "INT 44 BC (death of Caesar)",
			wantYear:       44,
			wantIsBC:       true,
			wantInterpFrom: "death of Caesar",
		},
		{
			name:           "INT with BCE",
			input:          "INT 500 BCE (approximate)",
			wantYear:       500,
			wantIsBC:       true,
			wantInterpFrom: "approximate",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			date, err := ParseDate(tt.input)
			if err != nil {
				t.Fatalf("ParseDate(%q) error = %v", tt.input, err)
			}

			if date.Year != tt.wantYear {
				t.Errorf("Year = %d, want %d", date.Year, tt.wantYear)
			}
			if date.IsBC != tt.wantIsBC {
				t.Errorf("IsBC = %v, want %v", date.IsBC, tt.wantIsBC)
			}
			if date.InterpretedFrom != tt.wantInterpFrom {
				t.Errorf("InterpretedFrom = %q, want %q", date.InterpretedFrom, tt.wantInterpFrom)
			}
			if date.Modifier != ModifierInterpreted {
				t.Errorf("Modifier = %v, want ModifierInterpreted", date.Modifier)
			}
			if !date.IsInterpreted {
				t.Error("IsInterpreted = false, want true")
			}
		})
	}
}

// TestParseDate_RejectsDayZeroAndYearZero pins issue #701: no calendar has a
// day 0 or a year 0, and 0 is the "absent" sentinel for both fields, so a
// written 0 must be refused rather than read as a partial date.
func TestParseDate_RejectsDayZeroAndYearZero(t *testing.T) {
	tests := []struct {
		input   string
		wantErr string
	}{
		{"0 JAN 1850", "invalid day: 0 (a day of the month is 1-31)"},
		{"00 JAN 1850", "invalid day: 00 (a day of the month is 1-31)"},
		{"@#DHEBREW@ 0 TSH 5785", "invalid day: 0 (a day of the month is 1-31)"},
		{"1 JAN 0", "invalid year: 0 (there is no year 0"},
		{"0 BC", "invalid year: 0 (there is no year 0"},
		{"0", "invalid year: 0 (there is no year 0"},
		{"JAN 0000", "invalid year: 0000 (there is no year 0"},
		{"0/1", "invalid year: 0 (there is no year 0"},
		{"1750/0000", "invalid year: 0000 (there is no year 0"},
		{"1 JAN 1750/000", "invalid year: 000 (there is no year 0"},
		{"BET 1850 AND 0", "invalid end date in range: invalid year: 0 (there is no year 0"},
		{"FROM 0 JAN 1850 TO 1860", "invalid start date in period: invalid day: 0"},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got, err := ParseDate(tt.input)
			if err == nil {
				t.Fatalf("ParseDate(%q) = %+v, want error containing %q", tt.input, got, tt.wantErr)
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("ParseDate(%q) error = %q, want it to contain %q", tt.input, err, tt.wantErr)
			}
		})
	}
}

// TestParseDate_RejectsSignedNumbers pins issue #701: strconv.Atoi accepted a
// sign, so "-1850" parsed as year -1850 with IsBC false and passed Validate.
// A B.C. year is written with a BC suffix; the error names the component.
func TestParseDate_RejectsSignedNumbers(t *testing.T) {
	tests := []struct {
		input   string
		wantErr string
	}{
		{"-1850", "invalid year: -1850 (a date number has no sign"},
		{"+1850", "invalid year: +1850 (a date number has no sign"},
		{"JAN -1850", "invalid year: -1850 (a date number has no sign"},
		{"@#DHEBREW@ -5785", "invalid year: -5785 (a date number has no sign"},
		{"-5 JAN 1850", "invalid day: -5 (a date number has no sign"},
		{"+5 JAN 1850", "invalid day: +5 (a date number has no sign"},
		{"-1750/51", "invalid primary year in dual date: -1750 (a date number has no sign"},
		{"1750/-1", "invalid secondary year in dual date: -1 (a date number has no sign"},
		{"1750/+51", "invalid secondary year in dual date: +51 (a date number has no sign"},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got, err := ParseDate(tt.input)
			if err == nil {
				t.Fatalf("ParseDate(%q) = %+v, want error containing %q", tt.input, got, tt.wantErr)
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("ParseDate(%q) error = %q, want it to contain %q", tt.input, err, tt.wantErr)
			}
		})
	}
}

// TestParseDate_LeadingZerosStillParse pins that refusing a sign and a
// written 0 leaves zero-padded numbers alone.
func TestParseDate_LeadingZerosStillParse(t *testing.T) {
	date, err := ParseDate("01 JAN 0850")
	if err != nil {
		t.Fatalf("ParseDate error = %v", err)
	}
	if date.Day != 1 || date.Month != 1 || date.Year != 850 {
		t.Errorf("got %d/%d/%d, want 1/1/850", date.Day, date.Month, date.Year)
	}
}

// TestDate_Validate_ReversedRange pins issue #701: a range or period whose
// start is entirely after its end is an error naming the range, while
// endpoints of differing precision that overlap stay valid.
func TestDate_Validate_ReversedRange(t *testing.T) {
	reversed := []string{
		"BET 1860 AND 1850",
		"FROM 1860 TO 1850",
		"BET 2 JAN 1850 AND 1 JAN 1850",
		"BET FEB 1850 AND JAN 1850",
		"BET 1850 BC AND 1860 BC",
		"BET 1 AND 1 BC",
		"BET @#DJULIAN@ 1 JAN 1700 AND @#DGREGORIAN@ 5 JAN 1700",
		"BET 11 FEB 1731/32 AND 1 DEC 1731", // New Style: 11 FEB 1732
	}
	for _, input := range reversed {
		t.Run(input, func(t *testing.T) {
			date, err := ParseDate(input)
			if err != nil {
				t.Fatalf("ParseDate error = %v", err)
			}
			err = date.Validate()
			want := `invalid date range "` + input + `": the end date is before the start date`
			if err == nil || err.Error() != want {
				t.Errorf("Validate() = %v, want %q", err, want)
			}
		})
	}

	ordered := []string{
		"BET JAN 1850 AND 1850",
		"BET 1850 AND JAN 1850",
		"BET 15 JAN 1850 AND JAN 1850",
		"BET 1850 AND 1850",
		"FROM 1850 TO 1860",
		"BET 1860 BC AND 1850 BC",
		"BET 1 BC AND 1",
		"BET @#DJULIAN@ 1 JAN 1700 AND @#DGREGORIAN@ 12 JAN 1700",
		"BET 20 DEC 1731 AND 11 FEB 1731/32",
	}
	for _, input := range ordered {
		t.Run(input, func(t *testing.T) {
			date, err := ParseDate(input)
			if err != nil {
				t.Fatalf("ParseDate error = %v", err)
			}
			if err := date.Validate(); err != nil {
				t.Errorf("Validate() = %v, want nil", err)
			}
		})
	}

	t.Run("hand-built", func(t *testing.T) {
		date := &Date{Year: 1860, Modifier: ModifierBetween, EndDate: &Date{Year: 1850}}
		want := "invalid date range: the end date is before the start date"
		if err := date.Validate(); err == nil || err.Error() != want {
			t.Errorf("Validate() = %v, want %q", err, want)
		}
	})
}

// TestDate_Validate_YearRange pins issue #701: a year beyond maxBoundsYear
// either side of the epoch is an error, so arithmetic on a hand-built Date
// (dual-year checks, Bounds) cannot overflow.
func TestDate_Validate_YearRange(t *testing.T) {
	tests := []struct {
		name    string
		date    *Date
		wantErr string // "" means valid
	}{
		{"MaxInt year with huge day", &Date{Year: math.MaxInt, Day: 99999999999}, "invalid date: year 9223372036854775807 is beyond 1000000"},
		{"MinInt year", &Date{Year: math.MinInt}, "is beyond 1000000"},
		{"just beyond", &Date{Year: maxBoundsYear + 1}, "invalid date: year 1000001 is beyond 1000000"},
		{"MaxInt year with dual year", &Date{Year: math.MaxInt, DualYear: math.MinInt}, "is beyond 1000000"},
		{"end date beyond", &Date{Year: 1850, Modifier: ModifierBetween, EndDate: &Date{Year: -maxBoundsYear - 1}}, "invalid end date: invalid date: year -1000001 is beyond 1000000"},
		{"at the limit", &Date{Year: maxBoundsYear}, ""},
		{"at the negative limit", &Date{Year: -maxBoundsYear}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.date.Validate()
			if tt.wantErr == "" {
				if err != nil {
					t.Errorf("Validate() = %v, want nil", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("Validate() = %v, want error containing %q", err, tt.wantErr)
			}
		})
	}

	t.Run("parsed", func(t *testing.T) {
		date, err := ParseDate("1 JAN 99999999")
		if err != nil {
			t.Fatalf("ParseDate error = %v", err)
		}
		if err := date.Validate(); err == nil || !strings.Contains(err.Error(), "year 99999999 is beyond 1000000") {
			t.Errorf("Validate() = %v, want year-range error", err)
		}
	})
}
