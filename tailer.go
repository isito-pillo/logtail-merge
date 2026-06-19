package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
)

const pollInterval = 200 * time.Millisecond

// Options controls how Merge reads and renders lines.
type Options struct {
	Follow bool
	Format string
	Cutoff time.Time
	Buffer int
}

// Entry is a single merged log line.
type Entry struct {
	Time   time.Time `json:"time"`
	Source string    `json:"source"`
	Text   string    `json:"text"`
}

type stream struct {
	source string
	file   *os.File
	reader *bufio.Reader
	head   *Entry
	last   time.Time
	done   bool
}

func openStream(path string, buffer int) (*stream, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	return &stream{source: path, file: f, reader: bufio.NewReaderSize(f, buffer)}, nil
}

// advance loads the next non-empty line into s.head. A line without a stamp
// keeps the timestamp of the previous line from the same file.
func (s *stream) advance() error {
	for {
		line, err := s.reader.ReadString('\n')
		trimmed := strings.TrimRight(line, "\r\n")
		if strings.TrimSpace(trimmed) != "" {
			ts, text, ok := ParseTimestamp(trimmed)
			if ok {
				s.last = ts
			}
			s.head = &Entry{Time: s.last, Source: s.source, Text: text}
			s.done = false
			return nil
		}
		if err != nil {
			if err == io.EOF {
				s.head = nil
				s.done = true
				return nil
			}
			return fmt.Errorf("%s: %w", s.source, err)
		}
	}
}

func (s *stream) close() {
	if s.file != nil {
		s.file.Close()
	}
}

// Merge writes every line from paths to w, ordered by timestamp prefix.
// Ties keep the order the files were passed on the command line.
func Merge(w io.Writer, paths []string, opts Options) error {
	streams := make([]*stream, 0, len(paths))
	defer func() {
		for _, s := range streams {
			s.close()
		}
	}()

	for _, path := range paths {
		s, err := openStream(path, opts.Buffer)
		if err != nil {
			return err
		}
		streams = append(streams, s)
		if err := s.advance(); err != nil {
			return err
		}
	}

	enc := json.NewEncoder(w)
	for {
		s := pick(streams)
		if s == nil {
			if !opts.Follow {
				return nil
			}
			time.Sleep(pollInterval)
			for _, idle := range streams {
				if err := idle.advance(); err != nil {
					return err
				}
			}
			continue
		}
		entry := s.head
		if opts.Cutoff.IsZero() || !entry.Time.Before(opts.Cutoff) {
			if opts.Format == "json" {
				if err := enc.Encode(entry); err != nil {
					return err
				}
			} else if _, err := fmt.Fprintf(w, "%s %s %s\n", entry.Time.Format(time.RFC3339), entry.Source, entry.Text); err != nil {
				return err
			}
		}
		if err := s.advance(); err != nil {
			return err
		}
	}
}

// pick returns the stream holding the oldest head entry, or nil when every
// stream has been drained.
func pick(streams []*stream) *stream {
	var best *stream
	for _, s := range streams {
		if s.head == nil {
			continue
		}
		if best == nil || s.head.Time.Before(best.head.Time) {
			best = s
		}
	}
	return best
}
