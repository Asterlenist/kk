# kk

`kk` is a small command-line utility that bundles the package-manager, Flatpak, systemd/runit, and host-inspection tasks you reach for most often. Native package operations are supported through APT, DNF/YUM, pacman, and XBPS (Void Linux) on Linux.

Run `kk help` for a one-screen summary, or `kk <command> --help` for usage details.

## Requirements

- Go 1.27 or newer to build from source.
- APT (`apt` or `apt-get`) on Debian-family distributions, DNF/YUM on RPM-family distributions, pacman on Arch-family distributions, or XBPS (`xbps-install`) on Void Linux.
- Flatpak for the `flatpak-*` commands and Flathub installs.
- Linux with systemd, or runit (Void Linux) for service commands.
- Administrative privileges where the selected system utility requires them. `kk` does not invoke `sudo` or elevate privileges automatically.

## Build

```sh
go build -o kk .
```

Run `./kk` without arguments to print the command summary.

## Install

With Go and Git installed, build the binary and install it manually:

```sh
sudo install -m 0755 kk /usr/local/bin/kk
```

Or use the project installer script:

```sh
curl -fsSL https://raw.githubusercontent.com/Asterlenist/kk/main/install.py | sudo python3
```

The installer builds `kk` and places it in `/usr/bin/` or `/usr/local/bin/` depending on the script implementation. Piping a downloaded script to `sudo python3` runs that script with administrative privileges; only use this command if you trust the source.

### Arch Linux (makepkg)

The repository ships a `PKGBUILD` that builds the package from the upstream git repository:

```sh
git clone https://github.com/Asterlenist/kk.git
cd kk
makepkg -si
```

This installs `kk` to `/usr/bin/kk` together with bash, zsh, and fish completions under `/usr/share`. The package is named `kk-git`, provides `kk`, and is tracked by pacman, so it can be removed with `sudo pacman -Rns kk-git`.

## Uninstall

Remove the installed binary:

```sh
sudo rm -f /usr/bin/kk /usr/local/bin/kk
```

Or use the project uninstaller script:

```sh
curl -fsSL https://raw.githubusercontent.com/Asterlenist/kk/main/uninstall.py | sudo python3
```

The uninstaller removes `kk` from `/usr/bin/` and `/usr/local/bin/`. Configuration (`~/.config/kk/`) and command history (`~/.local/share/kk/`) are kept unless you ask to remove them. Options:

```sh
# Do not ask for confirmation.
curl -fsSL https://raw.githubusercontent.com/Asterlenist/kk/main/uninstall.py | sudo python3 - -y

# Also remove the config and history directories.
curl -fsSL https://raw.githubusercontent.com/Asterlenist/kk/main/uninstall.py | sudo python3 - --purge
```

When run with `sudo`, the uninstaller looks for config and history in the invoking user's home directory (`$SUDO_USER`), not in `/root`.

## Commands

### Package management

```text
kk -i <package> [package...]        install packages
kk -s <query> [query...]            search for packages
kk -up                              refresh package data
kk -UP                              upgrade installed packages
kk -r <package> [package...]        remove packages
kk -R <package> [package...]        remove packages and their configuration
kk pkg-info <package> [package...]  show package details
kk list                             list installed packages
kk outdated                         list packages with available upgrades
kk clean                            clean the package manager cache
kk autoremove                       remove dependencies that are no longer needed
```

- `-i` installs one or more packages using the detected native package manager.
- `-s` searches for packages matching one or more queries.
- `-up` refreshes package data. On pacman systems this performs a full system synchronization and upgrade, as Arch Linux does not support a safe standalone package-index refresh.
- `-UP` upgrades installed packages. On pacman systems this performs a full system synchronization and upgrade.
- `-r` removes packages.
- `-R` removes packages and cleans configuration/dependencies where the package manager supports it. DNF/YUM have no purge action and fall back to `remove`.
- `pkg-info` shows the package description and metadata.
- `list` prints the installed package set.
- `outdated` prints packages that have a newer version available.
- `clean` clears the package manager cache.
- `autoremove` removes unused dependencies. On pacman systems `kk` queries orphaned packages (`pacman -Qdtq`) and removes them when any are found. On Void Linux `kk` runs `xbps-remove -o`.

### Flathub

```text
kk -fi <app-id> [app-id...]         install applications from Flathub
kk flatpak-list                     list installed Flatpak applications
kk flatpak-remove <app-id> [...]    remove Flatpak applications
kk flatpak-update [app-id...]       update Flatpak applications
```

- `-fi` installs application IDs from the Flathub remote. Flatpak must already be installed and configured with Flathub.
- `flatpak-update` with no arguments updates every installed application; with application IDs it updates only those applications.

### Services (systemd and runit)

```text
kk -Sa <service> [service...]          enable and start services
kk -Sr <service> [service...]          stop and disable services
kk services                            list running services
kk services-status <service> [...]     show service status
kk services-restart <service> [...]    restart services
kk services-enable <service> [...]     enable services without starting them
kk services-disable <service> [...]    disable services without stopping them
kk services-logs <service>             show the last 50 log lines for a service
```

- `-Sa` enables and starts services immediately.
- `-Sr` stops and disables services. It does not delete unit files.
- Service commands are available only on Linux and use systemd or runit, whichever `kk` detects (runit when `sv` and `runsvdir` are present).
- With systemd, `enable`/`disable` map to `systemctl enable`/`disable`, and `services-logs` reads `journalctl`.
- With runit (Void Linux), `enable`/`disable` link or unlink the service in `/var/service` (sources are looked up in `/etc/sv`), `start`/`stop`/`restart`/`status` map to `sv`, and `services-logs` reads the runsv log under `/var/sv/<service>/current` or `/var/log/<service>/current`.

### Host information

```text
kk system                          OS, distribution, kernel, and package manager
kk info                            compact host report (host, kernel, uptime, load, memory, disk)
kk memory                          memory usage
kk disk                            root filesystem usage
kk uptime                          uptime and load average
kk ports                           listening TCP/UDP sockets
```

`kk info`, `kk memory`, `kk disk`, and `kk uptime` read `/proc`, so the values are available on Linux. On other platforms they report that the data is unavailable. `kk ports` parses `/proc/net/{tcp,tcp6,udp,udp6}` and lists listening sockets with their protocol, address, and port.

### General

```text
kk history [-n <count>] [--all] [--clear]   show or clear command history
kk config                                   show the config file location and contents
kk completion <bash|zsh|fish>               print a shell completion script
kk doctor                                   run environment checks
kk update                                   update kk to the latest version
kk version                                  show kk and Go versions
kk help                                     show the command summary
```

- `kk history` prints the newest entries first. The default is 20 entries; `-n <count>` changes the limit and `--all` prints everything. `--clear` deletes the history file.
- `kk completion` prints a script you can source from your shell configuration:

  ```sh
  # bash: add to ~/.bashrc
  eval "$(kk completion bash)"
  # zsh: add to ~/.zshrc
  eval "$(kk completion zsh)"
  # fish
  kk completion fish | source
  ```

- `kk doctor` checks the operating system, package manager, init system (systemd or runit), sudo, Flatpak, the config file, internet access, and free disk space. Critical failures make the command exit with a non-zero status.
- `kk update` downloads the project installer and runs it, replacing the installed binary.

Short flags also have long aliases: `install`, `remove`, `purge`, `search`, `pkg-update`, `pkg-upgrade`, `service-add`, and `service-remove` map to `-i`, `-r`, `-R`, `-s`, `-up`, `-UP`, `-Sa`, and `-Sr`.

## Exit codes

| Code | Meaning |
| ---- | ------- |
| `0` | Success. |
| `1` | The command failed, for example a missing package manager, invalid arguments, or a failed system utility. |
| `2` | No command was given, or the command name is unknown. |

## Command history

`kk` automatically records each invocation in `~/.local/share/kk/history.log`. On first run it creates `~/.config/kk/config.toml` with these settings:

```toml
[logging]
enabled = true
path = "~/.local/share/kk/history.log"
max_size = 0
```

- Set `enabled = false` to disable command history.
- Set `path` to change the log file location. A path beginning with `~/` is resolved relative to your home directory; other relative paths are relative to the current working directory.
- `max_size` is the maximum log size in bytes. `0` means unlimited. Set it to at least `128` to cap the file; when the cap is reached, old complete entries are removed so the newest history is retained. A command record longer than the cap is shortened.

Inspect the history with `kk history`, check the active configuration with `kk config`, and delete recorded entries with `kk history --clear`.

## Output

Status lines use color when standard output is a terminal. Set `NO_COLOR=1` (or use `TERM=dumb`) to disable color; output is automatically uncolored when piped.

## Supported package managers

The detector recognizes `apt-get`/`apt`, `dnf`/`yum`, `pacman`, and `xbps-install` (Void Linux; `xbps-query` and `xbps-remove` are used for the remaining actions). On Linux distributions using other package managers, and on macOS, Windows, and FreeBSD, `kk system` still reports the operating system but does not select a package manager; native package commands return an error. Flatpak and service commands are separate from native package-manager support.

## Development

```sh
go test ./...
go vet ./...
gofmt -l .
```
