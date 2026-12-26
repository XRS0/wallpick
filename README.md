![One local clock reading can occur twice when the offset changes](assets/cover.webp)

# wallpick

**Which 02:30 did the user mean?** Convert a local date and clock reading into every matching UTC instant. A scheduler can skip a missing time, ask for clarification or book both occurrences.

![Berlin's 02:30 clock reading maps to zero UTC instants in March and two in October](assets/example.svg)

[Install](#install) · [API](#api) · [Errors](#errors) · [Go reference](https://pkg.go.dev/github.com/XRS0/wallpick)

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
go get github.com/XRS0/wallpick@v0.1.0
```

```go
import "github.com/XRS0/wallpick"
```

Load the location in your application. If your deployment lacks a system time zone database, add `import _ "time/tzdata"` to your main package to include Go's fallback data.

## API

```go
func Candidates(v Local, loc *time.Location) ([]time.Time, error)
```

`Local` holds `Year`, `Month`, `Day`, `Hour`, `Minute`, `Second` and `Nanosecond`. Month is a `time.Month`. All other fields are `int`. Pass the original civil fields from your form or schedule. Constructing a zoned `time.Time` first can lose the distinction you need.

After handling errors, branch on `len(times)`.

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
| `ErrNilLocation` | Missing location |
| `ErrYearRange` | Local year outside 1900–2100 inclusive |
| `ErrInvalidLocal` | Invalid date or clock fields, including leap seconds |
| `ErrOffsetRange` | An observed zone offset is outside ±24 hours |

## Why a window of 48 hours?

Treat the civil fields as a temporary UTC coordinate. For every supported offset, the actual instant must fall within 24 hours on either side. The package walks the offset intervals in that window using `Time.ZoneBounds`. Each proposed instant must convert back to exactly the original civil fields, down to the nanosecond.

This handles half-hour changes on Lord Howe Island and the skipped day in Samoa. The supported inputs are IANA locations, UTC and fixed zones with offsets in the stated range. Historical and projected rules depend on the caller's time zone database. The year restriction applies to local input, so a valid result can fall in 1899 or 2101 UTC.

[Half-hour example](example_test.go) · [Implementation](wallpick.go) · [Transition cases](wallpick_test.go)
