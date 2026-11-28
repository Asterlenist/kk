package cmd

import (
	"reflect"
	"testing"
)

func TestPackageCommand(t *testing.T) {
	tests := []struct {
		manager string
		action  string
		program string
		args    []string
	}{
		{"apt", "install", "apt", []string{"install", "-y", "curl"}},
		{"apt-get", "purge", "apt-get", []string{"purge", "-y", "curl"}},
		{"apt-get", "search", "apt", []string{"search", "curl"}},
		{"apt-get", "info", "apt", []string{"show", "curl"}},
		{"apt", "list", "apt", []string{"list", "--installed"}},
		{"apt", "outdated", "apt", []string{"list", "--upgradable"}},
		{"apt", "clean", "apt", []string{"clean"}},
		{"apt", "autoremove", "apt", []string{"autoremove", "-y"}},
		{"dnf", "install", "dnf", []string{"install", "-y", "curl"}},
		{"yum", "purge", "yum", []string{"remove", "-y", "curl"}},
		{"dnf", "search", "dnf", []string{"search", "curl"}},
		{"dnf", "info", "dnf", []string{"info", "curl"}},
		{"dnf", "list", "dnf", []string{"list", "installed"}},
		{"dnf", "outdated", "dnf", []string{"list", "upgrades"}},
		{"dnf", "clean", "dnf", []string{"clean", "all"}},
		{"dnf", "autoremove", "dnf", []string{"autoremove", "-y"}},
		{"pacman", "install", "pacman", []string{"-S", "--needed", "--noconfirm", "curl"}},
		{"pacman", "remove", "pacman", []string{"-R", "--noconfirm", "curl"}},
		{"pacman", "purge", "pacman", []string{"-Rns", "--noconfirm", "curl"}},
		{"pacman", "update", "pacman", []string{"-Syu", "--noconfirm"}},
		{"pacman", "upgrade", "pacman", []string{"-Syu", "--noconfirm"}},
		{"pacman", "search", "pacman", []string{"-Ss", "curl"}},
		{"pacman", "info", "pacman", []string{"-Si", "curl"}},
		{"pacman", "list", "pacman", []string{"-Q"}},
		{"pacman", "outdated", "pacman", []string{"-Qu"}},
		{"pacman", "clean", "pacman", []string{"-Sc", "--noconfirm"}},
	}

	for _, test := range tests {
		packages := []string{"curl"}
		if !actionUsesPackages(test.action) {
			packages = nil
		}
		program, args, err := packageCommand(test.manager, test.action, packages)
		if err != nil {
			t.Fatalf("packageCommand(%q, %q): %v", test.manager, test.action, err)
		}
		if program != test.program || !reflect.DeepEqual(args, test.args) {
			t.Errorf("packageCommand(%q, %q) = (%q, %#v), want (%q, %#v)", test.manager, test.action, program, args, test.program, test.args)
		}
	}
}

func TestPackageCommandRejectsUnsupportedInput(t *testing.T) {
	for _, manager := range []string{"zypper", "apk", "emerge", "xbps-install", "brew", "winget", "choco", "scoop", "pkg"} {
		if _, _, err := packageCommand(manager, "install", []string{"curl"}); err == nil {
			t.Errorf("packageCommand(%q) unexpectedly succeeded", manager)
		}
	}
	if _, _, err := packageCommand("pacman", "unknown", nil); err == nil {
		t.Error("packageCommand(\"pacman\", \"unknown\") unexpectedly succeeded")
	}
	if _, _, err := packageCommand("pacman", "autoremove", nil); err == nil {
		t.Error("packageCommand(\"pacman\", \"autoremove\") unexpectedly succeeded")
	}
}

func TestValidateNames(t *testing.T) {
	if err := validateNames(nil, "usage"); err == nil {
		t.Fatal("expected an error for empty names")
	}
	if err := validateNames([]string{"curl", "git"}, "usage"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for _, name := range []string{"", "  ", "-y"} {
		if err := validateNames([]string{name}, "usage"); err == nil {
			t.Errorf("validateNames(%q) unexpectedly succeeded", name)
		}
	}
}
