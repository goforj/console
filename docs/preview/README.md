# Record terminal previews

Run these commands from the repository root on macOS or Linux. Install Go, Node.js 22, Chrome and FFmpeg first. The capture tools live in this private npm package. The library and its Go examples do not depend on them.

```sh
npm --prefix docs/preview ci
npm --prefix docs/preview run capture
```

The recorder builds the local examples, runs each in a pseudo-terminal and replays the output in xterm.js in headless Chrome. Each pair of themes uses the same terminal events. The release example simulates work, so timings vary between recordings.

Check the files in [docs/assets](../assets) before committing them. The status image shows the full table. The layout crop ends after the last dot leader. The release GIF should show both build steps at once, then one remaining step, packaging and the upload bar. Its PNG shows the completed release for readers who prefer reduced motion.

If you change a sample's dimensions, adjust the column and row counts in [capture.mjs](capture.mjs). The recorder saves images at twice their display resolution. Use the width it prints for the README image.
