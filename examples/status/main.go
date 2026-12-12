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
	c.DottedKeyValues(
		console.KV("Release", "v1.8.0"),
		console.KV("Region", "eu-west-1"),
	)
	c.NewLine()
	c.Table([]string{"Service", "Status", "Replicas", "Latency"}, [][]string{
		{"API", c.Badge("Ready", console.ColorGreen), "3/3", "24 ms"},
		{"Worker", c.Badge("Starting", console.ColorYellow), "1/2", "12 ms"},
		{"Scheduler", c.Badge("Ready", console.ColorGreen), "1/1", "8 ms"},
	}, console.TableCompact(), console.TableWidths(11, 12, 9, 10), console.TableRightAlign(2, 3))
	c.NewLine()
	c.Info("Waiting for one worker to start.")
}
