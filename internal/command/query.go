package command

import (
	"io"
	"os"

	tq "github.com/tsvsheet/go-tq"
	"github.com/urfave/cli/v3"

	"github.com/tsvsheet/tq.go/internal/constants"
)

// runQuery runs the query of the first argument over the table of the second one, and
// writes the result as TSV. The engine gives each step its meaning, and its errors
// pass through, so that the caller can match them.
func runQuery(env Env, c *cli.Command) error {
	if err := atMost(2, c.Args()); err != nil {
		return err
	}
	opts, err := options(env, c)
	if err != nil {
		return err
	}
	if c.Args().First() == "" {
		return constants.ErrMissingArgument.With(nil, "query")
	}
	program, err := tq.Parse(tq.Query(c.Args().First()))
	if err != nil {
		return err
	}
	table, err := readTable(env.In, sourcePath(c.Args().Get(1)), opts)
	if err != nil {
		return err
	}
	result, err := program.Run(table, opts)
	if err != nil {
		return err
	}
	return tq.WriteTable(env.Out, result)
}

// sourcePath is the path of a table. The empty path and "-" are the standard input.
type sourcePath string

// readTable reads the table of a path.
func readTable(stdin io.Reader, path sourcePath, opts tq.Options) (tq.Table, error) {
	if path == "" || path == "-" {
		return tq.ReadTable(stdin, opts)
	}
	file, err := os.Open(string(path))
	if err != nil {
		return tq.Table{}, constants.ErrOpenFile.With(err)
	}
	defer func() { _ = file.Close() }()
	return tq.ReadTable(file, opts)
}
