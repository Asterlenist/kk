package cmd

import (
	"fmt"
	"net"
	"os/exec"
	"runtime"
	"time"

	"kk/internal/config"
	"kk/internal/sysinfo"
	"kk/systeminfo"
)

// Doctor runs environment checks and reports each result. It returns an error
// when a critical check fails.
func Doctor(args []string) error {
	if err := rejectArgs(args, "usage: kk doctor"); err != nil {
		return err
	}

	type check struct {
		name     string
		critical bool
		run      func() (bool, string)
	}
	checks := []check{
		{"Operating system", true, func() (bool, string) {
			if runtime.GOOS == "linux" {
				return true, "Linux"
			}
			return false, runtime.GOOS + " (only Linux is fully supported)"
		}},
		{"Package manager", true, func() (bool, string) {
			info, err := systeminfo.Detect()
			if err != nil {
				return false, err.Error()
			}
			if info.PackageManager == "" {
				return false, "none of apt, dnf/yum, pacman, or xbps was found"
			}
			return true, info.PackageManager
		}},
		{"Init system", false, func() (bool, string) {
			if detectInit() == initRunit {
				if _, err := exec.LookPath("runsvdir"); err != nil {
					return false, "runit detected but runsvdir not found"
				}
				return true, "runit"
			}
			return checkProgram("systemctl", "systemctl not found")()
		}},
		{"sudo", false, checkProgram("sudo", "sudo not found")},
		{"flatpak", false, checkProgram("flatpak", "flatpak not found (optional)")},
		{"Config file", true, func() (bool, string) {
			if _, err := config.Load(); err != nil {
				return false, err.Error()
			}
			path, err := config.ConfigPath()
			if err != nil {
				return false, err.Error()
			}
			return true, path
		}},
		{"Internet access", false, func() (bool, string) {
			conn, err := net.DialTimeout("tcp", "1.1.1.1:53", 2*time.Second)
			if err != nil {
				return false, "no connection to 1.1.1.1:53"
			}
			conn.Close()
			return true, "reachable"
		}},
		{"Free disk space", false, func() (bool, string) {
			stats, err := sysinfo.Collect()
			if err != nil {
				return false, err.Error()
			}
			disk := stats.RootDisk
			if disk.Total == 0 {
				return true, "not available on this platform"
			}
			free := percent(disk.Free, disk.Total)
			return free >= 5, fmt.Sprintf("%.0f%% free on /", free)
		}},
	}

	failed := 0
	for _, c := range checks {
		ok, detail := c.run()
		switch {
		case ok:
			Success("%s: %s", c.name, detail)
		case c.critical:
			failed++
			Error("%s: %s", c.name, detail)
		default:
			Warning("%s: %s", c.name, detail)
		}
	}

	if failed > 0 {
		return fmt.Errorf("%d critical check(s) failed", failed)
	}
	return nil
}

// checkProgram reports whether a program is available on PATH.
func checkProgram(program, missing string) func() (bool, string) {
	return func() (bool, string) {
		if _, err := exec.LookPath(program); err != nil {
			return false, missing
		}
		return true, "found"
	}
}
