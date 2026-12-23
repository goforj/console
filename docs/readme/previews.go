package main

import (
	"fmt"
	"strings"
)

// preview describes the terminal capture shown above a single runnable snippet.
type preview struct {
	width    int
	animated bool
	alt      string
}

// inlinePreviews keeps the preview with its example even when sections move.
var inlinePreviews = map[string]preview{
	"api-newloader":             {382, true, "A spinner runs while modules download, then a checkmark confirms they are ready."},
	"api-newsteploader":         {497, true, "Assets and Binary start together. Assets finish first and the binary keeps building."},
	"api-newprogress":           {478, true, "The deployment advances from zero to one to two services, then reports success."},
	"api-loader":                {324, true, "A build spinner turns into an application ready checkmark."},
	"api-steploader":            {458, true, "Compile and Test finish in order on one line."},
	"api-task":                  {458, true, "A configuration check finishes with its elapsed time."},
	"api-progress":              {478, true, "The deployment bar fills as two services finish."},
	"api-each":                  {497, true, "The file check advances one item at a time and prints the checked files."},
	"api-askrequired":           {343, true, "A blank project name triggers a retry. The user enters storefront."},
	"api-choosemany":            {554, true, "Selecting 3, 1, 3 returns Scheduler and API in that order."},
	"api-asksecret":             {286, true, "The token stays hidden and a checkmark confirms receipt."},
	"example-output":            {343, true, "Streamed and diagnostic lines appear above the running file check."},
	"example-loader":            {353, true, "The download succeeds and the registry refuses the upload."},
	"example-progress":          {497, true, "Packaging switches to uploading at 40 percent and finishes at 100 percent."},
	"example-prompts":           {516, true, "The user confirms a storefront deployment to staging."},
	"example-selection":         {420, true, "The user chooses beta and enters a token without echo."},
	"example-deployment-recipe": {497, true, "The deployment updates in place and ends with a table of ready services."},
	"example-messages":          {362, false, "Action, multiline success, warning and error messages."},
	"example-trees":             {238, false, "The project tree shows the deploy command under cmd."},
	"example-boxes":             {401, false, "A status box reports that the API and worker are healthy."},
	"example-tables":            {218, false, "A bordered table shows the API and worker in the ready state."},
	"example-text":              {238, false, "Unicode width, padding, middle truncation and wrapping results."},
}

// writePreview uses the completed frame when the reader requests reduced motion.
func writePreview(out *strings.Builder, name string) {
	p, ok := inlinePreviews[name]
	if !ok {
		return
	}
	path := "./docs/assets/" + name
	out.WriteString("<picture>\n")
	ext := "png"
	if p.animated {
		ext = "gif"
		fmt.Fprintf(out, "  <source media=\"(prefers-reduced-motion: reduce) and (prefers-color-scheme: dark)\" srcset=\"%s-dark.png\">\n", path)
		fmt.Fprintf(out, "  <source media=\"(prefers-reduced-motion: reduce)\" srcset=\"%s-light.png\">\n", path)
	}
	fmt.Fprintf(out, "  <source media=\"(prefers-color-scheme: dark)\" srcset=\"%s-dark.%s\">\n", path, ext)
	fmt.Fprintf(out, "  <img src=\"%s-light.%s\" width=\"%d\" alt=\"%s\">\n</picture>\n\n", path, ext, p.width, p.alt)
}
