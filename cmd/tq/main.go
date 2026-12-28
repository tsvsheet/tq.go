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
	run(context.Background(), command.Env{
		In:      os.Stdin,
		Out:     os.Stdout,
		Err:     os.Stderr,
		Now:     time.Now,
		Version: version,
	}, os.Args, os.Exit)
}

// run runs the program. It calls exit only for an exit code other than 0.
func run(ctx context.Context, env command.Env, args []string, exit func(int)) {
	if code := int(command.Main(ctx, env, args)); code != 0 {
		exit(code)
	}
}
