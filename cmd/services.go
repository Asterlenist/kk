package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

// serviceInit describes how to manage services on the detected init system.
type serviceInit int

const (
	initSystemd serviceInit = iota
	initRunit
)

// detectInit picks runit when its control programs are installed, otherwise
// falls back to systemd.
func detectInit() serviceInit {
	if _, err := exec.LookPath("sv"); err == nil {
		if _, err := exec.LookPath("runsvdir"); err == nil {
			return initRunit
		}
	}
	if _, err := os.Stat("/run/runit"); err == nil {
		return initRunit
	}
	return initSystemd
}

// Services lists running services.
func Services(args []string) error {
	if runtime.GOOS != "linux" {
		return fmt.Errorf("services are supported only on Linux")
	}
	if err := rejectArgs(args, "usage: kk services"); err != nil {
		return err
	}
	if detectInit() == initRunit {
		return runitList()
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
	if detectInit() == initRunit {
		return runitApply("status", args)
	}
	return runCommand("systemctl", append([]string{"status", "--no-pager"}, args...)...)
}

// ServicesRestart restarts each service.
func ServicesRestart(args []string) error {
	if err := requireServices(args, "usage: kk services-restart <service> [service...]"); err != nil {
		return err
	}
	if detectInit() == initRunit {
		return runCommand("sv", append([]string{"restart"}, args...)...)
	}
	return runCommand("systemctl", append([]string{"restart"}, args...)...)
}

// ServicesEnable enables services without starting them.
func ServicesEnable(args []string) error {
	if err := requireServices(args, "usage: kk services-enable <service> [service...]"); err != nil {
		return err
	}
	if detectInit() == initRunit {
		return runitLink(args, true)
	}
	return runCommand("systemctl", append([]string{"enable"}, args...)...)
}

// ServicesDisable disables services without stopping them.
func ServicesDisable(args []string) error {
	if err := requireServices(args, "usage: kk services-disable <service> [service...]"); err != nil {
		return err
	}
	if detectInit() == initRunit {
		return runitLink(args, false)
	}
	return runCommand("systemctl", append([]string{"disable"}, args...)...)
}

// ServicesLogs prints recent log entries for a service.
func ServicesLogs(args []string) error {
	if len(args) != 1 {
		return usageError("usage: kk services-logs <service>")
	}
	service := args[0]
	if err := validateServiceName(service); err != nil {
		return err
	}
	if detectInit() == initRunit {
		if _, err := exec.LookPath("tail"); err != nil {
			return fmt.Errorf("tail is required for runit logs")
		}
		return runCommand("tail", "-n", "50", runitLogPath(service))
	}
	return runCommand("journalctl", "-u", service, "-n", "50", "--no-pager")
}

// ServiceAdd enables and starts services immediately.
func ServiceAdd(args []string) error {
	if err := requireServices(args, "usage: kk -Sa <service> [service...]"); err != nil {
		return err
	}
	if detectInit() == initRunit {
		if err := runitLink(args, true); err != nil {
			return err
		}
		return runCommand("sv", append([]string{"up"}, args...)...)
	}
	return runCommand("systemctl", append([]string{"enable", "--now"}, args...)...)
}

// ServiceRemove stops and disables services.
func ServiceRemove(args []string) error {
	if err := requireServices(args, "usage: kk -Sr <service> [service...]"); err != nil {
		return err
	}
	if detectInit() == initRunit {
		if err := runCommand("sv", append([]string{"down"}, args...)...); err != nil {
			return err
		}
		return runitLink(args, false)
	}
	return runCommand("systemctl", append([]string{"disable", "--now"}, args...)...)
}

// runitApply prints "sv <action>" output for services, treating unknown
// services as a warning instead of aborting the whole batch.
func runitApply(action string, services []string) error {
	for _, service := range services {
		if err := runCommand("sv", action, service); err != nil {
			if action == "status" {
				Warning("%s: %v", service, err)
				continue
			}
			return err
		}
	}
	return nil
}

// runitList lists services that runsvdir supervises and are running.
func runitList() error {
	entries, err := os.ReadDir("/var/service")
	if err != nil {
		return fmt.Errorf("read /var/service: %w", err)
	}
	for _, entry := range entries {
		path := "/var/service/" + entry.Name()
		if _, err := os.Stat(path + "/supervise"); err != nil {
			continue
		}
		fmt.Println(entry.Name())
	}
	return nil
}

// runitLink enables (links into /var/service) or disables (unlinks) services.
// Source directories are resolved like "ln -s": absolute paths are used as is,
// short names are searched in /etc/sv and /etc/service.
func runitLink(services []string, enable bool) error {
	for _, service := range services {
		if enable {
			target := runitSource(service)
			link := "/var/service/" + service
			if _, err := os.Stat(target); err != nil {
				return fmt.Errorf("runit service %q: %w", service, err)
			}
			if _, err := os.Lstat(link); err == nil {
				Warning("%s is already enabled", service)
				continue
			}
			if err := runCommand("ln", "-s", target, link); err != nil {
				return err
			}
			continue
		}
		link := "/var/service/" + service
		if _, err := os.Lstat(link); os.IsNotExist(err) {
			Warning("%s is not enabled", service)
			continue
		}
		if err := runCommand("rm", link); err != nil {
			return err
		}
	}
	return nil
}

func runitSource(service string) string {
	if strings.HasPrefix(service, "/") {
		return service
	}
	for _, dir := range []string{"/etc/sv/", "/etc/service/"} {
		if _, err := os.Stat(dir + service); err == nil {
			return dir + service
		}
	}
	return "/etc/sv/" + service
}

func runitLogPath(service string) string {
	for _, candidate := range []string{
		"/var/sv/" + service + "/current",
		"/var/log/" + service + "/current",
	} {
		if _, err := os.Stat(candidate); err == nil {
			return candidate
		}
	}
	return "/var/sv/" + service + "/current"
}

// requireServices validates the platform and the service names.
func requireServices(args []string, usage string) error {
	if runtime.GOOS != "linux" {
		return fmt.Errorf("service commands are supported only on Linux")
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
