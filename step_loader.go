package console

import (
	"fmt"
	"strings"
	"time"
)

// StepLoader shows concurrent steps on one animated line. Create it when work
// begins so elapsed time includes any delay before Start. Step indexes start at
// zero. Redirected output contains the initial label and the outcome only.
//
// Example:
//
//	var steps *console.StepLoader = console.NewStepLoader("Building", "Compile", "Test")
//	if err := steps.Start(); err != nil {
//	    return
//	}
//	// · Building
//	steps.Begin(0)
//	steps.Complete(0)
//	steps.Begin(1)
//	steps.Complete(1)
//	steps.Success("Tests passed")
//	// ✔ Tests passed
type StepLoader struct{ loader *Loader }

// stepDisplay shares the owning Loader's lock, ticker and terminal lifecycle.
type stepDisplay struct {
	created time.Time
	title   string
	names   []string
	states  []stepState
	longest int
}

// stepState distinguishes concurrent work from pending and finished steps.
type stepState uint8

const (
	stepPending stepState = iota
	stepActive
	stepDone
)

// StepLoader constructs a single-use display for the supplied steps in presentation order.
func (c *Console) StepLoader(title string, steps ...string) *StepLoader {
	l := c.Loader(title)
	d := &stepDisplay{created: time.Now(), title: l.message, states: make([]stepState, len(steps))}
	for _, name := range steps {
		name = normalizeTransientMessage(name)
		d.names = append(d.names, name)
		d.longest = max(d.longest, VisibleWidth(name))
	}
	l.steps = d
	return &StepLoader{loader: l}
}

// NewStepLoader constructs a step display on the current default console.
//
// Example:
//
//	steps := console.NewStepLoader("Building", "Assets", "Binary")
//	steps.Begin(0)
//	steps.Begin(1)
//	if err := steps.Start(); err != nil {
//		console.Error(err.Error())
//		return
//	}
//	// · Building
//	defer steps.Stop()
//	steps.Complete(0)
//	steps.Complete(1)
//	steps.Success("Build ready")
//	// ✔ Build ready
func NewStepLoader(title string, steps ...string) *StepLoader {
	return Default().StepLoader(title, steps...)
}

// Start acquires the transient line. Steps may begin before the first frame.
//
// Example:
//
//	steps := console.NewStepLoader("Testing", "Unit tests")
//	steps.Begin(0)
//	if err := steps.Start(); err != nil {
//	    return
//	}
//	// · Testing
//	steps.Stop()
func (s *StepLoader) Start() error { return s.loader.Start() }

// Begin marks a step active without completing other steps. Invalid indexes are ignored.
//
// Example:
//
//	steps := console.NewStepLoader("Building", "Assets", "Compile")
//	if err := steps.Start(); err != nil {
//	    return
//	}
//	// · Building
//	steps.Begin(0)
//	steps.Begin(1)
//	steps.Stop()
func (s *StepLoader) Begin(index int) { s.set(index, stepActive) }

// Complete marks one step finished. A finished step can start again for a retry.
//
// Example:
//
//	steps := console.NewStepLoader("Testing", "Unit tests")
//	if err := steps.Start(); err != nil {
//	    return
//	}
//	// · Testing
//	steps.Begin(0)
//	steps.Complete(0)
//	steps.Success("Tests passed")
//	// ✔ Tests passed
func (s *StepLoader) Complete(index int) { s.set(index, stepDone) }

// set redraws outside the state lock so durable writes can take a consistent snapshot.
func (s *StepLoader) set(index int, state stepState) {
	l := s.loader
	l.mu.Lock()
	if l.state == loaderFinished || index < 0 || index >= len(l.steps.states) || l.steps.states[index] == state {
		l.mu.Unlock()
		return
	}
	l.steps.states[index] = state
	live := l.state == loaderRunning && l.dynamic
	l.mu.Unlock()
	if live {
		l.console.renderTransient(l)
	}
}

// Stop clears a live step display without a final message.
//
// Example:
//
//	steps := console.NewStepLoader("Checking", "Configuration")
//	if err := steps.Start(); err != nil {
//	    return
//	}
//	// · Checking
//	steps.Stop()
func (s *StepLoader) Stop() { s.loader.Stop() }

// Success replaces the step display with a durable success message.
//
// Example:
//
//	steps := console.NewStepLoader("Building", "Compile")
//	if err := steps.Start(); err != nil {
//	    return
//	}
//	// · Building
//	steps.Success("Built app")
//	// ✔ Built app
func (s *StepLoader) Success(message string) { s.loader.Success(message) }

// Fail replaces the step display with a durable error message on stderr.
//
// Example:
//
//	steps := console.NewStepLoader("Building", "Compile")
//	if err := steps.Start(); err != nil {
//	    return
//	}
//	// · Building
//	steps.Fail("Compilation failed")
//	// ✖ Compilation failed
func (s *StepLoader) Fail(message string) { s.loader.Fail(message) }

// render drops indicators before shortening the active names on narrow terminals.
func (d *stepDisplay) render(style outputRender, width int, elapsed time.Duration) string {
	marks := [3]string{"o", "*", "+"}
	if style.unicode {
		marks = [3]string{"○", "●", "✓"}
	}
	colors := [3]string{ColorGray, ColorCyan, ColorGreen}
	var indicators, active []string
	for i, state := range d.states {
		indicators = append(indicators, style.colorize(colors[state], marks[state]))
		if state == stepActive {
			active = append(active, d.names[i])
		}
	}
	name := strings.Join(active, " + ")
	duration := fmt.Sprintf("%.1fs", elapsed.Seconds())
	if elapsed >= time.Minute {
		duration = formatElapsed(elapsed)
	}
	prefix := d.title
	if len(indicators) > 0 {
		prefix += "   " + strings.Join(indicators, " ")
	}
	detail := PadRight(name, max(d.longest, VisibleWidth(name)))
	timed := "   " + style.colorize(ColorGray, duration)
	if VisibleWidth(prefix+"   "+detail+timed) <= width {
		return prefix + "   " + detail + timed
	}
	if VisibleWidth(d.title+"   "+name+timed) <= width {
		return d.title + "   " + name + timed
	}
	if name == "" {
		name = d.title
	}
	if VisibleWidth(name+timed) <= width {
		return name + timed
	}
	return name
}
