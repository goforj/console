package console

import (
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"

	"golang.org/x/term"
)

// ErrNonInteractive is returned when a prompt would read from a console that is not interactive.
// Set Config.InteractiveEnabled when intentionally driving prompts with an injected reader.
//
// Example: recognize a non-interactive prompt
//
//	interactive := false
//	console.SetDefault(console.New(console.Config{InteractiveEnabled: &interactive}))
//	_, err := console.Ask("Name")
//	fmt.Println(errors.Is(err, console.ErrNonInteractive))
//	// true
var ErrNonInteractive = errors.New("console: prompting requires an interactive console")

// Ask prompts for one trimmed line of input.
// An empty line is returned as an empty string; EOF without input is returned as an error.
func (c *Console) Ask(prompt string) (string, error) {
	return c.ask(prompt, nil)
}

// AskDefault prompts for one trimmed line and returns defaultValue when the line is empty.
func (c *Console) AskDefault(prompt, defaultValue string) (string, error) {
	return c.ask(prompt, &defaultValue)
}

// AskSecret prompts for one value without echoing input to the terminal.
// Config.ReadSecret can provide compatible behavior for tests and custom terminals.
func (c *Console) AskSecret(prompt string) (string, error) {
	if !c.IsInteractive() {
		return "", ErrNonInteractive
	}

	c.inputMu.Lock()
	defer c.inputMu.Unlock()

	c.sessionMu.Lock()
	defer c.sessionMu.Unlock()

	c.transientMu.Lock()
	c.promptActive = true
	c.transientMu.Unlock()
	if err := c.writePrompt(prompt); err != nil {
		return "", errors.Join(err, c.resumeTransient(false))
	}
	secret, err := c.readSecret()
	return secret, errors.Join(err, c.resumeTransient(false))
}

// Confirm prompts until it reads yes or no, using defaultValue for an empty line.
// Accepted answers are y, yes, n, and no in any letter case.
func (c *Console) Confirm(prompt string, defaultValue bool) (bool, error) {
	if !c.IsInteractive() {
		return false, ErrNonInteractive
	}

	c.inputMu.Lock()
	defer c.inputMu.Unlock()

	hint := "[y/N]"
	if defaultValue {
		hint = "[Y/n]"
	}
	for {
		answer, err := c.promptLine(prompt + " " + hint)
		if err != nil {
			return false, err
		}
		switch strings.ToLower(answer) {
		case "":
			return defaultValue, nil
		case "y", "yes":
			return true, nil
		case "n", "no":
			return false, nil
		default:
			if err := c.promptWarning("Please answer yes or no."); err != nil {
				return false, err
			}
		}
	}
}

// Choose prints numbered options and returns the selected value.
// defaultIndex is zero-based; use -1 to require an explicit choice.
func (c *Console) Choose(prompt string, options []string, defaultIndex int) (string, error) {
	index, err := c.ChooseIndex(prompt, options, defaultIndex)
	if err != nil {
		return "", err
	}
	return options[index], nil
}

// ChooseIndex prints numbered options and returns the selected zero-based index.
// defaultIndex is zero-based; use -1 to require an explicit choice.
func (c *Console) ChooseIndex(prompt string, options []string, defaultIndex int) (int, error) {
	if len(options) == 0 {
		return -1, errors.New("console: choose requires at least one option")
	}
	if defaultIndex < -1 || defaultIndex >= len(options) {
		return -1, fmt.Errorf("console: default choice index %d is outside 0..%d", defaultIndex, len(options)-1)
	}
	if !c.IsInteractive() {
		return -1, ErrNonInteractive
	}

	c.inputMu.Lock()
	defer c.inputMu.Unlock()

	if err := c.writeChoices(prompt, options); err != nil {
		return -1, err
	}
	for {
		label := fmt.Sprintf("Choose [1-%d]", len(options))
		if defaultIndex >= 0 {
			label = fmt.Sprintf("Choose [1-%d, default %d]", len(options), defaultIndex+1)
		}
		answer, err := c.promptLine(label)
		if err != nil {
			return -1, err
		}
		if answer == "" && defaultIndex >= 0 {
			return defaultIndex, nil
		}
		selection, err := strconv.Atoi(answer)
		if err == nil && selection >= 1 && selection <= len(options) {
			return selection - 1, nil
		}
		warning := fmt.Sprintf("Choose a number from 1 to %d.", len(options))
		if err := c.promptWarning(warning); err != nil {
			return -1, err
		}
	}
}

// AskRequired retries blank answers and applies optional checks to the trimmed
// value in order. The first error is shown as a warning before retrying.
// Checks must not start another prompt on the same console.
func (c *Console) AskRequired(prompt string, checks ...func(string) error) (string, error) {
	if !c.IsInteractive() {
		return "", ErrNonInteractive
	}
	c.inputMu.Lock()
	defer c.inputMu.Unlock()

	for {
		answer, err := c.promptLine(prompt)
		if err != nil {
			return "", err
		}
		if problem := validateAnswer(answer, checks); problem != nil {
			if err := c.promptWarning(problem.Error()); err != nil {
				return "", err
			}
			continue
		}
		return answer, nil
	}
}

// validateAnswer handles empty input before any application-specific check runs.
func validateAnswer(answer string, checks []func(string) error) error {
	if answer == "" {
		return errors.New("Enter a value.")
	}
	for _, check := range checks {
		if err := check(answer); err != nil {
			return err
		}
	}
	return nil
}

// ChooseMany returns one or more options in input order. Enter comma-separated
// numbers starting at 1. Repeated numbers count once. An invalid number rejects
// the entire answer so the caller never receives a partial selection.
func (c *Console) ChooseMany(prompt string, options []string) ([]string, error) {
	if len(options) == 0 {
		return nil, errors.New("console: choose requires at least one option")
	}
	if !c.IsInteractive() {
		return nil, ErrNonInteractive
	}
	c.inputMu.Lock()
	defer c.inputMu.Unlock()

	if err := c.writeChoices(prompt, options); err != nil {
		return nil, err
	}
	label := fmt.Sprintf("Choose one or more [1-%d, comma-separated]", len(options))
	for {
		answer, err := c.promptLine(label)
		if err != nil {
			return nil, err
		}
		if selected := parseChoices(answer, options); selected != nil {
			return selected, nil
		}
		if err := c.promptWarning(fmt.Sprintf("Enter numbers from 1 to %d separated by commas.", len(options))); err != nil {
			return nil, err
		}
	}
}

// parseChoices deduplicates by position so separate options may share a label.
func parseChoices(answer string, options []string) []string {
	seen := make(map[int]bool)
	var selected []string
	for part := range strings.SplitSeq(answer, ",") {
		n, err := strconv.Atoi(strings.TrimSpace(part))
		if err != nil || n < 1 || n > len(options) {
			return nil
		}
		if !seen[n] {
			selected = append(selected, options[n-1])
			seen[n] = true
		}
	}
	return selected
}

// writeChoices keeps the visible numbering consistent for single and multiple selections.
func (c *Console) writeChoices(prompt string, options []string) error {
	return c.writePromptOutput(singleLineLayoutText(prompt) + "\n" + c.renderList(options, true))
}

// promptWarning reports output failures so a retry cannot silently wait for more input.
func (c *Console) promptWarning(message string) error {
	return c.writePromptOutput(c.renderSemanticMessage(c.WarnMark(), message))
}

// Pause waits for a line of input and discards the answer. An empty prompt
// uses "Press Enter to continue". Non-interactive consoles return ErrNonInteractive.
func (c *Console) Pause(prompt string) error {
	if prompt == "" {
		prompt = "Press Enter to continue"
	}
	_, err := c.Ask(prompt)
	return err
}

// Ask prompts through the default console.
//
// Example:
//
//	var output bytes.Buffer
//	interactive := true
//	console.SetDefault(console.New(console.Config{
//		Stdin:              strings.NewReader("Ada\n"),
//		Stdout:             &output,
//		InteractiveEnabled: &interactive,
//		Characters: console.Unicode,
//	}))
//	name, err := console.Ask("Name")
//	fmt.Println(strings.TrimSpace(output.String()))
//	// › Name:
//	fmt.Println(name, err)
//	// Ada <nil>
func Ask(prompt string) (string, error) { return Default().Ask(prompt) }

// AskDefault prompts with a default through the default console.
//
// Example:
//
//	var output bytes.Buffer
//	interactive := true
//	console.SetDefault(console.New(console.Config{
//		Stdin:              strings.NewReader("\n"),
//		Stdout:             &output,
//		InteractiveEnabled: &interactive,
//		Characters: console.Unicode,
//	}))
//	environment, err := console.AskDefault("Environment", "production")
//	fmt.Println(strings.TrimSpace(output.String()))
//	// › Environment [production]:
//	fmt.Println(environment, err)
//	// production <nil>
func AskDefault(prompt, defaultValue string) (string, error) {
	return Default().AskDefault(prompt, defaultValue)
}

// AskSecret prompts without echoing input through the default console.
//
// Example:
//
//	var output bytes.Buffer
//	interactive := true
//	console.SetDefault(console.New(console.Config{
//		Stdout:             &output,
//		InteractiveEnabled: &interactive,
//		Characters: console.Unicode,
//		ReadSecret: func() (string, error) {
//			return "token-value", nil
//		},
//	}))
//	secret, err := console.AskSecret("API token")
//	fmt.Println(strings.TrimSpace(output.String()))
//	// › API token:
//	fmt.Println(len(secret), err)
//	// 11 <nil>
func AskSecret(prompt string) (string, error) {
	return Default().AskSecret(prompt)
}

// Confirm asks for confirmation through the default console.
//
// Example:
//
//	var output bytes.Buffer
//	interactive := true
//	console.SetDefault(console.New(console.Config{
//		Stdin:              strings.NewReader("yes\n"),
//		Stdout:             &output,
//		InteractiveEnabled: &interactive,
//		Characters: console.Unicode,
//	}))
//	confirmed, err := console.Confirm("Deploy now", false)
//	fmt.Println(strings.TrimSpace(output.String()))
//	// › Deploy now [y/N]:
//	fmt.Println(confirmed, err)
//	// true <nil>
func Confirm(prompt string, defaultValue bool) (bool, error) {
	return Default().Confirm(prompt, defaultValue)
}

// Choose asks the user to select an option through the default console.
//
// Example:
//
//	var output bytes.Buffer
//	interactive := true
//	console.SetDefault(console.New(console.Config{
//		Stdin:              strings.NewReader("2\n"),
//		Stdout:             &output,
//		InteractiveEnabled: &interactive,
//		Characters: console.Unicode,
//	}))
//	channel, err := console.Choose("Release channel", []string{"stable", "beta"}, 0)
//	fmt.Println(strings.TrimSpace(output.String()))
//	// Release channel
//	// 1. stable
//	// 2. beta
//	// › Choose [1-2, default 1]:
//	fmt.Println(channel, err)
//	// beta <nil>
func Choose(prompt string, options []string, defaultIndex int) (string, error) {
	return Default().Choose(prompt, options, defaultIndex)
}

// ChooseIndex asks the user to select an option index through the default console.
//
// Example:
//
//	var output bytes.Buffer
//	interactive := true
//	console.SetDefault(console.New(console.Config{
//		Stdin:              strings.NewReader("2\n"),
//		Stdout:             &output,
//		InteractiveEnabled: &interactive,
//		Characters: console.Unicode,
//	}))
//	index, err := console.ChooseIndex("Release channel", []string{"stable", "beta"}, 0)
//	fmt.Println(strings.TrimSpace(output.String()))
//	// Release channel
//	// 1. stable
//	// 2. beta
//	// › Choose [1-2, default 1]:
//	fmt.Println(index, err)
//	// 1 <nil>
func ChooseIndex(prompt string, options []string, defaultIndex int) (int, error) {
	return Default().ChooseIndex(prompt, options, defaultIndex)
}

// AskRequired asks for a nonempty value through the default console.
// Checks receive trimmed input and must not prompt on the same console.
// The first error becomes a warning before the question repeats.
//
// Example:
//
//	var output bytes.Buffer
//	interactive := true
//	console.SetDefault(console.New(console.Config{
//		Stdin: strings.NewReader("  api  \n"),
//		Stdout: &output,
//		InteractiveEnabled: &interactive,
//	}))
//	name, err := console.AskRequired("Project name")
//	fmt.Println(name, err)
//	// api <nil>
func AskRequired(prompt string, checks ...func(string) error) (string, error) {
	return Default().AskRequired(prompt, checks...)
}

// ChooseMany asks for comma-separated option numbers through the default console.
// It returns each selected position once, in the order entered.
//
// Example:
//
//	var output bytes.Buffer
//	interactive := true
//	console.SetDefault(console.New(console.Config{
//		Stdin: strings.NewReader("3, 1\n"),
//		Stdout: &output,
//		InteractiveEnabled: &interactive,
//	}))
//	services, err := console.ChooseMany("Services", []string{"API", "Worker", "Scheduler"})
//	fmt.Println(services, err)
//	// [Scheduler API] <nil>
func ChooseMany(prompt string, options []string) ([]string, error) {
	return Default().ChooseMany(prompt, options)
}

// Pause waits for acknowledgment through the default console.
// Pass an empty string for the standard prompt.
//
// Example:
//
//	var output bytes.Buffer
//	interactive := true
//	console.SetDefault(console.New(console.Config{
//		Stdin: strings.NewReader("\n"),
//		Stdout: &output,
//		InteractiveEnabled: &interactive,
//		Characters: console.Unicode,
//	}))
//	if err := console.Pause(""); err != nil {
//		return
//	}
//	fmt.Println(strings.TrimSpace(output.String()))
//	// › Press Enter to continue:
func Pause(prompt string) error {
	return Default().Pause(prompt)
}

// ask serializes a complete prompt session so buffered input cannot be consumed by another caller.
func (c *Console) ask(prompt string, defaultValue *string) (string, error) {
	if !c.IsInteractive() {
		return "", ErrNonInteractive
	}

	c.inputMu.Lock()
	defer c.inputMu.Unlock()

	label := prompt
	if defaultValue != nil {
		label += " [" + *defaultValue + "]"
	}
	answer, err := c.promptLine(label)
	if err != nil {
		return "", err
	}
	if answer == "" && defaultValue != nil {
		return *defaultValue, nil
	}
	return answer, nil
}

// promptLine owns the output session until input returns so messages cannot erase a live prompt.
func (c *Console) promptLine(prompt string) (string, error) {
	c.sessionMu.Lock()
	defer c.sessionMu.Unlock()

	c.transientMu.Lock()
	c.promptActive = true
	c.transientMu.Unlock()
	if err := c.writePrompt(prompt); err != nil {
		return "", errors.Join(err, c.resumeTransient(false))
	}
	answer, lineTerminated, err := c.readPromptLine()
	return answer, errors.Join(err, c.resumeTransient(lineTerminated))
}

// writePrompt renders one prompt without a newline because interactive terminals echo submitted input.
func (c *Console) writePrompt(prompt string) error {
	style := c.renderStyle(c.stdout)
	pointer := style.colorize(ColorCyan, singleLineLayoutText(style.marks.Pointer))
	_, err := c.writeCoordinated(c.stdout, pointer+" "+singleLineLayoutText(prompt)+": ", true)
	return err
}

// writePromptOutput reports prelude and retry output failures instead of silently continuing to read input.
func (c *Console) writePromptOutput(value string) error {
	c.sessionMu.RLock()
	_, err := c.writeCoordinated(c.stdout, value, true)
	c.sessionMu.RUnlock()
	if err == nil {
		return nil
	}
	return errors.Join(err, c.resumeTransient(false))
}

// readPromptLine accepts a final unterminated value while preserving EOF as distinct from an empty line.
func (c *Console) readPromptLine() (string, bool, error) {
	line, err := c.stdin.ReadString('\n')
	line = strings.TrimSpace(strings.TrimSuffix(strings.TrimSuffix(line, "\n"), "\r"))
	if err == nil {
		return line, true, nil
	}
	if errors.Is(err, io.EOF) && line != "" {
		return line, false, nil
	}
	return "", false, err
}

// readTerminalSecret reads a password from a terminal-backed input without weakening to echoed input.
func readTerminalSecret(reader io.Reader) (string, error) {
	descriptor, ok := readerDescriptor(reader)
	if !ok {
		return "", errors.New("console: secret input requires a terminal reader or Config.ReadSecret")
	}
	value, err := term.ReadPassword(descriptor)
	if err != nil {
		return "", err
	}
	return string(value), nil
}
