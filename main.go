package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
)

const usageText = `cronnext prints upcoming run times for a five-field cron expression.

usage:
  cronnext <expression> [flags]
  cronnext - [flags]     read one expression per line from stdin

flags:
  --count N     run times per expression (default 5)
  --from TIME   start instant in RFC3339 (default: now)

examples:
  cronnext "0,15,30,45 * * * *" --count 5
  cronnext "*/10 9-17 * * 1-5" --from 2024-03-04T08:55:00Z
`

// valueFlags lists the options that consume the following argument.
var valueFlags = map[string]bool{"count": true, "from": true}

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "cronnext:", err)
		os.Exit(1)
	}
}

// run executes one invocation and returns an error instead of exiting.
func run(args []string, in io.Reader, out io.Writer) error {
	fs := flag.NewFlagSet("cronnext", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	count := fs.Int("count", 5, "run times per expression")
	from := fs.String("from", "", "start instant in RFC3339")
	opts, exprs := splitArgs(args)
	if err := fs.Parse(opts); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fmt.Fprint(out, usageText)
			return nil
		}
		return err
	}
	if *count < 1 {
		return errors.New("--count must be at least 1")
	}
	start := time.Now()
	if *from != "" {
		parsed, err := time.Parse(time.RFC3339, *from)
		if err != nil {
			return fmt.Errorf("bad --from value: %w", err)
		}
		start = parsed
	}
	if len(exprs) == 0 {
		return errors.New("missing cron expression")
	}
	w := bufio.NewWriter(out)
	defer w.Flush()
	for _, expr := range exprs {
		if expr == "-" {
			if err := scanExpressions(in, w, start, *count); err != nil {
				return err
			}
			continue
		}
		sched, err := ParseSchedule(expr)
		if err != nil {
			return err
		}
		printRuns(w, sched, start, *count)
	}
	return nil
}

// splitArgs separates options from positional expressions so flags may follow
// the expression on the command line.
func splitArgs(args []string) (opts, rest []string) {
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			rest = append(rest, args[i+1:]...)
			return opts, rest
		}
		if len(arg) < 2 || arg[0] != '-' || arg == "-" {
			rest = append(rest, arg)
			continue
		}
		opts = append(opts, arg)
		name := strings.TrimLeft(arg, "-")
		if strings.ContainsRune(name, '=') || !valueFlags[name] {
			continue
		}
		if i+1 < len(args) {
			i++
			opts = append(opts, args[i])
		}
	}
	return opts, rest
}

// scanExpressions reads one expression per line, skipping blanks and comments.
func scanExpressions(r io.Reader, w io.Writer, start time.Time, count int) error {
	scanner := bufio.NewScanner(r)
	for line := 1; scanner.Scan(); line++ {
		expr := strings.TrimSpace(scanner.Text())
		if expr == "" || strings.HasPrefix(expr, "#") {
			continue
		}
		sched, err := ParseSchedule(expr)
		if err != nil {
			return fmt.Errorf("stdin line %d: %w", line, err)
		}
		printRuns(w, sched, start, count)
	}
	return scanner.Err()
}

// printRuns writes one RFC3339 timestamp per line.
func printRuns(w io.Writer, sched *Schedule, start time.Time, count int) {
	for _, t := range sched.NextN(start, count) {
		fmt.Fprintln(w, t.Format(time.RFC3339))
	}
}
