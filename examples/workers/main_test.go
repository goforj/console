package main

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"

	"goforj.dev/console"
)

// TestAskWorkers distinguishes correctable input from an unavailable or closed terminal.
func TestAskWorkers(t *testing.T) {
	for _, tc := range []struct {
		name    string
		input   string
		want    int
		retries int
		wantErr error
	}{
		{name: "default", input: "\n", want: 4},
		{name: "minimum", input: "1\n", want: 1},
		{name: "maximum", input: "32\n", want: 32},
		{name: "invalid answers", input: "two\n0\n33\n8\n", retries: 3, want: 8},
		{name: "closed after retry", input: "no\n", retries: 1, wantErr: io.EOF},
		{name: "noninteractive", input: "4\n", wantErr: console.ErrNonInteractive},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			interactive := tc.wantErr != console.ErrNonInteractive
			c := console.New(console.Config{
				Stdin:              strings.NewReader(tc.input),
				Stdout:             &out,
				InteractiveEnabled: &interactive,
			})
			got, err := askWorkers(c)
			if got != tc.want || !errors.Is(err, tc.wantErr) {
				t.Fatalf("askWorkers() = (%d, %v), want (%d, %v)", got, err, tc.want, tc.wantErr)
			}
			if n := strings.Count(out.String(), "Enter a whole number from 1 to 32."); n != tc.retries {
				t.Fatalf("got %d retries, want %d", n, tc.retries)
			}
		})
	}
}

// TestMainOutput checks that automation gets a failing exit status without a success message.
func TestMainOutput(t *testing.T) {
	previous := console.Default()
	defer console.SetDefault(previous)
	for _, interactive := range []bool{true, false} {
		var out, stderr bytes.Buffer
		status := 0

		console.SetDefault(console.New(console.Config{
			Stdin:              strings.NewReader("8\n"),
			Stdout:             &out,
			Stderr:             &stderr,
			Color:              console.ColorNever,
			Characters:         console.ASCII,
			InteractiveEnabled: &interactive,
			Exit:               func(code int) { status = code },
		}))
		main()
		if interactive {
			if status != 0 || stderr.Len() != 0 || !strings.Contains(out.String(), "+ Worker count set to 8\n") {
				t.Fatalf("interactive status %d, stdout %q, stderr %q", status, out.String(), stderr.String())
			}
		} else if status != 1 || out.Len() != 0 || !strings.Contains(stderr.String(), console.ErrNonInteractive.Error()) {
			t.Fatalf("noninteractive status %d, stdout %q, stderr %q", status, out.String(), stderr.String())
		}
	}
}
