package console_test

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"strings"

	"goforj.dev/console"
)

// useExampleDefault installs a deterministic package-level console and returns its restore function.
func useExampleDefault(config console.Config) func() {
	previous := console.Default()
	console.SetDefault(console.New(config))
	return func() {
		console.SetDefault(previous)
	}
}

// ExampleAction demonstrates semantic messages and hanging indentation with the default console.
//
// @readme messages
func ExampleAction() {
	// @readme:setup:start
	defer useExampleDefault(console.Config{
		Stdout:     os.Stdout,
		Stderr:     os.Stdout,
		Color:      console.ColorNever,
		Characters: console.Unicode,
	})()
	// @readme:setup:end

	c := console.Default()
	c.Action("Building application")
	// · Building application
	c.Success("API ready\nWorker ready")
	// ✔ API ready
	//   Worker ready
	c.Warn("Configuration is incomplete")
	// ! Configuration is incomplete
	c.Error("Port already in use")
	// ✖ Port already in use

	// Output:
	// · Building application
	// ✔ API ready
	//   Worker ready
	// ! Configuration is incomplete
	// ✖ Port already in use
}

// ExamplePrintln demonstrates ordinary output and writer adapters that cooperate with transient displays.
//
// @readme output
func ExamplePrintln() {
	// @readme:setup:start
	defer useExampleDefault(console.Config{
		Stdout:     os.Stdout,
		Stderr:     os.Stdout,
		Color:      console.ColorNever,
		Characters: console.Unicode,
	})()
	// @readme:setup:end

	c := console.Default()
	c.Println("plain output")
	// plain output
	loader := c.Loader("Checking files")
	if err := loader.Start(); err != nil {
		c.Error(err.Error())
		return
	}
	// · Checking files
	defer loader.Stop()
	fmt.Fprintln(c.StdoutWriter(), "streamed output")
	// streamed output
	fmt.Fprintln(c.StderrWriter(), "diagnostic output")
	// diagnostic output
	loader.Success("Files checked")
	// ✔ Files checked

	// Output:
	// plain output
	// · Checking files
	// streamed output
	// diagnostic output
	// ✔ Files checked
}

// ExampleStyle demonstrates marks and styles that follow the console's output policy.
//
// @readme styling
func ExampleStyle() {
	// @readme:setup:start
	defer useExampleDefault(console.Config{
		Color:      console.ColorNever,
		Characters: console.Unicode,
	})()
	// @readme:setup:end

	c := console.Default()
	fmt.Println(c.ActionMark(), c.SuccessMark(), c.ErrorMark())
	// · ✔ ✖
	fmt.Println(c.Style("release ready", console.StyleBold, console.ColorGreen))
	// release ready

	// Output:
	// · ✔ ✖
	// release ready
}

// ExampleSection demonstrates how to group a summary between two headings.
//
// @readme summaries
func ExampleSection() {
	// @readme:setup:start
	defer useExampleDefault(console.Config{
		Color:      console.ColorNever,
		Characters: console.Unicode,
		Width:      24,
	})()
	// @readme:setup:end

	c := console.Default()
	c.Section("Deployment")
	// ◇ Deployment
	c.Summary().
		Row("Environment", "production").
		Row("Region", "eu-west-1").
		Print()
	// Environment  production
	// Region       eu-west-1
	c.Rule("Next")
	// ── Next ────────────────

	// Output:
	// ◇ Deployment
	// Environment  production
	// Region       eu-west-1
	// ── Next ────────────────
}

// ExampleList demonstrates the two common list presentations.
//
// @readme lists
func ExampleList() {
	// @readme:setup:start
	defer useExampleDefault(console.Config{
		Stdout:     os.Stdout,
		Color:      console.ColorNever,
		Characters: console.Unicode,
	})()
	// @readme:setup:end

	console.List("validate configuration", "connect to database")
	// • validate configuration
	// • connect to database
	console.NumberedList("build", "test", "publish")
	// 1. build
	// 2. test
	// 3. publish

	// Output:
	// • validate configuration
	// • connect to database
	// 1. build
	// 2. test
	// 3. publish
}

// ExampleTree demonstrates an ordered static hierarchy with automatic connectors.
//
// @readme trees
func ExampleTree() {
	// @readme:setup:start
	defer useExampleDefault(console.Config{
		Stdout:     os.Stdout,
		Color:      console.ColorNever,
		Characters: console.Unicode,
	})()
	// @readme:setup:end

	console.Node("project").
		Child("cmd", console.Node("deploy")).
		Child("internal").
		Child("README.md").
		Print()
	// project
	// ├── cmd
	// │   └── deploy
	// ├── internal
	// └── README.md

	// Output:
	// project
	// ├── cmd
	// │   └── deploy
	// ├── internal
	// └── README.md
}

// ExampleBox demonstrates the useful box defaults and the two common adjustments.
//
// @readme boxes
func ExampleBox() {
	// @readme:setup:start
	defer useExampleDefault(console.Config{
		Stdout:     os.Stdout,
		Color:      console.ColorNever,
		Characters: console.Unicode,
	})()
	// @readme:setup:end

	console.NewBox("The API and worker are healthy.").
		Title("Status").
		Width(38).
		Print()
	// ┌─ Status ───────────────────────────┐
	// │ The API and worker are healthy.    │
	// └────────────────────────────────────┘

	// Output:
	// ┌─ Status ───────────────────────────┐
	// │ The API and worker are healthy.    │
	// └────────────────────────────────────┘
}

// ExampleTable demonstrates the bordered table used by default.
//
// @readme tables
func ExampleTable() {
	// @readme:setup:start
	defer useExampleDefault(console.Config{
		Stdout:     os.Stdout,
		Color:      console.ColorNever,
		Characters: console.Unicode,
	})()
	// @readme:setup:end

	console.NewTable("Service", "State").
		Row("api", "ready").
		Row("worker", "ready").
		Print()
	// ┌─────────┬───────┐
	// │ Service │ State │
	// ├─────────┼───────┤
	// │ api     │ ready │
	// │ worker  │ ready │
	// └─────────┴───────┘

	// Output:
	// ┌─────────┬───────┐
	// │ Service │ State │
	// ├─────────┼───────┤
	// │ api     │ ready │
	// │ worker  │ ready │
	// └─────────┴───────┘
}

// ExampleTable_options demonstrates the restrained options for compact, fixed, aligned, and wrapped columns.
//
// @readme table-options
func ExampleTable_options() {
	// @readme:setup:start
	defer useExampleDefault(console.Config{
		Stdout:     os.Stdout,
		Color:      console.ColorNever,
		Characters: console.Unicode,
	})()
	// @readme:setup:end

	console.NewTable("Task", "Seconds").
		Row("compile packages", "12").
		Row("test", "3").
		Compact().
		Widths(8, 7).
		RightAlign(1).
		Print()
	// Task      Seconds
	// ────────  ───────
	// compile        12
	// packages
	// test            3

	// Output:
	// Task      Seconds
	// ────────  ───────
	// compile        12
	// packages
	// test            3
}

// ExampleTable_ascii demonstrates the ASCII fallback and centered columns for constrained terminals.
//
// @readme table-ascii
func ExampleTable_ascii() {
	c := console.New(console.Config{Characters: console.ASCII})
	c.NewTable("Status", "Count").
		Row("ready", "2").
		Row("waiting", "12").
		Widths(8, 5).
		CenterAlign(0).
		RightAlign(1).
		Print()
	// +----------+-------+
	// |  Status  | Count |
	// +----------+-------+
	// |  ready   |     2 |
	// | waiting  |    12 |
	// +----------+-------+

	// Output:
	// +----------+-------+
	// |  Status  | Count |
	// +----------+-------+
	// |  ready   |     2 |
	// | waiting  |    12 |
	// +----------+-------+
}

// ExampleNewLoader demonstrates stable loader outcomes when output is redirected.
//
// @readme loader
func ExampleNewLoader() {
	// @readme:setup:start
	defer useExampleDefault(console.Config{
		Stdout:            os.Stdout,
		Stderr:            os.Stdout,
		Color:             console.ColorNever,
		Characters:        console.Unicode,
		AnimationsEnabled: new(false),
	})()
	// @readme:setup:end

	c := console.Default()
	download := c.Loader("Downloading modules")
	if err := download.Start(); err != nil {
		c.Error(err.Error())
		return
	}
	// · Downloading modules
	defer download.Stop()
	download.Success("Modules ready")
	// ✔ Modules ready

	publish := c.Loader("Publishing release")
	if err := publish.Start(); err != nil {
		c.Error(err.Error())
		return
	}
	// · Publishing release
	defer publish.Stop()
	publish.Fail("Registry refused upload")
	// ✖ Registry refused upload

	// Output:
	// · Downloading modules
	// ✔ Modules ready
	// · Publishing release
	// ✖ Registry refused upload
}

// ExampleNewProgress demonstrates determinate work with a durable redirected-output contract.
//
// @readme progress
func ExampleNewProgress() {
	// @readme:setup:start
	defer useExampleDefault(console.Config{
		Stdout:            os.Stdout,
		Color:             console.ColorNever,
		Characters:        console.Unicode,
		AnimationsEnabled: new(false),
	})()
	// @readme:setup:end

	c := console.Default()
	progress := c.Progress(100, "Packaging release")
	if err := progress.Start(); err != nil {
		c.Error(err.Error())
		return
	}
	// · Packaging release
	defer progress.Stop()
	progress.Step(40, "Uploading release")
	progress.Add(60)
	progress.Complete("Release ready")
	// ✔ Release ready

	// Output:
	// · Packaging release
	// ✔ Release ready
}

// ExampleAsk collects a project name and confirms the selected environment.
//
// @readme prompts
func ExampleAsk() {
	// @readme:setup:start
	input := io.MultiReader(strings.NewReader("storefront\n"), strings.NewReader("staging\n"), strings.NewReader("yes\n"))
	defer useExampleDefault(console.Config{
		Stdin:              io.TeeReader(input, os.Stdout),
		Stdout:             os.Stdout,
		InteractiveEnabled: new(true),
		Width:              80,
		Color:              console.ColorNever,
		Characters:         console.Unicode,
	})()
	// @readme:setup:end

	c := console.Default()
	name, err := c.AskRequired("Project name")
	if err != nil {
		return
	}
	// › Project name: storefront

	environment, err := c.AskDefault("Environment", "production")
	if err != nil {
		return
	}
	// › Environment [production]: staging

	confirmed, err := c.Confirm("Deploy "+name+" to "+environment+"?", false)
	if err != nil || !confirmed {
		return
	}
	// › Deploy storefront to staging? [y/N]: yes

	// Output:
	// › Project name: storefront
	// › Environment [production]: staging
	// › Deploy storefront to staging? [y/N]: yes
}

// ExampleChoose asks for a release channel before reading its token without echo.
//
// @readme selection
func ExampleChoose() {
	// @readme:setup:start
	defer useExampleDefault(console.Config{
		Stdin:              io.TeeReader(strings.NewReader("2\n"), os.Stdout),
		Stdout:             os.Stdout,
		InteractiveEnabled: new(true),
		Width:              80,
		Color:              console.ColorNever,
		Characters:         console.Unicode,
		ReadSecret:         func() (string, error) { return "sample-token", nil },
	})()
	// @readme:setup:end

	c := console.Default()
	channel, err := c.Choose("Release channel", []string{"stable", "beta"}, 0)
	if err != nil {
		return
	}
	// Release channel
	// 1. stable
	// 2. beta
	// › Choose [1-2, default 1]: 2

	token, err := c.AskSecret("API token for " + channel)
	if err != nil || token == "" {
		return
	}
	// › API token for beta:

	// Output:
	// Release channel
	// 1. stable
	// 2. beta
	// › Choose [1-2, default 1]: 2
	// › API token for beta:
}

// ExampleStripANSI demonstrates terminal-cell-aware shaping for plain and styled text.
//
// @readme text
func ExampleStripANSI() {
	c := console.Default()
	styled := "\x1b[31mGo 世界\x1b[0m"

	fmt.Println(c.StripANSI(styled))
	// Go 世界
	fmt.Println(c.VisibleWidth(styled))
	// 7
	fmt.Printf("%q\n", c.PadLeft("Go", 6))
	// "    Go"
	fmt.Printf("%q\n", c.PadCenter("Go", 6))
	// "  Go  "
	fmt.Println(c.TruncateMiddle("goforj.dev/console", 15))
	// goforj.…console
	fmt.Println(c.Wrap("deploying worker service", 10))
	// deploying
	// worker
	// service

	// Output:
	// Go 世界
	// 7
	// "    Go"
	// "  Go  "
	// goforj.…console
	// deploying
	// worker
	// service
}

// Example_deploymentRecipe demonstrates a deployment with a single console.
//
// @readme deployment-recipe
func Example_deploymentRecipe() {
	// @readme:setup:start
	defer useExampleDefault(console.Config{
		Stdout:            os.Stdout,
		Stderr:            os.Stdout,
		Color:             console.ColorNever,
		Characters:        console.Unicode,
		AnimationsEnabled: new(false),
	})()
	// @readme:setup:end

	c := console.Default()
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

	// Output:
	// ◇ Deploy production
	// Environment  production
	// Region       eu-west-1
	// · Deploying services
	// ✔ Services deployed
	// ┌─────────┬───────┐
	// │ Service │ State │
	// ├─────────┼───────┤
	// │ api     │ ready │
	// │ worker  │ ready │
	// └─────────┴───────┘
	// ✔ Deployment complete
}

// Example_validationRecipe demonstrates a compact report that tells users what to fix next.
//
// @readme validation-recipe
func Example_validationRecipe() {
	// @readme:setup:start
	defer useExampleDefault(console.Config{
		Stdout:     os.Stdout,
		Stderr:     os.Stdout,
		Color:      console.ColorNever,
		Characters: console.Unicode,
	})()
	// @readme:setup:end

	c := console.Default()
	c.Section("Configuration check")
	// ◇ Configuration check
	c.Summary().
		Row("Checks", 8).
		Row("Passed", 6).
		Row("Failed", 2).
		Print()
	// Checks  8
	// Passed  6
	// Failed  2
	c.Warn("2 issues need attention")
	// ! 2 issues need attention
	c.List("DATABASE_URL is missing", "PORT must be between 1 and 65535")
	// • DATABASE_URL is missing
	// • PORT must be between 1 and 65535
	c.Error("Validation failed")
	// ✖ Validation failed

	// Output:
	// ◇ Configuration check
	// Checks  8
	// Passed  6
	// Failed  2
	// ! 2 issues need attention
	// • DATABASE_URL is missing
	// • PORT must be between 1 and 65535
	// ✖ Validation failed
}

// Example_ciRecipe demonstrates keeping machine output separate from human-facing CI status.
//
// @readme ci-recipe
func Example_ciRecipe() {
	var machineOutput bytes.Buffer
	var statusOutput bytes.Buffer
	c := console.New(console.Config{
		Stdout:     &machineOutput,
		Stderr:     &statusOutput,
		Color:      console.ColorNever,
		Characters: console.ASCII,
	})

	fmt.Fprintln(c.StdoutWriter(), `{"artifact":"app.tar.gz","status":"ready"}`)
	fmt.Fprintln(c.StderrWriter(), "status: uploading app.tar.gz")
	fmt.Println("stdout:")
	// stdout:
	fmt.Print(machineOutput.String())
	// {"artifact":"app.tar.gz","status":"ready"}
	fmt.Println("stderr:")
	// stderr:
	fmt.Print(statusOutput.String())
	// status: uploading app.tar.gz

	// Output:
	// stdout:
	// {"artifact":"app.tar.gz","status":"ready"}
	// stderr:
	// status: uploading app.tar.gz
}

// ExampleNew demonstrates an isolated console for libraries and independently configured commands.
//
// @readme instance
func ExampleNew() {
	var output bytes.Buffer
	commandConsole := console.New(console.Config{
		Stdout:     &output,
		Color:      console.ColorNever,
		Characters: console.ASCII,
	})

	commandConsole.Success("Isolated output")
	fmt.Print(output.String())
	// + Isolated output

	// Output:
	// + Isolated output
}
