package command

import (
	"time"

	tq "github.com/tsvsheet/go-tq"
	"github.com/urfave/cli/v3"

	"github.com/tsvsheet/tq.go/internal/constants"
)

// The names of the query flags. Each one sets a field of [tq.Options].
const (
	flagNoHeader = "no-header"
	flagStrict   = "strict"
	flagRaw      = "raw"
	flagMaxCells = "max-cells"
	flagAt       = "at"
)

// queryFlags returns the flags of a query.
func queryFlags() []cli.Flag {
	return []cli.Flag{
		&cli.BoolFlag{
			Name: flagNoHeader, Value: false, Sources: cli.EnvVars("TQ_NO_HEADER"),
			Usage: "treat every row as data: no header, positional column references only",
		},
		&cli.BoolFlag{
			Name: flagStrict, Value: false, Sources: cli.EnvVars("TQ_STRICT"),
			Usage: "abort on the first expression producing an error value (exit 1)",
		},
		&cli.BoolFlag{
			Name: flagRaw, Value: false, Sources: cli.EnvVars("TQ_RAW"),
			Usage: "skip the compute-first pass: every cell is verbatim text, =formulas included",
		},
		&cli.IntFlag{
			Name: flagMaxCells, Value: 0, Sources: cli.EnvVars("TQ_MAX_CELLS"),
			Usage: "cap on the input cells (rows × columns) admitted; 0 = unbounded",
		},
		&cli.StringFlag{
			Name: flagAt, Value: "", Sources: cli.EnvVars("TQ_AT"),
			Usage: "RFC 3339 instant that volatile functions (NOW, TODAY) read; defaults to process start",
		},
	}
}

// options returns the options of the flags. A run without the instant flag reads the
// clock once, so each cell sees the same instant.
func options(env Env, c *cli.Command) (tq.Options, error) {
	if c.Int(flagMaxCells) < 0 {
		return tq.Options{}, constants.ErrUsage.With(nil, "--"+flagMaxCells, "is negative")
	}
	at := env.Now()
	if text := c.String(flagAt); text != "" {
		parsed, err := time.Parse(time.RFC3339, text)
		if err != nil {
			return tq.Options{}, constants.ErrInvalidAt.With(err)
		}
		at = parsed
	}
	return tq.Options{
		At:           at,
		MaxCells:     c.Int(flagMaxCells),
		IsHeaderless: c.Bool(flagNoHeader),
		IsStrict:     c.Bool(flagStrict),
		IsRaw:        c.Bool(flagRaw),
	}, nil
}
