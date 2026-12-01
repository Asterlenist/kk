package systeminfo

import (
	"errors"
	"reflect"
	"testing"
)

func TestParseOSRelease(t *testing.T) {
	got := parseOSRelease([]byte(`
# comment
ID=ubuntu
ID_LIKE="debian"
PRETTY_NAME="Ubuntu 24.04 LTS"
VERSION_ID='24.04'
`))

	want := map[string]string{
		"ID":          "ubuntu",
		"ID_LIKE":     "debian",
		"PRETTY_NAME": "Ubuntu 24.04 LTS",
		"VERSION_ID":  "24.04",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("parseOSRelease() = %#v, want %#v", got, want)
	}
}

func TestDetectPackageManagerPrefersDistributionManager(t *testing.T) {
	available := map[string]bool{"apt-get": true, "dnf": true}
	got := detectPackageManager("linux", []string{"ubuntu", "debian"}, func(name string) (string, error) {
		if available[name] {
			return "/usr/bin/" + name, nil
		}
		return "", errors.New("not found")
	})
	if got != "apt-get" {
		t.Fatalf("detectPackageManager() = %q, want apt-get", got)
	}
}

func TestDetectPackageManagerReturnsEmptyWhenUnavailable(t *testing.T) {
	got := detectPackageManager("linux", []string{"unknown"}, func(string) (string, error) {
		return "", errors.New("not found")
	})
	if got != "" {
		t.Fatalf("detectPackageManager() = %q, want empty", got)
	}
}

func TestDetectPackageManagerSupportsPacmanOnArchFamily(t *testing.T) {
	for _, id := range []string{"arch", "manjaro", "endeavouros", "artix", "garuda"} {
		got := detectPackageManager("linux", []string{id}, func(name string) (string, error) {
			if name == "pacman" {
				return "/usr/bin/pacman", nil
			}
			return "", errors.New("not found")
		})
		if got != "pacman" {
			t.Errorf("detectPackageManager(%q) = %q, want pacman", id, got)
		}
	}
}

func TestDetectPackageManagerSupportsXbpsOnVoid(t *testing.T) {
	got := detectPackageManager("linux", []string{"void"}, func(name string) (string, error) {
		if name == "xbps-install" {
			return "/usr/bin/xbps-install", nil
		}
		return "", errors.New("not found")
	})
	if got != "xbps-install" {
		t.Fatalf("detectPackageManager(void) = %q, want xbps-install", got)
	}
}

func TestDetectPackageManagerIgnoresUnsupportedManagersOnOtherOSes(t *testing.T) {
	available := map[string]bool{
		"brew":   true,
		"winget": true,
		"pkg":    true,
	}
	for _, goos := range []string{"darwin", "windows", "freebsd"} {
		got := detectPackageManager(goos, []string{"arch"}, func(name string) (string, error) {
			if available[name] {
				return "/usr/bin/" + name, nil
			}
			return "", errors.New("not found")
		})
		if got != "" {
			t.Errorf("detectPackageManager(%q) = %q, want empty", goos, got)
		}
	}
}

func TestDetectPackageManagerDoesNotUseFallbackOnUnknownSystem(t *testing.T) {
	got := detectPackageManager("linux", []string{"unknown"}, func(name string) (string, error) {
		if name == "apt-get" {
			return "/usr/bin/apt-get", nil
		}
		return "", errors.New("not found")
	})
	if got != "" {
		t.Fatalf("detectPackageManager() = %q, want empty", got)
	}
}
