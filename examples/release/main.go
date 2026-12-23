// Command release simulates a release so you can watch three live displays without deploying anything.
package main

import (
	"os"
	"time"

	"goforj.dev/console"
)

// main keeps the summary compact on wide terminals and skips simulated delays in logs.
func main() {
	c := console.New(console.Config{Width: min(console.Width(), 56)})
	pause := time.Sleep
	if !c.IsInteractive() {
		pause = func(time.Duration) {}
	}
	if err := release(c, pause); err != nil {
		c.Error(err.Error())
		os.Exit(1)
	}
}

// release uses the same steps for the live preview and its redirected output test.
func release(c *console.Console, pause func(time.Duration)) error {
	c.Rule("Release v1.8.0")
	c.Summary().
		Row("Environment", "production").
		Row("Region", "eu-west-1").
		Dotted().
		Print()
	c.NewLine()
	if err := c.Task("Check configuration", func() error {
		pause(900 * time.Millisecond)
		return nil
	}); err != nil {
		return err
	}

	build := c.StepLoader("Build", "Assets", "Go binary", "Package")
	build.Begin(0)
	build.Begin(1)
	if err := build.Start(); err != nil {
		return err
	}
	defer build.Stop()
	pause(time.Second)
	build.Complete(0)
	pause(800 * time.Millisecond)
	build.Complete(1)
	build.Begin(2)
	pause(800 * time.Millisecond)
	build.Complete(2)
	build.Success("Built release package")

	upload := c.Progress(20, "Upload files")
	if err := upload.Start(); err != nil {
		return err
	}
	defer upload.Stop()
	for range 20 {
		pause(100 * time.Millisecond)
		upload.Add(1)
	}
	upload.Complete("Uploaded 20 files")
	return nil
}
