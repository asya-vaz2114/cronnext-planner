# cronnext-planner

`cronnext` prints the upcoming run times for a five-field cron expression. It
is a single static binary with no runtime dependencies, aimed at checking
schedules before they are wired into job runners and log archive rotation.

```
git clone https://github.com/asya-vaz2114/cronnext-planner
cd cronnext-planner
go run . "0,15,30,45 * * * *" --count 5
```

The run below pins the start instant so the output is reproducible:

```
go run . "0,15,30,45 * * * *" --count 5 --from 2024-03-04T08:07:00Z
2024-03-04T08:15:00Z
2024-03-04T08:30:00Z
2024-03-04T08:45:00Z
2024-03-04T09:00:00Z
2024-03-04T09:15:00Z
```

## How it works

Each field is expanded once into a 64-bit mask; a candidate minute is accepted
when all five masks contain the matching bit.

- The start instant is truncated to the minute and advanced by one minute.
- `NextN` walks forward, feeding each result back as the new start.
- The scan stops after five years, which catches expressions that never fire.

## Expression grammar

Fields are `minute hour day-of-month month day-of-week`, in that order.

| Form | Example | Meaning |
| --- | --- | --- |
| literal | `30` | exact value |
| list | `0,15,30,45` | any listed value |
| range | `1-5` | inclusive span |
| step | `*/20` | every twentieth value |
| range step | `10-30/10` | stepped span |

Day-of-week uses 0 for Sunday. Month and day names are not accepted.

## Options

| Flag | Default | Purpose |
| --- | --- | --- |
| `--count N` | `5` | run times printed per expression |
| `--from TIME` | now | start instant in RFC3339 |

Exit codes: `0` success, `1` bad expression, flag or time value.

## Reading from stdin

Pass `-` to read one expression per line; blank lines and lines starting with
`#` are skipped. This is useful for checking a batch of archive jobs:

```
printf '0 2 * * *\n30 3 1 * *\n' | go run . - --count 2
```

## Project layout

- `main.go` — flag handling, stdin scanning and output formatting
- `schedule.go` — field parser, mask matching and next-run search
- `schedule_test.go` — parser and planner tests

## Development and tests

```
gofmt -l .
go vet ./...
go test ./...
```

## Limitations and license

Only the five-field form is supported; macros such as `@daily` are out of
scope. Times use the local zone of the host. Released under the MIT license.
