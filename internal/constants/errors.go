// Package constants holds the errors of the program. The errors of the query language
// come from the go-tq package.
package constants

import errs "github.com/gomatic/go-error"

const (
	// ErrInvalidAt is a clock instant that is not RFC 3339.
	ErrInvalidAt errs.Const = "invalid --at time"
	// ErrManPage is a man page that the program cannot write.
	ErrManPage errs.Const = "failed to render man page"
	// ErrMissingArgument is a command without an argument that it needs.
	ErrMissingArgument errs.Const = "missing required argument"
	// ErrOpenFile is a table file that the program cannot open.
	ErrOpenFile errs.Const = "failed to open file"
	// ErrTooManyArguments is a command with more arguments than it takes.
	ErrTooManyArguments errs.Const = "too many arguments"
	// ErrUnsupportedShell is a completion request for an unknown shell.
	ErrUnsupportedShell errs.Const = "unsupported shell"
	// ErrUsage is a flag that the program cannot read.
	ErrUsage errs.Const = "invalid usage"
)
