package cmd

import "os/exec"

// FlatpakInstall installs application IDs from the Flathub remote.
func FlatpakInstall(args []string) error {
	if err := validateNames(args, "usage: kk -fi <app-id> [app-id...]"); err != nil {
		return err
	}
	commandArgs := append([]string{"install", "--noninteractive", "flathub"}, args...)
	return runCommand("flatpak", commandArgs...)
}

// FlatpakList lists installed Flatpak applications.
func FlatpakList(args []string) error {
	if err := rejectArgs(args, "usage: kk flatpak-list"); err != nil {
		return err
	}
	return runCommand("flatpak", "list", "--app", "--columns=application,version,branch,origin")
}

// FlatpakRemove uninstalls Flatpak applications.
func FlatpakRemove(args []string) error {
	if err := validateNames(args, "usage: kk flatpak-remove <app-id> [app-id...]"); err != nil {
		return err
	}
	commandArgs := append([]string{"uninstall", "--noninteractive"}, args...)
	return runCommand("flatpak", commandArgs...)
}

// FlatpakUpdate updates installed Flatpak applications. With application IDs it
// updates only those applications.
func FlatpakUpdate(args []string) error {
	if len(args) > 0 {
		if err := validateNames(args, "usage: kk flatpak-update [app-id...]"); err != nil {
			return err
		}
	}
	commandArgs := append([]string{"update", "--noninteractive"}, args...)
	return runCommand("flatpak", commandArgs...)
}

// FlatpakAvailable reports whether the flatpak executable is installed.
func FlatpakAvailable() bool {
	_, err := exec.LookPath("flatpak")
	return err == nil
}
