package console

import (
	"bytes"
	"testing"
)

// TestBuilderOutput checks the examples and the distinction between rendering and writing.
func TestBuilderOutput(t *testing.T) {
	previous := Default()
	t.Cleanup(func() { SetDefault(previous) })
	var out bytes.Buffer
	SetDefault(New(Config{Stdout: &out, Characters: Unicode, Color: ColorNever, Width: 48}))

	for _, test := range []struct {
		name   string
		layout interface {
			Render() string
			Print()
		}
		want string
	}{
		{"box", NewBox("Ready").Title("API").Width(12), "┌─ API ────┐\n│ Ready    │\n└──────────┘"},
		{"summary", Summary().Row("Region", "west").Row("Workers", 12), "Region   west\nWorkers  12"},
		{"dotted", Summary().Row("Workers", 12).Dotted(), "Workers ..................................... 12"},
		{"table", NewTable("Service", "Count").Row("API", "12").Compact().RightAlign(1),
			"Service  Count\n───────  ─────\nAPI         12"},
		{"tree", Node("project").Child("cmd", Node("deploy")).Child("README.md"),
			"project\n├── cmd\n│   └── deploy\n└── README.md"},
		{"empty summary", Summary(), ""},
		{"empty table", NewTable(), ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			out.Reset()
			if got := test.layout.Render(); got != test.want || out.Len() != 0 {
				t.Fatalf("Render() = %q, stdout = %q, want %q and empty stdout", got, out.String(), test.want)
			}
			test.layout.Print()
			want := test.want
			if want != "" {
				want += "\n"
			}
			if out.String() != want {
				t.Fatalf("Print() wrote %q, want %q", out.String(), want)
			}
		})
	}
}

// TestBuilderConsole keeps existing width, color and alignment policies on the selected console.
func TestBuilderConsole(t *testing.T) {
	t.Parallel()
	var out bytes.Buffer
	c := New(Config{Stdout: &out, Characters: ASCII, Color: ColorAlways, Width: 24})
	box := c.NewBox("世界").Padding(2).Title("Title").Color(ColorRed).Width(15)
	box.Print()
	want := c.RenderBox("世界", BoxPadding(2), BoxTitle("Title"), BoxColor(ColorRed), BoxWidth(15))
	if out.String() != want+"\n" {
		t.Fatalf("box = %q, want %q", out.String(), want)
	}
	out.Reset()
	headers := []string{"Service", "Count"}
	row := []string{"API", "2"}
	widths := []int{8, 6}
	table := c.NewTable(headers...).Row(row...).Widths(widths...).CenterAlign(0).RightAlign(1)
	headers[0], row[0], widths[0] = "changed", "changed", 1
	table.Row("Worker", "12").Print()
	want = c.RenderTable([]string{"Service", "Count"}, [][]string{{"API", "2"}, {"Worker", "12"}},
		TableWidths(8, 6), TableCenterAlign(0), TableRightAlign(1))
	if out.String() != want+"\n" {
		t.Fatalf("table = %q, want %q", out.String(), want)
	}
	out.Reset()
	summary := c.Summary().Dotted().Row("Jobs", 3)
	summary.Print()
	if want := c.RenderDottedKeyValues(KV("Jobs", 3)); out.String() != want+"\n" {
		t.Fatalf("summary = %q, want %q", out.String(), want)
	}
}

// TestChildBranches guards against append reusing spare capacity shared by sibling trees.
func TestChildBranches(t *testing.T) {
	t.Parallel()
	root := TreeNode{Label: "root", Children: make([]TreeNode, 0, 2)}
	children := []TreeNode{Node("main.go")}
	left := root.Child("app", children...)
	right := root.Child("docs")
	children[0] = Node("changed")
	c := New(Config{Characters: ASCII, Color: ColorNever, Width: 40})
	if got := c.RenderTree(root, left, right); got != "root\nroot\n`-- app\n    `-- main.go\nroot\n`-- docs" {
		t.Fatalf("branches changed each other:\n%s", got)
	}
}
