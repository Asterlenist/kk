package cmd

import (
	"fmt"
	"runtime"
	"strings"
)

// Services lists running systemd services.
func Services(args []string) error {
	if runtime.GOOS != "linux" {
		return fmt.Errorf("services are supported only on Linux")
	}
	if err := rejectArgs(args, "usage: kk services"); err != nil {
		return err
	}
	return runCommand(
		"systemctl",
		"list-units",
		"--type=service",
		"--state=running",
		"--no-legend",
		"--no-pager",
	)
}

// ServicesStatus shows the status of each service.
func ServicesStatus(args []string) error {
	if err := requireServices(args, "usage: kk services-status <service> [service...]"); err != nil {
		return err
	}
	return runCommand("systemctl", append([]string{"status", "--no-pager"}, args...)...)
}

// ServicesRestart restarts each service.
func ServicesRestart(args []string) error {
	if err := requireServices(args, "usage: kk services-restart <service> [service...]"); err != nil {
		return err
	}
	return runCommand("systemctl", append([]string{"restart"}, args...)...)
}

// ServicesEnable enables services without starting them.
func ServicesEnable(args []string) error {
	if err := requireServices(args, "usage: kk services-enable <service> [service...]"); err != nil {
		return err
	}
	return runCommand("systemctl", append([]string{"enable"}, args...)...)
}

// ServicesDisable disables services without stopping them.
func ServicesDisable(args []string) error {
	if err := requireServices(args, "usage: kk services-disable <service> [service...]"); err != nil {
		return err
	}
	return runCommand("systemctl", append([]string{"disable"}, args...)...)
}

// ServicesLogs prints recent journal entries for a service.
func ServicesLogs(args []string) error {
	if len(args) != 1 {
		return usageError("usage: kk services-logs <service>")
	}
	service := args[0]
	if err := validateServiceName(service); err != nil {
		return err
	}
	return runCommand("journalctl", "-u", service, "-n", "50", "--no-pager")
}

// ServiceAdd enables and starts systemd services immediately.
func ServiceAdd(args []string) error {
	if err := requireServices(args, "usage: kk -Sa <service> [service...]"); err != nil {
		return err
	}
	return runCommand("systemctl", append([]string{"enable", "--now"}, args...)...)
}

// ServiceRemove stops and disables systemd services.
func ServiceRemove(args []string) error {
	if err := requireServices(args, "usage: kk -Sr <service> [service...]"); err != nil {
		return err
	}
	return runCommand("systemctl", append([]string{"disable", "--now"}, args...)...)
}

// requireServices validates the platform and the service names.
func requireServices(args []string, usage string) error {
	if runtime.GOOS != "linux" {
		return fmt.Errorf("systemd service commands are supported only on Linux")
	}
	if len(args) == 0 {
		return usageError("%s", usage)
	}
	for _, service := range args {
		if err := validateServiceName(service); err != nil {
			return err
		}
	}
	return nil
}

func validateServiceName(service string) error {
	if strings.TrimSpace(service) == "" || strings.HasPrefix(service, "-") {
		return fmt.Errorf("invalid service name %q", service)
	}
	return nil
}
