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

// ExampleAction demonstrates semantic messages and hanging indentation through package-level helpers.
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

	console.Action("Building application")
	// · Building application
	console.Success("API ready\nWorker ready")
	// ✔ API ready
	//   Worker ready
	console.Warn("Configuration is incomplete")
	// ! Configuration is incomplete
	console.Error("Port already in use")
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

	console.Println("plain output")
	// plain output
	loader := console.NewLoader("Checking files")
	if err := loader.Start(); err != nil {
		console.Error(err.Error())
		return
	}
	// · Checking files
	defer loader.Stop()
	fmt.Fprintln(console.StdoutWriter(), "streamed output")
	// streamed output
	fmt.Fprintln(console.StderrWriter(), "diagnostic output")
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

	fmt.Println(console.ActionMark(), console.SuccessMark(), console.ErrorMark())
	// · ✔ ✖
	fmt.Println(console.Style("release ready", console.StyleBold, console.ColorGreen))
	// release ready

	// Output:
	// · ✔ ✖
	// release ready
}

// ExampleSection demonstrates render-only layout helpers for composing deployment summaries.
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

	fmt.Println(console.RenderSection("Deployment"))
	// ◇ Deployment
	fmt.Println(console.RenderKeyValues(
		console.KV("Environment", "production"),
		console.KV("Region", "eu-west-1"),
	))
	// Environment  production
	// Region       eu-west-1
	fmt.Println(console.RenderRule("Next"))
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

	console.Tree(console.Node("project",
		console.Node("cmd", console.Node("deploy")),
		console.Node("internal"),
		console.Node("README.md"),
	))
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

	console.Box(
		"The API and worker are healthy.",
		console.BoxTitle("Status"),
		console.BoxWidth(38),
	)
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

	console.Table(
		[]string{"Task", "Seconds"},
		[][]string{{"compile packages", "12"}, {"test", "3"}},
		console.TableCompact(),
		console.TableWidths(8, 7),
		console.TableRightAlign(1),
	)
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
	// @readme:setup:start
	defer useExampleDefault(console.Config{
		Stdout:     os.Stdout,
		Color:      console.ColorNever,
		Characters: console.ASCII,
	})()
	// @readme:setup:end

	console.Table(
		[]string{"Status", "Count"},
		[][]string{{"ready", "2"}, {"waiting", "12"}},
		console.TableWidths(8, 5),
		console.TableCenterAlign(0),
		console.TableRightAlign(1),
	)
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
	animations := false
	defer useExampleDefault(console.Config{
		Stdout:            os.Stdout,
		Stderr:            os.Stdout,
		Color:             console.ColorNever,
		Characters:        console.Unicode,
		AnimationsEnabled: &animations,
	})()
	// @readme:setup:end

	download := console.NewLoader("Downloading modules")
	if err := download.Start(); err != nil {
		console.Error(err.Error())
		return
	}
	// · Downloading modules
	defer download.Stop()
	download.Success("Modules ready")
	// ✔ Modules ready

	publish := console.NewLoader("Publishing release")
	if err := publish.Start(); err != nil {
		console.Error(err.Error())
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
	animations := false
	defer useExampleDefault(console.Config{
		Stdout:            os.Stdout,
		Color:             console.ColorNever,
		Characters:        console.Unicode,
		AnimationsEnabled: &animations,
	})()
	// @readme:setup:end

	progress := console.NewProgress(100, "Packaging release")
	if err := progress.Start(); err != nil {
		console.Error(err.Error())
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
	interactive := true
	input := io.MultiReader(strings.NewReader("storefront\n"), strings.NewReader("staging\n"), strings.NewReader("yes\n"))
	defer useExampleDefault(console.Config{
		Stdin:              io.TeeReader(input, os.Stdout),
		Stdout:             os.Stdout,
		InteractiveEnabled: &interactive,
		Width:              80,
		Color:              console.ColorNever,
		Characters:         console.Unicode,
	})()
	// @readme:setup:end

	name, err := console.AskRequired("Project name")
	if err != nil {
		return
	}
	// › Project name: storefront

	environment, err := console.AskDefault("Environment", "production")
	if err != nil {
		return
	}
	// › Environment [production]: staging

	confirmed, err := console.Confirm("Deploy "+name+" to "+environment+"?", false)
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
	interactive := true
	defer useExampleDefault(console.Config{
		Stdin:              io.TeeReader(strings.NewReader("2\n"), os.Stdout),
		Stdout:             os.Stdout,
		InteractiveEnabled: &interactive,
		Width:              80,
		Color:              console.ColorNever,
		Characters:         console.Unicode,
		ReadSecret:         func() (string, error) { return "sample-token", nil },
	})()
	// @readme:setup:end

	channel, err := console.Choose("Release channel", []string{"stable", "beta"}, 0)
	if err != nil {
		return
	}
	// Release channel
	// 1. stable
	// 2. beta
	// › Choose [1-2, default 1]: 2

	token, err := console.AskSecret("API token for " + channel)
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
	styled := "\x1b[31mGo 世界\x1b[0m"

	fmt.Println(console.StripANSI(styled))
	// Go 世界
	fmt.Println(console.VisibleWidth(styled))
	// 7
	fmt.Printf("%q\n", console.PadLeft("Go", 6))
	// "    Go"
	fmt.Printf("%q\n", console.PadCenter("Go", 6))
	// "  Go  "
	fmt.Println(console.TruncateMiddle("goforj.dev/console", 15))
	// goforj.…console
	fmt.Println(console.Wrap("deploying worker service", 10))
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

// Example_deploymentRecipe demonstrates a complete deployment lifecycle with concise package helpers.
//
// @readme deployment-recipe
func Example_deploymentRecipe() {
	// @readme:setup:start
	animations := false
	defer useExampleDefault(console.Config{
		Stdout:            os.Stdout,
		Stderr:            os.Stdout,
		Color:             console.ColorNever,
		Characters:        console.Unicode,
		AnimationsEnabled: &animations,
	})()
	// @readme:setup:end

	console.Section("Deploy production")
	// ◇ Deploy production
	console.KeyValues(
		console.KV("Environment", "production"),
		console.KV("Region", "eu-west-1"),
	)
	// Environment  production
	// Region       eu-west-1

	progress := console.NewProgress(2, "Deploying services")
	if err := progress.Start(); err != nil {
		console.Error(err.Error())
		return
	}
	// · Deploying services
	defer progress.Stop()
	progress.Step(1, "Deploying worker")
	progress.Complete("Services deployed")
	// ✔ Services deployed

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
	console.Success("Deployment complete")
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

	console.Section("Configuration check")
	// ◇ Configuration check
	console.KeyValues(
		console.KV("Checks", 8),
		console.KV("Passed", 6),
		console.KV("Failed", 2),
	)
	// Checks  8
	// Passed  6
	// Failed  2
	console.Warn("2 issues need attention")
	// ! 2 issues need attention
	console.List("DATABASE_URL is missing", "PORT must be between 1 and 65535")
	// • DATABASE_URL is missing
	// • PORT must be between 1 and 65535
	console.Error("Validation failed")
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
	// @readme:setup:start
	previous := console.Default()
	defer console.SetDefault(previous)
	// @readme:setup:end
	console.SetDefault(console.New(console.Config{
		Stdout:     &machineOutput,
		Stderr:     &statusOutput,
		Color:      console.ColorNever,
		Characters: console.ASCII,
	}))

	fmt.Fprintln(console.StdoutWriter(), `{"artifact":"app.tar.gz","status":"ready"}`)
	fmt.Fprintln(console.StderrWriter(), "status: uploading app.tar.gz")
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
