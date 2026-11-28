package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

const installerURL = "https://raw.githubusercontent.com/Asterlenist/kk/main/install.py"

// Update downloads the project installer and runs it to replace the installed
// kk binary.
func Update(args []string) error {
	if err := rejectArgs(args, "usage: kk update"); err != nil {
		return err
	}
	for _, program := range []string{"curl", "sudo", "python3"} {
		if _, err := exec.LookPath(program); err != nil {
			return fmt.Errorf("%s is required to update kk", program)
		}
	}

	tempDir, err := os.MkdirTemp("", "kk-update-")
	if err != nil {
		return fmt.Errorf("create temporary directory: %w", err)
	}
	defer os.RemoveAll(tempDir)
	script := filepath.Join(tempDir, "install.py")

	download := exec.Command("curl", "-fsSL", installerURL, "-o", script)
	download.Stdout = os.Stdout
	download.Stderr = os.Stderr
	if err := download.Run(); err != nil {
		return fmt.Errorf("download installer: %w", err)
	}

	install := exec.Command("sudo", "python3", script)
	install.Stdin = os.Stdin
	install.Stdout = os.Stdout
	install.Stderr = os.Stderr
	if err := install.Run(); err != nil {
		return fmt.Errorf("run installer: %w", err)
	}
	return nil
}

// Version prints the kk and Go versions.
func VersionInfoCmd(args []string) error {
	if err := rejectArgs(args, "usage: kk version"); err != nil {
		return err
	}
	fmt.Print(VersionInfo())
	return nil
}
