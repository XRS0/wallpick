// Plan a daily run without shifting the requested local time across DST.
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"
	_ "time/tzdata"

	"github.com/XRS0/wallpick"
)

func run() error {
	name := flag.String("zone", "Europe/Berlin", "IANA location")
	start := flag.String("start", "2026-10-24T02:30", "local YYYY-MM-DDTHH:MM")
	days := flag.Int("days", 3, "number of calendar days")
	pick := flag.String("pick", "later", "strict, earlier or later")
	flag.Parse()
	policy, ok := map[string]wallpick.Policy{"strict": wallpick.Strict, "earlier": wallpick.Earlier, "later": wallpick.Later}[*pick]
	if !ok {
		return fmt.Errorf("unknown policy %q", *pick)
	}
	loc, err := time.LoadLocation(*name)
	if err != nil {
		return err
	}

	// Parse without a zone so neither side of a fold is chosen prematurely.
	t, err := time.Parse("2006-01-02T15:04", *start)
	if err != nil {
		return err
	}
	local := wallpick.Local{Year: t.Year(), Month: t.Month(), Day: t.Day(), Hour: t.Hour(), Minute: t.Minute()}
	for d, err := range wallpick.Daily(local, loc, *days) {
		if err != nil {
			return err
		}
		v := d.Local
		fmt.Printf("%04d-%02d-%02d %02d:%02d  ", v.Year, v.Month, v.Day, v.Hour, v.Minute)
		var choices []string
		for _, instant := range d.Instants {
			choices = append(choices, instant.Format(time.RFC3339))
		}
		when, err := d.Pick(policy)
		switch {
		case errors.Is(err, wallpick.ErrGap):
			fmt.Println("skip")
		case errors.Is(err, wallpick.ErrAmbiguous):
			fmt.Printf("choose between %s\n", strings.Join(choices, " and "))
		case err != nil:
			return err
		default:
			fmt.Printf("run %s  (%s)\n", when.Format(time.RFC3339), when.In(loc).Format("MST -07:00"))
		}
	}
	return nil
}
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
