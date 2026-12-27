package command

import (
	"io"
	"time"
)

// Clock returns the current instant.
type Clock func() time.Time

// Env is the runtime of the program: its streams, its clock, and its version.
type Env struct {
	In      io.Reader
	Out     io.Writer
	Err     io.Writer
	Now     Clock
	Version string
}
