package command

import (
	"context"
	"slices"
	"strings"

	"github.com/urfave/cli/v3"

	"github.com/tsvsheet/tq.go/internal/constants"
)

// builtinCompletionName renames urfave/cli's auto-added (hidden)
// shell-completion command so it does not collide with this repo's own visible
// `completion` command. EnableShellCompletion still drives on-the-fly <TAB>
// completion; the renamed built-in only supplies the per-shell script
// templates the `completion` command delegates to.
const builtinCompletionName = "__completion"

// shellName is the name of a shell.
type shellName string

// completionScript writes the completion script for a shell with the templates of the
// library.
func completionScript(ctx context.Context, root *cli.Command, shell shellName) error {
	supported := []string{"bash", "zsh", "fish"}
	if shell == "" {
		return constants.ErrMissingArgument.With(nil, "shell", "supported", strings.Join(supported, ", "))
	}
	if !slices.Contains(supported, string(shell)) {
		return constants.ErrUnsupportedShell.With(nil, shell, "supported", strings.Join(supported, ", "))
	}
	script := root.Command(builtinCompletionName).Command(string(shell))
	return script.Action(ctx, script)
}

// completionCommand builds the `completion` command: it prints the shell
// completion script for the requested shell so a user can source it.
func completionCommand() *cli.Command {
	return &cli.Command{
		Name:      "completion",
		Usage:     "Print a shell completion script for bash, zsh, or fish.",
		ArgsUsage: "<shell>",
		Description: `Print the shell completion script for the named shell (bash, zsh, or fish)
to stdout. Source the output to enable completion of tq's commands and flags.

Examples:
  source <(tq completion bash)                            # .bashrc
  source <(tq completion zsh)                             # .zshrc
  tq completion fish > ~/.config/fish/completions/tq.fish`,
		Action: func(ctx context.Context, c *cli.Command) error {
			if err := atMost(1, c.Args()); err != nil {
				return err
			}
			return completionScript(ctx, c.Root(), shellName(c.Args().First()))
		},
	}
}
