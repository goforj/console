package console

import (
	"fmt"
	"time"
)

// Task runs work once after starting a loader. It marks the task as successful
// or failed and returns the original error. If the loader cannot start, work
// does not run. A panic releases the loader and continues to the caller.
func (c *Console) Task(label string, work func() error) error {
	loader := c.Loader(label)
	if err := loader.Start(); err != nil {
		return err
	}
	defer loader.Stop()

	started := time.Now()
	err := work()
	outcome := c.taskOutcome(loader.message, "", time.Since(started), loader.dynamic, err != nil)
	if err != nil {
		loader.Fail(outcome)
		return err
	}
	loader.Success(outcome)
	return nil
}

// Task runs work with a loader on the default console and returns any error.
// Live terminals show elapsed time when it fits. Redirected output omits timing.
//
// Example:
//
//	check := func() error { return nil }
//	if err := console.Task("Check configuration", check); err != nil {
//		return
//	}
//	// · Check configuration
//	// ✔ Check configuration
func Task(label string, work func() error) error {
	return Default().Task(label, work)
}

// Each runs work once per item in slice order, showing progress on the default
// console. It stops at the first error and returns it unchanged. An empty slice
// produces no output. If the display cannot start, no items are processed.
//
// Example:
//
//	files := []string{"app.go", "main.go"}
//	var checked []string
//	err := console.Each("Check files", files, func(file string) error {
//		checked = append(checked, file)
//		return nil
//	})
//	// · Check files
//	// ✔ Check files (2/2)
//	fmt.Println(checked, err)
//	// [app.go main.go] <nil>
func Each[T any](label string, items []T, work func(T) error) error {
	if len(items) == 0 {
		return nil
	}
	c := Default()
	p := c.Progress(len(items), label)
	p.showCount = true
	if err := p.Start(); err != nil {
		return err
	}
	defer p.Stop()

	started := time.Now()
	var lastFrame time.Time
	for i, item := range items {
		if err := work(item); err != nil {
			count := fmt.Sprintf(" (%d/%d)", i, len(items))
			p.Fail(c.taskOutcome(p.message, count, time.Since(started), p.dynamic, true))
			return err
		}
		// Bound redraws for fast loops without delaying the first or final update.
		if i+1 == len(items) || time.Since(lastFrame) >= 50*time.Millisecond {
			p.Set(i + 1)
			lastFrame = time.Now()
		}
	}
	count := fmt.Sprintf(" (%d/%d)", len(items), len(items))
	p.Complete(c.taskOutcome(p.message, count, time.Since(started), p.dynamic, false))
	return nil
}

// taskOutcome keeps logs stable when a task runs without animation or its error goes to a file.
func (c *Console) taskOutcome(label, count string, elapsed time.Duration, live, failed bool) string {
	if !live {
		return label + count
	}
	dest := c.stdout
	if failed {
		dest = c.stderr
		fd, ok := writerDescriptor(dest)
		if !ok || !c.isTerminal(fd) {
			return label + count
		}
	}
	style := c.renderStyle(dest)
	mark := style.marks.Success
	if failed {
		mark = style.marks.Error
	}
	width := c.Width() - VisibleWidth(singleLineLayoutText(mark)) - 1
	duration := formatElapsed(elapsed)
	if VisibleWidth(label)+len(count)+1+len(duration) > width {
		// Keep the completed count when the terminal cannot also fit timing.
		if width <= len(count) {
			return style.truncate(label, max(width, 1))
		}
		return style.truncate(label, width-len(count)) + count
	}
	return dottedLine(label+count, duration, width, style.color)
}

// formatElapsed keeps durations short enough to scan down a list of completed tasks.
func formatElapsed(d time.Duration) string {
	switch {
	case d < time.Millisecond:
		return "<1ms"
	case d < time.Second:
		return d.Truncate(time.Millisecond).String()
	case d < time.Minute:
		return d.Truncate(100 * time.Millisecond).String()
	default:
		return d.Truncate(time.Second).String()
	}
}
