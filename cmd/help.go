package cmd

import (
	"fmt"
	"strings"
)

// Version is the released version of kk.
const Version = "0.3.0"

// commandHelp describes one documented command. It drives the help text, the
// per-command help, and the shell completion scripts so they stay in sync.
type commandHelp struct {
	Group       string
	Name        string
	Usage       string
	Description string
}

var commands = []commandHelp{
	{"Package management", "-i", "kk -i <package> [package...]", "Installs packages"},
	{"Package management", "-s", "kk -s <query> [query...]", "Searches for packages"},
	{"Package management", "-up", "kk -up", "Updates the package index"},
	{"Package management", "-UP", "kk -UP", "Upgrades installed packages"},
	{"Package management", "-r", "kk -r <package> [package...]", "Removes packages"},
	{"Package management", "-R", "kk -R <package> [package...]", "Purges packages and configuration"},
	{"Package management", "-fi", "kk -fi <app-id> [app-id...]", "Installs apps from Flathub"},
	{"Package management", "pkg-info", "kk pkg-info <package> [package...]", "Shows package details"},
	{"Package management", "list", "kk list", "Lists installed packages"},
	{"Package management", "outdated", "kk outdated", "Lists upgradable packages"},
	{"Package management", "clean", "kk clean", "Cleans the package cache"},
	{"Package management", "autoremove", "kk autoremove", "Removes unused dependencies"},

	{"Flathub", "flatpak-list", "kk flatpak-list", "Lists installed Flatpak applications"},
	{"Flathub", "flatpak-remove", "kk flatpak-remove <app-id> [app-id...]", "Removes Flatpak applications"},
	{"Flathub", "flatpak-update", "kk flatpak-update [app-id...]", "Updates Flatpak applications"},

	{"System management", "-Sa", "kk -Sa <service> [service...]", "Enables and starts services (systemd or runit)"},
	{"System management", "-Sr", "kk -Sr <service> [service...]", "Disables and stops services (systemd or runit)"},
	{"System management", "services", "kk services", "Shows active services"},
	{"System management", "services-status", "kk services-status <service> [service...]", "Shows the status of services"},
	{"System management", "services-restart", "kk services-restart <service> [service...]", "Restarts services"},
	{"System management", "services-enable", "kk services-enable <service> [service...]", "Enables services without starting them"},
	{"System management", "services-disable", "kk services-disable <service> [service...]", "Disables services without stopping them"},
	{"System management", "services-logs", "kk services-logs <service>", "Shows recent service logs"},

	{"Host information", "info", "kk info", "Shows host, kernel, memory, and disk data"},
	{"Host information", "memory", "kk memory", "Shows memory usage"},
	{"Host information", "disk", "kk disk", "Shows root filesystem usage"},
	{"Host information", "uptime", "kk uptime", "Shows uptime and load average"},
	{"Host information", "ports", "kk ports", "Shows listening TCP/UDP ports"},

	{"General", "system", "kk system", "Displays OS and package manager information"},
	{"General", "history", "kk history [-n <count>] [--all] [--clear]", "Shows or clears the command history"},
	{"General", "config", "kk config", "Shows the config file location and contents"},
	{"General", "completion", "kk completion <bash|zsh|fish>", "Prints a shell completion script"},
	{"General", "update", "kk update", "Updates kk to the latest version"},
	{"General", "version", "kk version", "Shows kk and Go versions"},
	{"General", "doctor", "kk doctor", "Checks the system"},
	{"General", "help", "kk help", "Shows this help"},
}

// commandNames lists the documented command names in display order.
var commandNames = func() []string {
	names := make([]string, 0, len(commands))
	for _, command := range commands {
		names = append(names, command.Name)
	}
	return names
}()

// Help returns the command summary printed by "kk help".
func Help() string {
	var builder strings.Builder
	builder.WriteString("Usage: kk <command> [args]\n")
	builder.WriteString("Run \"kk <command> --help\" for details about a command.\n")

	group := ""
	for _, command := range commands {
		if command.Group != group {
			group = command.Group
			fmt.Fprintf(&builder, "\n%s:\n", group)
		}
		fmt.Fprintf(&builder, "  %-34s %s\n", command.Usage, command.Description)
	}
	return builder.String()
}

// CommandHelp returns the detailed help text for a command. The second result
// is false when the command is unknown.
func CommandHelp(name string) (string, bool) {
	for _, command := range commands {
		if command.Name != name {
			continue
		}
		var builder strings.Builder
		fmt.Fprintf(&builder, "%s\n\n", command.Description)
		fmt.Fprintf(&builder, "Usage: %s\n", command.Usage)
		if notes := commandNotes[command.Name]; notes != "" {
			fmt.Fprintf(&builder, "\n%s\n", notes)
		}
		return builder.String(), true
	}
	return "", false
}

// commandNotes holds extra guidance shown by per-command help.
var commandNotes = map[string]string{
	"-up":            "On pacman systems this performs a full system synchronization and upgrade,\nas Arch Linux does not support a safe standalone package-index refresh.",
	"-UP":            "On pacman systems this performs a full system synchronization and upgrade.",
	"-R":             "DNF/YUM have no purge action and fall back to remove.",
	"autoremove":     "On pacman systems kk removes orphaned dependencies reported by \"pacman -Qdtq\".",
	"-Sa":            "Requires systemd or runit (Void Linux). Enables and starts the services immediately.",
	"-Sr":            "Requires systemd or runit (Void Linux). Stops and disables the services but keeps their files.",
	"services-logs":  "Prints the last 50 journal (systemd) or runsv log (runit) lines for the service.",
	"history":        "Prints the newest entries first. --clear deletes the history file.",
	"completion":     "Prints a script for bash, zsh, or fish. Source it from your shell configuration.",
	"doctor":         "Critical failures make the command exit with a non-zero status.",
	"update":         "Downloads the project installer and runs it to replace the installed binary.",
	"flatpak-update": "With no arguments every installed application is updated.",
	"pkg-info":       "Uses \"apt show\", \"dnf info\", \"pacman -Si\", or \"xbps-query -R\".",
}

// VersionInfo returns the version summary printed by "kk version".
func VersionInfo() string {
	return fmt.Sprintf("kk %s (built with %s)\n", Version, goVersion())
}
