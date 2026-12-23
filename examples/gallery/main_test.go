package main

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"goforj.dev/console"
)

// TestGallery exercises the same commands as the terminal recorder without clock delays.
func TestGallery(t *testing.T) {
	for _, tc := range []struct {
		name, input, want string
	}{
		{"prompts", "\nstorefront\n\ny\n", "storefront in west"},
		{"prompts", "storefront\neast\nn\n", "Canceled"},
		{"services", "3, 1, 3\n", "Selected Scheduler, API"},
		{"logs", "", "Scheduler ready\n✔ All services ready"},
		{"resize", "", "Uploaded 40 assets"},
		{"messages", "", "✖ Scheduler is offline"},
		{"tree", "", "└── main.go"},
		{"boxes", "", "[Starting] Worker"},
		{"tables", "", "Compile           12\npackages"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			enabled := true
			c := console.New(console.Config{
				Stdin:              strings.NewReader(tc.input),
				Stdout:             &out,
				Stderr:             &out,
				Characters:         console.Unicode,
				Color:              console.ColorNever,
				InteractiveEnabled: &enabled,
				DebugEnabled:       &enabled,
				Width:              48,
			})
			if err := show(c, []string{tc.name}, func(time.Duration) {}); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(out.String(), tc.want) {
				t.Fatalf("missing %q in %q", tc.want, out.String())
			}
		})
	}
}

// TestGalleryErrors makes sure missing arguments and closed input never report success.
func TestGalleryErrors(t *testing.T) {
	for _, args := range [][]string{nil, {"unknown"}, {"prompts"}, {"services"}} {
		var out bytes.Buffer
		enabled := true
		c := console.New(console.Config{
			Stdin:              strings.NewReader(""),
			Stdout:             &out,
			InteractiveEnabled: &enabled,
		})
		if err := show(c, args, func(time.Duration) {}); err == nil {
			t.Fatalf("expected %v to fail", args)
		}
	}
}
