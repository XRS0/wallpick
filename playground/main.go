//go:build js && wasm

// This entry point runs the real Go package and embeds the IANA time zone data.
package main

import (
	"encoding/json"
	"syscall/js"
	"time"
	_ "time/tzdata"

	"github.com/XRS0/wallpick"
)

type instant struct {
	UTC    string `json:"utc"`
	Zone   string `json:"zone"`
	Offset string `json:"offset"`
}
type day struct {
	Date  string `json:"date"`
	Count int    `json:"count"`
}
type result struct {
	Choices []instant `json:"choices"`
	Days    []day     `json:"days"`
	Error   string    `json:"error,omitempty"`
}

func civil(t time.Time) wallpick.Local {
	return wallpick.Local{Year: t.Year(), Month: t.Month(), Day: t.Day(), Hour: t.Hour(), Minute: t.Minute()}
}
func compute(args []js.Value) result {
	locName := args[0].String()
	if locName == "" || locName == "Local" || len(locName) > 100 {
		return result{Error: "Use a named time zone such as Europe/Berlin."}
	}
	loc, err := time.LoadLocation(locName)
	if err != nil {
		return result{Error: "Unknown time zone. Choose a name from the list."}
	}
	clock, err := time.Parse("2006-01-02T15:04", args[1].String())
	if err != nil {
		return result{Error: "Enter the date and time to the nearest minute."}
	}
	matches, err := wallpick.Candidates(civil(clock), loc)
	if err != nil {
		return result{Error: err.Error()}
	}
	out := result{Choices: []instant{}}
	for _, utc := range matches {
		t := utc.In(loc)
		zone, _ := t.Zone()
		off := t.Format("-07:00")
		if t.Format("05") != utc.Format("05") {
			off = t.Format("-07:00:00")
		}
		out.Choices = append(out.Choices, instant{utc.Format(time.RFC3339), zone, off})
	}
	start := clock.AddDate(0, 0, -2)
	if start.Year() < 1900 {
		start = time.Date(1900, 1, 1, clock.Hour(), clock.Minute(), 0, 0, time.UTC)
	}
	if start.AddDate(0, 0, 4).Year() > 2100 {
		start = time.Date(2100, 12, 27, clock.Hour(), clock.Minute(), 0, 0, time.UTC)
	}
	for entry, err := range wallpick.Daily(civil(start), loc, 5) {
		if err != nil {
			return result{Error: err.Error()}
		}
		d := entry.Local
		date := time.Date(d.Year, d.Month, d.Day, 0, 0, 0, 0, time.UTC)
		out.Days = append(out.Days, day{date.Format("2006-01-02"), len(entry.Instants)})
	}
	return out
}
func main() {
	js.Global().Set("runExample", js.FuncOf(func(_ js.Value, args []js.Value) any {
		if len(args) != 2 {
			return `{"error":"Missing input."}`
		}
		data, _ := json.Marshal(compute(args))
		return string(data)
	}))
	select {}
}
