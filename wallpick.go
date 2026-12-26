// Package wallpick finds the UTC instants behind a date and time on a local
// clock. A skipped reading has no candidates, and a repeated one has more
// than one. The caller decides which occurrence to use.
package wallpick

import (
	"errors"
	"fmt"
	"slices"
	"time"
)

var (
	// ErrNilLocation indicates that no time zone was supplied.
	ErrNilLocation = errors.New("wallpick: nil location")
	// ErrYearRange indicates a local year outside 1900 through 2100.
	ErrYearRange = errors.New("wallpick: local year must be between 1900 and 2100")
	// ErrInvalidLocal indicates a malformed date or clock reading.
	ErrInvalidLocal = errors.New("wallpick: invalid local date or time")
	// ErrOffsetRange indicates a UTC offset outside the supported search window.
	ErrOffsetRange = errors.New("wallpick: UTC offset exceeds 24 hours")
)

// Local is a civil date and time without an offset or a location.
// Fields follow the Gregorian calendar and a 24-hour clock.
// Days start at 1. Seconds run from 0 to 59.
type Local struct {
	Year       int
	Month      time.Month
	Day        int
	Hour       int
	Minute     int
	Second     int
	Nanosecond int
}

const maxOffset = 24 * time.Hour

// Candidates returns the distinct UTC instants that display as v in loc,
// earliest first. A valid clock reading skipped by a zone change returns
// an empty slice and no error. Use len to distinguish gaps from folds.
//
// The supported local years are 1900 through 2100, inclusive. Use an IANA
// location loaded by [time.LoadLocation], UTC, or a fixed zone. Offsets must
// lie between -24 and +24 hours. Results depend on the caller's zone data.
func Candidates(v Local, loc *time.Location) ([]time.Time, error) {
	if loc == nil {
		return nil, ErrNilLocation
	}
	if v.Year < 1900 || v.Year > 2100 {
		return nil, fmt.Errorf("%w: %d", ErrYearRange, v.Year)
	}

	// UTC is a coordinate system here. Constructing v in loc would already
	// choose a side of a transition, losing information before the search.
	wall := time.Date(v.Year, v.Month, v.Day, v.Hour, v.Minute, v.Second, v.Nanosecond, time.UTC)
	if fields(wall) != v {
		return nil, fmt.Errorf("%w: %+v", ErrInvalidLocal, v)
	}

	var matches []time.Time
	last := wall.Add(maxOffset)
	for at := wall.Add(-maxOffset); !at.After(last); {
		zoned := at.In(loc)
		_, offset := zoned.Zone()
		if offset < -86400 || offset > 86400 {
			return nil, fmt.Errorf("%w: %d seconds", ErrOffsetRange, offset)
		}

		// Each offset gives exactly one possible instant. A round trip
		// rejects offsets that were not in effect at that instant.
		candidate := wall.Add(-time.Duration(offset) * time.Second)
		if fields(candidate.In(loc)) == v && !slices.Contains(matches, candidate) {
			matches = append(matches, candidate)
		}

		_, end := zoned.ZoneBounds()
		if end.IsZero() {
			break
		}
		if !end.After(at) {
			// Extended POSIX rules can report the end of a 365-day year
			// on December 31 of a leap year, after its final transition.
			// Resume at the next UTC year instead of revisiting that bound.
			end = time.Date(at.UTC().Year()+1, time.January, 1, 0, 0, 0, 0, time.UTC)
		}
		at = end
	}
	slices.SortFunc(matches, time.Time.Compare)
	return matches, nil
}

func fields(t time.Time) Local {
	year, month, day := t.Date()
	hour, minute, second := t.Clock()
	return Local{
		Year: year, Month: month, Day: day,
		Hour: hour, Minute: minute, Second: second, Nanosecond: t.Nanosecond(),
	}
}
