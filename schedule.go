package wallpick

import (
	"errors"
	"fmt"
	"iter"
	"time"
)

// Policy specifies how to choose an instant for a repeated clock reading.
// No policy silently shifts a nonexistent reading across a clock change.
type Policy uint8

const (
	// Strict accepts only unambiguous readings. It is the zero value.
	Strict Policy = iota
	// Earlier chooses the earliest matching UTC instant.
	Earlier
	// Later chooses the latest matching UTC instant.
	Later
)

var (
	// ErrGap means that no instant displays the requested wall time.
	ErrGap = errors.New("wallpick: nonexistent local time")
	// ErrAmbiguous means that Strict refused multiple possible instants.
	ErrAmbiguous = errors.New("wallpick: ambiguous local time")
	// ErrInvalidPolicy indicates an unknown Policy value.
	ErrInvalidPolicy = errors.New("wallpick: invalid selection policy")
	// ErrInvalidDays means the number of requested calendar days was negative.
	ErrInvalidDays = errors.New("wallpick: days must be nonnegative")
)

// Day groups one requested wall reading with all its matching UTC instants,
// ordered from earliest to latest. Instants is empty on a skipped reading.
type Day struct {
	Local    Local
	Instants []time.Time
}

// Pick applies policy to a result of [Daily] without looking up the zone
// again. The zero time accompanies every error. For a manually constructed
// Day the caller is responsible for supplying ordered candidates.
func (d Day) Pick(policy Policy) (time.Time, error) {
	if policy > Later {
		return time.Time{}, fmt.Errorf("%w: %d", ErrInvalidPolicy, policy)
	}
	switch len(d.Instants) {
	case 0:
		return time.Time{}, ErrGap
	case 1:
		return d.Instants[0], nil
	}
	switch policy {
	case Earlier:
		return d.Instants[0], nil
	case Later:
		return d.Instants[len(d.Instants)-1], nil
	default:
		return time.Time{}, ErrAmbiguous
	}
}

// Resolve chooses a single UTC instant. A skipped reading produces ErrGap
// under all policies. A repeated reading produces ErrAmbiguous with Strict.
// For access to every occurrence, use [Candidates].
func Resolve(v Local, loc *time.Location, policy Policy) (time.Time, error) {
	times, err := Candidates(v, loc)
	if err != nil {
		return time.Time{}, err
	}
	return (Day{Local: v, Instants: times}).Pick(policy)
}

// Daily visits consecutive calendar dates beginning with the start date.
// It keeps the clock fields fixed. A skipped or repeated reading occupies one day.
// Each result owns its Instants slice.
//
// A count of zero yields nothing. A negative count, invalid input or an
// out-of-range date yields a zero Day and one error, then ends the sequence.
// Dates are evaluated lazily and iteration can stop after any day.
func Daily(start Local, loc *time.Location, days int) iter.Seq2[Day, error] {
	return func(yield func(Day, error) bool) {
		if days < 0 {
			yield(Day{}, ErrInvalidDays)
			return
		}
		v := start
		for range days {
			times, err := Candidates(v, loc)
			if err != nil {
				yield(Day{}, err)
				return
			}
			if !yield(Day{Local: v, Instants: times}, nil) {
				return
			}
			// Advance a civil date in UTC coordinates. Adding a duration to
			// a resolved instant would drift at offset changes and skip gaps.
			v.Year, v.Month, v.Day = time.Date(v.Year, v.Month, v.Day+1, 0, 0, 0, 0, time.UTC).Date()
		}
	}
}
