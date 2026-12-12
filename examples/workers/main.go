// Command workers asks for a bounded worker count and retries invalid answers.
package main

import (
	"strconv"

	"goforj.dev/console"
)

// main reports input failures separately from answers the user can correct.
func main() {
	c := console.Default()
	count, err := askWorkers(c)
	if err != nil {
		c.Fatal(err.Error())
		return
	}
	c.Successf("Worker count set to %d", count)
}

// askWorkers retries only submitted answers so closed input cannot cause an endless loop.
func askWorkers(c *console.Console) (int, error) {
	for {
		answer, err := c.AskDefault("Workers", "4")
		if err != nil {
			return 0, err
		}
		count, err := strconv.Atoi(answer)
		if err == nil && count >= 1 && count <= 32 {
			return count, nil
		}
		c.Warn("Enter a whole number from 1 to 32.")
	}
}
