// Command prompts demonstrates deterministic line and confirmation prompts.
package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"strings"

	"goforj.dev/console"
)

// main drives prompts with injected input so the complete exchange is reproducible.
func main() {
	if err := run(os.Stdout); err != nil {
		console.Error(err.Error())
		os.Exit(1)
	}
}

// run writes the scripted prompt exchange to an injected stream for exact verification.
func run(stdout io.Writer) error {
	var output bytes.Buffer
	c := console.New(console.Config{
		Stdin:              strings.NewReader("Ada\n\nyes\n"),
		Stdout:             &output,
		InteractiveEnabled: new(true),
		Color:              console.ColorNever,
		Characters:         console.Unicode,
	})

	name, err := c.Ask("Name")
	if err != nil {
		return err
	}
	fmt.Fprintln(stdout, strings.TrimSpace(output.String()))
	// › Name:
	output.Reset()
	environment, err := c.AskDefault("Environment", "production")
	if err != nil {
		return err
	}
	fmt.Fprintln(stdout, strings.TrimSpace(output.String()))
	// › Environment [production]:
	output.Reset()
	confirmed, err := c.Confirm("Deploy now", false)
	if err != nil {
		return err
	}
	fmt.Fprintln(stdout, strings.TrimSpace(output.String()))
	// › Deploy now [y/N]:
	fmt.Fprintln(stdout, name, environment, confirmed)
	// Ada production true
	return nil
}
