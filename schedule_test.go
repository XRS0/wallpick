package wallpick_test

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/XRS0/wallpick"
)

func TestResolve(t *testing.T) {
	loc := zone(t, "Australia/Lord_Howe")
	fold := wallpick.Local{Year: 2026, Month: 4, Day: 5, Hour: 1, Minute: 45}
	gap := wallpick.Local{Year: 2026, Month: 10, Day: 4, Hour: 2, Minute: 15}
	single := wallpick.Local{Year: 2026, Month: 4, Day: 6, Hour: 1, Minute: 45}
	for _, tc := range []struct {
		v      wallpick.Local
		policy wallpick.Policy
		want   string
		cause  error
	}{
		{fold, wallpick.Strict, "", wallpick.ErrAmbiguous},
		{fold, wallpick.Earlier, "2026-04-04T14:45:00Z", nil},
		{fold, wallpick.Later, "2026-04-04T15:15:00Z", nil},
		{single, wallpick.Strict, "2026-04-05T15:15:00Z", nil},
		{single, wallpick.Later, "2026-04-05T15:15:00Z", nil},
		{single, 7, "", wallpick.ErrInvalidPolicy},
		{gap, wallpick.Strict, "", wallpick.ErrGap},
		{gap, wallpick.Earlier, "", wallpick.ErrGap},
		{gap, wallpick.Later, "", wallpick.ErrGap},
		{wallpick.Local{Year: 2026, Month: 2, Day: 29}, wallpick.Earlier, "", wallpick.ErrInvalidLocal},
	} {
		got, err := wallpick.Resolve(tc.v, loc, tc.policy)
		if !errors.Is(err, tc.cause) || err != nil && !got.IsZero() || err == nil && got.Format(time.RFC3339) != tc.want {
			t.Errorf("%+v policy %d: got (%v, %v), want (%s, %v)", tc.v, tc.policy, got, err, tc.want, tc.cause)
		}
	}
}

func TestDailyRetainsSkippedDate(t *testing.T) {
	loc := zone(t, "Pacific/Apia")
	start := wallpick.Local{Year: 2011, Month: 12, Day: 29, Hour: 9, Nanosecond: 7}
	n := 0
	for day, err := range wallpick.Daily(start, loc, 4) {
		if err != nil {
			t.Fatal(err)
		}
		date := time.Date(2011, time.December, 29+n, 0, 0, 0, 0, time.UTC)
		want := start
		want.Year, want.Month, want.Day = date.Date()
		if day.Local != want {
			t.Fatalf("day %d: got %+v, want %+v", n, day.Local, want)
		}
		tm, err := day.Pick(wallpick.Strict)
		if n == 1 {
			if len(day.Instants) != 0 || !errors.Is(err, wallpick.ErrGap) {
				t.Fatalf("skipped day: %v %v", day, err)
			}
		} else if err != nil || tm.In(loc).Day() != want.Day || tm.In(loc).Hour() != 9 || tm.Nanosecond() != 7 {
			t.Fatalf("day %d: %v %v", n, day, err)
		}
		n++
	}
	if n != 4 {
		t.Fatalf("%d days", n)
	}
}

func TestDailyBounds(t *testing.T) {
	last := wallpick.Local{Year: 2100, Month: 12, Day: 31}
	for _, tc := range []struct {
		days, valid int
		err         error
	}{
		{-1, 0, wallpick.ErrInvalidDays}, {0, 0, nil}, {1, 1, nil}, {2, 1, wallpick.ErrYearRange},
	} {
		count := 0
		var failure error
		for d, err := range wallpick.Daily(last, time.UTC, tc.days) {
			if failure != nil {
				t.Fatal("yield after error")
			}
			if err != nil {
				if d.Local != (wallpick.Local{}) || d.Instants != nil {
					t.Fatal("nonzero error result")
				}
				failure = err
				continue
			}
			count++
		}
		if count != tc.valid || !errors.Is(failure, tc.err) {
			t.Fatalf("%d: %d %v", tc.days, count, failure)
		}
	}
	for day, err := range wallpick.Daily(last, time.UTC, 2) {
		if day.Local != last || err != nil {
			t.Fatal(day, err)
		}
		break
	}
}

func ExampleDaily() {
	loc, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		panic(err)
	}
	start := wallpick.Local{Year: 2026, Month: 10, Day: 24, Hour: 2, Minute: 30}
	for day, err := range wallpick.Daily(start, loc, 3) {
		if err != nil {
			panic(err)
		}
		run, err := day.Pick(wallpick.Later)
		if err != nil {
			panic(err)
		}
		fmt.Printf("Oct %d: %d available, run at %s\n", day.Local.Day, len(day.Instants), run.Format("15:04Z"))
	}
	// Output:
	// Oct 24: 1 available, run at 00:30Z
	// Oct 25: 2 available, run at 01:30Z
	// Oct 26: 1 available, run at 01:30Z
}
