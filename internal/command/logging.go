package command

import (
	"context"

	golog "github.com/gomatic/go-log"
	"github.com/urfave/cli/v3"

	"github.com/tsvsheet/tq.go/internal/constants"
)

// The names of the logging flags.
const (
	flagLogLevel  = "log-level"
	flagLogFormat = "log-format"
)

// loggingFlags returns the flags that shape the error record.
func loggingFlags() []cli.Flag {
	return []cli.Flag{
		&cli.StringFlag{
			Name: flagLogLevel, Value: "info", Sources: cli.EnvVars("TQ_LOG_LEVEL"),
			Usage: "Logging level (debug, info, warn, error)",
		},
		&cli.StringFlag{
			Name: flagLogFormat, Value: "text", Sources: cli.EnvVars("TQ_LOG_FORMAT"),
			Usage: "Log output format (text, json)",
		},
	}
}

// logging returns the logging configuration of the flags.
func logging(c *cli.Command) golog.LoggerConfig {
	return golog.LoggerConfig{
		Level:  golog.Level(c.String(flagLogLevel)),
		Format: golog.Format(c.String(flagLogFormat)),
	}
}

// checkLogging refuses a logging flag with an unknown value.
func checkLogging(ctx context.Context, c *cli.Command) (context.Context, error) {
	if err := logging(c).Validate(); err != nil {
		return ctx, constants.ErrUsage.With(err)
	}
	return ctx, nil
}
