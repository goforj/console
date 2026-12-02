package console

import (
	"bytes"
	"testing"
)

// TestOutputModes verifies output selection with automatic, legacy, and explicit settings.
func TestOutputModes(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		config  Config
		env     map[string]string
		color   bool
		unicode bool
	}{
		{
			name: "auto detects a constrained terminal",
			env:  map[string]string{"TERM": "dumb"},
		},
		{
			name:    "auto detects forced color and a UTF-8 locale",
			env:     map[string]string{"CLICOLOR_FORCE": "1", "LANG": "en_US.UTF-8"},
			color:   true,
			unicode: true,
		},
		{
			name:    "auto honors legacy overrides before detection",
			config:  Config{ColorEnabled: boolPointer(true), UnicodeEnabled: boolPointer(false)},
			env:     map[string]string{"NO_COLOR": "1", "LANG": "en_US.UTF-8"},
			color:   true,
			unicode: false,
		},
		{
			name:    "explicit modes take priority over legacy overrides",
			config:  Config{Color: ColorNever, Unicode: UnicodeAlways, ColorEnabled: boolPointer(true), UnicodeEnabled: boolPointer(false)},
			env:     map[string]string{"CLICOLOR_FORCE": "1", "TERM": "dumb"},
			unicode: true,
		},
		{
			name:   "explicit modes take priority over environment detection",
			config: Config{Color: ColorAlways, Unicode: UnicodeNever},
			env:    map[string]string{"NO_COLOR": "1", "LANG": "en_US.UTF-8"},
			color:  true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			var stdout bytes.Buffer
			config := test.config
			config.Stdout = &stdout
			config.Getenv = getenvFrom(test.env)
			output := New(config)

			if got := output.SupportsColor(); got != test.color {
				t.Errorf("SupportsColor() = %t, want %t", got, test.color)
			}
			if got := output.SupportsUnicode(); got != test.unicode {
				t.Errorf("SupportsUnicode() = %t, want %t", got, test.unicode)
			}
			mark := ASCIIMarks().Success
			if test.unicode {
				mark = DefaultMarks().Success
			}
			if test.color {
				mark = "\x1b[32m" + mark + "\x1b[0m"
			}
			output.Success("ready")
			if got, want := stdout.String(), mark+" ready\n"; got != want {
				t.Errorf("output = %q, want %q", got, want)
			}
		})
	}
}

// TestNewRejectsInvalidOutputModes covers both public enum fields.
func TestNewRejectsInvalidOutputModes(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name   string
		config Config
		want   string
	}{
		{"color", Config{Color: ColorMode(99)}, "console: invalid color mode"},
		{"Unicode", Config{Unicode: UnicodeMode(99)}, "console: invalid Unicode mode"},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			defer func() {
				if got := recover(); got != test.want {
					t.Errorf("New panic = %v, want %q", got, test.want)
				}
			}()
			New(test.config)
		})
	}
}
