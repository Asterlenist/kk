package cmd

import (
	"fmt"
	"os"
	"strconv"

	"kk/internal/config"
	"kk/internal/history"
)

const historyUsage = "usage: kk history [-n <count>] [--all] [--clear]"

// History prints the most recent command history entries, newest first.
// With --clear it deletes the history file instead.
func History(args []string) error {
	limit := 20
	clear := false
	for i := 0; i < len(args); i++ {
		switch arg := args[i]; {
		case arg == "--clear":
			clear = true
		case arg == "--all":
			limit = 0
		case arg == "-n":
			i++
			if i >= len(args) {
				return usageError("%s", historyUsage)
			}
			value, err := strconv.Atoi(args[i])
			if err != nil || value < 1 {
				return usageError("invalid entry count %q", args[i])
			}
			limit = value
		default:
			return usageError("%s", historyUsage)
		}
	}

	cfg, err := config.Load()
	if err != nil {
		return err
	}
	path := cfg.Logging.Path

	if clear {
		if err := history.Clear(path); err != nil {
			return err
		}
		Success("Command history cleared")
		return nil
	}

	entries, err := history.Read(path, limit)
	if err != nil {
		return err
	}
	if len(entries) == 0 {
		Info("No command history recorded")
		return nil
	}
	for _, entry := range entries {
		status := paint(Green, "ok  ", "")
		if entry.Status != "success" {
			status = paint(Red, "fail", "")
		}
		fmt.Printf("%s  %s  %s\n", status, entry.Timestamp, entry.Command)
		if entry.Error != "" {
			fmt.Printf("      %s\n", entry.Error)
		}
	}
	return nil
}

// Config prints the config file location and its contents.
func Config(args []string) error {
	if err := rejectArgs(args, "usage: kk config"); err != nil {
		return err
	}
	path, err := config.ConfigPath()
	if err != nil {
		return err
	}
	// Load creates the default file on first use.
	if _, err := config.Load(); err != nil {
		return err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read config %q: %w", path, err)
	}
	fmt.Println(bold(path))
	fmt.Print(string(data))
	return nil
}
