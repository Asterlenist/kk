package cmd

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// PkgInfo shows package details for each requested package.
func PkgInfo(args []string) error {
	if err := validateNames(args, "usage: kk pkg-info <package> [package...]"); err != nil {
		return err
	}
	manager, err := detectManager()
	if err != nil {
		return err
	}
	program, commandArgs, err := packageCommand(manager, "info", args)
	if err != nil {
		return err
	}
	return runCommand(program, commandArgs...)
}

// PkgList lists installed packages.
func PkgList(args []string) error {
	return runPackageAction("list", "usage: kk list", args)
}

// PkgOutdated lists packages with available upgrades.
func PkgOutdated(args []string) error {
	return runPackageAction("outdated", "usage: kk outdated", args)
}

// PkgClean clears the package manager cache.
func PkgClean(args []string) error {
	return runPackageAction("clean", "usage: kk clean", args)
}

// PkgAutoremove removes dependencies that are no longer needed.
func PkgAutoremove(args []string) error {
	if err := rejectArgs(args, "usage: kk autoremove"); err != nil {
		return err
	}
	manager, err := detectManager()
	if err != nil {
		return err
	}
	if manager == "pacman" {
		return pacmanAutoremove()
	}
	program, commandArgs, err := packageCommand(manager, "autoremove", nil)
	if err != nil {
		return err
	}
	return runCommand(program, commandArgs...)
}

// pacmanAutoremove removes packages installed as dependencies that nothing
// requires any more. pacman has no single command for this, so kk queries the
// orphan list first and only invokes the removal when it is non-empty.
func pacmanAutoremove() error {
	query := exec.Command("pacman", "-Qdtq")
	query.Stderr = os.Stderr
	out, err := query.Output()
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) && len(strings.TrimSpace(string(out))) == 0 {
			Info("No orphaned packages found")
			return nil
		}
		return fmt.Errorf("pacman -Qdtq: %w", err)
	}
	orphans := strings.Fields(string(out))
	if len(orphans) == 0 {
		Info("No orphaned packages found")
		return nil
	}
	commandArgs := append([]string{"-Rns", "--noconfirm"}, orphans...)
	return runCommand("pacman", commandArgs...)
}

// PkgSearch searches for packages matching every query argument.
func PkgSearch(args []string) error {
	if err := validateNames(args, "usage: kk -s <query> [query...]"); err != nil {
		return err
	}
	manager, err := detectManager()
	if err != nil {
		return err
	}
	program, commandArgs, err := packageCommand(manager, "search", args)
	if err != nil {
		return err
	}
	return runCommand(program, commandArgs...)
}

// PkgRemove removes packages.
func PkgRemove(args []string) error {
	if err := validateNames(args, "usage: kk -r <package> [package...]"); err != nil {
		return err
	}
	manager, err := detectManager()
	if err != nil {
		return err
	}
	program, commandArgs, err := packageCommand(manager, "remove", args)
	if err != nil {
		return err
	}
	return runCommand(program, commandArgs...)
}

// PkgPurge removes packages together with their configuration.
func PkgPurge(args []string) error {
	if err := validateNames(args, "usage: kk -R <package> [package...]"); err != nil {
		return err
	}
	manager, err := detectManager()
	if err != nil {
		return err
	}
	program, commandArgs, err := packageCommand(manager, "purge", args)
	if err != nil {
		return err
	}
	return runCommand(program, commandArgs...)
}

// PkgUpdate refreshes package metadata.
func PkgUpdate(args []string) error {
	if err := rejectArgs(args, "usage: kk -up"); err != nil {
		return err
	}
	manager, err := detectManager()
	if err != nil {
		return err
	}
	program, commandArgs, err := packageCommand(manager, "update", nil)
	if err != nil {
		return err
	}
	return runCommand(program, commandArgs...)
}

// PkgUpgrade upgrades installed packages.
func PkgUpgrade(args []string) error {
	return runPackageAction("upgrade", "usage: kk -UP", args)
}
