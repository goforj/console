// Command gallery runs the individual terminal demonstrations in the Console README.
package main

import (
	"errors"
	"os"
	"strings"
	"time"

	"goforj.dev/console"
)

// main enables debug messages for the gallery without changing the caller's environment.
func main() {
	debug := true
	c := console.New(console.Config{DebugEnabled: &debug})
	if err := show(c, os.Args[1:], time.Sleep); err != nil {
		c.Error(err.Error())
		os.Exit(1)
	}
}

// show keeps the examples independent so the recorder sees the same output as a reader.
func show(c *console.Console, args []string, pause func(time.Duration)) error {
	const usage = "choose a preview: prompts, services, logs, resize, messages, tree, boxes, tables"
	if len(args) != 1 {
		return errors.New(usage)
	}
	switch args[0] {
	case "prompts":
		return prompts(c)
	case "services":
		services, err := c.ChooseMany("Services", []string{"API", "Worker", "Scheduler"})
		if err != nil {
			return err
		}
		c.Success("Selected " + strings.Join(services, ", "))
	case "logs":
		return logs(c, pause)
	case "resize":
		return resize(c, pause)
	case "messages":
		c.Action("Checking services")
		c.Debug("Using local configuration")
		c.Info("Found three services")
		c.Success("API is ready")
		c.Warn("Worker is starting")
		c.Error("Scheduler is offline")
	case "tree":
		c.Tree(console.Node("storefront",
			console.Node("cmd", console.Node("app", console.Node("main.go"))),
			console.Node("internal", console.Node("orders"), console.Node("payments")),
			console.Node("go.mod"),
		))
	case "boxes":
		c.Box(c.Badge("Ready", console.ColorGreen)+"    API\n"+
			c.Badge("Starting", console.ColorYellow)+" Worker",
			console.BoxTitle("Service health"),
			console.BoxWidth(32),
			console.BoxColor(console.ColorCyan),
		)
	case "tables":
		c.Table([]string{"Service", "Replicas"}, [][]string{
			{"API", "12"}, {"Worker", "2"},
		}, console.TableRightAlign(1))
		c.NewLine()
		c.Table([]string{"Task", "Seconds"}, [][]string{
			{"Compile packages", "12"}, {"Test", "3"},
		}, console.TableCompact(), console.TableWidths(10, 8), console.TableRightAlign(1))
	default:
		return errors.New(usage)
	}
	return nil
}

// prompts demonstrates retries and defaults without creating a project.
func prompts(c *console.Console) error {
	name, err := c.AskRequired("Project")
	if err != nil {
		return err
	}
	region, err := c.AskDefault("Region", "west")
	if err != nil {
		return err
	}
	ok, err := c.Confirm("Use these settings", false)
	if err != nil {
		return err
	}
	if ok {
		c.Successf("%s in %s", name, region)
	} else {
		c.Info("Canceled")
	}
	return nil
}

// logs writes durable messages while the loader updates on its own goroutine.
func logs(c *console.Console, pause func(time.Duration)) error {
	loader := c.Loader("Checking services")
	if err := loader.Start(); err != nil {
		return err
	}
	defer loader.Stop()
	for _, service := range []string{"API", "Worker", "Scheduler"} {
		pause(800 * time.Millisecond)
		c.Info(service + " ready")
	}
	pause(800 * time.Millisecond)
	loader.Success("All services ready")
	return nil
}

// resize gives the reader time to resize the terminal while the bar advances.
func resize(c *console.Console, pause func(time.Duration)) error {
	p := c.Progress(40, "Uploading assets")
	if err := p.Start(); err != nil {
		return err
	}
	defer p.Stop()
	for range 40 {
		pause(125 * time.Millisecond)
		p.Add(1)
	}
	p.Complete("Uploaded 40 assets")
	return nil
}
