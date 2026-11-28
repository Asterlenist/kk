package cmd

import (
	"fmt"
	"runtime"

	"kk/internal/sysinfo"
	"kk/systeminfo"
)

// SystemInfo prints the operating system, distribution, kernel, architecture,
// and the detected native package manager.
func SystemInfo(args []string) error {
	if err := rejectArgs(args, "usage: kk system"); err != nil {
		return err
	}
	info, err := systeminfo.Detect()
	if err != nil {
		return err
	}

	fmt.Println("Operating system:", info.OS)
	if info.Distribution != "" {
		fmt.Println("Distribution:", info.Distribution)
	}
	if info.Version != "" {
		fmt.Println("Version:", info.Version)
	}
	fmt.Println("Architecture:", runtime.GOARCH)
	if stats, err := sysinfo.Collect(); err == nil {
		if stats.Kernel != "" {
			fmt.Println("Kernel:", stats.Kernel)
		}
		fmt.Println("CPUs:", stats.CPUs)
	}
	if info.PackageManager == "" {
		fmt.Println("Package manager: not found")
	} else {
		fmt.Println("Package manager:", info.PackageManager)
	}
	return nil
}
