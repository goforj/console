// Command status prints a deployment summary using sample service data.
package main

import "goforj.dev/console"

// main limits the summary width so labels and values stay close on wide terminals.
func main() {
	showStatus(console.New(console.Config{Width: min(console.Width(), 48)}))
}

// showStatus uses the same data for the terminal preview and the plain output test.
func showStatus(c *console.Console) {
	c.Rule("Production")
	c.Summary().
		Row("Release", "v1.8.0").
		Row("Region", "eu-west-1").
		Dotted().
		Print()
	c.NewLine()
	c.NewTable("Service", "Status", "Replicas", "Latency").
		Row("API", c.Badge("Ready", console.ColorGreen), "3/3", "24 ms").
		Row("Worker", c.Badge("Starting", console.ColorYellow), "1/2", "12 ms").
		Row("Scheduler", c.Badge("Ready", console.ColorGreen), "1/1", "8 ms").
		Compact().
		Widths(11, 12, 9, 10).
		RightAlign(2, 3).
		Print()
	c.NewLine()
	c.Info("Waiting for one worker to start.")
}
