package console

import (
	"bytes"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"
)

// TestStepLoaderFrames exercises independent workers and retries on the same line.
func TestStepLoaderFrames(t *testing.T) {
	c, out, _, ticker := newLoaderTestConsole(true)
	s := c.StepLoader("Build", "Assets", "Wire", "Compile")
	s.Begin(0)
	s.Begin(-1)
	s.Complete(3)
	if err := s.Start(); err != nil {
		t.Fatal(err)
	}
	defer s.Stop()
	if err := c.Loader("other").Start(); !errors.Is(err, ErrTransientActive) {
		t.Fatal(err)
	}
	check := func(want string) {
		t.Helper()
		line := waitForLoaderWrite(t, out)
		if !strings.Contains(line, want) || !strings.HasPrefix(line, clearTransientLine) || !strings.HasSuffix(line, "s") {
			t.Fatalf("frame %q, want %q", line, want)
		}
	}
	check("Build   * o o   Assets")
	s.Begin(1)
	check("* * o   Assets + Wire")
	s.Complete(1)
	check("* + o   Assets")
	s.Begin(1)
	check("* * o   Assets + Wire")
	ticker.Tick()
	check("2 Build")
	s.Success("Built")
	s.Begin(2)
	s.Fail("too late")
	if !strings.HasSuffix(out.String(), "+ Built\n") {
		t.Fatal(out.String())
	}
}

// TestStepLoaderLayout checks the width fallback with a fixed clock.
func TestStepLoaderLayout(t *testing.T) {
	c := New(Config{Characters: Unicode, Color: ColorNever})
	s := c.StepLoader("Build", "Fetch\nmodules", "Compile")
	s.Complete(0)
	s.Begin(1)
	d := s.loader.steps
	style := c.renderStyle(c.stdout)
	for width, want := range map[int]string{70: "Build   ✓ ●   Compile         1.2s", 27: "Build   Compile   1.2s", 16: "Compile   1.2s", 9: "Compile"} {
		if got := d.render(style, width, 1200*time.Millisecond); got != want {
			t.Errorf("width %d: got %q want %q", width, got, want)
		}
	}
	style.color = true
	frame := d.render(style, 80, 61*time.Second)
	for _, part := range []string{ColorGreen + "✓", ColorCyan + "●", ColorGray + "1m1s"} {
		if !strings.Contains(frame, part) {
			t.Error(frame)
		}
	}
	if got := c.StepLoader("Build").loader.steps.render(style, 6, 0); got != "Build" {
		t.Error(got)
	}
}

// TestStepLoaderRedirect verifies that worker updates never leak into logs.
func TestStepLoaderRedirect(t *testing.T) {
	var out bytes.Buffer
	previous := Default()
	defer SetDefault(previous)
	SetDefault(New(Config{Stdout: &out, Stderr: &out, Characters: ASCII, Color: ColorNever}))
	s := NewStepLoader("Check", "Frontend", "API")
	if err := s.Start(); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for i := range 2 {
		wg.Go(func() { s.Begin(i); s.Complete(i) })
	}
	wg.Wait()
	s.Fail("Failed")
	s.Stop()
	if got := out.String(); got != "- Check\nx Failed\n" {
		t.Fatal(got)
	}
}
