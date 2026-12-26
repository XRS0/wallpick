package wallpick_test

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/XRS0/wallpick"
)

func zone(t *testing.T, name string) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation(name)
	if err != nil {
		t.Fatal(err)
	}
	return loc
}

func TestCandidates(t *testing.T) {
	berlin := zone(t, "Europe/Berlin")
	lordHowe := zone(t, "Australia/Lord_Howe")
	tests := []struct {
		name string
		loc  *time.Location
		v    wallpick.Local
		want []string
	}{
		{
			"ordinary", berlin, wallpick.Local{Year: 2026, Month: 6, Day: 5, Hour: 11, Minute: 32, Second: 41, Nanosecond: 123},
			[]string{"2026-06-05T09:32:41.000000123Z"},
		},
		{
			"last instant before gap", berlin, wallpick.Local{Year: 2026, Month: 3, Day: 29, Hour: 1, Minute: 59, Second: 59, Nanosecond: 999999999},
			[]string{"2026-03-29T00:59:59.999999999Z"},
		},
		{"first skipped reading", berlin, wallpick.Local{Year: 2026, Month: 3, Day: 29, Hour: 2}, nil},
		{
			"first instant after gap", berlin, wallpick.Local{Year: 2026, Month: 3, Day: 29, Hour: 3},
			[]string{"2026-03-29T01:00:00Z"},
		},
		{
			"fold begins", berlin, wallpick.Local{Year: 2026, Month: 10, Day: 25, Hour: 2},
			[]string{"2026-10-25T00:00:00Z", "2026-10-25T01:00:00Z"},
		},
		{
			"fold ends", berlin, wallpick.Local{Year: 2026, Month: 10, Day: 25, Hour: 3},
			[]string{"2026-10-25T02:00:00Z"},
		},
		{
			"west of UTC", zone(t, "America/New_York"), wallpick.Local{Year: 2026, Month: 11, Day: 1, Hour: 1, Minute: 30},
			[]string{"2026-11-01T05:30:00Z", "2026-11-01T06:30:00Z"},
		},
		{
			"half hour fold", lordHowe, wallpick.Local{Year: 2026, Month: 4, Day: 5, Hour: 1, Minute: 45},
			[]string{"2026-04-04T14:45:00Z", "2026-04-04T15:15:00Z"},
		},
		{"half hour gap", lordHowe, wallpick.Local{Year: 2026, Month: 10, Day: 4, Hour: 2, Minute: 15}, nil},
		{"skipped date", zone(t, "Pacific/Apia"), wallpick.Local{Year: 2011, Month: 12, Day: 30, Hour: 12}, nil},
		{
			"UTC leap day", time.UTC, wallpick.Local{Year: 2000, Month: 2, Day: 29},
			[]string{"2000-02-29T00:00:00Z"},
		},
		{
			"extended zone rules at leap year end", berlin, wallpick.Local{Year: 2040, Month: 12, Day: 31, Hour: 12},
			[]string{"2040-12-31T11:00:00Z"},
		},
		{
			"second precision", time.FixedZone("seconds", 61), wallpick.Local{Year: 2024, Month: 1, Day: 1},
			[]string{"2023-12-31T23:58:59Z"},
		},
		{
			"lower year and earliest possible instant", time.FixedZone("east", 86400), wallpick.Local{Year: 1900, Month: 1, Day: 1},
			[]string{"1899-12-31T00:00:00Z"},
		},
		{
			"upper year and latest possible instant", time.FixedZone("west", -86400), wallpick.Local{Year: 2100, Month: 12, Day: 31},
			[]string{"2101-01-01T00:00:00Z"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := wallpick.Candidates(tc.v, tc.loc)
			if err != nil {
				t.Fatal(err)
			}
			var formatted []string
			for i, candidate := range got {
				if candidate.Location() != time.UTC {
					t.Errorf("candidate %d is not UTC", i)
				}
				if i > 0 && !got[i-1].Before(candidate) {
					t.Errorf("non-increasing sequence %v", got)
				}
				formatted = append(formatted, candidate.Format(time.RFC3339Nano))
			}
			if !slices.Equal(formatted, tc.want) {
				t.Fatalf("got %v, want %v", formatted, tc.want)
			}
		})
	}
}

func TestInvalidInput(t *testing.T) {
	valid := wallpick.Local{Year: 2026, Month: 1, Day: 1}
	for _, tc := range []struct {
		v   wallpick.Local
		loc *time.Location
		err error
	}{
		{valid, nil, wallpick.ErrNilLocation},
		{valid, time.FixedZone("east", 86401), wallpick.ErrOffsetRange},
		{valid, time.FixedZone("west", -86401), wallpick.ErrOffsetRange},
		{wallpick.Local{Year: 1899, Month: 12, Day: 31}, time.UTC, wallpick.ErrYearRange},
		{wallpick.Local{Year: 2101, Month: 1, Day: 1}, time.UTC, wallpick.ErrYearRange},
		{wallpick.Local{Year: 1900, Month: 2, Day: 29}, time.UTC, wallpick.ErrInvalidLocal},
		{wallpick.Local{Year: 2026, Month: 13, Day: 1}, time.UTC, wallpick.ErrInvalidLocal},
		{wallpick.Local{Year: 2026, Month: 1, Day: 0}, time.UTC, wallpick.ErrInvalidLocal},
		{wallpick.Local{Year: 2026, Month: 1, Day: 1, Hour: 24}, time.UTC, wallpick.ErrInvalidLocal},
		{wallpick.Local{Year: 2026, Month: 1, Day: 1, Minute: -1}, time.UTC, wallpick.ErrInvalidLocal},
		{wallpick.Local{Year: 2026, Month: 1, Day: 1, Second: 60}, time.UTC, wallpick.ErrInvalidLocal},
		{wallpick.Local{Year: 2026, Month: 1, Day: 1, Nanosecond: 1e9}, time.UTC, wallpick.ErrInvalidLocal},
	} {
		got, err := wallpick.Candidates(tc.v, tc.loc)
		if len(got) > 0 || !errors.Is(err, tc.err) {
			t.Errorf("%+v in %v: got (%v, %v), want %v", tc.v, tc.loc, got, err, tc.err)
		}
	}
}
