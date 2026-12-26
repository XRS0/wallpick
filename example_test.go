package wallpick_test

import (
	"errors"
	"fmt"
	"time"
	_ "time/tzdata"

	"github.com/XRS0/wallpick"
)

func ExampleCandidates() {
	berlin, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		panic(err)
	}
	for _, local := range []wallpick.Local{
		{Year: 2026, Month: time.March, Day: 29, Hour: 2, Minute: 30},
		{Year: 2026, Month: time.October, Day: 25, Hour: 2, Minute: 30},
	} {
		times, err := wallpick.Candidates(local, berlin)
		if err != nil {
			panic(err)
		}
		fmt.Printf("%s: %d candidates\n", local.Month, len(times))
		for _, t := range times {
			fmt.Println(t.Format(time.RFC3339))
		}
	}
	// Output:
	// March: 0 candidates
	// October: 2 candidates
	// 2026-10-25T00:30:00Z
	// 2026-10-25T01:30:00Z
}

func ExampleCandidates_halfHour() {
	loc, err := time.LoadLocation("Australia/Lord_Howe")
	if err != nil {
		panic(err)
	}
	v := wallpick.Local{Year: 2026, Month: time.April, Day: 5, Hour: 1, Minute: 45}
	times, err := wallpick.Candidates(v, loc)
	if err != nil {
		panic(err)
	}
	for _, t := range times {
		fmt.Println(t.Format(time.RFC3339), t.In(loc).Format("15:04 -07:00"))
	}
	// Output:
	// 2026-04-04T14:45:00Z 01:45 +11:00
	// 2026-04-04T15:15:00Z 01:45 +10:30
}

func ExampleCandidates_invalidDate() {
	v := wallpick.Local{Year: 2026, Month: time.April, Day: 31}
	_, err := wallpick.Candidates(v, time.UTC)
	fmt.Println(errors.Is(err, wallpick.ErrInvalidLocal))
	// Output:
	// true
}
