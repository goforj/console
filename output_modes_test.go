package console

import (
	"bytes"
	"strings"
	"sync"
	"testing"
	"time"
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
			config:  Config{Color: ColorNever, Characters: Unicode, ColorEnabled: boolPointer(true), UnicodeEnabled: boolPointer(false)},
			env:     map[string]string{"CLICOLOR_FORCE": "1", "TERM": "dumb"},
			unicode: true,
		},
		{
			name:   "explicit modes take priority over environment detection",
			config: Config{Color: ColorAlways, Characters: ASCII},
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
		{"Unicode", Config{Characters: CharacterMode(99)}, "console: invalid character mode"},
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

// TestSetOutputStyleChangesExistingConsole verifies that current consumers keep using the same instance.
func TestSetOutputStyleChangesExistingConsole(t *testing.T) {
	t.Parallel()

	var output bytes.Buffer
	c := New(Config{
		Stdout:         &output,
		Getenv:         getenvFrom(map[string]string{"NO_COLOR": "1", "TERM": "dumb"}),
		ColorEnabled:   boolPointer(true),
		UnicodeEnabled: boolPointer(true),
	})
	report := c.Success
	report("before")
	c.SetOutputStyle(ColorAuto, CharactersAuto)
	report("automatic")

	if c.SupportsColor() || c.SupportsUnicode() {
		t.Fatal("automatic mode did not restore detection")
	}
	c.SetOutputStyle(ColorNever, Unicode)
	report("after")

	want := "\x1b[32m✔\x1b[0m before\n+ automatic\n✔ after\n"
	if got := output.String(); got != want {
		t.Fatalf("output = %q, want %q", got, want)
	}
}

// TestSetOutputStylePreservesCustomMarks checks that style updates keep caller-owned presentation choices.
func TestSetOutputStylePreservesCustomMarks(t *testing.T) {
	t.Parallel()

	marks := ASCIIMarks()
	marks.Success = "OK"
	c := New(Config{Color: ColorNever, Characters: ASCII, Marks: &marks})
	marks.Success = "changed"
	c.SetOutputStyle(ColorAlways, Unicode)
	if got, want := c.SuccessMark(), "\x1b[32mOK\x1b[0m"; got != want {
		t.Fatalf("success mark = %q, want %q", got, want)
	}
}

// TestSetOutputStyleRejectsInvalidModes verifies that a failed update keeps the previous policy.
func TestSetOutputStyleRejectsInvalidModes(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name       string
		color      ColorMode
		characters CharacterMode
		want       string
	}{
		{"color", ColorMode(99), ASCII, "console: invalid color mode"},
		{"characters", ColorAlways, CharacterMode(99), "console: invalid character mode"},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			c := New(Config{Color: ColorNever, Characters: Unicode})
			defer func() {
				if got := recover(); got != test.want {
					t.Errorf("SetOutputStyle panic = %v, want %q", got, test.want)
				}
				if c.SupportsColor() || !c.SupportsUnicode() {
					t.Error("invalid update changed the output style")
				}
			}()
			c.SetOutputStyle(test.color, test.characters)
		})
	}
}

// TestConcurrentRendersUseOneOutputStyle checks that a render never combines two sets of presentation choices.
func TestConcurrentRendersUseOneOutputStyle(t *testing.T) {
	t.Parallel()

	type rendering struct {
		name string
		draw func(*Console) string
	}
	renderings := []rendering{
		{"mark", func(c *Console) string { return c.SuccessMark() }},
		{"badge", func(c *Console) string { return c.Badge("Ready", ColorGreen) }},
		{"dotted summary", func(c *Console) string { return c.RenderDottedKeyValues(KV("Service", "web"), KV("State", "ready")) }},
		{"section", func(c *Console) string { return c.RenderSection("deploy") }},
		{"rule", func(c *Console) string { return c.RenderRule("deploy") }},
		{"box", func(c *Console) string { return c.RenderBox("ready", BoxTitle("status")) }},
		{"table", func(c *Console) string { return c.RenderTable([]string{"job"}, [][]string{{"deploy"}, {"verify"}}) }},
		{"list", func(c *Console) string { return c.RenderList("deploy", "verify") }},
		{"key values", func(c *Console) string { return c.RenderKeyValues(KV("Stage", "deploy"), KV("State", "ready")) }},
		{"tree", func(c *Console) string { return c.RenderTree(Node("jobs", Node("deploy"), Node("verify"))) }},
	}

	plain := New(Config{Color: ColorNever, Characters: ASCII})
	styled := New(Config{Color: ColorAlways, Characters: Unicode})
	c := New(Config{Color: ColorNever, Characters: ASCII})
	start := make(chan struct{})
	var workers sync.WaitGroup
	workers.Go(func() {
		<-start
		for range 1000 {
			c.SetOutputStyle(ColorAlways, Unicode)
			c.SetOutputStyle(ColorNever, ASCII)
		}
	})
	for _, render := range renderings {
		first, second := render.draw(plain), render.draw(styled)
		if first == second {
			t.Errorf("%s fixture does not distinguish the two styles", render.name)
		}
		workers.Go(func() {
			<-start
			for range 100 {
				if got := render.draw(c); got != first && got != second {
					t.Errorf("%s mixed output styles: %q", render.name, got)
					return
				}
			}
		})
	}
	close(start)
	workers.Wait()
}

// TestSetOutputStyleRestylesActiveDisplays checks the next redraw for progress and loaders.
func TestSetOutputStyleRestylesActiveDisplays(t *testing.T) {
	t.Parallel()

	t.Run("progress", func(t *testing.T) {
		stdout := newLoaderTestWriter(1)
		c := New(Config{
			Stdout:            stdout,
			Width:             80,
			Color:             ColorNever,
			Characters:        ASCII,
			IsTerminal:        func(int) bool { return true },
			AnimationsEnabled: boolPointer(true),
		})
		progress := c.Progress(2, "work")
		if err := progress.Start(); err != nil {
			t.Fatal(err)
		}
		defer progress.Stop()
		if frame := waitForLoaderWrite(t, stdout); !strings.Contains(frame, "----") {
			t.Fatalf("initial progress frame = %q", frame)
		}
		c.SetOutputStyle(ColorAlways, Unicode)
		progress.Set(1)
		if frame := waitForLoaderWrite(t, stdout); !strings.Contains(frame, ColorGreen+"█") {
			t.Fatalf("updated progress frame = %q", frame)
		}
	})

	t.Run("loader", func(t *testing.T) {
		stdout := newLoaderTestWriter(1)
		c := New(Config{
			Stdout:            stdout,
			Width:             80,
			Color:             ColorNever,
			Characters:        ASCII,
			IsTerminal:        func(int) bool { return true },
			AnimationsEnabled: boolPointer(true),
		})
		ticker := newFakeLoaderTicker()
		c.newTicker = func(time.Duration) loaderTicker { return ticker }
		loader := c.Loader("work")
		if err := loader.Start(); err != nil {
			t.Fatal(err)
		}
		defer loader.Stop()
		if frame := waitForLoaderWrite(t, stdout); frame != clearTransientLine+"| work" {
			t.Fatalf("initial loader frame = %q", frame)
		}
		c.SetOutputStyle(ColorAlways, Unicode)
		loader.Update("updated")
		if frame := waitForLoaderWrite(t, stdout); frame != clearTransientLine+ColorGreen+"⠋"+ColorReset+" updated" {
			t.Fatalf("updated loader frame = %q", frame)
		}
	})
}

// TestSetOutputStyleUpdatesDefaultConsole checks the package helper updates the same instance.
func TestSetOutputStyleUpdatesDefaultConsole(t *testing.T) {
	previous := Default()
	t.Cleanup(func() { SetDefault(previous) })
	c := New(Config{Color: ColorNever, Characters: ASCII})
	SetDefault(c)

	SetOutputStyle(ColorAlways, Unicode)
	if Default() != c || !c.SupportsColor() || !c.SupportsUnicode() {
		t.Fatal("package helper did not update the existing default console")
	}
}
