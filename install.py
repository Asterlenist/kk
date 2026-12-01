#!/usr/bin/env python3

import os
import sys
import subprocess
import tempfile
from pathlib import Path

GIT_REPO = "https://github.com/Asterlenist/kk.git"

# Colors
RESET = "\033[0m"
RED = "\033[31m"
GREEN = "\033[32m"
YELLOW = "\033[33m"
BLUE = "\033[34m"
PURPLE = "\033[35m"
CYAN = "\033[36m"
GRAY = "\033[90m"
BOLD = "\033[1m"

def success(message):
    print(f"{GREEN}✓ {message}{RESET}")

def error(message):
    print(f"{RED}✗ {message}{RESET}")

def warning(message):
    print(f"{YELLOW}! {message}{RESET}")

def info(message):
    print(f"{CYAN}i {message}{RESET}")

def check_root():
    if os.geteuid() != 0:
        print(f"{RED}✗ :: Run this installer via sudo!{RESET}", file=sys.stderr)
        sys.exit(1)

if __name__ == "__main__":
    check_root()
    if subprocess.run(["which", "go"], capture_output=True).returncode == 0:
        info(":: Go is already installed. Let's continue...")
    else:
        print(f"{RED}✗ :: Go is not installed...{RESET}", file=sys.stderr)
        sys.exit(1)
    
    source_dir = Path.cwd()
    temporary_directory = None
    if (source_dir / "main.go").is_file():
        warning(":: main.go file found. Don't copy the Git repository...")
    else:
        info(":: Copying Git repository...")
        temporary_directory = tempfile.TemporaryDirectory(prefix="kk-install-")
        source_dir = Path(temporary_directory.name) / "kk"
        subprocess.run(["git", "clone", GIT_REPO, str(source_dir)], check=True)

    binary_path = source_dir / "kk"
    subprocess.run(["go", "build", "-o", str(binary_path), "."], cwd=source_dir, check=True)
    subprocess.run(["mv", str(binary_path), "/usr/bin/"], check=True)
    
    print("\033[0;90m▄\033[0;92;42m██\033[0;37m \033[0;90m▄\033[0;92;42m██\033[0;37m \033[0;90m▄\033[0;92;42m██\033[0;37m \033[0;90m▄\033[0;92;42m██\033[0m")
    print("\033[0;90m█\033[0;92;42m█▓\033[0;37m \033[0;92;42m▄▓█\033[0;37m \033[0;90m█\033[0;92;42m█▓\033[0;37m \033[0;92;42m▄▓█\033[0m")
    print("\033[0;90m█\033[0;92;42m▓▒▒▒\033[0;32m▀\033[0;37m  \033[0;90m█\033[0;92;42m▓▒▒▒\033[0;32m▀\033[0;37m \033[0m")
    print("\033[0;90m█\033[0;92;42m░░\033[0;90m█\033[0;92;42m░░\033[0;37m  \033[0;90m█\033[0;92;42m░░\033[0;90m█\033[0;92;42m░░\033[0;37m \033[0m")
    print("\033[0;90m█\033[0;92;42m░ \033[0;90m▀█\033[0;92;42m░ \033[0;37m \033[0;90m█\033[0;92;42m░ \033[0;90m▀█\033[0;92;42m░ \033[0m")
    print("\033[0;90m▀▀\033[0;37m  \033[0;90m▀▀\033[0;37m  \033[0;90m▀▀\033[0;37m  \033[0;90m▀▀\033[0;37m \033[0m")

    success("Installation complete! You can now run 'kk' from anywhere.")
