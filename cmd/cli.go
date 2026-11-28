package cmd

import (
	"errors"
	"fmt"
	"os"
	"strings"
)

// UsageError reports invalid command-line usage. The CLI maps it to exit code 2.
type UsageError struct {
	Message string
}

func (e *UsageError) Error() string { return e.Message }

// IsUsageError reports whether err was caused by invalid command-line usage.
func IsUsageError(err error) bool {
	var usage *UsageError
	return errors.As(err, &usage)
}

func usageError(format string, args ...any) error {
	return &UsageError{Message: fmt.Sprintf(format, args...)}
}

// requireArgs returns a usage error when no positional arguments were given.
func requireArgs(args []string, usage string) error {
	if len(args) == 0 {
		return usageError("%s", usage)
	}
	return nil
}

// rejectArgs returns a usage error when arguments were given.
func rejectArgs(args []string, usage string) error {
	if len(args) > 0 {
		return usageError("%s", usage)
	}
	return nil
}

// isRoot reports whether the process runs with administrative privileges.
func isRoot() bool {
	return os.Getuid() == 0
}

// requireRoot refuses to continue unless the process is privileged.
func requireRoot() error {
	if !isRoot() {
		return fmt.Errorf("this command must be run as root: use sudo or switch to the root user")
	}
	return nil
}

// splitFlags separates leading flags from positional arguments.
func splitFlags(args []string) (flags []string, positional []string) {
	for _, arg := range args {
		if strings.HasPrefix(arg, "-") && arg != "-" {
			flags = append(flags, arg)
			continue
		}
		positional = append(positional, arg)
	}
	return flags, positional
}
