// Command loader demonstrates the stable output used when animation is disabled or redirected.
package main

import (
	"io"
	"os"

	"goforj.dev/console"
)

// main runs one loader lifecycle without terminal control sequences.
func main() {
	run(os.Stdout, os.Stderr)
}

// run writes the loader lifecycle to injected streams so its durable output is testable.
func run(stdout, stderr io.Writer) {
	c := console.New(console.Config{
		Stdout:            stdout,
		Stderr:            stderr,
		Color:             console.ColorNever,
		Characters:        console.Unicode,
		AnimationsEnabled: new(false),
	})

	loader := c.Loader("Downloading modules")
	if err := loader.Start(); err != nil {
		c.Error(err.Error())
		return
	}
	// · Downloading modules
	defer loader.Stop()
	loader.Update("Verifying modules")
	loader.Success("Modules ready")
	// ✔ Modules ready
}
