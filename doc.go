// Package console provides lightweight building blocks for polished command-line output.
//
// It includes semantic messages, ANSI-aware text utilities, composable layouts,
// tables, boxes, trees, prompts, loaders, and progress without imposing a
// full-screen event loop.
//
// Use [Default] for a series of messages or [New] for isolated streams.
// Start a layout with [NewBox], [NewTable], [Summary] or [Node]. Finish with
// Print to write it or Render to return a string without a trailing newline.
// Box, table and summary builders keep their console and mutate in place.
// Build them in one goroutine. [TreeNode.Child] returns a new value.
//
//go:generate go -C docs run ./readme
package console
