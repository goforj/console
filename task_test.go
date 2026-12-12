package console

import (
	"context"
	"errors"
	"io"
	"slices"
	"strings"
	"testing"
	"time"
)

// TestTaskOutcomes verifies that only the caller decides how to present error details.
func TestTaskOutcomes(t *testing.T) {
	c, stdout, stderr, _ := newLoaderTestConsole(false)
	previous := Default()
	defer SetDefault(previous)
	SetDefault(c)
	calls := 0
	if err := Task("Check", func() error { calls++; return nil }); err != nil {
		t.Fatal(err)
	}
	failure := errors.New("private detail")
	if err := c.Task("Build", func() error { calls++; return failure }); err != failure {
		t.Fatalf("got %v, want original error", err)
	}
	if calls != 2 || stdout.String() != "- Check\n+ Check\n- Build\n" || stderr.String() != "x Build\n" {
		t.Fatalf("calls %d, stdout %q, stderr %q", calls, stdout.String(), stderr.String())
	}
}

// TestTaskRequiresFreeDisplay ensures a failed start never runs the callback.
func TestTaskRequiresFreeDisplay(t *testing.T) {
	c, _, _, _ := newLoaderTestConsole(true)
	progress := c.Progress(1, "Busy")
	if err := progress.Start(); err != nil {
		t.Fatal(err)
	}
	defer progress.Stop()
	err := c.Task("Blocked", func() error {
		t.Fatal("work ran after start failed")
		return nil
	})
	if !errors.Is(err, ErrTransientActive) {
		t.Fatalf("got %v, want ErrTransientActive", err)
	}
}

// TestTaskPanicReleasesLoader verifies panic propagation and reuse of the live display.
func TestTaskPanicReleasesLoader(t *testing.T) {
	c, _, _, _ := newLoaderTestConsole(true)
	func() {
		defer func() {
			if got := recover(); got != "failed" {
				t.Fatalf("recovered %v", got)
			}
		}()
		_ = c.Task("Build", func() error { panic("failed") })
	}()
	progress := c.Progress(1, "Next")
	if err := progress.Start(); err != nil {
		t.Fatal(err)
	}
	progress.Stop()
}

// TestEach checks ordered execution, the first failure, and exact log output.
func TestEach(t *testing.T) {
	previous := Default()
	defer SetDefault(previous)
	c, out, stderr, _ := newLoaderTestConsole(false)
	SetDefault(c)
	failure := errors.New("unavailable")
	var visited []int
	work := func(n int) error {
		visited = append(visited, n)
		if n == 3 {
			return failure
		}
		return nil
	}
	if err := Each("Nothing", []int{}, work); err != nil {
		t.Fatal(err)
	}
	if err := Each("Check", []int{1, 2}, work); err != nil {
		t.Fatal(err)
	}
	if err := Each("Build", []int{2, 3, 4}, work); err != failure {
		t.Fatalf("got %v, want original failure", err)
	}
	if !slices.Equal(visited, []int{1, 2, 2, 3}) || out.String() != "- Check\n+ Check (2/2)\n- Build\n" || stderr.String() != "x Build (1/3)\n" {
		t.Fatalf("visited %v, stdout %q, stderr %q", visited, out.String(), stderr.String())
	}
}

// TestEachLiveDisplay checks ownership and the first and final counts on fast loops.
func TestEachLiveDisplay(t *testing.T) {
	previous := Default()
	defer SetDefault(previous)
	c, out, _, _ := newLoaderTestConsole(true)
	SetDefault(c)
	p := c.Progress(1, "Busy")
	if err := p.Start(); err != nil {
		t.Fatal(err)
	}
	if err := Each("Blocked", []int{1}, func(int) error { t.Fatal("work ran"); return nil }); !errors.Is(err, ErrTransientActive) {
		t.Fatal(err)
	}
	p.Stop()
	if err := Each("Copy", []int{1, 2, 3, 4}, func(int) error { return nil }); err != nil {
		t.Fatal(err)
	}
	for _, part := range []string{"0% 0/4", "25% 1/4", "100% 4/4", "+ Copy (4/4) ..."} {
		if !strings.Contains(out.String(), part) {
			t.Fatalf("missing %q in %q", part, out.String())
		}
	}
}

// TestTaskTiming checks precision and graceful degradation for narrow and redirected output.
func TestTaskTiming(t *testing.T) {
	c, _, _, _ := newLoaderTestConsole(true)
	c.width = 18
	for elapsed, want := range map[time.Duration]string{
		0: "<1ms", 32 * time.Millisecond: "32ms", 1450 * time.Millisecond: "1.4s", 63 * time.Second: "1m3s",
	} {
		if got := formatElapsed(elapsed); got != want {
			t.Errorf("formatElapsed(%v) = %q", elapsed, got)
		}
	}
	if got := c.taskOutcome("Build", "", 32*time.Millisecond, true, false); got != "Build ..... 32ms" {
		t.Errorf("success %q", got)
	}
	if got := c.taskOutcome("Build", "", 32*time.Millisecond, true, true); got != "Build ..... 32ms" {
		t.Errorf("failure %q", got)
	}
	c.stderr = io.Discard
	if got := c.taskOutcome("Build", "", time.Second, true, true); got != "Build" {
		t.Errorf("redirected %q", got)
	}
	c.width = 14
	if got := c.taskOutcome("Shipping files", " (1/2)", time.Second, true, false); got != "Shipp. (1/2)" {
		t.Errorf("narrow %q", got)
	}
	c.width = 5
	if got := c.taskOutcome("Shipping", " (1/2)", time.Second, true, false); got != "Sh." {
		t.Errorf("tiny %q", got)
	}
}

// TestEachFrameWidth verifies that counts leave space for a label and progress bar.
func TestEachFrameWidth(t *testing.T) {
	c, _, _, _ := newLoaderTestConsole(true)
	p := c.Progress(100, "Checking dependencies")
	p.showCount = true
	for width := 1; width <= 100; width++ {
		c.width = width
		frame := p.renderLine(p.message, 1, 100)
		if VisibleWidth(frame) > width {
			t.Fatalf("width %d: %q", width, frame)
		}
		if strings.Contains(frame, "1/100") != (width >= 32) {
			t.Fatalf("width %d: %q", width, frame)
		}
	}
}

// TestEachCancellation verifies cooperative cancellation releases the line without running later work.
func TestEachCancellation(t *testing.T) {
	previous := Default()
	defer SetDefault(previous)
	c, _, stderr, _ := newLoaderTestConsole(true)
	SetDefault(c)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var calls int
	err := Each("Check", []int{1, 2, 3}, func(n int) error {
		calls++
		if n == 2 {
			cancel()
		}
		return ctx.Err()
	})
	if err != context.Canceled || calls != 2 || !strings.Contains(stderr.String(), "(1/3)") {
		t.Fatalf("calls %d, error %v, stderr %q", calls, err, stderr.String())
	}
	if err := c.Task("Next", func() error { return nil }); err != nil {
		t.Fatal(err)
	}
}
