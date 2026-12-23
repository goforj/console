package console

import "slices"

// SummaryBuilder collects ordered rows for one console. Row and Dotted modify the same builder.
type SummaryBuilder struct {
	c      *Console
	rows   []KeyValue
	dotted bool
}

// Summary starts an ordered summary on the default console.
// Row adds a label and value. Dotted fills the space between them with dots.
// Call Print to write the summary or Render to return it as a string.
//
// Example: print a deployment summary
//
//	console.Summary().
//		Row("Region", "west").
//		Row("Workers", 12).
//		Print()
//	// Region   west
//	// Workers  12
func Summary() *SummaryBuilder { return Default().Summary() }

// Summary uses this console's width, style and output stream.
func (c *Console) Summary() *SummaryBuilder { return &SummaryBuilder{c: c} }

// Row appends a label and value in display order.
func (s *SummaryBuilder) Row(label string, value any) *SummaryBuilder {
	s.rows = append(s.rows, KV(label, value))
	return s
}

// Dotted aligns values at the right edge and fills the gap with dots.
func (s *SummaryBuilder) Dotted() *SummaryBuilder {
	s.dotted = true
	return s
}

// Render returns the summary without a trailing newline.
func (s *SummaryBuilder) Render() string {
	if s.dotted {
		return s.c.RenderDottedKeyValues(s.rows...)
	}
	return s.c.RenderKeyValues(s.rows...)
}

// Print writes the summary as one coordinated update.
func (s *SummaryBuilder) Print() { s.c.printLayout(s.Render()) }

// BoxBuilder configures a single box for a console.
type BoxBuilder struct {
	c       *Console
	content string
	options []BoxOption
}

// NewBox starts a box on the default console.
// Title and Color style the border. Width includes the border and horizontal Padding.
// Call Print to write the box or Render to return it as a string.
//
// Example: frame a service status
//
//	console.NewBox("Ready").
//		Title("API").
//		Width(12).
//		Print()
//	// ┌─ API ────┐
//	// │ Ready    │
//	// └──────────┘
func NewBox(content string) *BoxBuilder { return Default().NewBox(content) }

// NewBox uses this console's width, style and output stream.
func (c *Console) NewBox(content string) *BoxBuilder {
	return &BoxBuilder{c: c, content: content}
}

// Title places a label in the top border.
func (b *BoxBuilder) Title(title string) *BoxBuilder {
	b.options = append(b.options, BoxTitle(title))
	return b
}

// Width requests a total width in terminal cells, including the border.
func (b *BoxBuilder) Width(width int) *BoxBuilder {
	b.options = append(b.options, BoxWidth(width))
	return b
}

// Padding sets the horizontal space between content and border.
func (b *BoxBuilder) Padding(cells int) *BoxBuilder {
	b.options = append(b.options, BoxPadding(cells))
	return b
}

// Color styles the border when the console supports color.
func (b *BoxBuilder) Color(color string) *BoxBuilder {
	b.options = append(b.options, BoxColor(color))
	return b
}

// Render returns the box without a trailing newline.
func (b *BoxBuilder) Render() string { return b.c.RenderBox(b.content, b.options...) }

// Print writes the box as one coordinated update.
func (b *BoxBuilder) Print() { b.c.printLayout(b.Render()) }

// TableBuilder collects rows and column settings for a single console.
type TableBuilder struct {
	c       *Console
	headers []string
	rows    [][]string
	options []TableOption
}

// NewTable starts a table on the default console. Omit headers for a headerless table.
// Row adds cells. Compact removes the frame. Widths sets column sizes in terminal cells.
// RightAlign and CenterAlign take zero-based column numbers.
// Call Print to write the table or Render to return it as a string.
//
// Example: align a count in a compact table
//
//	console.NewTable("Service", "Count").
//		Row("API", "12").
//		Compact().
//		RightAlign(1).
//		Print()
//	// Service  Count
//	// ───────  ─────
//	// API         12
func NewTable(headers ...string) *TableBuilder { return Default().NewTable(headers...) }

// NewTable copies the headers and uses this console's width, style and output stream.
func (c *Console) NewTable(headers ...string) *TableBuilder {
	return &TableBuilder{c: c, headers: slices.Clone(headers)}
}

// Row copies the cells so callers can reuse their input slice.
func (t *TableBuilder) Row(cells ...string) *TableBuilder {
	t.rows = append(t.rows, slices.Clone(cells))
	return t
}

// Compact removes the outer frame and keeps the header separator.
func (t *TableBuilder) Compact() *TableBuilder {
	t.options = append(t.options, TableCompact())
	return t
}

// Widths sets content widths in cells. Use zero for automatic sizing.
func (t *TableBuilder) Widths(widths ...int) *TableBuilder {
	t.options = append(t.options, TableWidths(widths...))
	return t
}

// RightAlign aligns the selected zero-based columns to the right.
func (t *TableBuilder) RightAlign(columns ...int) *TableBuilder {
	t.options = append(t.options, TableRightAlign(columns...))
	return t
}

// CenterAlign centers the selected zero-based columns.
func (t *TableBuilder) CenterAlign(columns ...int) *TableBuilder {
	t.options = append(t.options, TableCenterAlign(columns...))
	return t
}

// Render returns the table without a trailing newline.
func (t *TableBuilder) Render() string { return t.c.RenderTable(t.headers, t.rows, t.options...) }

// Print writes the table as one coordinated update.
func (t *TableBuilder) Print() { t.c.printLayout(t.Render()) }
