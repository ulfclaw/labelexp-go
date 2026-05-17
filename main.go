package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/ulfclaw/labelexp-go/internal/labelio"
)

var errHelp = errors.New("help requested")

func usage(w io.Writer) {
	fmt.Fprintln(w, "usage: labelexp <data.jsonl> --out <review.csv>")
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "Export labeled JSONL records into a compact CSV for review.")
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "options:")
	fmt.Fprintln(w, "  --out path   destination CSV file (required)")
	fmt.Fprintln(w, "  -h, --help   show this message")
}

func parseArgs(args []string) (string, string, error) {
	var input, out string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "-h" || arg == "--help":
			return "", "", errHelp
		case arg == "--out":
			if i+1 >= len(args) {
				return "", "", errors.New("--out needs a path")
			}
			i++
			out = args[i]
		case strings.HasPrefix(arg, "-"):
			return "", "", fmt.Errorf("unknown flag %q", arg)
		default:
			if input != "" {
				return "", "", errors.New("expected exactly one input file")
			}
			input = arg
		}
	}
	if input == "" {
		return "", "", errors.New("missing input jsonl file")
	}
	if out == "" {
		return "", "", errors.New("missing --out path")
	}
	return input, out, nil
}

func run(args []string, stdout, stderr io.Writer) int {
	input, out, err := parseArgs(args)
	if errors.Is(err, errHelp) {
		usage(stdout)
		return 0
	}
	if err != nil {
		fmt.Fprintf(stderr, "labelexp: %v\n", err)
		usage(stderr)
		return 2
	}

	src, err := os.Open(input)
	if err != nil {
		fmt.Fprintf(stderr, "labelexp: open input: %v\n", err)
		return 1
	}
	defer src.Close()

	records, err := labelio.DecodeJSONL(src)
	if err != nil {
		fmt.Fprintf(stderr, "labelexp: read input: %v\n", err)
		return 1
	}

	dst, err := os.Create(out)
	if err != nil {
		fmt.Fprintf(stderr, "labelexp: create output: %v\n", err)
		return 1
	}
	defer dst.Close()

	if err := labelio.WriteCSV(dst, records); err != nil {
		fmt.Fprintf(stderr, "labelexp: write output: %v\n", err)
		return 1
	}
	fmt.Fprintf(stdout, "wrote %d rows to %s\n", len(records), out)
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
