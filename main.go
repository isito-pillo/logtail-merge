package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"time"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("logtail", flag.ContinueOnError)
	fs.SetOutput(stderr)
	follow := fs.Bool("follow", false, "keep polling the files for new lines")
	format := fs.String("format", "text", "output format: text or json")
	from := fs.String("from", "", "drop lines older than this RFC3339 timestamp")
	buffer := fs.Int("buffer", 64*1024, "read buffer size in bytes")

	fs.Usage = func() {
		fmt.Fprintln(stderr, "usage: logtail [flags] file [file...]")
		fs.PrintDefaults()
	}

	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() == 0 {
		fs.Usage()
		return 2
	}
	if *format != "text" && *format != "json" {
		fmt.Fprintf(stderr, "logtail: unknown format %q\n", *format)
		return 2
	}
	if *buffer < 1024 {
		fmt.Fprintln(stderr, "logtail: buffer must be at least 1024 bytes")
		return 2
	}

	opts := Options{Follow: *follow, Format: *format, Buffer: *buffer}
	if *from != "" {
		cutoff, err := time.Parse(time.RFC3339, *from)
		if err != nil {
			fmt.Fprintf(stderr, "logtail: bad --from value: %v\n", err)
			return 2
		}
		opts.Cutoff = cutoff
	}

	if err := Merge(stdout, fs.Args(), opts); err != nil {
		fmt.Fprintln(stderr, "logtail:", err)
		return 1
	}
	return 0
}
