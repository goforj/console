<p align="center">
  <img src="https://raw.githubusercontent.com/goforj/console/main/docs/assets/logo.png" width="300" alt="console logo">
</p>

<p align="center">
  Lightweight building blocks for polished Go console output.
</p>

<p align="center">
  <a href="https://pkg.go.dev/goforj.dev/console"><img src="https://pkg.go.dev/badge/goforj.dev/console.svg" alt="Go Reference"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-blue.svg" alt="License: MIT"></a>
  <a href="https://github.com/goforj/console/actions"><img src="https://github.com/goforj/console/actions/workflows/test.yml/badge.svg" alt="Go Test"></a>
  <a href="https://go.dev"><img src="https://img.shields.io/badge/go-1.26%2B-blue?logo=go" alt="Go 1.26 or newer"></a>
  <!-- goforj:release-badges:start -->
<img src="https://img.shields.io/github/v/tag/goforj/console?label=version&sort=semver" alt="Latest tag">
  <a href="https://github.com/goforj/console/releases"><img src="https://img.shields.io/badge/dynamic/json?url=https%3A%2F%2Fraw.githubusercontent.com%2Fgoforj%2Fconsole%2Frelease-badges%2Frelease.json&amp;query=%24.count&amp;label=releases&amp;color=blue" alt="Published GitHub release count"></a>
<!-- goforj:release-badges:end -->
  <a href="https://codecov.io/gh/goforj/console"><img src="https://codecov.io/github/goforj/console/graph/badge.svg" alt="Coverage"></a>

</p>

<!-- goforj:navigation:start -->
<p align="center">
  <a href="#quick-start">Quick start</a> ·
  <a href="#terminal-gallery">Gallery</a> ·
  <a href="#output-behavior">Behavior</a> ·
  <a href="#runnable-examples">Examples</a> ·
  <a href="#api-index">API</a> ·
  <a href="#recipes">Recipes</a>
</p>
<!-- goforj:navigation:end -->

Show progress, ask questions, and print summaries in Go. Console animates work in a terminal and writes plain status lines when you redirect output.

<p align="center">
  <picture>
    <source media="(prefers-reduced-motion: reduce) and (prefers-color-scheme: dark)" srcset="./docs/assets/release-dark.png">
    <source media="(prefers-reduced-motion: reduce) and (prefers-color-scheme: light)" srcset="./docs/assets/release-light.png">
    <source media="(prefers-color-scheme: dark)" srcset="./docs/assets/release-dark.gif">
    <img src="./docs/assets/release-light.gif" width="574" alt="A configuration check finishes, the build tracks assets and the Go binary together, then an upload bar advances through 20 files.">
  </picture>
</p>

Run the [release demo](examples/release/main.go) with `go -C examples run ./release`. It simulates a build and upload locally.

## Installation

Requires Go 1.26 or newer.

```sh
go get goforj.dev/console
```

## Quick start

```go
package main

import "goforj.dev/console"

// main shows the stages of a command with the default console.
func main() {
	c := console.Default()
	c.Action("Building application")
	// · Building application
	c.Infof("Environment: %s", "development")
	// · Environment: development
	c.Success("Application ready")
	// ✔ Application ready
}
```

Package functions use the default console. Create a [separate console](#capture-plain-output) to control where output goes and how it looks.

| When you need to | Use |
| --- | --- |
| Run a function and report its outcome | [`Task`](#task) |
| Process a slice and show progress | [`Each`](#each) |
| Require a valid answer | [`AskRequired`](#askrequired) |
| Select several items | [`ChooseMany`](#choosemany) |
| Show service status | [`Badge`](#badge) and [`NewTable`](#newtable) |

## Terminal gallery

Select a title for documentation or a preview for source. Run `go -C examples run ./gallery prompts` from the repository root. Replace `prompts` with a demo name below, or use the full command where shown.

<table>
  <tr>
    <td width="50%" align="center">
      <a href="#askrequired"><strong>Prompt validation</strong></a><br>
      <a href="examples/gallery/main.go">
        <picture>
          <source media="(prefers-reduced-motion: reduce) and (prefers-color-scheme: dark)" srcset="./docs/assets/prompts-dark.png">
          <source media="(prefers-reduced-motion: reduce) and (prefers-color-scheme: light)" srcset="./docs/assets/prompts-light.png">
          <source media="(prefers-color-scheme: dark)" srcset="./docs/assets/prompts-dark.gif">
          <img src="./docs/assets/prompts-light.gif" width="400" alt="A blank project name triggers a retry. The user accepts the default region and confirms.">
        </picture>
      </a><br>
      <code>prompts</code>
    </td>
    <td width="50%" align="center">
      <a href="#choosemany"><strong>Multiple selection</strong></a><br>
      <a href="examples/gallery/main.go">
        <picture>
          <source media="(prefers-reduced-motion: reduce) and (prefers-color-scheme: dark)" srcset="./docs/assets/services-dark.png">
          <source media="(prefers-reduced-motion: reduce) and (prefers-color-scheme: light)" srcset="./docs/assets/services-light.png">
          <source media="(prefers-color-scheme: dark)" srcset="./docs/assets/services-dark.gif">
          <img src="./docs/assets/services-light.gif" width="400" alt="Selecting 3, 1, 3 returns Scheduler and API once each.">
        </picture>
      </a><br>
      <code>services</code>
    </td>
  </tr>
  <tr>
    <td width="50%" align="center">
      <a href="#control-the-display-yourself"><strong>Logs during a service check</strong></a><br>
      <a href="examples/gallery/main.go">
        <picture>
          <source media="(prefers-reduced-motion: reduce) and (prefers-color-scheme: dark)" srcset="./docs/assets/logs-dark.png">
          <source media="(prefers-reduced-motion: reduce) and (prefers-color-scheme: light)" srcset="./docs/assets/logs-light.png">
          <source media="(prefers-color-scheme: dark)" srcset="./docs/assets/logs-dark.gif">
          <img src="./docs/assets/logs-light.gif" width="400" alt="Three service checks print above a spinner that keeps running.">
        </picture>
      </a><br>
      <code>logs</code>
    </td>
    <td width="50%" align="center">
      <a href="#newprogress"><strong>Responsive progress</strong></a><br>
      <a href="examples/gallery/main.go">
        <picture>
          <source media="(prefers-reduced-motion: reduce) and (prefers-color-scheme: dark)" srcset="./docs/assets/resize-dark.png">
          <source media="(prefers-reduced-motion: reduce) and (prefers-color-scheme: light)" srcset="./docs/assets/resize-light.png">
          <source media="(prefers-color-scheme: dark)" srcset="./docs/assets/resize-dark.gif">
          <img src="./docs/assets/resize-light.gif" width="400" alt="The progress bar shrinks to a short label and percentage at 16 columns, then expands again.">
        </picture>
      </a><br>
      <code>resize</code>
    </td>
  </tr>
  <tr>
    <td width="50%" align="center">
      <a href="#output-behavior"><strong>Message levels</strong></a><br>
      <a href="examples/gallery/main.go">
        <picture>
          <source media="(prefers-color-scheme: dark)" srcset="./docs/assets/messages-dark.png">
          <img src="./docs/assets/messages-light.png" width="372" alt="Action, debug, info, success, warning and error marks distinguish service messages.">
        </picture>
      </a><br>
      <code>messages</code>
    </td>
    <td width="50%" align="center">
      <a href="#box"><strong>Boxes and badges</strong></a><br>
      <a href="examples/gallery/main.go">
        <picture>
          <source media="(prefers-color-scheme: dark)" srcset="./docs/assets/boxes-dark.png">
          <img src="./docs/assets/boxes-light.png" width="343" alt="A service health box shows a green Ready badge and an amber Starting badge.">
        </picture>
      </a><br>
      <code>boxes</code>
    </td>
  </tr>
  <tr>
    <td width="50%" align="center">
      <a href="#tree"><strong>Project tree</strong></a><br>
      <a href="examples/gallery/main.go">
        <picture>
          <source media="(prefers-color-scheme: dark)" srcset="./docs/assets/tree-dark.png">
          <img src="./docs/assets/tree-light.png" width="266" alt="The storefront tree shows cmd/app/main.go, internal packages and go.mod.">
        </picture>
      </a><br>
      <code>tree</code>
    </td>
    <td width="50%" align="center">
      <a href="#table"><strong>Table layouts</strong></a><br>
      <a href="examples/gallery/main.go">
        <picture>
          <source media="(prefers-color-scheme: dark)" srcset="./docs/assets/tables-dark.png">
          <img src="./docs/assets/tables-light.png" width="266" alt="A bordered table aligns replica counts. A compact table wraps a long task name.">
        </picture>
      </a><br>
      <code>tables</code>
    </td>
  </tr>
  <tr>
    <td width="50%" align="center">
      <a href="#list"><strong>Validation report</strong></a><br>
      <a href="examples/validation/main.go">
        <picture>
          <source media="(prefers-color-scheme: dark)" srcset="./docs/assets/validation-dark.png">
          <img src="./docs/assets/validation-light.png" width="400" alt="Six of eight checks pass. The database URL is missing and the port is outside the allowed range.">
        </picture>
      </a><br>
      <code>go -C examples run ./validation</code>
    </td>
    <td width="50%" align="center">
      <a href="#badge"><strong>Service status</strong></a><br>
      <a href="examples/status/main.go">
        <picture>
          <source media="(prefers-color-scheme: dark)" srcset="./docs/assets/status-dark.png">
          <img src="./docs/assets/status-light.png" width="400" alt="A compact table shows replica counts, latency and a starting worker.">
        </picture>
      </a><br>
      <code>go -C examples run ./status</code>
    </td>
  </tr>
</table>

### Design principles

- **Keep the terminal usable.** Console updates one line at a time. You can still print messages while a task runs.
- **Keep logs readable.** Redirected output records the start and result of each task without animation.
- **Align text by display width.** Console measures terminal cells, including wide characters and emoji, and ignores ANSI styling.

## Layout

Finish a layout with `Print()` to write it or `Render()` to get a string without the trailing newline. Use [`NewBox`](#newbox) to frame a message.

```go
console.NewBox("All services healthy.").
	Title("Status").
	Width(26).
	Print()
// ┌─ Status ───────────────┐
// │ All services healthy.  │
// └────────────────────────┘
```

[`NewTable`](#newtable) wraps cells to fit the terminal. Column numbers start at zero. Use [`Badge`](#badge) in a cell to highlight a status.

```go
console.NewTable("Service", "Replicas").
	Row("API", "12").
	Row("Worker", "2").
	RightAlign(1).
	Compact().
	Print()
// Service  Replicas
// ───────  ────────
// API            12
// Worker          2
```

Set `Characters` to `console.ASCII` for terminals with limited character support. Text measurement still accounts for Unicode.

### Dot leaders

Call `Dotted()` on a [summary](#summary) to connect each label to a right-aligned value. The dots fill the available space. This example fixes the width at 48 columns so the rows match the output of `go -C examples run ./layout`.

```go
c := console.New(console.Config{Width: 48})
c.Summary().
	Row("Workers", 12).
	Row("Pending migrations", 0).
	Row("Failed jobs", 1).
	Dotted().
	Print()
// Workers ..................................... 12
// Pending migrations ........................... 0
// Failed jobs .................................. 1
```

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="./docs/assets/layout-dark.png">
    <img src="./docs/assets/layout-light.png" width="497" alt="Deployment summary with dot leaders aligning 12 workers, 0 pending migrations and 1 failed job.">
  </picture>
</p>

Omit `Width` to use the terminal width. [`RenderDottedKeyValues`](#renderdottedkeyvalues) returns the rows as a string.

### Trees

[`Child`](#node) returns the parent with a new child. Pass descendants after the label to nest them. Use `c.Tree(project)` to print on a specific console.

```go
project := console.Node("project").
	Child("cmd", console.Node("deploy")).
	Child("internal").
	Child("README.md")
project.Print()
// project
// ├── cmd
// │   └── deploy
// ├── internal
// └── README.md
```

## Loaders and progress

The [release example](examples/release/main.go) uses [`StepLoader`](#steploader) to show overlapping work. Each step has its own indicator. When the assets finish, the Go build stays visible until packaging begins.

Use [`Task`](#task) for one operation and [`Each`](#each) for a slice. In this example, `check` has the signature `func() error` and `upload` has the signature `func(string) error`.

<picture>
  <source media="(prefers-reduced-motion: reduce) and (prefers-color-scheme: dark)" srcset="./docs/assets/guide-upload-dark.png">
  <source media="(prefers-reduced-motion: reduce)" srcset="./docs/assets/guide-upload-light.png">
  <source media="(prefers-color-scheme: dark)" srcset="./docs/assets/guide-upload-dark.gif">
  <img src="./docs/assets/guide-upload-light.gif" width="535" alt="A configuration check finishes, then five files upload one at a time.">
</picture>

```go
if err := console.Task("Check configuration", check); err != nil {
	return err
}
// ⠙ Check configuration

files := []string{"app.js", "app.css", "logo.svg", "index.html", "robots.txt"}
if err := console.Each("Upload files", files, upload); err != nil {
	return err
}
// Upload files [██████████████░░░░░░░░░░]  60% 3/5
```

Each display updates in place. At 14 columns, the upload frame reads `Upload fi… 60%`. Redirect output to a file to record just the start and outcome of each operation.

```text
· Check configuration
✔ Check configuration
· Upload files
✔ Upload files (5/5)
```

`Each` uses the default console. For a separate console, use [`c.Progress`](#newprogress).

`Each` processes items in order and stops at the first error. Its final count includes only completed items. An empty slice produces no output. Both helpers return the original error. If another live display owns the line, they return `ErrTransientActive` before starting work.

### Control the display yourself

Use [`NewLoader`](#newloader) to change the label or finish with a warning. Use [`NewProgress`](#newprogress) to track a known total. Call `Start` and defer `Stop` so an early return releases the line.

<picture>
  <source media="(prefers-reduced-motion: reduce) and (prefers-color-scheme: dark)" srcset="./docs/assets/guide-modules-dark.png">
  <source media="(prefers-reduced-motion: reduce)" srcset="./docs/assets/guide-modules-light.png">
  <source media="(prefers-color-scheme: dark)" srcset="./docs/assets/guide-modules-dark.gif">
  <img src="./docs/assets/guide-modules-light.gif" width="382" alt="The spinner changes from downloading to verifying modules before the success message.">
</picture>

```go
loader := console.NewLoader("Downloading modules")
if err := loader.Start(); err != nil {
	return err
}
// ⠋ Downloading modules
defer loader.Stop()

loader.Update("Verifying modules")
// ⠋ Verifying modules
loader.Success("Modules ready")
// ✔ Modules ready
```

For determinate progress, use `Add` for relative increments or `Step(current, message)` to set the count and label together. Reaching the total leaves the display active until you call `Complete`, `Fail`, or `Stop`. The first terminal operation wins.

Complete output lines temporarily clear and redraw a live display. Partial writes and prompts pause it until the line completes or input returns.

By default, CI disables animation. Set `AnimationsEnabled` to opt a terminal back in. Set `TerminalProgressEnabled` to mirror progress in a supporting terminal tab, window, or taskbar using OSC 9;4. This indicator works independently of animation and clears when the display finishes. Neither option sends control sequences to redirected output.

## Prompts

Call [`AskRequired`](#askrequired) to retry blank input. Press Enter at the first prompt, then enter `storefront`.

```go
c := console.Default()
name, err := c.AskRequired("Project name")
if err != nil {
	return err
}
// › Project name:
// ! Enter a value.
// › Project name: storefront
```

Use [`ChooseMany`](#choosemany) to select several services. Enter `3, 1, 3` to see how it keeps the order and ignores repeated numbers.

```go
services, err := c.ChooseMany("Services", []string{"API", "Worker", "Scheduler"})
if err != nil {
	return err
}
// Services
// 1. API
// 2. Worker
// 3. Scheduler
// › Choose one or more [1-3, comma-separated]: 3, 1, 3

c.Infof("%s will run %v", name, services)
// · storefront will run [Scheduler API]
```

To check the trimmed answer against your own rules, pass a function with the signature `func(string) error` to `console.AskRequired("Project name", validateName)`. The first error appears as a warning before the question repeats. Checks must avoid starting another prompt on the same console.

Use [`Confirm`](#confirm) for a yes or no decision and [`Pause`](#pause) to wait for Enter. Prompts return `ErrNonInteractive` before reading if either stdin or stdout is outside a terminal or if `CI` is set to a truthy value. Tests and scripts can opt in with `InteractiveEnabled`.

Use the same console for sequential questions so the next prompt can read any buffered input. While a prompt waits for an answer, writes through that console wait until the user finishes typing.

`AskSecret` reads without echoing the answer. Tests and custom terminals can supply `Config.ReadSecret`.

`Choose` returns the selected value. Use `ChooseIndex` to look up related configuration by its zero-based position. Pass `-1` as the default index to require an explicit choice.

### Validate an answer

The [worker count example](examples/workers/main.go) uses `AskDefault` in a loop. Press Enter to accept four workers, or enter a whole number from 1 to 32. An invalid answer triggers a warning and another prompt. An input error ends the loop, so closing stdin never selects the default or causes repeated prompts.

Run the example in a terminal and try `0`, then `8`.

```text
$ go -C examples run ./workers
› Workers [4]: 0
! Enter a whole number from 1 to 32.
› Workers [4]: 8
✔ Worker count set to 8
```

## Output behavior

Console writes errors and fatal messages to stderr and other messages to stdout. Each stream detects terminal support independently. Only `Fatal` and `Fatalf` call the configured exit function.

### Capture plain output

Pass a buffer to `New` to capture output without changing the process-wide default.

```go
var output bytes.Buffer
c := console.New(console.Config{
	Stdout:     &output,
	Color:      console.ColorNever,
	Characters: console.ASCII,
})
c.Success("Application ready")
fmt.Print(output.String())
// + Application ready
```

Omit `Color` and `Characters` for automatic detection. Explicit modes take priority over the legacy `ColorEnabled` and `UnicodeEnabled` fields. [`SetOutputStyle`](#setoutputstyle) updates live displays on the next redraw.

### Terminal settings

[`Width`](#width) and [`Height`](#height) use the terminal size when available, then `COLUMNS` and `LINES`, then 80 columns and 24 rows.

Console checks color settings in this order.

1. An explicit `Config.Color` mode.
2. The legacy `Config.ColorEnabled` override when set.
3. `NO_COLOR` disables styling.
4. A nonzero `CLICOLOR_FORCE` enables styling.
5. `CLICOLOR=0` or `TERM=dumb` disables styling.
6. Otherwise the destination must expose a terminal file descriptor with ANSI support.

On Windows, ANSI support is probed without leaving console mode changed. ANSI-bearing writes temporarily enable virtual-terminal processing and restore the original mode before returning.

Debug output is enabled by a nonzero `FORJ_DEBUG`, `APP_DEBUG`, or `DEBUG` value unless `Config.DebugEnabled` overrides it.

## Runnable examples

Run these commands from the repository root. Each example links to its Go source.

| Example | Command |
| --- | --- |
| [Interactive prompts](examples/gallery/main.go) | go -C examples run ./gallery prompts |
| [Live build and upload](examples/release/main.go) | go -C examples run ./release |
| [Message levels](examples/messages/main.go) | go -C examples run ./messages |
| [Boxes, dot leaders, and tables](examples/layout/main.go) | go -C examples run ./layout |
| [Table styles](examples/tables/main.go) | go -C examples run ./tables |
| [Redirected loader output](examples/loader/main.go) | go -C examples run ./loader |
| [Redirected progress output](examples/progress/main.go) | go -C examples run ./progress |
| [Status badges](examples/status/main.go) | go -C examples run ./status |
| [Scripted prompts](examples/prompts/main.go) | go -C examples run ./prompts |
| [Worker count validation](examples/workers/main.go) | go -C examples run ./workers |
| [Deployment lifecycle](examples/deploy/main.go) | go -C examples run ./deploy |
| [Configuration report](examples/validation/main.go) | go -C examples run ./validation |
| [Separate stdout and stderr](examples/ci/main.go) | go -C examples run ./ci |

<!-- api:embed:start -->

## API index

See [pkg.go.dev](https://pkg.go.dev/goforj.dev/console) for full declarations. Each link below opens an example. Package functions and equivalent `Console` methods share one entry. On a `Console` instance, use `Loader`, `StepLoader` and `Progress` for `NewLoader`, `NewStepLoader` and `NewProgress`.

| Group | API |
| --- | --- |
| Boxes | [Box](#box) · [BoxBuilder](#newbox) · [BoxColor](#boxcolor) · [BoxOption](#boxoption) · [BoxPadding](#boxpadding) · [BoxTitle](#boxtitle) · [BoxWidth](#boxwidth) · [NewBox](#newbox) · [RenderBox](#renderbox) |
| BoxBuilder methods | [Color](#newbox) · [Padding](#newbox) · [Print](#newbox) · [Render](#newbox) · [Title](#newbox) · [Width](#newbox) |
| Layout | [DottedKeyValues](#dottedkeyvalues) · [KV](#kv) · [KeyValue](#keyvalue) · [KeyValueMap](#keyvaluemap) · [KeyValues](#keyvalues) · [List](#list) · [NumberedList](#numberedlist) · [RenderDottedKeyValues](#renderdottedkeyvalues) · [RenderKeyValueMap](#renderkeyvaluemap) · [RenderKeyValues](#renderkeyvalues) · [RenderList](#renderlist) · [RenderNumberedList](#rendernumberedlist) · [RenderRule](#renderrule) · [RenderSection](#rendersection) · [Rule](#rule) · [Section](#section) · [Summary](#summary) · [SummaryBuilder](#summary) |
| SummaryBuilder methods | [Dotted](#summary) · [Print](#summary) · [Render](#summary) · [Row](#summary) |
| Loaders | [Loader](#loader) · [NewLoader](#newloader) · [NewStepLoader](#newsteploader) · [StepLoader](#steploader) · [Task](#task) |
| Loader methods | [Fail](#loader-fail) · [Start](#loader-start) · [Stop](#loader-stop) · [Success](#loader-success) · [Update](#loader-update) · [Warn](#loader-warn) |
| StepLoader methods | [Begin](#steploader-begin) · [Complete](#steploader-complete) · [Fail](#steploader-fail) · [Start](#steploader-start) · [Stop](#steploader-stop) · [Success](#steploader-success) |
| Marks | [ActionMark](#actionmark) · [DebugMark](#debugmark) · [ErrorMark](#errormark) · [InfoMark](#infomark) · [SuccessMark](#successmark) · [WarnMark](#warnmark) |
| Messages | [Action](#action) · [Actionf](#actionf) · [Debug](#debug) · [Debugf](#debugf) · [Error](#error) · [Errorf](#errorf) · [Fatal](#fatal) · [Fatalf](#fatalf) · [Info](#info) · [Infof](#infof) · [Success](#success) · [Successf](#successf) · [Warn](#warn) · [Warnf](#warnf) |
| Output | [NewLine](#newline) · [Print](#print) · [Printf](#printf) · [Println](#println) · [StderrWriter](#stderrwriter) · [StdoutWriter](#stdoutwriter) |
| Progress | [Each](#each) · [NewProgress](#newprogress) · [Progress](#progress) |
| Progress methods | [Add](#progress-add) · [Complete](#progress-complete) · [Fail](#progress-fail) · [Set](#progress-set) · [Start](#progress-start) · [Step](#progress-step) · [Stop](#progress-stop) · [Update](#progress-update) |
| Prompts | [Ask](#ask) · [AskDefault](#askdefault) · [AskRequired](#askrequired) · [AskSecret](#asksecret) · [Choose](#choose) · [ChooseIndex](#chooseindex) · [ChooseMany](#choosemany) · [Confirm](#confirm) · [ErrNonInteractive](#errnoninteractive) · [Pause](#pause) |
| Runtime | [ASCII](#charactermode) · [ASCIIMarks](#asciimarks) · [CharacterMode](#charactermode) · [CharactersAuto](#charactermode) · [ColorAlways](#colormode) · [ColorAuto](#colormode) · [ColorMode](#colormode) · [ColorNever](#colormode) · [Config](#config) · [Console](#console) · [Default](#default) · [DefaultMarks](#defaultmarks) · [Marks](#marks) · [New](#new) · [SetDefault](#setdefault) · [SetOutputStyle](#setoutputstyle) · [Unicode](#charactermode) |
| Marks methods | [WithLabels](#marks-withlabels) |
| Styling | [Badge](#badge) · [ColorBlack](#colorblack) · [ColorBlue](#colorblue) · [ColorBoldGreen](#colorboldgreen) · [ColorBoldWhite](#colorboldwhite) · [ColorCyan](#colorcyan) · [ColorGray](#colorgray) · [ColorGreen](#colorgreen) · [ColorMagenta](#colormagenta) · [ColorRed](#colorred) · [ColorReset](#colorreset) · [ColorWhite](#colorwhite) · [ColorYellow](#coloryellow) · [Colorize](#colorize) · [Style](#style) · [StyleBold](#stylebold) · [StyleDim](#styledim) · [StyleUnderline](#styleunderline) |
| Tables | [NewTable](#newtable) · [RenderTable](#rendertable) · [Table](#table) · [TableBuilder](#newtable) · [TableCenterAlign](#tablecenteralign) · [TableCompact](#tablecompact) · [TableOption](#tableoption) · [TableRightAlign](#tablerightalign) · [TableWidths](#tablewidths) |
| TableBuilder methods | [CenterAlign](#newtable) · [Compact](#newtable) · [Print](#newtable) · [Render](#newtable) · [RightAlign](#newtable) · [Row](#newtable) · [Widths](#newtable) |
| Terminal | [ErrTransientActive](#errtransientactive) · [Height](#height) · [IsInteractive](#isinteractive) · [SupportsColor](#supportscolor) · [SupportsUnicode](#supportsunicode) · [Width](#width) |
| Text | [ExpandTabs](#expandtabs) · [Indent](#indent) · [PadCenter](#padcenter) · [PadLeft](#padleft) · [PadRight](#padright) · [StripANSI](#stripansi) · [Truncate](#truncate) · [TruncateMiddle](#truncatemiddle) · [VisibleWidth](#visiblewidth) · [Wrap](#wrap) |
| Trees | [Node](#node) · [RenderTree](#rendertree) · [Tree](#tree) · [TreeNode](#treenode) |
| TreeNode methods | [Child](#node) · [Print](#node) · [Render](#node) |

## API examples

Package functions use the default console. Previews pause between updates. Comments show the output without animation.

### Boxes API

#### Box

Box prints text inside a border.

```go
console.Box("ready", console.BoxTitle("Status"), console.BoxColor(""))
// ┌─ Status ┐
// │ ready   │
// └─────────┘
```

#### NewBox

NewBox starts a box on the default console.
Title and Color style the border. Width includes the border and horizontal Padding.
Call Print to write the box or Render to return it as a string.

```go
console.NewBox("Ready").
	Title("API").
	Width(12).
	Print()
// ┌─ API ────┐
// │ Ready    │
// └──────────┘
```

#### BoxColor

BoxColor sets the ANSI color used for borders when styling is enabled.
An empty color leaves borders unstyled.

```go
fmt.Println(console.StripANSI(console.RenderBox("healthy", console.BoxColor(console.ColorGreen))))
// ┌─────────┐
// │ healthy │
// └─────────┘
```

#### BoxOption

BoxOption configures one rendered box.

```go
options := []console.BoxOption{
	console.BoxTitle("Status"),
	console.BoxColor(""),
}
fmt.Println(console.RenderBox("ready", options...))
// ┌─ Status ┐
// │ ready   │
// └─────────┘
```

#### BoxPadding

BoxPadding sets the horizontal padding on both sides of the content.
Negative values are treated as zero, and padding is capped when necessary to fit the console width.

```go
fmt.Println(console.RenderBox("ready", console.BoxPadding(0), console.BoxColor("")))
// ┌─────┐
// │ready│
// └─────┘
```

#### BoxTitle

BoxTitle adds a title to the top border.

```go
fmt.Println(console.RenderBox("ready", console.BoxTitle("Status"), console.BoxColor("")))
// ┌─ Status ┐
// │ ready   │
// └─────────┘
```

#### BoxWidth

BoxWidth fixes the total visible width, including borders and padding.
Values below the structural minimum expand enough to preserve a valid frame.
Values less than one select an automatic width bounded by the console width.
Larger values are bounded by the console width when the structural minimum permits.

```go
fmt.Println(console.RenderBox("ready", console.BoxWidth(16), console.BoxColor("")))
// ┌──────────────┐
// │ ready        │
// └──────────────┘
```

#### RenderBox

RenderBox returns the box without a trailing newline.

```go
fmt.Println(console.RenderBox("complete", console.BoxColor("")))
// ┌──────────┐
// │ complete │
// └──────────┘
```

[Back to API index](#api-index)

### Layout API

#### DottedKeyValues

DottedKeyValues prints a summary with dot leaders.

```go
c := console.New(console.Config{Width: 20})
c.DottedKeyValues(console.KV("Region", "west"), console.KV("Workers", 4))
// Region ........ west
// Workers .......... 4
```

#### KV

KV creates one ordered key/value entry.

```go
console.KeyValues(console.KV("Region", "eu-west-1"))
// Region  eu-west-1
```

#### KeyValue

KeyValue contains one ordered label and value for KeyValues.

```go
entries := []console.KeyValue{
	{Key: "Mode", Value: "production"},
	{Key: "Port", Value: 8080},
}
console.KeyValues(entries...)
// Mode  production
// Port  8080
```

#### KeyValueMap

KeyValueMap prints a sorted key/value map.

```go
console.KeyValueMap(map[string]any{"port": 8080, "mode": "production"})
// mode  production
// port  8080
```

#### KeyValues

KeyValues prints ordered key/value entries.

```go
console.KeyValues(
	console.KV("Mode", "production"),
	console.KV("Port", 8080),
)
// Mode  production
// Port  8080
```

#### List

List prints an unordered list.

```go
console.List("build", "test", "publish")
// • build
// • test
// • publish
```

#### NumberedList

NumberedList prints an ordered list.

```go
console.NumberedList("build", "test", "publish")
// 1. build
// 2. test
// 3. publish
```

#### RenderDottedKeyValues

RenderDottedKeyValues returns a summary with dot leaders and no trailing newline.

```go
c := console.New(console.Config{Width: 20})
fmt.Println(c.RenderDottedKeyValues(console.KV("Region", "west")))
// Region ........ west
```

#### RenderKeyValueMap

RenderKeyValueMap renders a sorted key/value map.

```go
fmt.Println(console.RenderKeyValueMap(map[string]any{"port": 8080, "mode": "production"}))
// mode  production
// port  8080
```

#### RenderKeyValues

RenderKeyValues renders ordered key/value entries.

```go
fmt.Println(console.RenderKeyValues(
	console.KV("Mode", "production"),
	console.KV("Port", 8080),
))
// Mode  production
// Port  8080
```

#### RenderList

RenderList renders an unordered list.

```go
fmt.Println(console.RenderList("build", "test"))
// • build
// • test
```

#### RenderNumberedList

RenderNumberedList renders an ordered list.

```go
fmt.Println(console.RenderNumberedList("build", "test"))
// 1. build
// 2. test
```

#### RenderRule

RenderRule renders a horizontal rule.

```go
c := console.New(console.Config{Width: 16})
fmt.Println(c.RenderRule("Next"))
// ── Next ────────
```

#### RenderSection

RenderSection renders a section heading.

```go
fmt.Println(console.RenderSection("Deployment"))
// ◇ Deployment
```

#### Rule

Rule prints a horizontal rule.

```go
c := console.New(console.Config{Width: 16})
c.Rule("Next")
// ── Next ────────
```

#### Section

Section prints a section heading.

```go
console.Section("Deployment")
// ◇ Deployment
```

#### Summary

Summary starts an ordered summary on the default console.
Row adds a label and value. Dotted fills the space between them with dots.
Call Print to write the summary or Render to return it as a string.

```go
console.Summary().
	Row("Region", "west").
	Row("Workers", 12).
	Print()
// Region   west
// Workers  12
```

[Back to API index](#api-index)

### Loaders API

#### Loader

Loader presents one transient activity line on terminals and stable semantic lines in redirected output.
A Loader is concurrency-safe, single-use, and must be constructed with Console.Loader or NewLoader;
the first call to Stop, Success, Warn, or Fail wins.

<picture>
  <source media="(prefers-reduced-motion: reduce) and (prefers-color-scheme: dark)" srcset="./docs/assets/api-loader-dark.png">
  <source media="(prefers-reduced-motion: reduce)" srcset="./docs/assets/api-loader-light.png">
  <source media="(prefers-color-scheme: dark)" srcset="./docs/assets/api-loader-dark.gif">
  <img src="./docs/assets/api-loader-light.gif" width="324" alt="A build spinner turns into an application ready checkmark.">
</picture>

```go
var loader *console.Loader = console.NewLoader("Building application")
if err := loader.Start(); err != nil {
	console.Error(err.Error())
	return
}
// · Building application
loader.Success("Application ready")
// ✔ Application ready
```

#### NewLoader

NewLoader constructs a loader using a snapshot of the current default console.
It does not start the loader.

<picture>
  <source media="(prefers-reduced-motion: reduce) and (prefers-color-scheme: dark)" srcset="./docs/assets/api-newloader-dark.png">
  <source media="(prefers-reduced-motion: reduce)" srcset="./docs/assets/api-newloader-light.png">
  <source media="(prefers-color-scheme: dark)" srcset="./docs/assets/api-newloader-dark.gif">
  <img src="./docs/assets/api-newloader-light.gif" width="382" alt="A spinner runs while modules download, then a checkmark confirms they are ready.">
</picture>

```go
loader := console.NewLoader("Downloading modules")
if err := loader.Start(); err != nil {
	console.Error(err.Error())
	return
}
// · Downloading modules
loader.Success("Modules ready")
// ✔ Modules ready
```

#### NewStepLoader

NewStepLoader constructs a step display on the current default console.

<picture>
  <source media="(prefers-reduced-motion: reduce) and (prefers-color-scheme: dark)" srcset="./docs/assets/api-newsteploader-dark.png">
  <source media="(prefers-reduced-motion: reduce)" srcset="./docs/assets/api-newsteploader-light.png">
  <source media="(prefers-color-scheme: dark)" srcset="./docs/assets/api-newsteploader-dark.gif">
  <img src="./docs/assets/api-newsteploader-light.gif" width="497" alt="Assets and Binary start together. Assets finish first and the binary keeps building.">
</picture>

```go
steps := console.NewStepLoader("Building", "Assets", "Binary")
steps.Begin(0)
steps.Begin(1)
if err := steps.Start(); err != nil {
	console.Error(err.Error())
	return
}
// · Building
defer steps.Stop()
steps.Complete(0)
steps.Complete(1)
steps.Success("Build ready")
// ✔ Build ready
```

#### StepLoader

StepLoader shows concurrent steps on one animated line. Create it when work
begins so elapsed time includes any delay before Start. Step indexes start at
zero. Redirected output contains the initial label and the outcome only.

<picture>
  <source media="(prefers-reduced-motion: reduce) and (prefers-color-scheme: dark)" srcset="./docs/assets/api-steploader-dark.png">
  <source media="(prefers-reduced-motion: reduce)" srcset="./docs/assets/api-steploader-light.png">
  <source media="(prefers-color-scheme: dark)" srcset="./docs/assets/api-steploader-dark.gif">
  <img src="./docs/assets/api-steploader-light.gif" width="458" alt="Compile and Test finish in order on one line.">
</picture>

```go
var steps *console.StepLoader = console.NewStepLoader("Building", "Compile", "Test")
if err := steps.Start(); err != nil {
    return
}
// · Building
steps.Begin(0)
steps.Complete(0)
steps.Begin(1)
steps.Complete(1)
steps.Success("Tests passed")
// ✔ Tests passed
```

#### Task

Task runs work with a loader and returns any error.
Live terminals show elapsed time when it fits. Redirected output omits timing.

<picture>
  <source media="(prefers-reduced-motion: reduce) and (prefers-color-scheme: dark)" srcset="./docs/assets/api-task-dark.png">
  <source media="(prefers-reduced-motion: reduce)" srcset="./docs/assets/api-task-light.png">
  <source media="(prefers-color-scheme: dark)" srcset="./docs/assets/api-task-dark.gif">
  <img src="./docs/assets/api-task-light.gif" width="458" alt="A configuration check finishes with its elapsed time.">
</picture>

```go
check := func() error { return nil }
if err := console.Task("Check configuration", check); err != nil {
	return
}
// · Check configuration
// ✔ Check configuration
```

#### <a id="loader-fail"></a>Loader.Fail

Fail completes the loader with an error message on stderr.
An empty message reuses the loader's current message.

```go
loader := console.NewLoader("Uploading release")
if err := loader.Start(); err != nil {
	console.Error(err.Error())
	return
}
// · Uploading release
loader.Fail("Registry refused upload")
// ✖ Registry refused upload
```

#### <a id="loader-start"></a>Loader.Start

Start begins the loader and is harmless when called more than once.
Animated loaders can return ErrTransientActive when another live display owns the same console.

```go
loader := console.NewLoader("Building application")
if err := loader.Start(); err != nil {
	console.Error(err.Error())
	return
}
// · Building application
loader.Stop()
```

#### <a id="loader-stop"></a>Loader.Stop

Stop removes the transient loader without printing a completion message.

```go
loader := console.NewLoader("Checking configuration")
if err := loader.Start(); err != nil {
	console.Error(err.Error())
	return
}
// · Checking configuration
loader.Stop()
```

#### <a id="loader-success"></a>Loader.Success

Success completes the loader with a success message.
An empty message reuses the loader's current message.

```go
loader := console.NewLoader("Publishing release")
if err := loader.Start(); err != nil {
	console.Error(err.Error())
	return
}
// · Publishing release
loader.Success("Release published")
// ✔ Release published
```

#### <a id="loader-update"></a>Loader.Update

Update changes the loader message and immediately redraws an active animation.
Updates after a terminal operation are ignored.

```go
loader := console.NewLoader("Downloading modules")
if err := loader.Start(); err != nil {
	console.Error(err.Error())
	return
}
// · Downloading modules
loader.Update("Verifying modules")
loader.Success("")
// ✔ Verifying modules
```

#### <a id="loader-warn"></a>Loader.Warn

Warn completes the loader with a warning message.
An empty message reuses the loader's current message.

```go
loader := console.NewLoader("Checking optional tools")
if err := loader.Start(); err != nil {
	console.Error(err.Error())
	return
}
// · Checking optional tools
loader.Warn("Optional tool not found")
// ! Optional tool not found
```

#### <a id="steploader-begin"></a>StepLoader.Begin

Begin marks a step active without completing other steps. Invalid indexes are ignored.

```go
steps := console.NewStepLoader("Building", "Assets", "Compile")
if err := steps.Start(); err != nil {
    return
}
// · Building
steps.Begin(0)
steps.Begin(1)
steps.Stop()
```

#### <a id="steploader-complete"></a>StepLoader.Complete

Complete marks one step finished. A finished step can start again for a retry.

```go
steps := console.NewStepLoader("Testing", "Unit tests")
if err := steps.Start(); err != nil {
    return
}
// · Testing
steps.Begin(0)
steps.Complete(0)
steps.Success("Tests passed")
// ✔ Tests passed
```

#### <a id="steploader-fail"></a>StepLoader.Fail

Fail replaces the step display with a durable error message on stderr.

```go
steps := console.NewStepLoader("Building", "Compile")
if err := steps.Start(); err != nil {
    return
}
// · Building
steps.Fail("Compilation failed")
// ✖ Compilation failed
```

#### <a id="steploader-start"></a>StepLoader.Start

Start acquires the transient line. Steps may begin before the first frame.

```go
steps := console.NewStepLoader("Testing", "Unit tests")
steps.Begin(0)
if err := steps.Start(); err != nil {
    return
}
// · Testing
steps.Stop()
```

#### <a id="steploader-stop"></a>StepLoader.Stop

Stop clears a live step display without a final message.

```go
steps := console.NewStepLoader("Checking", "Configuration")
if err := steps.Start(); err != nil {
    return
}
// · Checking
steps.Stop()
```

#### <a id="steploader-success"></a>StepLoader.Success

Success replaces the step display with a durable success message.

```go
steps := console.NewStepLoader("Building", "Compile")
if err := steps.Start(); err != nil {
    return
}
// · Building
steps.Success("Built app")
// ✔ Built app
```

[Back to API index](#api-index)

### Marks API

#### ActionMark

ActionMark returns the default console's action indicator.

```go
fmt.Println(console.ActionMark())
// ·
```

#### DebugMark

DebugMark returns the default console's debug indicator.

```go
fmt.Println(console.DebugMark())
// ?
```

#### ErrorMark

ErrorMark returns the default console's error indicator.

```go
fmt.Println(console.ErrorMark())
// ✖
```

#### InfoMark

InfoMark returns the default console's informational indicator.

```go
fmt.Println(console.InfoMark())
// ·
```

#### SuccessMark

SuccessMark returns the default console's success indicator.

```go
fmt.Println(console.SuccessMark())
// ✔
```

#### WarnMark

WarnMark returns the default console's warning indicator.

```go
fmt.Println(console.WarnMark())
// !
```

[Back to API index](#api-index)

### Messages API

#### Action

Action prints an action message.

```go
console.Action("building release")
// · building release
```

#### Actionf

Actionf prints a formatted action message.

```go
console.Actionf("building %s", "release")
// · building release
```

#### Debug

Debug prints a diagnostic message when enabled.

```go
c := console.New(console.Config{DebugEnabled: new(true)})
c.Debug("cache miss")
// ? cache miss
```

#### Debugf

Debugf prints a formatted diagnostic message when enabled.

```go
c := console.New(console.Config{DebugEnabled: new(true)})
c.Debugf("attempt %d of %d", 1, 3)
// ? attempt 1 of 3
```

#### Error

Error prints an error message.

```go
console.Error("deployment failed")
// ✖ deployment failed
```

#### Errorf

Errorf prints a formatted error message.

```go
console.Errorf("deployment failed: %s", "timeout")
// ✖ deployment failed: timeout
```

#### Fatal

Fatal prints an error and exits with status 1.

```go
c := console.New(console.Config{
	Exit: func(code int) { fmt.Println("exit", code) },
})
c.Fatal("invalid configuration")
// ✖ invalid configuration
// exit 1
```

#### Fatalf

Fatalf prints a formatted error and exits with status 1.

```go
c := console.New(console.Config{
	Exit: func(code int) { fmt.Println("exit", code) },
})
c.Fatalf("invalid port: %d", 0)
// ✖ invalid port: 0
// exit 1
```

#### Info

Info prints an informational message.

```go
console.Info("using cached dependencies")
// · using cached dependencies
```

#### Infof

Infof prints a formatted informational message.

```go
console.Infof("using %s dependencies", "cached")
// · using cached dependencies
```

#### Success

Success prints a success message.

```go
console.Success("release published")
// ✔ release published
```

#### Successf

Successf prints a formatted success message.

```go
console.Successf("published %s", "v1.2.0")
// ✔ published v1.2.0
```

#### Warn

Warn prints a warning message.

```go
console.Warn("configuration is deprecated")
// ! configuration is deprecated
```

#### Warnf

Warnf prints a formatted warning message.

```go
console.Warnf("retrying in %d seconds", 5)
// ! retrying in 5 seconds
```

[Back to API index](#api-index)

### Output API

#### NewLine

NewLine writes one blank line.

```go
console.Println("before")
console.NewLine()
console.Println("after")
// before
//
// after
```

#### Print

Print writes values without adding a newline.

```go
var output bytes.Buffer
c := console.New(console.Config{Stdout: &output})
c.Print("deploying")
fmt.Printf("%q\n", output.String())
// "deploying"
```

#### Printf

Printf writes formatted output without adding a newline.

```go
var output bytes.Buffer
c := console.New(console.Config{Stdout: &output})
c.Printf("copied %d files", 3)
fmt.Printf("%q\n", output.String())
// "copied 3 files"
```

#### Println

Println writes values followed by a newline.

```go
console.Println("deployment complete")
// deployment complete
```

#### StderrWriter

StderrWriter returns a coordinated writer using a snapshot of the current default console.
Later calls to SetDefault do not retarget an existing writer.

```go
fmt.Fprintln(console.StderrWriter(), "download failed")
// download failed
```

#### StdoutWriter

StdoutWriter returns a coordinated writer using a snapshot of the current default console.
Later calls to SetDefault do not retarget an existing writer.

```go
fmt.Fprintln(console.StdoutWriter(), "download complete")
// download complete
```

[Back to API index](#api-index)

### Progress API

#### Each

Each runs work once per item in slice order, showing progress on the default
console. It stops at the first error and returns it unchanged. An empty slice
produces no output. If the display cannot start, no items are processed.

<picture>
  <source media="(prefers-reduced-motion: reduce) and (prefers-color-scheme: dark)" srcset="./docs/assets/api-each-dark.png">
  <source media="(prefers-reduced-motion: reduce)" srcset="./docs/assets/api-each-light.png">
  <source media="(prefers-color-scheme: dark)" srcset="./docs/assets/api-each-dark.gif">
  <img src="./docs/assets/api-each-light.gif" width="497" alt="The file check advances one item at a time and prints the checked files.">
</picture>

```go
files := []string{"app.go", "main.go"}
var checked []string
err := console.Each("Check files", files, func(file string) error {
	checked = append(checked, file)
	return nil
})
// · Check files
// ✔ Check files (2/2)
fmt.Println(checked, err)
// [app.go main.go] <nil>
```

#### NewProgress

NewProgress constructs a progress display using a snapshot of the current default console.
It does not start the display.

<picture>
  <source media="(prefers-reduced-motion: reduce) and (prefers-color-scheme: dark)" srcset="./docs/assets/api-newprogress-dark.png">
  <source media="(prefers-reduced-motion: reduce)" srcset="./docs/assets/api-newprogress-light.png">
  <source media="(prefers-color-scheme: dark)" srcset="./docs/assets/api-newprogress-dark.gif">
  <img src="./docs/assets/api-newprogress-light.gif" width="478" alt="The deployment advances from zero to one to two services, then reports success.">
</picture>

```go
progress := console.NewProgress(2, "Deploying services")
if err := progress.Start(); err != nil {
	console.Error(err.Error())
	return
}
// · Deploying services
defer progress.Stop()
progress.Step(1, "Deploying API")
progress.Step(2, "Deploying worker")
progress.Complete("Services deployed")
// ✔ Services deployed
```

#### Progress

Progress presents determinate work as one transient terminal line and stable semantic lines in redirected output.
A Progress is concurrency-safe, single-use, and must be constructed with Console.Progress or NewProgress;
the first call to Complete, Fail, or Stop wins.

<picture>
  <source media="(prefers-reduced-motion: reduce) and (prefers-color-scheme: dark)" srcset="./docs/assets/api-progress-dark.png">
  <source media="(prefers-reduced-motion: reduce)" srcset="./docs/assets/api-progress-light.png">
  <source media="(prefers-color-scheme: dark)" srcset="./docs/assets/api-progress-dark.gif">
  <img src="./docs/assets/api-progress-light.gif" width="478" alt="The deployment bar fills as two services finish.">
</picture>

```go
var progress *console.Progress = console.NewProgress(2, "Deploying services")
if err := progress.Start(); err != nil {
	console.Error(err.Error())
	return
}
// · Deploying services
progress.Add(1)
progress.Add(1)
progress.Complete("Services deployed")
// ✔ Services deployed
```

#### <a id="progress-add"></a>Progress.Add

Add changes the completed amount by delta and clamps it between zero and the total.

```go
progress := console.NewProgress(2, "Deploying services")
if err := progress.Start(); err != nil {
	console.Error(err.Error())
	return
}
// · Deploying services
progress.Add(1)
progress.Add(1)
progress.Complete("Services deployed")
// ✔ Services deployed
```

#### <a id="progress-complete"></a>Progress.Complete

Complete fills and finishes the display with a success message.
An empty message reuses the current progress message.

```go
progress := console.NewProgress(1, "Packaging release")
if err := progress.Start(); err != nil {
	console.Error(err.Error())
	return
}
// · Packaging release
progress.Complete("Release ready")
// ✔ Release ready
```

#### <a id="progress-fail"></a>Progress.Fail

Fail finishes the display with an error message on stderr.
An empty message reuses the current progress message.

```go
progress := console.NewProgress(1, "Publishing release")
if err := progress.Start(); err != nil {
	console.Error(err.Error())
	return
}
// · Publishing release
progress.Fail("Registry refused upload")
// ✖ Registry refused upload
```

#### <a id="progress-set"></a>Progress.Set

Set replaces the completed amount and clamps it between zero and the total.
Reaching the total does not complete the display; Complete records the durable outcome.

```go
progress := console.NewProgress(100, "Uploading release")
if err := progress.Start(); err != nil {
	console.Error(err.Error())
	return
}
// · Uploading release
progress.Set(100)
progress.Complete("Release uploaded")
// ✔ Release uploaded
```

#### <a id="progress-start"></a>Progress.Start

Start begins the progress display and is harmless when called more than once.
Live terminal displays can return ErrTransientActive when another display owns the console.

```go
progress := console.NewProgress(3, "Running checks")
if err := progress.Start(); err != nil {
	console.Error(err.Error())
	return
}
// · Running checks
progress.Stop()
```

#### <a id="progress-step"></a>Progress.Step

Step replaces the completed amount and message in one atomic progress update.
The amount is clamped between zero and the total, and updates after a terminal
operation are ignored.

```go
progress := console.NewProgress(2, "Deploying API")
if err := progress.Start(); err != nil {
	console.Error(err.Error())
	return
}
// · Deploying API
progress.Step(1, "Deploying worker")
progress.Complete("")
// ✔ Deploying worker
```

#### <a id="progress-stop"></a>Progress.Stop

Stop removes the transient display without printing a completion message.

```go
progress := console.NewProgress(1, "Checking release")
if err := progress.Start(); err != nil {
	console.Error(err.Error())
	return
}
// · Checking release
progress.Stop()
```

#### <a id="progress-update"></a>Progress.Update

Update changes the progress message and immediately redraws a live terminal display.
Updates after a terminal operation are ignored.

```go
progress := console.NewProgress(2, "Deploying API")
if err := progress.Start(); err != nil {
	console.Error(err.Error())
	return
}
// · Deploying API
progress.Update("Deploying worker")
progress.Complete("")
// ✔ Deploying worker
```

[Back to API index](#api-index)

### Prompts API

#### Ask

Ask returns one line of input with surrounding whitespace removed.

```go
name, err := console.Ask("Name")
if err != nil {
	return
}
// › Name: Ada
console.Infof("Hello, %s", name)
// · Hello, Ada
```

#### AskDefault

AskDefault returns the default value when the user presses Enter on an empty line.

```go
environment, err := console.AskDefault("Environment", "production")
if err != nil {
	return
}
// › Environment [production]:
console.Infof("Target: %s", environment)
// · Target: production
```

#### AskRequired

AskRequired asks for a nonempty value.
Checks receive trimmed input and must not prompt on the same console.
The first error becomes a warning before the question repeats.

<picture>
  <source media="(prefers-reduced-motion: reduce) and (prefers-color-scheme: dark)" srcset="./docs/assets/api-askrequired-dark.png">
  <source media="(prefers-reduced-motion: reduce)" srcset="./docs/assets/api-askrequired-light.png">
  <source media="(prefers-color-scheme: dark)" srcset="./docs/assets/api-askrequired-dark.gif">
  <img src="./docs/assets/api-askrequired-light.gif" width="343" alt="A blank project name triggers a retry. The user enters storefront.">
</picture>

```go
name, err := console.AskRequired("Project name")
if err != nil {
	return
}
// › Project name:
// ! Enter a value.
// › Project name: storefront
console.Infof("Project: %s", name)
// · Project: storefront
```

#### AskSecret

AskSecret reads a value without echoing it to the terminal.

<picture>
  <source media="(prefers-reduced-motion: reduce) and (prefers-color-scheme: dark)" srcset="./docs/assets/api-asksecret-dark.png">
  <source media="(prefers-reduced-motion: reduce)" srcset="./docs/assets/api-asksecret-light.png">
  <source media="(prefers-color-scheme: dark)" srcset="./docs/assets/api-asksecret-dark.gif">
  <img src="./docs/assets/api-asksecret-light.gif" width="286" alt="The token stays hidden and a checkmark confirms receipt.">
</picture>

```go
token, err := console.AskSecret("API token")
if err != nil {
	return
}
// › API token:
if token != "" {
	console.Success("Token received")
}
// ✔ Token received
```

#### Choose

Choose returns the selected value. Pass -1 to require an explicit choice.

```go
channel, err := console.Choose("Release channel", []string{"stable", "beta"}, 0)
if err != nil {
	return
}
// Release channel
// 1. stable
// 2. beta
// › Choose [1-2, default 1]: 2
console.Infof("Channel: %s", channel)
// · Channel: beta
```

#### ChooseIndex

ChooseIndex returns the zero-based position of the selected option.

```go
index, err := console.ChooseIndex("Release channel", []string{"stable", "beta"}, 0)
if err != nil {
	return
}
// Release channel
// 1. stable
// 2. beta
// › Choose [1-2, default 1]: 2
fmt.Println(index)
// 1
```

#### ChooseMany

ChooseMany accepts comma-separated option numbers and returns the selected values
in input order. Repeated numbers count once.

<picture>
  <source media="(prefers-reduced-motion: reduce) and (prefers-color-scheme: dark)" srcset="./docs/assets/api-choosemany-dark.png">
  <source media="(prefers-reduced-motion: reduce)" srcset="./docs/assets/api-choosemany-light.png">
  <source media="(prefers-color-scheme: dark)" srcset="./docs/assets/api-choosemany-dark.gif">
  <img src="./docs/assets/api-choosemany-light.gif" width="554" alt="Selecting 3, 1, 3 returns Scheduler and API in that order.">
</picture>

```go
services, err := console.ChooseMany("Services", []string{"API", "Worker", "Scheduler"})
if err != nil {
	return
}
// Services
// 1. API
// 2. Worker
// 3. Scheduler
// › Choose one or more [1-3, comma-separated]: 3, 1, 3
fmt.Println(services)
// [Scheduler API]
```

#### Confirm

Confirm asks a yes or no question. Press Enter to accept the default shown in uppercase.

```go
confirmed, err := console.Confirm("Deploy now", false)
if err != nil {
	return
}
// › Deploy now [y/N]: yes
if confirmed {
	console.Action("Deploying")
}
// · Deploying
```

#### ErrNonInteractive

ErrNonInteractive is returned when a prompt would read from a console that is not interactive.
Set Config.InteractiveEnabled when intentionally driving prompts with an injected reader.

```go
c := console.New(console.Config{InteractiveEnabled: new(false)})
_, err := c.Ask("Name")
fmt.Println(errors.Is(err, console.ErrNonInteractive))
// true
```

#### Pause

Pause waits for Enter and discards any text on the line.
Pass an empty string for the standard prompt.

```go
if err := console.Pause(""); err != nil {
	return
}
// › Press Enter to continue:
```

[Back to API index](#api-index)

### Runtime API

#### CharacterMode

CharacterMode controls whether a Console uses Unicode presentation characters.

```go
output := console.New(console.Config{Characters: console.Unicode})
fmt.Println(output.SupportsUnicode())
// true
```

#### ASCIIMarks

ASCIIMarks returns symbols suitable for constrained terminals and plain logs.

```go
marks := console.ASCIIMarks()
fmt.Println(marks.Success, marks.Warn, marks.Error)
// + ! x
```

#### ColorMode

ColorMode controls how a Console decides whether to emit ANSI styling.

```go
output := console.New(console.Config{Color: console.ColorNever})
fmt.Println(output.SupportsColor())
// false
```

#### Config

Config configures a Console instance.

Every field is optional. Nil functions and writers use their operating-system
defaults, while nil boolean pointers select automatic behavior.

```go
configuration := console.Config{Width: 100}
commandConsole := console.New(configuration)
fmt.Println(commandConsole.Width())
// 100
```

#### Console

Console coordinates output policy, terminal capabilities, prompts, and transient displays.
A Console is safe for concurrent message writes and style updates. Construct it with New.

```go
var commandConsole *console.Console = console.New(console.Config{Width: 120})
fmt.Println(commandConsole.Width())
// 120
```

#### Default

Default returns the console currently used by package-level helpers.

```go
fmt.Println(console.Default() != nil)
// true
```

#### DefaultMarks

DefaultMarks returns the Unicode symbols used by a default console.

```go
marks := console.DefaultMarks()
fmt.Println(marks.Success, marks.Warn, marks.Error)
// ✔ ! ✖
```

#### Marks

Marks contains the symbols used for messages, lists, selections, and loaders.

```go
marks := console.Marks{Success: "OK"}
fmt.Println(marks.Success)
// OK
```

#### New

New creates an isolated console with optional runtime overrides.
New panics if Color or Characters has an unknown mode.

```go
var output bytes.Buffer
commandConsole := console.New(console.Config{
	Stdout:  &output,
	Color:   console.ColorNever,
	Characters: console.Unicode,
})
commandConsole.Success("ready")
fmt.Print(output.String())
// ✔ ready
```

#### SetDefault

SetDefault replaces the console used by package-level helpers.
It panics when console is nil because package helpers always require a usable runtime.

```go
previous := console.Default()
defer console.SetDefault(previous)

var output bytes.Buffer
console.SetDefault(console.New(console.Config{Stdout: &output}))
console.Println("ready")
fmt.Print(output.String())
// ready
```

#### SetOutputStyle

SetOutputStyle changes color and character modes on the default console.
It panics if either mode is unknown.

```go
var output bytes.Buffer
c := console.New(console.Config{
	Stdout:     &output,
	Color:      console.ColorNever,
	Characters: console.Unicode,
})
c.Success("Connected")
c.SetOutputStyle(console.ColorNever, console.ASCII)
c.Success("Saved")
fmt.Print(output.String())
// ✔ Connected
// + Saved
```

#### <a id="marks-withlabels"></a>Marks.WithLabels

WithLabels replaces message symbols with short text labels. It preserves the
caller's list markers, selection pointer and spinner frames. Console adds
one space after a mark, so the suffix provides a two-space column gap.

```go
marks := console.DefaultMarks().WithLabels()
out := console.New(console.Config{Marks: &marks, Color: console.ColorNever})
out.Success("Saved")
//   Done  Saved
```

[Back to API index](#api-index)

### Styling API

#### Badge

Badge formats a status label for use in messages, tables, or summaries.

```go
c := console.New(console.Config{Color: console.ColorNever})
fmt.Println(c.Badge("Running", console.ColorGreen))
// [Running]
```

#### ColorBlack

ColorBlack is a black ANSI foreground color.

```go
fmt.Printf("%q\n", console.ColorBlack)
// "\x1b[30m"
```

#### ColorBlue

ColorBlue is a blue ANSI foreground color.

```go
fmt.Printf("%q\n", console.ColorBlue)
// "\x1b[34m"
```

#### ColorBoldGreen

ColorBoldGreen is a bold green ANSI foreground color.

```go
fmt.Printf("%q\n", console.ColorBoldGreen)
// "\x1b[1;32m"
```

#### ColorBoldWhite

ColorBoldWhite is a bold white ANSI foreground color.

```go
fmt.Printf("%q\n", console.ColorBoldWhite)
// "\x1b[1;97m"
```

#### ColorCyan

ColorCyan is a cyan ANSI foreground color.

```go
fmt.Printf("%q\n", console.ColorCyan)
// "\x1b[36m"
```

#### ColorGray

ColorGray is a muted gray ANSI foreground color.

```go
fmt.Printf("%q\n", console.ColorGray)
// "\x1b[90m"
```

#### ColorGreen

ColorGreen is a green ANSI foreground color.

```go
fmt.Printf("%q\n", console.ColorGreen)
// "\x1b[32m"
```

#### ColorMagenta

ColorMagenta is a magenta ANSI foreground color.

```go
fmt.Printf("%q\n", console.ColorMagenta)
// "\x1b[35m"
```

#### ColorRed

ColorRed is a red ANSI foreground color.

```go
fmt.Printf("%q\n", console.ColorRed)
// "\x1b[31m"
```

#### ColorReset

ColorReset resets ANSI styling.

```go
fmt.Printf("%q\n", console.ColorReset)
// "\x1b[0m"
```

#### ColorWhite

ColorWhite is a white ANSI foreground color.

```go
fmt.Printf("%q\n", console.ColorWhite)
// "\x1b[37m"
```

#### ColorYellow

ColorYellow is a yellow ANSI foreground color.

```go
fmt.Printf("%q\n", console.ColorYellow)
// "\x1b[33m"
```

#### Colorize

Colorize applies an ANSI color using the default console's color policy.

```go
c := console.New(console.Config{Color: console.ColorAlways})
fmt.Printf("%q\n", c.Colorize(console.ColorCyan, "connected"))
// "\x1b[36mconnected\x1b[0m"
```

#### Style

Style applies ANSI styles using the default console's color policy.

```go
c := console.New(console.Config{Color: console.ColorAlways})
fmt.Printf("%q\n", c.Style("ready", console.StyleBold, console.ColorGreen))
// "\x1b[1m\x1b[32mready\x1b[0m"
```

#### StyleBold

StyleBold enables bold ANSI text.

```go
fmt.Printf("%q\n", console.StyleBold)
// "\x1b[1m"
```

#### StyleDim

StyleDim enables dim ANSI text.

```go
fmt.Printf("%q\n", console.StyleDim)
// "\x1b[2m"
```

#### StyleUnderline

StyleUnderline enables underlined ANSI text.

```go
fmt.Printf("%q\n", console.StyleUnderline)
// "\x1b[4m"
```

[Back to API index](#api-index)

### Tables API

#### NewTable

NewTable starts a table on the default console. Omit headers for a headerless table.
Row adds cells. Compact removes the frame. Widths sets column sizes in terminal cells.
RightAlign and CenterAlign take zero-based column numbers.
Call Print to write the table or Render to return it as a string.

```go
console.NewTable("Service", "Count").
	Row("API", "12").
	Compact().
	RightAlign(1).
	Print()
// Service  Count
// ───────  ─────
// API         12
```

#### RenderTable

RenderTable returns the table without a trailing newline.

```go
fmt.Println(console.RenderTable(
	[]string{"Name", "State"},
	[][]string{{"worker", "idle"}},
))
// ┌────────┬───────┐
// │ Name   │ State │
// ├────────┼───────┤
// │ worker │ idle  │
// └────────┴───────┘
```

#### Table

Table prints rows under column headings.

```go
console.Table(
	[]string{"Name", "State"},
	[][]string{{"api", "ready"}},
)
// ┌──────┬───────┐
// │ Name │ State │
// ├──────┼───────┤
// │ api  │ ready │
// └──────┴───────┘
```

#### TableCenterAlign

TableCenterAlign centers the headers and values in the selected zero-based columns.
Negative and out-of-range columns are ignored.

```go
fmt.Println(console.RenderTable(
	[]string{"Service", "State"},
	[][]string{{"api", "up"}},
	console.TableCenterAlign(1),
))
// ┌─────────┬───────┐
// │ Service │ State │
// ├─────────┼───────┤
// │ api     │  up   │
// └─────────┴───────┘
```

#### TableCompact

TableCompact removes the outer frame and separates columns with two spaces.
A compact table with headers retains one horizontal separator for readability.

```go
fmt.Println(console.RenderTable(
	[]string{"Name", "State"},
	[][]string{{"api", "ready"}},
	console.TableCompact(),
))
// Name  State
// ────  ─────
// api   ready
```

#### TableOption

TableOption configures one rendered table.

```go
options := []console.TableOption{console.TableCompact()}
fmt.Println(console.RenderTable(
	[]string{"Name", "State"},
	[][]string{{"api", "ready"}},
	options...,
))
// Name  State
// ────  ─────
// api   ready
```

#### TableRightAlign

TableRightAlign right-aligns the headers and values in the selected zero-based columns.
Negative and out-of-range columns are ignored.

```go
fmt.Println(console.RenderTable(
	[]string{"Item", "Count"},
	[][]string{{"api", "12"}},
	console.TableRightAlign(1),
))
// ┌──────┬───────┐
// │ Item │ Count │
// ├──────┼───────┤
// │ api  │    12 │
// └──────┴───────┘
```

#### TableWidths

TableWidths sets content widths by zero-based column position.
Values less than one leave that column automatic, and configured widths may
still shrink when the complete table would exceed the console width.

```go
fmt.Println(console.RenderTable(
	[]string{"Name", "State"},
	[][]string{{"api", "ready"}},
	console.TableWidths(6, 7),
))
// ┌────────┬─────────┐
// │ Name   │ State   │
// ├────────┼─────────┤
// │ api    │ ready   │
// └────────┴─────────┘
```

[Back to API index](#api-index)

### Terminal API

#### ErrTransientActive

ErrTransientActive is returned when another live loader or progress display owns the transient line.

```go
fmt.Println(console.ErrTransientActive)
// console: another transient display is already active
```

#### Height

Height returns the height of the default console in rows.

```go
c := console.New(console.Config{
	Stdout: &bytes.Buffer{},
	Getenv: func(key string) string {
		if key == "LINES" {
			return "40"
		}
		return ""
	},
})
fmt.Println(c.Height())
// 40
```

#### IsInteractive

IsInteractive reports whether the default console is interactive.

```go
c := console.New(console.Config{InteractiveEnabled: new(true)})

fmt.Println(c.IsInteractive())
// true
```

#### SupportsColor

SupportsColor reports whether the default console emits ANSI styling.

```go
c := console.New(console.Config{Color: console.ColorAlways})

fmt.Println(c.SupportsColor())
// true
```

#### SupportsUnicode

SupportsUnicode reports whether the default console uses Unicode presentation characters.

```go
c := console.New(console.Config{Characters: console.ASCII})

fmt.Println(c.SupportsUnicode())
// false
```

#### Width

Width returns the width of the default console.

```go
c := console.New(console.Config{Width: 100})

fmt.Println(c.Width())
// 100
```

[Back to API index](#api-index)

### Text API

#### ExpandTabs

ExpandTabs replaces tabs with spaces at eight-cell stops on each line.
ANSI escape sequences do not affect tab positions.

```go
fmt.Printf("%q\n", console.ExpandTabs("a\tb"))
// "a       b"
```

#### Indent

Indent prefixes every line in value with prefix.
Empty input remains empty.

```go
fmt.Println(console.Indent("one\ntwo", "> "))
// > one
// > two
```

#### PadCenter

PadCenter adds spaces around every line until it reaches width terminal cells.
Odd padding places the extra space on the right. Lines already at or beyond width are unchanged.
Tabs are expanded only on lines that need padding so their alignment remains stable.

```go
fmt.Printf("%q\n", console.PadCenter("go", 6))
// "  go  "
```

#### PadLeft

PadLeft prepends spaces until every line reaches width terminal cells.
Lines already at or beyond width are unchanged. Tabs are expanded only on lines that need padding
because leading spaces otherwise change their terminal tab stops.

```go
fmt.Printf("%q\n", console.PadLeft("go", 5))
// "   go"
```

#### PadRight

PadRight appends spaces until every line reaches width terminal cells.
Lines already at or beyond width are unchanged.

```go
fmt.Printf("%q\n", console.PadRight("go", 5))
// "go   "
```

#### StripANSI

StripANSI removes complete ANSI CSI, OSC, and ESC sequences from value.
Incomplete escape sequences are retained so malformed input is not silently discarded.

```go
fmt.Println(console.StripANSI(console.ColorRed + "failed" + console.ColorReset))
// failed
```

#### Truncate

Truncate shortens each line of value to width terminal cells and uses an ellipsis when content is removed.
Active SGR styles and OSC 8 hyperlinks are closed before the ellipsis.
Values less than one produce an empty string.

```go
fmt.Println(console.Truncate("deployment", 7))
// deploy…
```

#### TruncateMiddle

TruncateMiddle shortens each line of value to width terminal cells by replacing its center with an ellipsis.
Active SGR styles and OSC 8 hyperlinks are kept with the visible text on either side of the ellipsis.
Values less than one produce an empty string.

```go
fmt.Println(console.TruncateMiddle("abcdefghij", 7))
// abc…hij
```

#### VisibleWidth

VisibleWidth returns the largest terminal-cell width among value's lines.
ANSI escapes and combining characters occupy no cells, tabs advance to an eight-cell stop,
and common East Asian and emoji runes occupy two cells.

```go
fmt.Println(console.VisibleWidth("Go界"))
// 4
```

#### Wrap

Wrap inserts newlines so each resulting line fits within width terminal cells where possible.
Existing line breaks and ANSI styling are preserved; active SGR styles and OSC 8 hyperlinks are balanced
at each line boundary so they cannot bleed into surrounding layout. Long unbroken words wrap at cell boundaries.
Breakable whitespace at the beginning or end of a resulting line is removed.
Values less than one are returned unchanged.

```go
fmt.Println(console.Wrap("ship the release", 8))
// ship the
// release
```

[Back to API index](#api-index)

### Trees API

#### Node

Node creates a tree node and preserves the supplied child order.
Child returns an updated parent. Call Print to write the tree or Render to return it as a string.

```go
console.Node("project").
	Child("cmd", console.Node("deploy")).
	Child("README.md").
	Print()
// project
// ├── cmd
// │   └── deploy
// └── README.md
```

#### RenderTree

RenderTree returns the tree without a trailing newline.

```go
services := console.Node("services").Child("api").Child("worker")
fmt.Println(console.RenderTree(services))
// services
// ├── api
// └── worker
```

#### Tree

Tree prints a static tree.

```go
project := console.Node("project").
	Child("cmd", console.Node("deploy")).
	Child("README.md")
console.Tree(project)
// project
// ├── cmd
// │   └── deploy
// └── README.md
```

#### TreeNode

TreeNode contains one label and its ordered child nodes.

```go
tree := console.TreeNode{
	Label: "project",
	Children: []console.TreeNode{
		{Label: "cmd"},
		{Label: "README.md"},
	},
}
console.Tree(tree)
// project
// ├── cmd
// └── README.md
```

[Back to API index](#api-index)

<a id="executable-examples"></a>

## Recipes

Go example tests verify the output shown in each recipe.

### Semantic and multiline messages

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="./docs/assets/example-messages-dark.png">
  <img src="./docs/assets/example-messages-light.png" width="362" alt="Action, multiline success, warning and error messages.">
</picture>

```go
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
```

### Plain output and coordinated writers

<picture>
  <source media="(prefers-reduced-motion: reduce) and (prefers-color-scheme: dark)" srcset="./docs/assets/example-output-dark.png">
  <source media="(prefers-reduced-motion: reduce)" srcset="./docs/assets/example-output-light.png">
  <source media="(prefers-color-scheme: dark)" srcset="./docs/assets/example-output-dark.gif">
  <img src="./docs/assets/example-output-light.gif" width="343" alt="Streamed and diagnostic lines appear above the running file check.">
</picture>

```go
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
```

### Adaptive styles and marks

```go
c := console.Default()
fmt.Println(c.ActionMark(), c.SuccessMark(), c.ErrorMark())
// · ✔ ✖
fmt.Println(c.Style("release ready", console.StyleBold, console.ColorGreen))
// release ready
```

### Sections, rules, and summaries

```go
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
```

### Bulleted and numbered lists

```go
console.List("validate configuration", "connect to database")
// • validate configuration
// • connect to database
console.NumberedList("build", "test", "publish")
// 1. build
// 2. test
// 3. publish
```

### Trees

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="./docs/assets/example-trees-dark.png">
  <img src="./docs/assets/example-trees-light.png" width="238" alt="The project tree shows the deploy command under cmd.">
</picture>

```go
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
```

### Boxes

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="./docs/assets/example-boxes-dark.png">
  <img src="./docs/assets/example-boxes-light.png" width="401" alt="A status box reports that the API and worker are healthy.">
</picture>

```go
console.NewBox("The API and worker are healthy.").
	Title("Status").
	Width(38).
	Print()
// ┌─ Status ───────────────────────────┐
// │ The API and worker are healthy.    │
// └────────────────────────────────────┘
```

### Tables

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="./docs/assets/example-tables-dark.png">
  <img src="./docs/assets/example-tables-light.png" width="218" alt="A bordered table shows the API and worker in the ready state.">
</picture>

```go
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
```

### Compact, fixed, and aligned tables

```go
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
```

### ASCII borders and centered columns

```go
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
```

### Redirect-safe loader outcomes

<picture>
  <source media="(prefers-reduced-motion: reduce) and (prefers-color-scheme: dark)" srcset="./docs/assets/example-loader-dark.png">
  <source media="(prefers-reduced-motion: reduce)" srcset="./docs/assets/example-loader-light.png">
  <source media="(prefers-color-scheme: dark)" srcset="./docs/assets/example-loader-dark.gif">
  <img src="./docs/assets/example-loader-light.gif" width="353" alt="The download succeeds and the registry refuses the upload.">
</picture>

```go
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
```

### Determinate progress

<picture>
  <source media="(prefers-reduced-motion: reduce) and (prefers-color-scheme: dark)" srcset="./docs/assets/example-progress-dark.png">
  <source media="(prefers-reduced-motion: reduce)" srcset="./docs/assets/example-progress-light.png">
  <source media="(prefers-color-scheme: dark)" srcset="./docs/assets/example-progress-dark.gif">
  <img src="./docs/assets/example-progress-light.gif" width="497" alt="Packaging switches to uploading at 40 percent and finishes at 100 percent.">
</picture>

```go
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
```

### Questions, defaults, and confirmation

<picture>
  <source media="(prefers-reduced-motion: reduce) and (prefers-color-scheme: dark)" srcset="./docs/assets/example-prompts-dark.png">
  <source media="(prefers-reduced-motion: reduce)" srcset="./docs/assets/example-prompts-light.png">
  <source media="(prefers-color-scheme: dark)" srcset="./docs/assets/example-prompts-dark.gif">
  <img src="./docs/assets/example-prompts-light.gif" width="516" alt="The user confirms a storefront deployment to staging.">
</picture>

```go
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
```

### Choices and secret input

<picture>
  <source media="(prefers-reduced-motion: reduce) and (prefers-color-scheme: dark)" srcset="./docs/assets/example-selection-dark.png">
  <source media="(prefers-reduced-motion: reduce)" srcset="./docs/assets/example-selection-light.png">
  <source media="(prefers-color-scheme: dark)" srcset="./docs/assets/example-selection-dark.gif">
  <img src="./docs/assets/example-selection-light.gif" width="420" alt="The user chooses beta and enters a token without echo.">
</picture>

```go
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
```

### ANSI-aware text utilities

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="./docs/assets/example-text-dark.png">
  <img src="./docs/assets/example-text-light.png" width="238" alt="Unicode width, padding, middle truncation and wrapping results.">
</picture>

```go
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
```

### Recipe: a deployment lifecycle

<picture>
  <source media="(prefers-reduced-motion: reduce) and (prefers-color-scheme: dark)" srcset="./docs/assets/example-deployment-recipe-dark.png">
  <source media="(prefers-reduced-motion: reduce)" srcset="./docs/assets/example-deployment-recipe-light.png">
  <source media="(prefers-color-scheme: dark)" srcset="./docs/assets/example-deployment-recipe-dark.gif">
  <img src="./docs/assets/example-deployment-recipe-light.gif" width="497" alt="The deployment updates in place and ends with a table of ready services.">
</picture>

```go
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
```

### Recipe: an actionable validation report

```go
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
```

### Recipe: machine stdout and status stderr

```go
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
```

### Isolated console instances

```go
var output bytes.Buffer
commandConsole := console.New(console.Config{
	Stdout:     &output,
	Color:      console.ColorNever,
	Characters: console.ASCII,
})

commandConsole.Success("Isolated output")
fmt.Print(output.String())
// + Isolated output
```
<!-- api:embed:end -->

## Contributing

See the [contributor guide](docs/CONTRIBUTING.md) for tests, README generation, terminal recordings, and releases. [Report a bug or request a feature](https://github.com/goforj/console/issues).

## License

Released under the [MIT License](LICENSE).
