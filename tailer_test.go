package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func writeLog(t *testing.T, dir, name, body string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatalf("write %s: %v", name, err)
	}
	return path
}

func TestParseTimestampRFC3339(t *testing.T) {
	ts, text, ok := ParseTimestamp("2024-05-01T10:00:00Z disk full")
	if !ok {
		t.Fatal("expected a timestamp")
	}
	if text != "disk full" {
		t.Fatalf("text = %q", text)
	}
	if got := ts.UTC().Format(time.RFC3339); got != "2024-05-01T10:00:00Z" {
		t.Fatalf("time = %s", got)
	}
}

func TestParseTimestampPlainDate(t *testing.T) {
	ts, text, ok := ParseTimestamp("2024-05-01 10:00:02 worker started")
	if !ok || text != "worker started" {
		t.Fatalf("ok=%v text=%q", ok, text)
	}
	if ts.Hour() != 10 || ts.Second() != 2 {
		t.Fatalf("unexpected time %s", ts)
	}
}

func TestParseTimestampSyslog(t *testing.T) {
	ts, text, ok := ParseTimestamp("Jan  2 03:04:05 host sshd[1]: accepted")
	if !ok {
		t.Fatal("expected a syslog timestamp")
	}
	if text != "host sshd[1]: accepted" {
		t.Fatalf("text = %q", text)
	}
	if ts.Day() != 2 || ts.Hour() != 3 {
		t.Fatalf("unexpected time %s", ts)
	}
}

func TestParseTimestampMissing(t *testing.T) {
	_, text, ok := ParseTimestamp("plain continuation line")
	if ok {
		t.Fatal("did not expect a timestamp")
	}
	if text != "plain continuation line" {
		t.Fatalf("text = %q", text)
	}
}

func TestMergeOrdersByTimestamp(t *testing.T) {
	dir := t.TempDir()
	a := writeLog(t, dir, "a.log", "2024-05-01T10:00:00Z alpha one\n2024-05-01T10:00:04Z alpha two\n")
	b := writeLog(t, dir, "b.log", "2024-05-01T10:00:01Z beta one\n2024-05-01T10:00:02Z beta two\n")

	var out bytes.Buffer
	if err := Merge(&out, []string{a, b}, Options{Format: "text", Buffer: 4096}); err != nil {
		t.Fatalf("merge: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	want := []string{"alpha one", "beta one", "beta two", "alpha two"}
	if len(lines) != len(want) {
		t.Fatalf("got %d lines: %q", len(lines), out.String())
	}
	for i, suffix := range want {
		if !strings.HasSuffix(lines[i], " "+suffix) {
			t.Fatalf("line %d = %q, want suffix %q", i, lines[i], suffix)
		}
	}
}

func TestMergeInheritsTimestamp(t *testing.T) {
	dir := t.TempDir()
	a := writeLog(t, dir, "a.log", "2024-05-01T10:00:00Z first\nstack trace line\n")
	b := writeLog(t, dir, "b.log", "2024-05-01T10:00:01Z other\n")

	var out bytes.Buffer
	if err := Merge(&out, []string{a, b}, Options{Format: "text", Buffer: 4096}); err != nil {
		t.Fatalf("merge: %v", err)
	}
	if !strings.Contains(out.String(), "stack trace line") {
		t.Fatalf("missing continuation line: %q", out.String())
	}
	first := strings.SplitN(out.String(), "\n", 2)[0]
	if !strings.HasSuffix(first, " first") {
		t.Fatalf("expected the stamped line first, got %q", first)
	}
}

func TestMergeJSONFormat(t *testing.T) {
	dir := t.TempDir()
	a := writeLog(t, dir, "a.log", "2024-05-01T10:00:00Z hello\n")

	var out bytes.Buffer
	if err := Merge(&out, []string{a}, Options{Format: "json", Buffer: 4096}); err != nil {
		t.Fatalf("merge: %v", err)
	}
	var entry Entry
	if err := json.Unmarshal(bytes.TrimSpace(out.Bytes()), &entry); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if entry.Text != "hello" || entry.Source != a {
		t.Fatalf("entry = %+v", entry)
	}
}

func TestMergeCutoff(t *testing.T) {
	dir := t.TempDir()
	a := writeLog(t, dir, "a.log", "2024-05-01T09:00:00Z old\n2024-05-01T11:00:00Z new\n")
	cutoff, err := time.Parse(time.RFC3339, "2024-05-01T10:00:00Z")
	if err != nil {
		t.Fatalf("cutoff: %v", err)
	}

	var out bytes.Buffer
	if err := Merge(&out, []string{a}, Options{Format: "text", Buffer: 4096, Cutoff: cutoff}); err != nil {
		t.Fatalf("merge: %v", err)
	}
	if strings.Contains(out.String(), "old") || !strings.Contains(out.String(), "new") {
		t.Fatalf("unexpected output %q", out.String())
	}
}

func TestRunRejectsBadFormat(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := run([]string{"--format", "yaml", "a.log"}, &out, &errOut); code != 2 {
		t.Fatalf("code = %d", code)
	}
}

func TestRunRequiresFiles(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := run(nil, &out, &errOut); code != 2 {
		t.Fatalf("code = %d", code)
	}
}

func TestRunMissingFile(t *testing.T) {
	var out, errOut bytes.Buffer
	missing := filepath.Join(t.TempDir(), "absent.log")
	if code := run([]string{missing}, &out, &errOut); code != 1 {
		t.Fatalf("code = %d", code)
	}
}
