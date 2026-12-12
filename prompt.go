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

// Ask returns one line of input with surrounding whitespace removed.
//
// Example:
//
//	name, err := console.Ask("Name")
//	if err != nil {
//		return
//	}
//	// › Name: Ada
//	console.Infof("Hello, %s", name)
//	// · Hello, Ada
func Ask(prompt string) (string, error) { return Default().Ask(prompt) }

// AskDefault returns the default value when the user presses Enter on an empty line.
//
// Example:
//
//	environment, err := console.AskDefault("Environment", "production")
//	if err != nil {
//		return
//	}
//	// › Environment [production]:
//	console.Infof("Target: %s", environment)
//	// · Target: production
func AskDefault(prompt, defaultValue string) (string, error) {
	return Default().AskDefault(prompt, defaultValue)
}

// AskSecret reads a value without echoing it to the terminal.
//
// Example:
//
//	token, err := console.AskSecret("API token")
//	if err != nil {
//		return
//	}
//	// › API token:
//	if token != "" {
//		console.Success("Token received")
//	}
//	// ✔ Token received
func AskSecret(prompt string) (string, error) {
	return Default().AskSecret(prompt)
}

// Confirm asks a yes or no question. Press Enter to accept the default shown in uppercase.
//
// Example:
//
//	confirmed, err := console.Confirm("Deploy now", false)
//	if err != nil {
//		return
//	}
//	// › Deploy now [y/N]: yes
//	if confirmed {
//		console.Action("Deploying")
//	}
//	// · Deploying
func Confirm(prompt string, defaultValue bool) (bool, error) {
	return Default().Confirm(prompt, defaultValue)
}

// Choose returns the selected value. Pass -1 to require an explicit choice.
//
// Example:
//
//	channel, err := console.Choose("Release channel", []string{"stable", "beta"}, 0)
//	if err != nil {
//		return
//	}
//	// Release channel
//	// 1. stable
//	// 2. beta
//	// › Choose [1-2, default 1]: 2
//	console.Infof("Channel: %s", channel)
//	// · Channel: beta
func Choose(prompt string, options []string, defaultIndex int) (string, error) {
	return Default().Choose(prompt, options, defaultIndex)
}

// ChooseIndex returns the zero-based position of the selected option.
//
// Example:
//
//	index, err := console.ChooseIndex("Release channel", []string{"stable", "beta"}, 0)
//	if err != nil {
//		return
//	}
//	// Release channel
//	// 1. stable
//	// 2. beta
//	// › Choose [1-2, default 1]: 2
//	fmt.Println(index)
//	// 1
func ChooseIndex(prompt string, options []string, defaultIndex int) (int, error) {
	return Default().ChooseIndex(prompt, options, defaultIndex)
}

// AskRequired asks for a nonempty value through the default console.
// Checks receive trimmed input and must not prompt on the same console.
// The first error becomes a warning before the question repeats.
//
// Example:
//
//	name, err := console.AskRequired("Project name")
//	if err != nil {
//		return
//	}
//	// › Project name:
//	// ! Enter a value.
//	// › Project name: storefront
//	console.Infof("Project: %s", name)
//	// · Project: storefront
func AskRequired(prompt string, checks ...func(string) error) (string, error) {
	return Default().AskRequired(prompt, checks...)
}

// ChooseMany accepts comma-separated option numbers and returns the selected values
// in input order. Repeated numbers count once.
//
// Example:
//
//	services, err := console.ChooseMany("Services", []string{"API", "Worker", "Scheduler"})
//	if err != nil {
//		return
//	}
//	// Services
//	// 1. API
//	// 2. Worker
//	// 3. Scheduler
//	// › Choose one or more [1-3, comma-separated]: 3, 1, 3
//	fmt.Println(services)
//	// [Scheduler API]
func ChooseMany(prompt string, options []string) ([]string, error) {
	return Default().ChooseMany(prompt, options)
}

// Pause waits for Enter and discards any text on the line.
// Pass an empty string for the standard prompt.
//
// Example:
//
//	if err := console.Pause(""); err != nil {
//		return
//	}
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
