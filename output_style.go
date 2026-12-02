package console

import "io"

// outputStyle holds one immutable set of presentation choices. Custom marks
// remain independent of character mode and are copied during construction.
type outputStyle struct {
	colorOverride *bool
	unicode       bool
	marks         Marks
}

// outputRender captures the style for one complete render to a destination.
type outputRender struct {
	*outputStyle
	color bool
}

// SetOutputStyle changes the color and character modes together on this Console.
// Renders that have already started may finish with their previous style. A live
// loader or progress display picks up the style on its next redraw.
// Automatic modes use detection even if New received legacy overrides.
// SetOutputStyle panics if either mode is unknown.
func (c *Console) SetOutputStyle(color ColorMode, characters CharacterMode) {
	c.setOutputStyle(color, characters, nil, nil)
}

// SetOutputStyle changes color and character modes on the default console.
// It panics if either mode is unknown.
//
// Example:
//
//	previous := console.Default()
//	defer console.SetDefault(previous)
//
//	var output bytes.Buffer
//	c := console.New(console.Config{
//		Stdout:     &output,
//		Color:      console.ColorNever,
//		Characters: console.Unicode,
//	})
//	console.SetDefault(c)
//	c.Success("Connected")
//	console.SetOutputStyle(console.ColorNever, console.ASCII)
//	c.Success("Saved")
//	fmt.Print(output.String())
//	// ✔ Connected
//	// + Saved
func SetOutputStyle(color ColorMode, characters CharacterMode) {
	Default().SetOutputStyle(color, characters)
}

// setOutputStyle resolves the requested policy before publishing it to renderers.
func (c *Console) setOutputStyle(color ColorMode, characters CharacterMode, legacyColor, legacyUnicode *bool) {
	override := colorOverride(color, legacyColor)
	unicode := characterUnicode(characters, legacyUnicode, c.getenv)
	marks := DefaultMarks()
	if !unicode {
		marks = ASCIIMarks()
	}
	if c.customMarks != nil {
		marks = *c.customMarks
	}
	c.outputStyle.Store(&outputStyle{colorOverride: override, unicode: unicode, marks: marks})
}

// renderStyle resolves color for the destination using the same policy as the marks and characters.
func (c *Console) renderStyle(writer io.Writer) outputRender {
	style := c.outputStyle.Load()
	return outputRender{outputStyle: style, color: c.shouldColor(writer, style.colorOverride)}
}

// colorOverride resolves the named policy before consulting the legacy override.
func colorOverride(mode ColorMode, legacy *bool) *bool {
	switch mode {
	case ColorAuto:
		return cloneBool(legacy)
	case ColorAlways, ColorNever:
		enabled := mode == ColorAlways
		return &enabled
	default:
		panic("console: invalid color mode")
	}
}

// characterUnicode resolves the named policy before consulting the legacy override.
func characterUnicode(mode CharacterMode, legacy *bool, getenv func(string) string) bool {
	switch mode {
	case CharactersAuto:
		return detectUnicode(legacy, getenv)
	case Unicode, ASCII:
		return mode == Unicode
	default:
		panic("console: invalid character mode")
	}
}
