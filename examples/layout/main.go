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
	console.SetDefault(console.New(console.Config{
		Stdout:     stdout,
		Characters: console.Unicode,
		Width:      48,
	}))

	console.Section("Deployment")
	// ◇ Deployment
	console.KeyValues(
		console.KV("Environment", "production"),
		console.KV("Region", "eu-west-1"),
	)
	// Environment  production
	// Region       eu-west-1
	console.DottedKeyValues(
		console.KV("Workers", 12),
		console.KV("Pending migrations", 0),
		console.KV("Failed jobs", 1),
	)
	// Workers ..................................... 12
	// Pending migrations ........................... 0
	// Failed jobs .................................. 1
	console.Box(
		"The API and worker are healthy.",
		console.BoxTitle("Status"),
		console.BoxWidth(38),
	)
	// ┌─ Status ───────────────────────────┐
	// │ The API and worker are healthy.    │
	// └────────────────────────────────────┘
	console.Table(
		[]string{"Service", "State"},
		[][]string{{"api", "ready"}, {"worker", "ready"}},
	)
	// ┌─────────┬───────┐
	// │ Service │ State │
	// ├─────────┼───────┤
	// │ api     │ ready │
	// │ worker  │ ready │
	// └─────────┴───────┘
}
