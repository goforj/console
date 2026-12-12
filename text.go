package console

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/rivo/uniseg"
)

const tabWidth = 8

// StripANSI removes complete ANSI CSI, OSC, and ESC sequences from value.
// Incomplete escape sequences are retained so malformed input is not silently discarded.
//
// Example: remove terminal styling
//
//	fmt.Println(console.StripANSI(console.ColorRed + "failed" + console.ColorReset))
//	// failed
func StripANSI(value string) string {
	var output strings.Builder
	for index := 0; index < len(value); {
		if end, ok := ansiSequenceEnd(value, index); ok {
			index = end
			continue
		}
		_, size := utf8.DecodeRuneInString(value[index:])
		output.WriteString(value[index : index+size])
		index += size
	}
	return output.String()
}

// StripANSI removes complete ANSI sequences from value through a Console instance.
// Its behavior matches the package-level StripANSI helper.
func (c *Console) StripANSI(value string) string {
	return StripANSI(value)
}

// VisibleWidth returns the largest terminal-cell width among value's lines.
// ANSI escapes and combining characters occupy no cells, tabs advance to an eight-cell stop,
// and common East Asian and emoji runes occupy two cells.
//
// Example: measure terminal cells
//
//	fmt.Println(console.VisibleWidth("Go界"))
//	// 4
func VisibleWidth(value string) int {
	// Printable ASCII needs no grapheme mapping, even when styled.
	width := 0
	for index := 0; index < len(value); {
		if value[index] >= ' ' && value[index] <= '~' {
			width++
			index++
			continue
		}
		if end, ok := ansiSequenceEnd(value, index); ok {
			index = end
			continue
		}
		return tokenizedWidth(value)
	}
	return width
}

// tokenizedWidth measures the full input because a later rune can change an earlier cluster's width.
func tokenizedWidth(value string) int {
	maximum := 0
	current := 0
	for _, token := range displayTokens(value) {
		if token.newline {
			maximum = max(maximum, current)
			current = 0
			continue
		}
		current += tokenWidthAt(token, current)
	}
	return max(maximum, current)
}

// VisibleWidth returns value's terminal-cell width through a Console instance.
// Its behavior matches the package-level VisibleWidth helper.
func (c *Console) VisibleWidth(value string) int {
	return VisibleWidth(value)
}

// Truncate shortens each line of value to width terminal cells and uses an ellipsis when content is removed.
// Active SGR styles and OSC 8 hyperlinks are closed before the ellipsis.
// Values less than one produce an empty string.
//
// Example: shorten text
//
//	fmt.Println(console.Truncate("deployment", 7))
//	// deploy…
func Truncate(value string, width int) string {
	return truncateWithTail(value, width, "…")
}

// Truncate shortens value through a Console instance using the public Unicode ellipsis contract.
// Its behavior matches the package-level Truncate helper regardless of the console's layout policy.
func (c *Console) Truncate(value string, width int) string {
	return Truncate(value, width)
}

// TruncateMiddle shortens each line of value to width terminal cells by replacing its center with an ellipsis.
// Active SGR styles and OSC 8 hyperlinks are kept with the visible text on either side of the ellipsis.
// Values less than one produce an empty string.
//
// Example: preserve both ends
//
//	fmt.Println(console.TruncateMiddle("abcdefghij", 7))
//	// abc…hij
func TruncateMiddle(value string, width int) string {
	if width < 1 {
		return ""
	}
	lines := truncationLines(value, width)
	for index, line := range lines {
		lines[index] = truncateMiddleLine(line, width)
	}
	return strings.Join(lines, "\n")
}

// TruncateMiddle shortens value through a Console instance using the public Unicode ellipsis contract.
// Its behavior matches the package-level TruncateMiddle helper regardless of the console's layout policy.
func (c *Console) TruncateMiddle(value string, width int) string {
	return TruncateMiddle(value, width)
}

// truncationLines balances styles before clipping can discard a reset intended for an earlier line.
func truncationLines(value string, width int) []string {
	lines := strings.Split(strings.ReplaceAll(value, "\r\n", "\n"), "\n")
	if len(lines) > 1 && strings.Contains(value, "\x1b") {
		for _, line := range lines {
			if VisibleWidth(line) > width {
				return balanceANSILines(lines)
			}
		}
	}
	return lines
}

// truncateWithTail shortens each line with a caller-selected one-cell truncation marker.
func truncateWithTail(value string, width int, tail string) string {
	if width < 1 {
		return ""
	}
	lines := truncationLines(value, width)
	for index, line := range lines {
		lines[index] = truncateLine(line, width, tail)
	}
	return strings.Join(lines, "\n")
}

// truncate selects the presentation marker that matches the console's Unicode policy.
func (s *outputStyle) truncate(value string, width int) string {
	if s.unicode {
		return Truncate(value, width)
	}
	return truncateWithTail(value, width, ".")
}

// Wrap inserts newlines so each resulting line fits within width terminal cells where possible.
// Existing line breaks and ANSI styling are preserved; active SGR styles and OSC 8 hyperlinks are balanced
// at each line boundary so they cannot bleed into surrounding layout. Long unbroken words wrap at cell boundaries.
// Breakable whitespace at the beginning or end of a resulting line is removed.
// Values less than one are returned unchanged.
//
// Example: wrap text to a terminal width
//
//	fmt.Println(console.Wrap("ship the release", 8))
//	// ship the
//	// release
func Wrap(value string, width int) string {
	if width < 1 || value == "" {
		return value
	}
	lines := wrapLines(strings.ReplaceAll(value, "\r\n", "\n"), width)
	return strings.Join(balanceANSILines(lines), "\n")
}

// Wrap inserts terminal-cell-aware line breaks through a Console instance.
// Its behavior matches the package-level Wrap helper.
func (c *Console) Wrap(value string, width int) string {
	return Wrap(value, width)
}

// PadRight appends spaces until every line reaches width terminal cells.
// Lines already at or beyond width are unchanged.
//
// Example: right-pad text
//
//	fmt.Printf("%q\n", console.PadRight("go", 5))
//	// "go   "
func PadRight(value string, width int) string {
	lines := strings.Split(strings.ReplaceAll(value, "\r\n", "\n"), "\n")
	for index, line := range lines {
		padding := width - VisibleWidth(line)
		if padding > 0 {
			lines[index] = line + strings.Repeat(" ", padding)
		}
	}
	return strings.Join(lines, "\n")
}

// PadRight pads value to a terminal-cell width through a Console instance.
// Its behavior matches the package-level PadRight helper.
func (c *Console) PadRight(value string, width int) string {
	return PadRight(value, width)
}

// PadLeft prepends spaces until every line reaches width terminal cells.
// Lines already at or beyond width are unchanged. Tabs are expanded only on lines that need padding
// because leading spaces otherwise change their terminal tab stops.
//
// Example: left-pad text
//
//	fmt.Printf("%q\n", console.PadLeft("go", 5))
//	// "   go"
func PadLeft(value string, width int) string {
	lines := strings.Split(strings.ReplaceAll(value, "\r\n", "\n"), "\n")
	for index, line := range lines {
		if VisibleWidth(line) >= width {
			continue
		}
		line = ExpandTabs(line)
		lines[index] = strings.Repeat(" ", width-VisibleWidth(line)) + line
	}
	return strings.Join(lines, "\n")
}

// PadLeft pads value on the left through a Console instance.
// Its behavior matches the package-level PadLeft helper.
func (c *Console) PadLeft(value string, width int) string {
	return PadLeft(value, width)
}

// PadCenter adds spaces around every line until it reaches width terminal cells.
// Odd padding places the extra space on the right. Lines already at or beyond width are unchanged.
// Tabs are expanded only on lines that need padding so their alignment remains stable.
//
// Example: center text
//
//	fmt.Printf("%q\n", console.PadCenter("go", 6))
//	// "  go  "
func PadCenter(value string, width int) string {
	lines := strings.Split(strings.ReplaceAll(value, "\r\n", "\n"), "\n")
	for index, line := range lines {
		if VisibleWidth(line) >= width {
			continue
		}
		line = ExpandTabs(line)
		padding := width - VisibleWidth(line)
		left := padding / 2
		lines[index] = strings.Repeat(" ", left) + line + strings.Repeat(" ", padding-left)
	}
	return strings.Join(lines, "\n")
}

// PadCenter pads value on both sides through a Console instance.
// Its behavior matches the package-level PadCenter helper.
func (c *Console) PadCenter(value string, width int) string {
	return PadCenter(value, width)
}

// ExpandTabs replaces tabs with spaces at eight-cell stops on each line.
// ANSI escape sequences do not affect tab positions.
//
// Example: expand terminal tab stops
//
//	fmt.Printf("%q\n", console.ExpandTabs("a\tb"))
//	// "a       b"
func ExpandTabs(value string) string {
	if !strings.Contains(value, "\t") {
		return value
	}

	var output strings.Builder
	current := 0
	for _, token := range displayTokens(value) {
		if token.newline {
			output.WriteString(token.raw)
			current = 0
			continue
		}
		width := tokenWidthAt(token, current)
		if token.dynamicTab {
			output.WriteString(strings.Repeat(" ", width))
		} else {
			output.WriteString(token.raw)
		}
		current += width
	}
	return output.String()
}

// ExpandTabs replaces tabs through a Console instance.
// Its behavior matches the package-level ExpandTabs helper.
func (c *Console) ExpandTabs(value string) string {
	return ExpandTabs(value)
}

// Indent prefixes every line in value with prefix.
// Empty input remains empty.
//
// Example: indent multiline text
//
//	fmt.Println(console.Indent("one\ntwo", "> "))
//	// > one
//	// > two
func Indent(value, prefix string) string {
	if value == "" {
		return ""
	}
	return prefix + strings.ReplaceAll(value, "\n", "\n"+prefix)
}

// Indent prefixes each line through a Console instance.
// Its behavior matches the package-level Indent helper.
func (c *Console) Indent(value, prefix string) string {
	return Indent(value, prefix)
}

// sanitizeLayoutText preserves printable content, SGR styling, and OSC 8 links while removing terminal controls
// that can move the cursor, mutate terminal state, or invalidate measured geometry.
func sanitizeLayoutText(value string, multiline bool) string {
	value = strings.ReplaceAll(value, "\r\n", "\n")
	var output strings.Builder
	for index := 0; index < len(value); {
		if end, ok := ansiSequenceEnd(value, index); ok {
			sequence := value[index:end]
			if isSGRSequence(sequence) {
				output.WriteString(sequence)
			} else if safeOSC8Sequence(sequence) {
				output.WriteString(sequence)
			}
			index = end
			continue
		}

		runeValue, size := utf8.DecodeRuneInString(value[index:])
		raw := value[index : index+size]
		index += size
		if runeValue == utf8.RuneError && size == 1 && raw[0] >= 0x80 && raw[0] <= 0x9f {
			continue
		}
		switch runeValue {
		case '\n', '\r':
			if multiline {
				output.WriteByte('\n')
			} else {
				output.WriteByte(' ')
			}
		case '\t':
			output.WriteByte('\t')
		default:
			if !unicode.IsControl(runeValue) {
				output.WriteString(raw)
			}
		}
	}
	return output.String()
}

// singleLineLayoutText normalizes metadata fields and closes caller styling before generated layout resumes.
func singleLineLayoutText(value string) string {
	value = ExpandTabs(sanitizeLayoutText(value, false))
	return balanceANSILines([]string{value})[0]
}

// displayToken contains one escape, rune, or logical newline and its layout properties.
type displayToken struct {
	raw        string
	width      int
	space      bool
	newline    bool
	escape     bool
	dynamicTab bool
}

// displayPart retains one source rune or escape while grapheme analysis operates on visible text only.
type displayPart struct {
	raw    string
	escape bool
}

// displayCluster contains the byte boundary and cell geometry for one extended grapheme cluster.
type displayCluster struct {
	end   int
	width int
	space bool
}

// displayTokens tokenizes styled text while retaining exact source bytes and grapheme boundaries.
func displayTokens(value string) []displayToken {
	tokens := make([]displayToken, 0, len(value))
	parts := make([]displayPart, 0)
	var visible strings.Builder
	flush := func() {
		tokens = appendDisplayRun(tokens, parts, visible.String())
		parts = parts[:0]
		visible.Reset()
	}

	for index := 0; index < len(value); {
		if end, ok := ansiSequenceEnd(value, index); ok {
			parts = append(parts, displayPart{raw: value[index:end], escape: true})
			index = end
			continue
		}

		runeValue, size := utf8.DecodeRuneInString(value[index:])
		raw := value[index : index+size]
		index += size
		switch runeValue {
		case '\n':
			flush()
			tokens = append(tokens, displayToken{raw: raw, newline: true})
		case '\r':
			flush()
			tokens = append(tokens, displayToken{raw: raw})
		case '\t':
			flush()
			tokens = append(tokens, displayToken{raw: raw, space: true, dynamicTab: true})
		default:
			parts = append(parts, displayPart{raw: raw})
			visible.WriteString(raw)
		}
	}
	flush()
	return tokens
}

// appendDisplayRun maps grapheme geometry back onto source parts without allowing ANSI to split a cluster.
func appendDisplayRun(tokens []displayToken, parts []displayPart, visible string) []displayToken {
	if len(parts) == 0 {
		return tokens
	}
	if visible == "" {
		for _, part := range parts {
			tokens = append(tokens, displayToken{raw: part.raw, escape: part.escape})
		}
		return tokens
	}

	clusters := displayClusters(visible)
	clusterIndex := 0
	visibleOffset := 0
	firstPart := true
	for _, part := range parts {
		if part.escape {
			tokens = append(tokens, displayToken{raw: part.raw, escape: true})
			continue
		}

		cluster := clusters[clusterIndex]
		width := 0
		if firstPart {
			width = cluster.width
		}
		tokens = append(tokens, displayToken{raw: part.raw, width: width, space: cluster.space})
		visibleOffset += len(part.raw)
		if visibleOffset == cluster.end {
			clusterIndex++
			firstPart = true
		} else {
			firstPart = false
		}
	}
	return tokens
}

// displayClusters delegates generated Unicode tables and UAX #29 rules to uniseg so this package does not
// accumulate hand-maintained emoji ranges or split user-perceived characters as Unicode evolves.
func displayClusters(value string) []displayCluster {
	clusters := make([]displayCluster, 0, utf8.RuneCountInString(value))
	rest := value
	offset := 0
	state := -1
	for len(rest) > 0 {
		var cluster string
		var width int
		cluster, rest, width, state = uniseg.FirstGraphemeClusterInString(rest, state)
		offset += len(cluster)
		firstRune, _ := utf8.DecodeRuneInString(cluster)
		clusters = append(clusters, displayCluster{
			end:   offset,
			width: normalizedClusterWidth(cluster, width),
			space: isBreakableSpace(firstRune),
		})
	}
	return clusters
}

// ansiSequenceEnd returns the exclusive end of one complete escape sequence at start.
func ansiSequenceEnd(value string, start int) (int, bool) {
	if start >= len(value) || value[start] != '\x1b' || start+1 >= len(value) {
		return start, false
	}

	switch value[start+1] {
	case '[':
		for index := start + 2; index < len(value); index++ {
			if value[index] >= 0x40 && value[index] <= 0x7e {
				return index + 1, true
			}
			if value[index] < 0x20 || value[index] > 0x3f {
				return start, false
			}
		}
		return start, false
	case ']':
		return ansiStringEnd(value, start, true)
	case 'P', 'X', '^', '_':
		return ansiStringEnd(value, start, false)
	default:
		index := start + 1
		for index < len(value) && value[index] >= 0x20 && value[index] <= 0x2f {
			index++
		}
		if index < len(value) && value[index] >= 0x30 && value[index] <= 0x7e {
			return index + 1, true
		}
		return start, false
	}
}

// ansiStringEnd returns one complete OSC or ST-terminated control string.
// An ESC inside the payload is data unless it forms ST; callers validate any retained payload separately.
func ansiStringEnd(value string, start int, bellTerminated bool) (int, bool) {
	for index := start + 2; index < len(value); index++ {
		if bellTerminated && value[index] == '\a' {
			return index + 1, true
		}
		if bellTerminated && (value[index] == '\r' || value[index] == '\n') {
			return start, false
		}
		if value[index] != '\x1b' {
			continue
		}
		if index+1 < len(value) && value[index+1] == '\\' {
			return index + 2, true
		}
	}
	return start, false
}

// isBreakableSpace keeps non-breaking Unicode separators attached to their surrounding text.
func isBreakableSpace(runeValue rune) bool {
	switch runeValue {
	case '\u00a0', '\u2007', '\u202f':
		return false
	default:
		return unicode.IsSpace(runeValue)
	}
}

// tokenWidthAt resolves tab stops while leaving fixed-width tokens unchanged.
func tokenWidthAt(token displayToken, current int) int {
	if token.dynamicTab {
		return tabWidth - current%tabWidth
	}
	return token.width
}

// truncateLine returns one line unchanged when it already fits.
func truncateLine(line string, width int, tail string) string {
	if VisibleWidth(line) <= width {
		return line
	}

	available := width - VisibleWidth(tail)
	if available < 1 {
		return tail
	}

	var output strings.Builder
	current := 0
	sgrActive := false
	hyperlinkActive := false
	for _, token := range displayTokens(line) {
		if token.escape {
			output.WriteString(token.raw)
			if target, ok := osc8Target(token.raw); ok {
				hyperlinkActive = target != ""
			}
			if resetsAll, hasStyle := sgrProperties(token.raw); resetsAll || hasStyle {
				if resetsAll {
					sgrActive = false
				}
				if hasStyle {
					sgrActive = true
				}
			}
			continue
		}
		tokenWidth := tokenWidthAt(token, current)
		if current+tokenWidth > available {
			break
		}
		output.WriteString(token.raw)
		current += tokenWidth
	}
	if sgrActive {
		output.WriteString(ColorReset)
	}
	if hyperlinkActive {
		output.WriteString("\x1b]8;;\a")
	}
	output.WriteString(tail)
	return output.String()
}

// truncateMiddleLine retains balanced presentation metadata around one unstyled ellipsis.
func truncateMiddleLine(line string, width int) string {
	if VisibleWidth(line) <= width {
		return line
	}
	if width == 1 {
		return "…"
	}

	tokens := displayTokens(line)
	leftBudget := width / 2
	prefixEnd, prefixWidth := truncatePrefixEnd(tokens, leftBudget)
	suffixBudget := width - prefixWidth - 1
	suffixStart := truncateSuffixStart(tokens, prefixEnd, prefixWidth+1, suffixBudget)

	prefix := balanceANSILines([]string{joinDisplayTokens(tokens[:prefixEnd])})[0]
	suffix := ""
	if suffixStart < len(tokens) {
		suffix = ansiContext(tokens[:suffixStart]) + joinDisplayTokens(tokens[suffixStart:])
		suffix = balanceANSILines([]string{suffix})[0]
	}
	return prefix + "…" + suffix
}

// truncatePrefixEnd finds the longest leading token sequence that fits within a cell budget.
func truncatePrefixEnd(tokens []displayToken, width int) (int, int) {
	end := 0
	current := 0
	for index, token := range tokens {
		if token.escape {
			end = index + 1
			continue
		}
		tokenWidth := tokenWidthAt(token, current)
		if tokenWidth > 0 && current+tokenWidth > width {
			break
		}
		current += tokenWidth
		end = index + 1
	}
	if current == 0 {
		return 0, 0
	}
	return end, current
}

// truncateSuffixStart finds the longest trailing token sequence that fits at its final terminal column.
func truncateSuffixStart(tokens []displayToken, minimum, column, width int) int {
	start := len(tokens)
	var additions [tabWidth]int
	for index := len(tokens) - 1; index >= minimum; index-- {
		token := tokens[index]
		if token.escape || token.width == 0 && !token.dynamicTab {
			continue
		}

		var next [tabWidth]int
		for residue := range tabWidth {
			if token.dynamicTab {
				added := tabWidth - residue
				next[residue] = added + additions[0]
				continue
			}
			next[residue] = token.width + additions[(residue+token.width)%tabWidth]
		}
		additions = next
		if additions[column%tabWidth] > width {
			break
		}
		start = index
	}
	return start
}

// ansiContext rebuilds the active presentation state at the end of tokens without visible content.
func ansiContext(tokens []displayToken) string {
	active := make([]string, 0)
	hyperlink := ""
	for _, token := range tokens {
		if !token.escape {
			continue
		}
		if target, ok := osc8Target(token.raw); ok {
			if target == "" {
				hyperlink = ""
			} else {
				hyperlink = token.raw
			}
			continue
		}
		resetsAll, hasStyle := sgrProperties(token.raw)
		if resetsAll {
			active = active[:0]
		}
		if hasStyle {
			active = append(active, token.raw)
		}
	}
	return hyperlink + strings.Join(active, "")
}

// wrapLines performs ANSI-aware word wrapping and preserves explicit blank lines.
func wrapLines(value string, width int) []string {
	tokens := displayTokens(value)
	lines := make([]string, 0, strings.Count(value, "\n")+1)
	line := make([]displayToken, 0)
	lineWidth := 0
	breakPending := false

	flush := func() {
		line = trimTrailingSpaceTokens(line)
		lines = append(lines, joinDisplayTokens(line))
		line = nil
		lineWidth = 0
	}

	for _, token := range tokens {
		if token.newline {
			breakPending = false
			flush()
			continue
		}
		if token.space {
			if breakPending {
				continue
			}
			if lineWidth == 0 {
				continue
			}
			if lineWidth+tokenWidthAt(token, lineWidth) > width {
				breakPending = true
				continue
			}
		}
		if breakPending && !token.escape {
			flush()
			breakPending = false
		}

		tokenWidth := tokenWidthAt(token, lineWidth)
		for tokenWidth > 0 && lineWidth+tokenWidth > width && lineWidth > 0 {
			breakAt := lastSpaceToken(line)
			if breakAt >= 0 {
				carry := trimLeadingSpaceTokens(append([]displayToken(nil), line[breakAt+1:]...))
				line = line[:breakAt]
				flush()
				line = carry
				lineWidth = visibleTokensWidth(line)
				tokenWidth = tokenWidthAt(token, lineWidth)
				continue
			}
			flush()
			tokenWidth = tokenWidthAt(token, lineWidth)
		}

		line = append(line, token)
		lineWidth += tokenWidth
	}
	flush()
	return lines
}

// visibleTokensWidth returns one token line's terminal-cell width.
func visibleTokensWidth(tokens []displayToken) int {
	width := 0
	for _, token := range tokens {
		width += tokenWidthAt(token, width)
	}
	return width
}

// lastSpaceToken returns the final breakable space token in a line.
func lastSpaceToken(tokens []displayToken) int {
	for index := len(tokens) - 1; index >= 0; index-- {
		if tokens[index].space {
			return index
		}
	}
	return -1
}

// trimLeadingSpaceTokens removes layout spaces while retaining leading escape sequences.
func trimLeadingSpaceTokens(tokens []displayToken) []displayToken {
	prefix := make([]displayToken, 0)
	index := 0
	for index < len(tokens) && (tokens[index].space || tokens[index].escape) {
		if tokens[index].escape {
			prefix = append(prefix, tokens[index])
		}
		index++
	}
	return append(prefix, tokens[index:]...)
}

// trimTrailingSpaceTokens removes layout spaces while retaining trailing control sequences.
func trimTrailingSpaceTokens(tokens []displayToken) []displayToken {
	index := len(tokens)
	hasSpace := false
	for index > 0 && (tokens[index-1].space || tokens[index-1].escape) {
		hasSpace = hasSpace || tokens[index-1].space
		index--
	}
	if !hasSpace {
		return tokens
	}

	trimmed := append([]displayToken(nil), tokens[:index]...)
	for _, token := range tokens[index:] {
		if token.escape {
			trimmed = append(trimmed, token)
		}
	}
	return trimmed
}

// joinDisplayTokens rebuilds the exact text represented by tokens.
func joinDisplayTokens(tokens []displayToken) string {
	var output strings.Builder
	for _, token := range tokens {
		output.WriteString(token.raw)
	}
	return output.String()
}

// balanceANSILines closes and reopens SGR styles so inserted line breaks cannot color layout padding or borders.
func balanceANSILines(lines []string) []string {
	balanced := make([]string, len(lines))
	active := make([]string, 0)
	activeHyperlink := ""
	for index, line := range lines {
		prefix := activeHyperlink + strings.Join(active, "")
		// Balancing only needs complete escapes, so avoid measuring each grapheme again.
		for rest := line; len(rest) > 0; {
			start := strings.IndexByte(rest, '\x1b')
			if start < 0 {
				break
			}
			end, ok := ansiSequenceEnd(rest, start)
			if !ok {
				rest = rest[start+1:]
				continue
			}
			sequence := rest[start:end]
			rest = rest[end:]
			if target, ok := osc8Target(sequence); ok {
				if target == "" {
					activeHyperlink = ""
				} else {
					activeHyperlink = sequence
				}
				continue
			}
			if !isSGRSequence(sequence) {
				continue
			}
			resetsAll, hasStyle := sgrProperties(sequence)
			if resetsAll {
				active = active[:0]
			}
			if hasStyle {
				active = append(active, sequence)
			}
		}

		balanced[index] = prefix + line
		if len(active) > 0 {
			balanced[index] += ColorReset
		}
		if activeHyperlink != "" {
			balanced[index] += "\x1b]8;;\a"
		}
	}
	return balanced
}

// isSGRSequence reports whether sequence changes Select Graphic Rendition state.
func isSGRSequence(sequence string) bool {
	return len(sequence) >= 3 && strings.HasPrefix(sequence, "\x1b[") && strings.HasSuffix(sequence, "m")
}

// sgrProperties reports whether an SGR sequence resets all state and whether it also applies nonzero styling.
func sgrProperties(sequence string) (bool, bool) {
	if !isSGRSequence(sequence) {
		return false, false
	}
	parameters := sequence[2 : len(sequence)-1]
	parts := strings.Split(parameters, ";")
	resetsAll := parameters == ""
	hasStyle := false
	for index := 0; index < len(parts); index++ {
		part := parts[index]
		if part == "" || part == "0" {
			resetsAll = true
			continue
		}
		hasStyle = true
		if part != "38" && part != "48" && part != "58" || index+1 >= len(parts) {
			continue
		}

		// Extended-color payload zeros are channel or palette values, not reset parameters.
		switch parts[index+1] {
		case "5":
			index = min(index+2, len(parts)-1)
		case "2":
			payloadEnd := index + 4
			if index+2 < len(parts) && parts[index+2] == "" {
				payloadEnd++
			}
			index = min(payloadEnd, len(parts)-1)
		}
	}
	return resetsAll, hasStyle
}

// osc8Target returns an OSC 8 hyperlink target, including an empty target for a closing sequence.
func osc8Target(sequence string) (string, bool) {
	if !strings.HasPrefix(sequence, "\x1b]8;") {
		return "", false
	}
	content := strings.TrimPrefix(sequence, "\x1b]8;")
	content = strings.TrimSuffix(content, "\a")
	content = strings.TrimSuffix(content, "\x1b\\")
	separator := strings.IndexByte(content, ';')
	if separator < 0 {
		return "", false
	}
	return content[separator+1:], true
}

// safeOSC8Sequence reports whether a hyperlink contains only valid UTF-8 printable metadata.
func safeOSC8Sequence(sequence string) bool {
	if _, ok := osc8Target(sequence); !ok {
		return false
	}
	payload := strings.TrimPrefix(sequence, "\x1b]")
	payload = strings.TrimSuffix(payload, "\a")
	payload = strings.TrimSuffix(payload, "\x1b\\")
	if !utf8.ValidString(payload) {
		return false
	}
	for _, runeValue := range payload {
		if unicode.IsControl(runeValue) {
			return false
		}
	}
	return true
}
