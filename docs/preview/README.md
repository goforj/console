# Record terminal previews

## Install the recorder

On macOS or Linux, install Node.js 22 or later, Google Chrome and FFmpeg. Linux also needs Python 3, Make and a C++ compiler for `node-pty`.

Download the `forj-record` artifact from the [recorder workflow](https://github.com/goforj/console/actions/workflows/recorder.yml) on `main`. Extract the ZIP and run these commands in the directory that contains the package.

```sh
npm install -g ./goforj-terminal-recorder-0.1.0.tgz
forj-record --help
```

The installed command runs from any directory. To record without installing it globally, use `npm install --prefix ./tools ./goforj-terminal-recorder-0.1.0.tgz` and run `./tools/node_modules/.bin/forj-record`.

## Record a command

Choose a looping GIF or a PNG of the final screen with the file extension. Try the first command in any Go project. The other two commands use the examples in the Console repository.

```sh
forj-record version.png -- go version
forj-record --cols 56 release.gif -- go -C examples run ./release
forj-record --cols 48 --theme light status.png -- go -C examples run ./status
```

Open `release.gif` to see the spinner, build steps and upload progress. The recorder keeps the tallest frame visible and holds the final result for two seconds. Use `--speed 0.5` to slow playback or `--speed 2` to double it.

Choose a command that finishes within 30 seconds without input. It runs with your environment in a 24-row terminal. The image includes the command, arguments and terminal output. Use sample data and check the recording for secrets before you share it.

## Compare two checkouts

Run the same command in two directories to get a single GIF with labeled panels. For example, from the Console repository root, compare the layout example in a sibling checkout named `console-main` with your working tree.

```sh
forj-record --before ../console-main --after . --cols 52 layout.gif -- go -C examples run ./layout
```

The recorder runs the command once in each directory, starting with `--before`. Both panels replay from the same starting time. To compare local binaries, use a relative path such as `./bin/forj` in both checkouts. A command on your `PATH` can select the same installed binary twice. For commands that change data, configure a separate disposable database in each directory.

## Build from source

Run these commands at the Console repository root to test and package the recorder. The archive contains the CLI and renderer. npm installs their dependencies when you install the archive.

```sh
npm --prefix docs/preview ci
npm --prefix docs/preview test
npm pack ./docs/preview
```

## Refresh the Console gallery

```sh
npm --prefix docs/preview run capture
```

The recorder builds the local examples, runs each in a pseudo-terminal and replays the output in xterm.js in headless Chrome. Each pair of themes uses the same terminal events. The release example simulates work, so timings vary between recordings.

Check the files in [docs/assets](../assets) before committing them. The status image shows the full table. The layout crop ends after the last dot leader. The release GIF should show both build steps at once, then one remaining step, packaging and the upload bar. Its PNG shows the completed release for readers who prefer reduced motion.

If you change a sample's dimensions, adjust the column and row counts in [capture.mjs](capture.mjs). The recorder saves images at twice their display resolution. Use the width it prints for the README image.

To refresh individual previews, pass their names after `--`. For example, `npm --prefix docs/preview run capture -- prompts services` records the two interactive examples. The recorder types the sample answers into the pseudo-terminal. For `resize`, it changes the width from 44 columns to 31, then 16 and back. Check that the percentage stays visible at the narrowest width. For `logs`, check that service messages appear above the spinner.

## Inline examples

After editing GoDoc or an executable example, regenerate the README before recording. The recorder compiles the Go block directly below each preview, adds short pauses to make instant operations visible and supplies sample answers in a pseudo-terminal. Secret prompts receive a fixed dummy value. Capture fails if that value appears in the output.

```sh
go -C docs run ./readme
npm --prefix docs/preview run capture -- inline
go -C docs test ./readme
```

To update one example, replace `inline` with its asset name, such as `api-steploader`. The API and recipe previews are listed in [docs/readme/previews.go](../readme/previews.go). The loader guide defines its previews directly in the README. The recorder supplies local callbacks for the configuration check and file upload. The row counts and simulated inputs live in `docs/preview/inline.mjs`.
