package console

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

// TestBadge checks that terminal styling stays inside the label and survives table wrapping.
func TestBadge(t *testing.T) {
	previous := Default()
	defer SetDefault(previous)
	c := New(Config{ColorEnabled: boolPointer(true), UnicodeEnabled: boolPointer(true), Width: 40})
	SetDefault(c)
	badge := Badge(" Ready\x1b[2J\n", ColorGreen)
	if got, want := badge, ColorGreen+"\x1b[7m\u00a0Ready\u00a0"+ColorReset; got != want {
		t.Fatalf("Badge = %q, want %q", got, want)
	}
	if got := c.RenderTable(nil, [][]string{{badge}}); !strings.Contains(got, badge) {
		t.Fatalf("table lost badge padding: %q", got)
	}
	if got := Badge("  ", ColorGreen); got != "" {
		t.Fatalf("empty badge = %q", got)
	}
	plain := New(Config{ColorEnabled: boolPointer(false)}).Badge("Ready", ColorGreen)
	if plain != "[Ready]" || VisibleWidth(plain) != VisibleWidth(badge) {
		t.Fatalf("plain badge = %q", plain)
	}
	ascii := New(Config{ColorEnabled: boolPointer(true), UnicodeEnabled: boolPointer(false)})
	if got := StripANSI(ascii.Badge("Ready", ColorGreen)); got != " Ready " {
		t.Fatalf("ASCII badge = %q", got)
	}
}

// TestDottedKeyValues checks aligned Unicode labels, narrow layouts and atomic output.
func TestDottedKeyValues(t *testing.T) {
	previous := Default()
	defer SetDefault(previous)
	var out bytes.Buffer
	c := New(Config{Width: 12, Stdout: &out, ColorEnabled: boolPointer(false)})
	SetDefault(c)
	entries := []KeyValue{KV("界", 1), KV("API", "running"), KV("Env", ""), KV("Version", "release build")}
	want := "界 ....... 1\nAPI  running\nEnv\nVersion\nrelease\nbuild"
	if got := RenderDottedKeyValues(entries...); got != want {
		t.Fatalf("rendered %q, want %q", got, want)
	}
	DottedKeyValues()
	DottedKeyValues(entries...)
	if got := out.String(); got != want+"\n" {
		t.Fatalf("printed %q", got)
	}
	c.SetOutputStyle(ColorAlways, Unicode)
	if got, want := c.RenderDottedKeyValues(KV("Name", ColorRed+"api")), "Name "+ColorGray+"..."+ColorReset+" "+ColorRed+"api"+ColorReset; got != want {
		t.Fatalf("styled %q, want %q", got, want)
	}
	if got := c.RenderDottedKeyValues(KV("Name", "a\nb")); got != "Name\na\nb" {
		t.Fatalf("multiline %q", got)
	}
}

// TestHeight exercises terminal resizing, unavailable descriptors and invalid environment values.
func TestHeight(t *testing.T) {
	previous := Default()
	defer SetDefault(previous)
	rows := 36
	var sizeErr error
	c := New(Config{Stdout: &descriptorBuffer{descriptor: 4}, Width: 80, GetSize: func(int) (int, int, error) { return 100, rows, sizeErr }, Getenv: getenvFrom(map[string]string{"LINES": " 48 "})})
	SetDefault(c)
	if got := Height(); got != 36 {
		t.Fatalf("detected height %d", got)
	}
	rows = 40000
	if got := Height(); got != 32768 {
		t.Fatalf("capped height %d", got)
	}
	rows = 0
	if got := Height(); got != 48 {
		t.Fatalf("environment height %d", got)
	}
	rows = 30
	sizeErr = errors.New("unavailable")
	if got := Height(); got != 48 {
		t.Fatalf("size error height %d", got)
	}
	for _, value := range []string{"", "0", "invalid", "-8"} {
		c := New(Config{Stdout: &bytes.Buffer{}, Getenv: getenvFrom(map[string]string{"LINES": value})})
		if got := c.Height(); got != 24 {
			t.Fatalf("LINES=%q: height %d", value, got)
		}
	}
}
