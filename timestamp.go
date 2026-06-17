package main

import (
	"strings"
	"time"
)

// layouts are tried against the first one to three whitespace separated
// fields of a line. Yearless syslog stamps parse with a zero year, which
// keeps them sortable relative to each other.
var layouts = []string{
	time.RFC3339Nano,
	time.RFC3339,
	"2006-01-02 15:04:05",
	"2006-01-02T15:04:05.000Z07:00",
	"2006/01/02 15:04:05",
	"Jan 2 15:04:05",
}

// ParseTimestamp splits a leading timestamp from a log line. It reports false
// when no layout matches, in which case the whole line is returned as text.
func ParseTimestamp(line string) (time.Time, string, bool) {
	trimmed := strings.TrimLeft(line, " \t")
	end := 0
	for field := 1; field <= 3; field++ {
		start := end
		for start < len(trimmed) && (trimmed[start] == ' ' || trimmed[start] == '\t') {
			start++
		}
		stop := start
		for stop < len(trimmed) && trimmed[stop] != ' ' && trimmed[stop] != '\t' {
			stop++
		}
		if start == stop {
			break
		}
		end = stop
		candidate := strings.Join(strings.Fields(trimmed[:end]), " ")
		for _, layout := range layouts {
			if ts, err := time.Parse(layout, candidate); err == nil {
				return ts, strings.TrimLeft(trimmed[end:], " \t"), true
			}
		}
	}
	return time.Time{}, line, false
}
