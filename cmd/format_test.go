package cmd

import (
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestHumanBytes(t *testing.T) {
	tests := []struct {
		value uint64
		want  string
	}{
		{0, "0 B"},
		{512, "512 B"},
		{1024, "1.0 KiB"},
		{1536, "1.5 KiB"},
		{5 * 1024 * 1024, "5.0 MiB"},
	}
	for _, test := range tests {
		if got := humanBytes(test.value); got != test.want {
			t.Errorf("humanBytes(%d) = %q, want %q", test.value, got, test.want)
		}
	}
}

func TestPercent(t *testing.T) {
	if got := percent(50, 200); got != 25 {
		t.Errorf("percent(50, 200) = %v, want 25", got)
	}
	if got := percent(5, 0); got != 0 {
		t.Errorf("percent(5, 0) = %v, want 0", got)
	}
}

func TestFormatDuration(t *testing.T) {
	tests := []struct {
		value time.Duration
		want  string
	}{
		{90 * time.Second, "1m"},
		{time.Hour + 5*time.Minute, "1h 5m"},
		{26*time.Hour + 3*time.Minute, "1d 2h 3m"},
		{0, "unknown"},
	}
	for _, test := range tests {
		if got := formatDuration(test.value); got != test.want {
			t.Errorf("formatDuration(%v) = %q, want %q", test.value, got, test.want)
		}
	}
}

func TestHelpMentionsEveryCommand(t *testing.T) {
	help := Help()
	for _, name := range commandNames {
		if !strings.Contains(help, name) {
			t.Errorf("help text does not mention %q", name)
		}
	}
}

func TestCommandHelp(t *testing.T) {
	help, ok := CommandHelp("history")
	if !ok {
		t.Fatal("CommandHelp(\"history\") reported the command as unknown")
	}
	if !strings.Contains(help, "Usage: kk history") {
		t.Errorf("history help = %q, want a usage line", help)
	}
	if _, ok := CommandHelp("not-a-command"); ok {
		t.Error("CommandHelp reported an unknown command as known")
	}
}

func TestCompletionListsCommands(t *testing.T) {
	for shell, script := range map[string]string{
		"bash": bashCompletion,
		"zsh":  zshCompletion,
		"fish": fishCompletion,
	} {
		for _, name := range commandNames {
			if shell == "fish" && strings.HasPrefix(name, "-") {
				continue // fish completion only lists subcommands
			}
			if !strings.Contains(script, name) {
				t.Errorf("%s completion is missing %q", shell, name)
			}
		}
	}
}

func TestSplitFlags(t *testing.T) {
	flags, positional := splitFlags([]string{"-n", "5", "--all", "curl"})
	if !reflect.DeepEqual(flags, []string{"-n", "--all"}) {
		t.Errorf("flags = %v", flags)
	}
	if !reflect.DeepEqual(positional, []string{"5", "curl"}) {
		t.Errorf("positional = %v", positional)
	}
}
