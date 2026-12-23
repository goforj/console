// Command validation demonstrates an actionable configuration report.
package main

import (
	"io"
	"os"

	"goforj.dev/console"
)

// main renders a validation report with separate error output.
func main() {
	run(os.Stdout, os.Stderr)
}

// run writes the validation report to injected streams for exact verification.
func run(stdout, stderr io.Writer) {
	c := console.New(console.Config{
		Stdout:     stdout,
		Stderr:     stderr,
		Characters: console.Unicode,
	})

	c.Section("Configuration check")
	// ◇ Configuration check
	c.Summary().
		Row("Checks", 8).
		Row("Passed", 6).
		Row("Failed", 2).
		Print()
	// Checks  8
	// Passed  6
	// Failed  2
	c.Warn("2 issues need attention")
	// ! 2 issues need attention
	c.List("DATABASE_URL is missing", "PORT must be between 1 and 65535")
	// • DATABASE_URL is missing
	// • PORT must be between 1 and 65535
	c.Error("Validation failed")
	// stderr: ✖ Validation failed
}
