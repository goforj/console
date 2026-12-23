// Command layout demonstrates composable console layout helpers.
package main

import (
	"io"
	"os"

	"goforj.dev/console"
)

// main renders a compact deployment summary.
func main() {
	run(os.Stdout)
}

// run writes the layout example to an injected stream for deterministic verification.
func run(stdout io.Writer) {
	c := console.New(console.Config{
		Stdout:     stdout,
		Characters: console.Unicode,
		Width:      48,
	})

	c.Section("Deployment")
	// ◇ Deployment
	c.Summary().
		Row("Environment", "production").
		Row("Region", "eu-west-1").
		Print()
	// Environment  production
	// Region       eu-west-1
	c.Summary().
		Row("Workers", 12).
		Row("Pending migrations", 0).
		Row("Failed jobs", 1).
		Dotted().
		Print()
	// Workers ..................................... 12
	// Pending migrations ........................... 0
	// Failed jobs .................................. 1
	c.NewBox("The API and worker are healthy.").
		Title("Status").
		Width(38).
		Print()
	// ┌─ Status ───────────────────────────┐
	// │ The API and worker are healthy.    │
	// └────────────────────────────────────┘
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
}
