package console

import (
	"fmt"
	"strings"
)

// Badge returns a single-line status label. Color terminals use reverse video
// and plain output uses brackets, keeping both forms the same visible width.
func (c *Console) Badge(label, color string) string {
	label = strings.TrimSpace(StripANSI(singleLineLayoutText(label)))
	if label == "" {
		return ""
	}
	style := c.renderStyle(c.stdout)
	if !style.color {
		return "[" + label + "]"
	}
	// Nonbreaking padding survives the whitespace trimming in tables and boxes.
	padding := " "
	if style.unicode {
		padding = "\u00a0"
	}
	return color + "\x1b[7m" + padding + label + padding + ColorReset
}

// Badge formats a status label for use in messages, tables, or summaries.
//
// Example:
//
//	console.SetDefault(console.New(console.Config{Color: console.ColorNever}))
//	fmt.Println(console.Badge("Running", console.ColorGreen))
//	// [Running]
func Badge(label, color string) string { return Default().Badge(label, color) }

// DottedKeyValues prints a summary with right-aligned values and dot leaders.
func (c *Console) DottedKeyValues(entries ...KeyValue) {
	c.printLayout(c.RenderDottedKeyValues(entries...))
}

// RenderDottedKeyValues returns a summary without a trailing newline.
// Long entries wrap onto separate lines when the key and value cannot fit together.
func (c *Console) RenderDottedKeyValues(entries ...KeyValue) string {
	width, color := c.Width(), c.SupportsColor()
	lines := make([]string, 0, len(entries))
	for _, entry := range entries {
		key := singleLineLayoutText(entry.Key)
		value := ExpandTabs(sanitizeLayoutText(fmt.Sprint(entry.Value), true))
		if strings.Contains(value, "\n") || VisibleWidth(key)+VisibleWidth(value)+1 > width {
			lines = append(lines, Wrap(key+"\n"+value, width))
			continue
		}
		value = balanceANSILines([]string{value})[0]
		lines = append(lines, dottedLine(key, value, width, color))
	}
	return strings.Join(lines, "\n")
}

// dottedLine keeps labels and values readable when the gap is too small for a leader.
func dottedLine(key, value string, width int, color bool) string {
	gap := width - VisibleWidth(key) - VisibleWidth(value)
	if key == "" || value == "" {
		return key + value
	}
	if gap < 4 {
		return key + strings.Repeat(" ", gap) + value
	}
	dots := strings.Repeat(".", gap-2)
	if color {
		dots = ColorGray + dots + ColorReset
	}
	return key + " " + dots + " " + value
}

// DottedKeyValues prints a summary with dot leaders on the default console.
//
// Example:
//
//	console.SetDefault(console.New(console.Config{Width: 20}))
//	console.DottedKeyValues(console.KV("Region", "west"), console.KV("Workers", 4))
//	// Region ........ west
//	// Workers .......... 4
func DottedKeyValues(entries ...KeyValue) { Default().DottedKeyValues(entries...) }

// RenderDottedKeyValues returns a summary with dot leaders and no trailing newline.
//
// Example:
//
//	console.SetDefault(console.New(console.Config{Width: 20}))
//	fmt.Println(console.RenderDottedKeyValues(console.KV("Region", "west")))
//	// Region ........ west
func RenderDottedKeyValues(entries ...KeyValue) string {
	return Default().RenderDottedKeyValues(entries...)
}
