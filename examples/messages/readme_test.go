package main

import (
	"os"
	"strings"
	"testing"
)

// TestReadmeQuickStart keeps the displayed program tied to the runnable source.
func TestReadmeQuickStart(t *testing.T) {
	readme, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Fatal(err)
	}
	_, section, ok := strings.Cut(string(readme), "## Quick start\n")
	_, snippet, opened := strings.Cut(section, "```go\n")
	snippet, _, closed := strings.Cut(snippet, "\n```")
	if !ok || !opened || !closed {
		t.Fatal("missing README program")
	}

	program, err := os.ReadFile("main.go")
	if err != nil {
		t.Fatal(err)
	}
	_, body, found := strings.Cut(string(program), "package main\n")
	if !found || strings.TrimSpace(snippet) != strings.TrimSpace("package main\n"+body) {
		t.Fatal("README program differs from the runnable example")
	}
}
