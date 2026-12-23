package console

import (
	"slices"
	"strings"
)

// TreeNode contains one label and its ordered child nodes.
//
// Example: construct a project hierarchy
//
//	tree := console.TreeNode{
//		Label: "project",
//		Children: []console.TreeNode{
//			{Label: "cmd"},
//			{Label: "README.md"},
//		},
//	}
//	console.Tree(tree)
//	// project
//	// ├── cmd
//	// └── README.md
type TreeNode struct {
	// Label is displayed on the node's first physical line.
	Label string
	// Children are displayed in their supplied order beneath the node.
	Children []TreeNode
}

// Node creates a tree node and preserves the supplied child order.
// Child returns an updated parent. Call Print to write the tree or Render to return it as a string.
//
// Example: build a project tree
//
//	console.Node("project").
//		Child("cmd", console.Node("deploy")).
//		Child("README.md").
//		Print()
//	// project
//	// ├── cmd
//	// │   └── deploy
//	// └── README.md
func Node(label string, children ...TreeNode) TreeNode {
	return TreeNode{Label: label, Children: append([]TreeNode(nil), children...)}
}

// Child returns a new parent with one more child, leaving sibling branches independent.
// For many children, pass the entire slice to Node in one call.
func (n TreeNode) Child(label string, children ...TreeNode) TreeNode {
	n.Children = append(slices.Clip(n.Children), Node(label, children...))
	return n
}

// Render returns this tree using the default console's style without a trailing newline.
func (n TreeNode) Render() string { return RenderTree(n) }

// Print writes this tree to the default console. Use c.Tree(n) for a specific console.
func (n TreeNode) Print() { Tree(n) }

// Tree prints a static tree followed by a newline.
// Empty trees produce no output.
func (c *Console) Tree(nodes ...TreeNode) {
	c.printLayout(c.RenderTree(nodes...))
}

// RenderTree returns a static tree without a trailing newline.
// Root labels remain unprefixed, while descendants use connectors selected by the console's Unicode policy.
func (c *Console) RenderTree(nodes ...TreeNode) string {
	if len(nodes) == 0 {
		return ""
	}

	style := c.renderStyle(c.stdout)
	characters := style.treeCharacters()
	width := c.Width()
	lines := make([]string, 0, len(nodes))
	for _, node := range nodes {
		style.renderTreeNode(node, "", true, true, characters, width, &lines)
	}
	return strings.Join(lines, "\n")
}

// Tree prints a static tree.
//
// Example: print a project tree
//
//	project := console.Node("project").
//		Child("cmd", console.Node("deploy")).
//		Child("README.md")
//	console.Tree(project)
//	// project
//	// ├── cmd
//	// │   └── deploy
//	// └── README.md
func Tree(nodes ...TreeNode) { Default().Tree(nodes...) }

// RenderTree returns the tree without a trailing newline.
//
// Example: compose a service tree
//
//	services := console.Node("services").Child("api").Child("worker")
//	fmt.Println(console.RenderTree(services))
//	// services
//	// ├── api
//	// └── worker
func RenderTree(nodes ...TreeNode) string { return Default().RenderTree(nodes...) }

// treeCharacters contains the equal-width connector units used to preserve hanging indentation.
type treeCharacters struct {
	branch   string
	last     string
	vertical string
	indent   string
}

// treeCharacters returns the connector vocabulary selected by the console's Unicode policy.
func (s *outputStyle) treeCharacters() treeCharacters {
	if !s.unicode {
		return treeCharacters{
			branch:   "|-- ",
			last:     "`-- ",
			vertical: "|   ",
			indent:   "    ",
		}
	}
	return treeCharacters{
		branch:   "├── ",
		last:     "└── ",
		vertical: "│   ",
		indent:   "    ",
	}
}

// renderTreeNode appends one node and its descendants while carrying visible ancestry connectors forward.
func (r outputRender) renderTreeNode(
	node TreeNode,
	ancestry string,
	root bool,
	last bool,
	characters treeCharacters,
	width int,
	lines *[]string,
) {
	firstPrefix := ""
	continuationPrefix := ""
	childAncestry := ancestry
	if !root {
		branch := characters.branch
		continuation := characters.vertical
		if last {
			branch = characters.last
			continuation = characters.indent
		}
		firstPrefix = ancestry + branch
		continuationPrefix = ancestry + continuation
		childAncestry = continuationPrefix
	}

	*lines = append(*lines, r.renderTreeLabel(node.Label, firstPrefix, continuationPrefix, width)...)
	for index, child := range node.Children {
		r.renderTreeNode(child, childAncestry, false, index == len(node.Children)-1, characters, width, lines)
	}
}

// renderTreeLabel sanitizes and wraps one label without allowing it to disturb connector geometry.
func (r outputRender) renderTreeLabel(label, firstPrefix, continuationPrefix string, width int) []string {
	label = singleLineLayoutText(label)
	contentWidth := max(width-VisibleWidth(firstPrefix), 1)
	wrapped := strings.Split(Wrap(label, contentWidth), "\n")
	lines := make([]string, 0, len(wrapped))
	for index, line := range wrapped {
		prefix := continuationPrefix
		if index == 0 {
			prefix = firstPrefix
		}
		lines = append(lines, r.styleTreePrefix(prefix)+r.truncate(line, contentWidth))
	}
	return lines
}

// styleTreePrefix keeps labels in the caller's style while muting visible connector prefixes.
func (r outputRender) styleTreePrefix(prefix string) string {
	if strings.TrimSpace(prefix) == "" {
		return prefix
	}
	return r.colorize(ColorGray, prefix)
}
