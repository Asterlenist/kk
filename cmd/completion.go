package cmd

import (
	"fmt"
	"strings"
)

// Completion prints a shell completion script for the requested shell.
func Completion(args []string) error {
	if len(args) != 1 {
		return usageError("usage: kk completion <bash|zsh|fish>")
	}
	switch args[0] {
	case "bash":
		fmt.Print(bashCompletion)
	case "zsh":
		fmt.Print(zshCompletion)
	case "fish":
		fmt.Print(fishCompletion)
	default:
		return usageError("unsupported shell %q: use bash, zsh, or fish", args[0])
	}
	return nil
}

var completionWords = strings.Join(commandNames, " ")

var bashCompletion = fmt.Sprintf(`# Add to ~/.bashrc: eval "$(kk completion bash)"
_kk_complete() {
    local cur
    cur="${COMP_WORDS[COMP_CWORD]}"
    if [ "$COMP_CWORD" -eq 1 ]; then
        COMPREPLY=( $(compgen -W "%s" -- "$cur") )
    fi
}
complete -F _kk_complete kk
`, completionWords)

var zshCompletion = fmt.Sprintf(`# Add to ~/.zshrc: eval "$(kk completion zsh)"
_kk() {
    local -a commands
    commands=(%s)
    if (( CURRENT == 2 )); then
        _describe 'command' commands
    fi
}
compdef _kk kk
`, strings.ReplaceAll(completionWords, " ", "\n        "))

var fishCompletion = func() string {
	var builder strings.Builder
	builder.WriteString("# Add to ~/.config/fish/completions/kk.fish or run: kk completion fish | source\n")
	for _, name := range commandNames {
		if strings.HasPrefix(name, "-") {
			continue
		}
		fmt.Fprintf(&builder, "complete -c kk -f -n '__fish_use_subcommand' -a '%s'\n", name)
	}
	return builder.String()
}()
