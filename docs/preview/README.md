# Record terminal previews

Run these commands from the repository root on macOS or Linux. Install Go, Node.js 22, Chrome and FFmpeg first. The capture tools live in this private npm package. The library and its Go examples do not depend on them.

```sh
npm --prefix docs/preview ci
```

## Record a command

Save the path to the recorder from the Console repository root. You can then run it from any checkout. The file extension selects a looping GIF or a PNG of the final screen.

```sh
record="$PWD/docs/preview/record.mjs"
"$record" --cols 56 release.gif -- go -C examples run ./release
"$record" --cols 48 --theme light status.png -- go -C examples run ./status
```

Open `release.gif` to see the spinner, build steps and upload progress. The recorder keeps the tallest frame visible and holds the final result for two seconds. Use `--speed 0.5` to slow playback or `--speed 2` to double it.

Choose a command that finishes within 30 seconds without input. It runs with your environment in a 24-row terminal. The image includes the command, arguments and terminal output. Use sample data and check the recording for secrets before you share it.

## Compare two checkouts

Run the same command in two directories to get a single GIF with labeled panels. For example, from the Console repository root, compare the layout example in a sibling checkout named `console-main` with your working tree.

```sh
"$record" --before ../console-main --after . --cols 52 layout.gif -- go -C examples run ./layout
```

The recorder runs the command once in each directory, starting with `--before`. Both panels replay from the same starting time. To compare local binaries, use a relative path such as `./bin/forj` in both checkouts. A command on your `PATH` can select the same installed binary twice. For commands that change data, configure a separate disposable database in each directory.

Run `"$record" --help` for available options. Run `npm --prefix docs/preview test` to check the recorder.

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
