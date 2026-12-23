// Command tables demonstrates the default and compact table presentations.
package main

import (
	"io"
	"os"

	"goforj.dev/console"
)

// main renders one framed table followed by a compact, aligned summary.
func main() {
	run(os.Stdout)
}

// run writes the table examples to an injected stream for deterministic verification.
func run(stdout io.Writer) {
	c := console.New(console.Config{
		Stdout:     stdout,
		Color:      console.ColorNever,
		Characters: console.Unicode,
	})

	c.NewTable("Service", "State").
		Row("api", "ready").
		Row("worker", "ready").
		Print()
	// ┌─────────┬───────┐
	// │ Service │ State │
	// ├─────────┼───────┤
	// │ api     │ ready │
	// │ worker  │ ready │
	// └─────────┴───────┘

	c.NewTable("Task", "Seconds").
		Row("compile packages", "12").
		Row("test", "3").
		Compact().
		Widths(8, 7).
		RightAlign(1).
		Print()
	// Task      Seconds
	// ────────  ───────
	// compile        12
	// packages
	// test            3

	c.SetOutputStyle(console.ColorNever, console.ASCII)
	c.NewTable("Status", "Count").
		Row("ready", "2").
		Row("waiting", "12").
		Widths(8, 5).
		CenterAlign(0).
		RightAlign(1).
		Print()
	// +----------+-------+
	// |  Status  | Count |
	// +----------+-------+
	// |  ready   |     2 |
	// | waiting  |    12 |
	// +----------+-------+
}
