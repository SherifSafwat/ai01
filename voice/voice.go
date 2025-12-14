package voice

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// Command represents a voice command
type Command struct {
	Text   string
	Action func() error
}

// Listener handles voice commands
type Listener struct {
	commands map[string]func() error
}

// NewListener creates a new voice command listener
func NewListener() *Listener {
	return &Listener{
		commands: make(map[string]func() error),
	}
}

// RegisterCommand registers a new voice command
func (l *Listener) RegisterCommand(text string, action func() error) {
	l.commands[strings.ToLower(text)] = action
}

// Listen starts listening for voice commands (simulated via text input)
func (l *Listener) Listen() error {
	fmt.Println("Voice Command Listener started. Type commands (or 'exit' to quit):")

	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		input := strings.ToLower(strings.TrimSpace(scanner.Text()))

		if input == "exit" || input == "quit" {
			fmt.Println("Stopping voice listener...")
			return nil
		}

		if action, found := l.commands[input]; found {
			if err := action(); err != nil {
				fmt.Printf("Error executing command: %v\n", err)
			}
		} else {
			fmt.Printf("Unknown command: %s\n", input)
			l.showAvailableCommands()
		}
	}

	return scanner.Err()
}

// showAvailableCommands displays all registered commands
func (l *Listener) showAvailableCommands() {
	fmt.Println("Available commands:")
	for cmd := range l.commands {
		fmt.Printf("  - %s\n", cmd)
	}
}
