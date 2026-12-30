[![wallpick — Two clocks in a mountaintop observatory show a sunrise and a night sky](assets/cover.webp)](https://xrs0.github.io/wallpick/)

<h3 align="center">Which 02:30 did the user mean?</h3>

<p align="center"><strong><a href="https://xrs0.github.io/wallpick/">Try in browser</a></strong> &nbsp; · &nbsp; <a href="https://github.com/XRS0/wallpick/releases/download/v0.2.0/wallpick.html">Offline HTML</a> &nbsp; · &nbsp; <a href="#install">Install</a> &nbsp; · &nbsp; <a href="examples/agenda/main.go">Go example</a> &nbsp; · &nbsp; <a href="https://pkg.go.dev/github.com/XRS0/wallpick">Go reference</a> &nbsp; · &nbsp; <a href="https://github.com/XRS0/wallpick/releases/tag/v0.2.0">v0.2.0</a></p>

Map a local date and clock reading to every matching UTC instant. A scheduler can ask for clarification, skip a gap or choose a specific occurrence.

[![Berlin has two, zero or one matching instants. Lord Howe repeats half an hour and Apia skips a day.](assets/preview.gif)](https://xrs0.github.io/wallpick/)

**[Explore the transitions](https://xrs0.github.io/wallpick/)** · Choose **Repeat** for two instants in Berlin, **30 min** for Lord Howe’s shorter change, or **Lost day** for 30 December 2011 in Apia. Pick a neighboring date to see its UTC matches.

The [playground](playground/) runs this Go library in your browser through WebAssembly. Inputs stay in the tab.

<details>
<summary>Spring and autumn in Berlin</summary>

![Berlin's 02:30 clock reading maps to zero UTC instants in March and two in October](assets/example.svg)

</details>

## Three days in Berlin

| Local date and time | First UTC instant | Second UTC instant |
| --- | --- | --- |
| 29 March 2026, 02:30 | *Skipped by the spring clock change* | — |
| 30 March 2026, 02:30 | 00:30Z | — |
| 25 October 2026, 02:30 | 00:30Z | 01:30Z |

```go
berlin, err := time.LoadLocation("Europe/Berlin")
if err != nil {
    return err
}
v := wallpick.Local{
    Year: 2026, Month: time.October, Day: 25,
    Hour: 2, Minute: 30,
}
times, err := wallpick.Candidates(v, berlin)
if err != nil {
    return err
}
for _, instant := range times {
    fmt.Println(instant.Format(time.RFC3339))
}
```

```text
2026-10-25T00:30:00Z
2026-10-25T01:30:00Z
```

## Install

Go 1.23 or later. No third-party dependencies.

```sh
go get github.com/XRS0/wallpick@v0.2.0
```

```go
import "github.com/XRS0/wallpick"
```

Load the location in your application. If your deployment lacks a system time zone database, add `import _ "time/tzdata"` to your main package to include Go's fallback data.

## Pick one occurrence

Use `Resolve` when you need one timestamp. In Berlin, 02:30 appears twice on October 25, 2026. A calendar invite can ask for clarification, while a scheduled task can always choose the later occurrence.

```go
v := wallpick.Local{Year: 2026, Month: 10, Day: 25, Hour: 2, Minute: 30}
instant, err := wallpick.Resolve(v, berlin, wallpick.Later)
if err != nil {
    return err
}
fmt.Println(instant.Format(time.RFC3339)) // 2026-10-25T01:30:00Z
```

| Reading in Berlin | `Strict` | `Earlier` | `Later` |
| --- | --- | --- | --- |
| March 29, 02:30 | `ErrGap` | `ErrGap` | `ErrGap` |
| March 30, 02:30 | 00:30Z | 00:30Z | 00:30Z |
| October 25, 02:30 | `ErrAmbiguous` | 00:30Z | 01:30Z |

The zero value of `Policy` is `Strict`. A gap never silently moves an appointment to a different wall reading. Every error comes with the zero `time.Time`.

## Schedule daily runs

A task scheduled at 02:30 local time should stay at 02:30 across offset changes. `Daily` advances the calendar date and looks up the original clock fields each time. This avoids the drift caused by repeatedly adding 24 hours to an instant.

```go
start := wallpick.Local{Year: 2026, Month: 10, Day: 24, Hour: 2, Minute: 30}
for day, err := range wallpick.Daily(start, berlin, 3) {
    if err != nil {
        return err
    }
    run, err := day.Pick(wallpick.Later)
    if errors.Is(err, wallpick.ErrGap) {
        continue
    }
    if err != nil {
        return err
    }
    fmt.Println(run.Format(time.RFC3339))
}
```

```text
2026-10-24T00:30:00Z
2026-10-25T01:30:00Z
2026-10-26T01:30:00Z
```

A requested day always occupies one position in the sequence, even if a time zone skips the entire date. Iterate over `day.Instants` to run every matching occurrence. Use `day.Local` to record which scheduled day a gap affected. `day.Pick` reuses the candidates already computed.

**Try the [agenda example](examples/agenda/main.go)** from the repository root. It bundles time zone data and accepts a zone, a local starting time, a day count and a policy.

```sh
go run ./examples/agenda
go run ./examples/agenda -start 2026-03-28T02:30
go run ./examples/agenda -zone Australia/Lord_Howe -start 2026-04-04T01:45 -pick strict
go run ./examples/agenda -zone Pacific/Apia -start 2011-12-29T12:00
```

The last two commands demonstrate a 30-minute fold and a skipped date. With `-pick strict`, the agenda prints every available alternative for a repeated time.

## API

```go
func Candidates(v Local, loc *time.Location) ([]time.Time, error)
func Resolve(v Local, loc *time.Location, policy Policy) (time.Time, error)
func Daily(start Local, loc *time.Location, days int) iter.Seq2[Day, error]
func (d Day) Pick(policy Policy) (time.Time, error)
```

`Local` holds `Year`, `Month`, `Day`, `Hour`, `Minute`, `Second` and `Nanosecond`. Month is a `time.Month`. All other fields are `int`. Pass the original civil fields from your form or schedule. Constructing a zoned `time.Time` first can lose the distinction you need.

`Daily` is lazy. A count of zero yields nothing. The first invalid date ends iteration with an error after any preceding valid days. Breaking the loop stops further lookups.

For `Candidates`, handle errors first and then branch on `len(times)`.

| Count | Meaning | Example policy |
| --- | --- | --- |
| 0 | Gap. The local clock skipped this reading. | Ask for another time. |
| 1 | One matching instant. | Book `times[0]`. |
| 2 or more | Fold. The clock displayed this reading more than once. | Present the UTC offsets and let the user choose. |

Results have location `time.UTC`, are distinct and appear earliest first. A gap returns no error. Invalid calendar dates such as April 31 do return an error.

## Errors

Use `errors.Is` with these package variables.

| Error | Cause |
| --- | --- |
| `ErrGap` | No matching instant when selecting one occurrence |
| `ErrAmbiguous` | A strict selection has multiple matching instants |
| `ErrInvalidPolicy` | Unknown selection policy |
| `ErrInvalidDays` | Negative number of calendar days |
| `ErrNilLocation` | Missing location |
| `ErrYearRange` | Local year outside 1900–2100 inclusive |
| `ErrInvalidLocal` | Invalid date or clock fields, including leap seconds |
| `ErrOffsetRange` | An observed zone offset is outside ±24 hours |

## Why a window of 48 hours?

Treat the civil fields as a temporary UTC coordinate. For every supported offset, the actual instant must fall within 24 hours on either side. The package walks the offset intervals in that window using `Time.ZoneBounds`. Each proposed instant must convert back to exactly the original civil fields, down to the nanosecond.

This handles half-hour changes on Lord Howe Island and the skipped day in Samoa. The supported inputs are IANA locations, UTC and fixed zones with offsets in the stated range. Historical and projected rules depend on the caller's time zone database. The year restriction applies to local input, so a valid result can fall in 1899 or 2101 UTC.

[Half-hour example](example_test.go) · [Candidate search](wallpick.go) · [Scheduling](schedule.go) · [Transition cases](wallpick_test.go)
