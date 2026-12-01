package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"kk/systeminfo"
)

func validateNames(names []string, usage string) error {
	if len(names) == 0 {
		return usageError("%s", usage)
	}
	for _, name := range names {
		if strings.TrimSpace(name) == "" || strings.HasPrefix(name, "-") {
			return fmt.Errorf("invalid name %q", name)
		}
	}
	return nil
}

func runCommand(program string, args ...string) error {
	command := exec.Command(program, args...)
	command.Stdin = os.Stdin
	command.Stdout = os.Stdout
	command.Stderr = os.Stderr
	if err := command.Run(); err != nil {
		return fmt.Errorf("%s: %w", program, err)
	}
	return nil
}

// packageCommand builds the package manager invocation for an action. Package
// names are appended only for actions that operate on named packages.
func packageCommand(manager, action string, packages []string) (string, []string, error) {
	program := manager
	var args []string

	switch manager {
	case "apt-get", "apt":
		switch action {
		case "install":
			args = []string{"install", "-y"}
		case "remove":
			args = []string{"remove", "-y"}
		case "purge":
			args = []string{"purge", "-y"}
		case "update": // -up
			args = []string{"update"}
		case "upgrade": // -UP
			args = []string{"upgrade", "-y"}
		case "search":
			program = "apt"
			args = []string{"search"}
		case "info":
			program = "apt"
			args = []string{"show"}
		case "list":
			args = []string{"list", "--installed"}
		case "outdated":
			args = []string{"list", "--upgradable"}
		case "clean":
			args = []string{"clean"}
		case "autoremove":
			args = []string{"autoremove", "-y"}
		default:
			return "", nil, fmt.Errorf("unsupported package action %q for %s", action, manager)
		}
	case "dnf", "yum":
		switch action {
		case "install":
			args = []string{"install", "-y"}
		case "remove", "purge": // dnf не имеет purge, используем remove
			args = []string{"remove", "-y"}
		case "update": // -up
			// Явно refresh, чтобы обновить кэш, если нужно
			args = []string{"refresh"}
		case "upgrade": // -UP
			args = []string{"update", "-y"}
		case "search":
			args = []string{"search"}
		case "info":
			args = []string{"info"}
		case "list":
			args = []string{"list", "installed"}
		case "outdated":
			args = []string{"list", "upgrades"}
		case "clean":
			args = []string{"clean", "all"}
		case "autoremove":
			args = []string{"autoremove", "-y"}
		default:
			return "", nil, fmt.Errorf("unsupported package action %q for %s", action, manager)
		}
	case "pacman":
		switch action {
		case "install":
			args = []string{"-S", "--needed", "--noconfirm"}
		case "remove":
			args = []string{"-R", "--noconfirm"}
		case "purge":
			args = []string{"-Rns", "--noconfirm"}
		case "update": // -up: pacman has no safe standalone index refresh
			args = []string{"-Syu", "--noconfirm"}
		case "upgrade": // -UP
			args = []string{"-Syu", "--noconfirm"}
		case "search":
			args = []string{"-Ss"}
		case "info":
			args = []string{"-Si"}
		case "list":
			args = []string{"-Q"}
		case "outdated":
			args = []string{"-Qu"}
		case "clean":
			args = []string{"-Sc", "--noconfirm"}
		case "autoremove":
			return "", nil, fmt.Errorf("pacman has no autoremove action: use \"kk -r\" for explicit packages")
		default:
			return "", nil, fmt.Errorf("unsupported package action %q for pacman", action)
		}
	case "xbps-install":
		switch action {
		case "install":
			args = []string{"-y"}
		case "remove":
			args = []string{"-r", "-y"}
		case "purge":
			args = []string{"-R", "-y"}
		case "update":
			args = []string{"-S"}
		case "upgrade":
			args = []string{"-Su", "-y"}
		case "search":
			program = "xbps-query"
			args = []string{"-Rs"}
		case "info":
			program = "xbps-query"
			args = []string{"-R"}
		case "list":
			program = "xbps-query"
			args = []string{"-l"}
		case "outdated":
			program = "xbps-install"
			args = []string{"-un"}
		case "clean":
			program = "xbps-remove"
			args = []string{"-O"}
		case "autoremove":
			program = "xbps-remove"
			args = []string{"-o", "-y"}
		default:
			return "", nil, fmt.Errorf("unsupported package action %q for xbps-install", action)
		}
	default:
		return "", nil, fmt.Errorf("unsupported package manager %q", manager)
	}

	if !actionUsesPackages(action) {
		return program, args, nil
	}
	return program, append(args, packages...), nil
}

// actionUsesPackages reports whether an action accepts package names.
func actionUsesPackages(action string) bool {
	switch action {
	case "install", "remove", "purge", "search", "info":
		return true
	default:
		return false
	}
}

// detectManager returns the detected native package manager or an error when
// the system has none of the supported managers.
func detectManager() (string, error) {
	info, err := systeminfo.Detect()
	if err != nil {
		return "", fmt.Errorf("detect system: %w", err)
	}
	if info.PackageManager == "" {
		return "", fmt.Errorf("no supported package manager found")
	}
	return info.PackageManager, nil
}

// runPackageAction runs a package-manager action that needs no package names.
func runPackageAction(action, usage string, args []string) error {
	if err := rejectArgs(args, usage); err != nil {
		return err
	}
	manager, err := detectManager()
	if err != nil {
		return err
	}
	program, commandArgs, err := packageCommand(manager, action, nil)
	if err != nil {
		return err
	}
	return runCommand(program, commandArgs...)
}
