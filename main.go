package main

import (
	"fmt"
	"os"
	"strings"

	"kk/cmd"
	"kk/internal/config"
	"kk/internal/history"
)

func main() {
	os.Exit(run())
}

func run() int {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}

	if len(os.Args) < 2 {
		fmt.Print(cmd.Help())
		logCommand(cfg, "kk", fmt.Errorf("no command provided"))
		return 2
	}

	command := os.Args[1]
	args := os.Args[2:]
	var commandErr error
	exitCode := 0

	// "kk <command> --help" prints help for that command.
	if len(args) > 0 && (args[0] == "--help" || args[0] == "-h") {
		if help, ok := cmd.CommandHelp(command); ok {
			fmt.Print(help)
			logCommand(cfg, strings.Join(os.Args[1:], " "), nil)
			return 0
		}
	}

	switch command {
	case "--help", "-h", "help":
		if len(args) > 0 {
			help, ok := cmd.CommandHelp(args[0])
			if !ok {
				fmt.Fprintf(os.Stderr, "Unknown command: %s\n", args[0])
				commandErr = fmt.Errorf("unknown command %q", args[0])
				exitCode = 2
				break
			}
			fmt.Print(help)
			break
		}
		fmt.Print(cmd.Help())
	case "--version", "version":
		commandErr = cmd.VersionInfoCmd(args)
	case "-i", "install", "pkg-inst":
		commandErr = cmd.PkgInstall(args)
	case "-s", "search", "pkg-search":
		commandErr = cmd.PkgSearch(args)
	case "-up", "pkg-update":
		commandErr = cmd.PkgUpdate(args)
	case "-UP", "pkg-upgrade":
		commandErr = cmd.PkgUpgrade(args)
	case "-r", "remove", "pkg-remove":
		commandErr = cmd.PkgRemove(args)
	case "-R", "purge", "pkg-purge":
		commandErr = cmd.PkgPurge(args)
	case "pkg-info":
		commandErr = cmd.PkgInfo(args)
	case "list", "pkg-list":
		commandErr = cmd.PkgList(args)
	case "outdated", "pkg-outdated":
		commandErr = cmd.PkgOutdated(args)
	case "clean", "pkg-clean":
		commandErr = cmd.PkgClean(args)
	case "autoremove", "pkg-autoremove":
		commandErr = cmd.PkgAutoremove(args)
	case "-fi", "flatpak-install":
		commandErr = cmd.FlatpakInstall(args)
	case "flatpak-list":
		commandErr = cmd.FlatpakList(args)
	case "flatpak-remove":
		commandErr = cmd.FlatpakRemove(args)
	case "flatpak-update":
		commandErr = cmd.FlatpakUpdate(args)
	case "-Sa", "service-add":
		commandErr = cmd.ServiceAdd(args)
	case "-Sr", "service-remove":
		commandErr = cmd.ServiceRemove(args)
	case "services":
		commandErr = cmd.Services(args)
	case "services-status":
		commandErr = cmd.ServicesStatus(args)
	case "services-restart":
		commandErr = cmd.ServicesRestart(args)
	case "services-enable":
		commandErr = cmd.ServicesEnable(args)
	case "services-disable":
		commandErr = cmd.ServicesDisable(args)
	case "services-logs":
		commandErr = cmd.ServicesLogs(args)
	case "system":
		commandErr = cmd.SystemInfo(args)
	case "info":
		commandErr = cmd.HostInfo()
	case "memory":
		commandErr = cmd.Memory(args)
	case "disk":
		commandErr = cmd.Disk(args)
	case "uptime":
		commandErr = cmd.Uptime(args)
	case "ports":
		commandErr = cmd.Ports(args)
	case "history":
		commandErr = cmd.History(args)
	case "config":
		commandErr = cmd.Config(args)
	case "completion":
		commandErr = cmd.Completion(args)
	case "update":
		commandErr = cmd.Update(args)
	case "doctor":
		commandErr = cmd.Doctor(args)
	default:
		fmt.Fprintln(os.Stderr, "Unknown command:", command)
		fmt.Fprintln(os.Stderr, `Run "kk help" to list available commands.`)
		commandErr = fmt.Errorf("unknown command %q", command)
		exitCode = 2
	}

	logCommand(cfg, strings.Join(os.Args[1:], " "), commandErr)
	if commandErr != nil {
		if exitCode == 0 {
			fmt.Fprintln(os.Stderr, commandErr)
			if cmd.IsUsageError(commandErr) {
				exitCode = 2
			} else {
				exitCode = 1
			}
		}
	}
	return exitCode
}

func logCommand(cfg config.Config, command string, commandErr error) {
	if !cfg.Logging.Enabled {
		return
	}
	if err := history.Append(cfg.Logging.Path, cfg.Logging.MaxSize, command, commandErr); err != nil {
		fmt.Fprintln(os.Stderr, "write command history:", err)
	}
}
