// Package command holds the command line of the program. It connects the engine, the
// go-tq package, to the arguments and the streams of a process.
package command

import (
	"context"
	"errors"

	tq "github.com/tsvsheet/go-tq"
)

// ExitCode is the exit code of the program.
type ExitCode int

const (
	// OK is the success of a command.
	OK ExitCode = iota
	// Failure is any error that is not about the syntax of the query.
	Failure
	// BadQuery is a query with a syntax error.
	BadQuery
)

// Main runs the program and returns its exit code. It writes an error to env.Err as
// one log record.
func Main(ctx context.Context, env Env, args []string) ExitCode {
	cmd := root(env)
	err := cmd.Run(ctx, args)
	if err == nil {
		return OK
	}
	logging(cmd).NewLogger(env.Err).ErrorContext(ctx, cmd.Name, "error", err)
	if errors.Is(err, tq.ErrSyntax) {
		return BadQuery
	}
	return Failure
}
