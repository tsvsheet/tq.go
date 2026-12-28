package main

import (
	"bytes"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/tsvsheet/tq.go/internal/command"
)

func TestRun(t *testing.T) {
	const table = "name\tstars\na\t1\nb\t2\n"
	for _, tt := range []struct {
		name, query, stdout, stderr string
		status                      int
	}{
		{name: "a query", query: "select stars", stdout: "stars\n1\n2\n", status: -1},
		{name: "a wrong query", query: "nope", stderr: "syntax error", status: 2},
		{name: "a missing column", query: "select none", stderr: "none", status: 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			status := -1
			run(t.Context(), command.Env{
				In: strings.NewReader(table), Out: &stdout, Err: &stderr, Now: time.Now,
			}, []string{"tq", tt.query}, func(s int) { status = s })
			if status != tt.status || stdout.String() != tt.stdout {
				t.Errorf("got the exit code %d and %q, want %d and %q", status, &stdout, tt.status, tt.stdout)
			}
			if !strings.Contains(stderr.String(), tt.stderr) || tt.stderr == "" && stderr.Len() > 0 {
				t.Errorf("got the errors %q, want %q", &stderr, tt.stderr)
			}
		})
	}
}

// Given a table on the standard input of the process,
// when main runs,
// then the result is on its standard output.
func TestMain_Streams(t *testing.T) {
	args, stdin, stdout := os.Args, os.Stdin, os.Stdout
	t.Cleanup(func() { os.Args, os.Stdin, os.Stdout = args, stdin, stdout })
	in, table, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	result, out, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _, _ = in.Close(), result.Close(), out.Close() })
	if _, err := table.WriteString("k\tv\nx\t=1+1\n"); err != nil {
		t.Fatal(err)
	}
	if err := table.Close(); err != nil {
		t.Fatal(err)
	}

	os.Args, os.Stdin, os.Stdout = []string{"tq", "select v"}, in, out
	main()

	got := make([]byte, 64)
	if n, err := result.Read(got); err != nil || string(got[:n]) != "v\n2\n" {
		t.Errorf("got %q, %v, want the computed column", got[:n], err)
	}
}
