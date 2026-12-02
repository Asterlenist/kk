#!/usr/bin/env python3

import os
import pwd
import shutil
import sys
from pathlib import Path

# Colors
RESET = "\033[0m"
RED = "\033[31m"
GREEN = "\033[32m"
YELLOW = "\033[33m"
CYAN = "\033[36m"

BINARY_LOCATIONS = (
    Path("/usr/bin/kk"),
    Path("/usr/local/bin/kk"),
)

def success(message):
    print(f"{GREEN}✓ {message}{RESET}")

def error(message):
    print(f"{RED}✗ {message}{RESET}", file=sys.stderr)

def warning(message):
    print(f"{YELLOW}! {message}{RESET}")

def info(message):
    print(f"{CYAN}i {message}{RESET}")

def check_root():
    if os.geteuid() != 0:
        error(":: Run this uninstaller via sudo!")
        sys.exit(1)

def target_home():
    """Return the home directory of the user who invoked sudo."""
    sudo_user = os.environ.get("SUDO_USER")
    if sudo_user and sudo_user != "root":
        try:
            return Path(pwd.getpwnam(sudo_user).pw_dir)
        except KeyError:
            pass
    return Path(os.path.expanduser("~"))

def parse_args(argv):
    assume_yes = False
    purge = False
    for arg in argv:
        if arg in ("-y", "--yes"):
            assume_yes = True
        elif arg in ("-p", "--purge"):
            purge = True
        elif arg in ("-h", "--help"):
            print("Usage: sudo python3 uninstall.py [-y] [-p]")
            print()
            print("  -y, --yes    Do not ask for confirmation.")
            print("  -p, --purge  Also remove the kk config and history directories.")
            sys.exit(0)
        else:
            error(f":: Unknown option: {arg}")
            sys.exit(2)
    return assume_yes, purge

def confirm(question, assume_yes):
    if assume_yes:
        return True
    if not sys.stdin.isatty():
        warning(":: Refusing to modify the system without confirmation; pass -y.")
        return False
    try:
        answer = input(f"{question} [y/N] ").strip().lower()
    except (EOFError, KeyboardInterrupt):
        print()
        return False
    return answer in ("y", "yes")

def remove_binaries(assume_yes):
    found = [path for path in BINARY_LOCATIONS if path.exists()]
    if not found:
        warning(":: No kk binary found in /usr/bin or /usr/local/bin.")
        return True

    for path in found:
        if not confirm(f":: Remove {path}?", assume_yes):
            info(f":: Skipping {path}.")
            continue
        try:
            path.unlink()
            success(f":: Removed {path}.")
        except OSError as exc:
            error(f":: Could not remove {path}: {exc}")
            return False
    return True

def remove_data(assume_yes, purge):
    home = target_home()
    data_dirs = (
        home / ".config" / "kk",
        home / ".local" / "share" / "kk",
    )
    existing = [path for path in data_dirs if path.exists()]

    if not existing:
        info(":: No kk configuration or history found.")
        return True

    if not purge:
        if not confirm(":: Remove kk configuration and command history?", assume_yes):
            info(":: Keeping configuration and history.")
            info(":: Use --purge to remove them.")
            return True

    for path in existing:
        try:
            shutil.rmtree(path)
            success(f":: Removed {path}.")
        except OSError as exc:
            error(f":: Could not remove {path}: {exc}")
            return False
    return True

def main():
    assume_yes, purge = parse_args(sys.argv[1:])
    check_root()

    info(":: Uninstalling kk...")
    binaries_removed = remove_binaries(assume_yes)
    data_removed = remove_data(assume_yes, purge)

    if not binaries_removed or not data_removed:
        error(":: Uninstallation finished with errors.")
        return 1

    success("Uninstallation complete! 'kk' has been removed.")
    return 0

if __name__ == "__main__":
    sys.exit(main())
