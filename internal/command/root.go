package command

import (
	"context"

	"github.com/urfave/cli/v3"

	"github.com/tsvsheet/tq.go/internal/constants"
)

const description = `tq runs a query — a pipeline of relational verbs (select, drop, where,
derive, rename, sort, distinct, limit, offset, group) whose embedded
expressions are tsvsheet formulas — over a TSV or .tsvt table and writes the
resulting table as TSV to stdout.

The query is the first positional argument; the table is the second — omitted
(or "-") reads stdin. The first data row is the header unless --no-header.
Input containing =formula cells is computed first, so the query sees values
(--raw skips this pass). The table is loaded fully into memory; --max-cells
bounds what a run admits.

Exit status: 0 success; 2 query syntax error; 1 any other error (invalid
usage, unreadable input, or a program error against the data).

tq writes only the result table to stdout, so it composes in unix pipelines:
  tq 'where [stars] > 1000 | sort -stars | limit 10' repos.tsv
  cat repos.tsv | tq 'select name, stars' | tq 'where [stars] > 500'`

// root returns the command tree. The root command runs a query.
func root(env Env) *cli.Command {
	cmd := &cli.Command{
		Name:                       "tq",
		Usage:                      "Query TSV with a pipeline of relational verbs.",
		Description:                description,
		ArgsUsage:                  "<query> [file]",
		Version:                    env.Version,
		EnableShellCompletion:      true,
		ShellCompletionCommandName: builtinCompletionName,
		Writer:                     env.Out,
		ErrWriter:                  env.Err,
		Before:                     checkLogging,
		OnUsageError:               usageError,
		// The caller reports an error, so the library must not.
		ExitErrHandler: func(context.Context, *cli.Command, error) {},
		Flags:          append(loggingFlags(), queryFlags()...),
		Commands:       []*cli.Command{completionCommand(), manCommand()},
		Action:         func(_ context.Context, c *cli.Command) error { return runQuery(env, c) },
	}
	for _, sub := range cmd.Commands {
		sub.OnUsageError = usageError
	}
	return cmd
}

// usageError marks an error of the flags as an invalid usage. The library would else
// print the error a second time, and the help into the output of the pipeline.
func usageError(_ context.Context, _ *cli.Command, err error, _ bool) error {
	return constants.ErrUsage.With(err)
}

// arity is a number of arguments.
type arity int

// atMost returns an error if a command has more than n arguments.
func atMost(n arity, args cli.Args) error {
	if args.Len() > int(n) {
		return constants.ErrTooManyArguments.With(nil, "unexpected", args.Get(int(n)))
	}
	return nil
}
