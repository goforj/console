package main

import (
	"bytes"
	"strings"
	"testing"

	"goforj.dev/console"
)

// TestStatus checks the README example with and without terminal styling.
func TestStatus(t *testing.T) {
	const want = `── Production ──────────────────────────────────
Release ................................. v1.8.0
Region ............................... eu-west-1

Service      Status         Replicas     Latency
───────────  ────────────  ─────────  ──────────
API          [Ready]             3/3       24 ms
Worker       [Starting]          1/2       12 ms
Scheduler    [Ready]             1/1        8 ms

· Waiting for one worker to start.
`
	var output bytes.Buffer
	c := console.New(console.Config{Stdout: &output, Width: 48, Color: console.ColorNever, Characters: console.Unicode})
	showStatus(c)
	if got := output.String(); got != want {
		t.Fatalf("plain status = %q, want %q", got, want)
	}
	output.Reset()
	c.SetOutputStyle(console.ColorAlways, console.Unicode)
	showStatus(c)
	styled := output.String()
	for _, label := range []string{c.Badge("Ready", console.ColorGreen), c.Badge("Starting", console.ColorYellow)} {
		if !strings.Contains(styled, label) {
			t.Fatalf("missing badge %q in %q", label, styled)
		}
	}
	if got := console.VisibleWidth(styled); got != 48 {
		t.Fatalf("styled width = %d, want 48", got)
	}
}
