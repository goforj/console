// Command deploy demonstrates a deployment with a local console.
package main

import (
	"io"
	"os"

	"goforj.dev/console"
)

// main renders the complete deployment lifecycle.
func main() {
	run(os.Stdout, os.Stderr)
}

// run writes a deterministic deployment lifecycle to injected streams.
func run(stdout, stderr io.Writer) {
	c := console.New(console.Config{
		Stdout:            stdout,
		Stderr:            stderr,
		Color:             console.ColorNever,
		Characters:        console.Unicode,
		AnimationsEnabled: new(false),
	})

	c.Section("Deploy production")
	// ◇ Deploy production
	c.Summary().
		Row("Environment", "production").
		Row("Region", "eu-west-1").
		Print()
	// Environment  production
	// Region       eu-west-1

	progress := c.Progress(2, "Deploying services")
	if err := progress.Start(); err != nil {
		c.Error(err.Error())
		return
	}
	// · Deploying services
	defer progress.Stop()
	progress.Step(1, "Deploying worker")
	progress.Complete("Services deployed")
	// ✔ Services deployed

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
	c.Success("Deployment complete")
	// ✔ Deployment complete
}
