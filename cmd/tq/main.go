// Command tq queries TSV with a pipeline of relational verbs. See
// https://tsvsheet.github.io/docs.tq.go/.
package main

import (
	"context"
	"os"
	"time"

	"github.com/tsvsheet/tq.go/internal/command"
)

// version is the version of the program. The release sets it with the linker flag
// -X main.version.
var version = "dev"

func main() {
	os.Exit(int(command.Main(context.Background(), command.Env{
		In:      os.Stdin,
		Out:     os.Stdout,
		Err:     os.Stderr,
		Now:     time.Now,
		Version: version,
	}, os.Args)))
}
