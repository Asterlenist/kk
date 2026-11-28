package cmd

import (
	"fmt"
	"os"
)

const (
	Reset  = "\033[0m"
	Red    = "\033[31m"
	Green  = "\033[32m"
	Yellow = "\033[33m"
	Blue   = "\033[34m"
	Purple = "\033[35m"
	Cyan   = "\033[36m"
	Gray   = "\033[90m"
	Bold   = "\033[1m"
)

// colorEnabled is false when stdout is not a terminal or NO_COLOR is set.
var colorEnabled = detectColor()

func detectColor() bool {
	if os.Getenv("NO_COLOR") != "" {
		return false
	}
	if os.Getenv("TERM") == "dumb" {
		return false
	}
	return isTerminal(os.Stdout)
}

func isTerminal(file *os.File) bool {
	info, err := file.Stat()
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeCharDevice != 0
}

func paint(color, prefix, message string, args ...any) string {
	text := prefix + fmt.Sprintf(message, args...)
	if !colorEnabled {
		return text
	}
	return color + text + Reset
}

// bold returns text wrapped in bold when color output is enabled.
func bold(text string) string {
	if !colorEnabled {
		return text
	}
	return Bold + text + Reset
}

// Success prints a green confirmation line.
func Success(message string, args ...any) {
	fmt.Println(paint(Green, "✓ ", message, args...))
}

// Error prints a red error line to stderr.
func Error(message string, args ...any) {
	fmt.Fprintln(os.Stderr, paint(Red, "✗ ", message, args...))
}

// Warning prints a yellow warning line.
func Warning(message string, args ...any) {
	fmt.Println(paint(Yellow, "! ", message, args...))
}

// Info prints a cyan informational line.
func Info(message string, args ...any) {
	fmt.Println(paint(Cyan, "i ", message, args...))
}
