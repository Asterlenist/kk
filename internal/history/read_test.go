package history

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReadReturnsNewestFirst(t *testing.T) {
	path := filepath.Join(t.TempDir(), "history.log")
	for _, command := range []string{"kk -i curl", "kk system", "kk -up"} {
		if err := Append(path, 0, command, nil); err != nil {
			t.Fatal(err)
		}
	}

	entries, err := Read(path, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 {
		t.Fatalf("got %d entries, want 2", len(entries))
	}
	if entries[0].Command != "kk -up" || entries[1].Command != "kk system" {
		t.Fatalf("entries = %+v, want newest first", entries)
	}
}

func TestReadMissingFileIsEmpty(t *testing.T) {
	entries, err := Read(filepath.Join(t.TempDir(), "missing.log"), 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("got %d entries, want none", len(entries))
	}
}

func TestClearRemovesFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "history.log")
	if err := Append(path, 0, "kk system", nil); err != nil {
		t.Fatal(err)
	}
	if err := Clear(path); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("history file still exists: %v", err)
	}
	if err := Clear(path); err != nil {
		t.Fatalf("clearing a missing file returned an error: %v", err)
	}
}
