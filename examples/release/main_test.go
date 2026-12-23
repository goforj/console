package main

import (
	"bytes"
	"testing"
	"time"

	"goforj.dev/console"
)

// TestRelease checks that redirected output contains only durable lines.
func TestRelease(t *testing.T) {
	var out bytes.Buffer
	c := console.New(console.Config{
		Stdout:     &out,
		Width:      56,
		Color:      console.ColorNever,
		Characters: console.Unicode,
	})
	if err := release(c, func(time.Duration) {}); err != nil {
		t.Fatal(err)
	}
	const want = `── Release v1.8.0 ──────────────────────────────────────
Environment ................................. production
Region ....................................... eu-west-1

· Check configuration
✔ Check configuration
· Build
✔ Built release package
· Upload files
✔ Uploaded 20 files
`
	if out.String() != want {
		t.Fatalf("release output = %q, want %q", out.String(), want)
	}
}
