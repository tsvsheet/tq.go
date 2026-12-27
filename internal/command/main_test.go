package command

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// repos is a table with a header.
const repos = "name\tstars\nalpha\t1500\nbeta\t900\ngamma\t2000\n"

// result is the outcome of one call of the program.
type result struct {
	out, err string
	code     ExitCode
}

// piped runs the program with arguments and an input. Its clock shows the last second
// of 1999.
func piped(t *testing.T, in io.Reader, args ...string) result {
	t.Helper()
	var out, errOut bytes.Buffer
	code := Main(t.Context(), Env{
		In: in, Out: &out, Err: &errOut, Version: "1.2.3",
		Now: func() time.Time { return time.Date(1999, 12, 31, 23, 59, 59, 0, time.UTC) },
	}, append([]string{"tq"}, args...))
	return result{out: out.String(), err: errOut.String(), code: code}
}

// call runs the program with arguments. Its input is repos.
func call(t *testing.T, args ...string) result {
	t.Helper()
	return piped(t, strings.NewReader(repos), args...)
}

// split returns the arguments that a text holds between semicolons.
func split(args string) []string {
	if args == "" {
		return nil
	}
	return strings.Split(args, ";")
}

// file writes a file of the test and returns its path.
func file(t *testing.T, text string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "table.tsv")
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestMain_output(t *testing.T) {
	path := file(t, "k\tv\nx\t=1+1\n")
	for name, c := range map[string]struct{ args, out string }{
		"stdin":            {"select name", "name\nalpha\nbeta\ngamma\n"},
		"dash":             {"select name | limit 1;-", "name\nalpha\n"},
		"empty path":       {"select name | limit 1;", "name\nalpha\n"},
		"file":             {"select v;" + path, "v\n2\n"},
		"raw":              {"--raw;select v;" + path, "v\n=1+1\n"},
		"flag at the end":  {"select v;" + path + ";--raw", "v\n=1+1\n"},
		"pipeline":         {"where [stars] > 1000 | sort -stars | select name", "name\ngamma\nalpha\n"},
		"no header":        {"--no-header;select [2] | limit 2", "stars\n1500\n"},
		"error is data":    {"derive e = 1/0 | select e | limit 1", "e\n#DIV/0!\n"},
		"clock":            {"derive t = now() | select t | limit 1", "t\n1999-12-31 23:59:59\n"},
		"at":               {"--at;2001-02-03T04:05:06Z;derive t = now() | select t | limit 1", "t\n2001-02-03 04:05:06\n"},
		"max-cells":        {"--max-cells;8;select name | limit 1", "name\nalpha\n"},
		"max-cells of all": {"--max-cells;0;select name | limit 1", "name\nalpha\n"},
		"version":          {"--version", "tq version 1.2.3\n"},
	} {
		t.Run(name, func(t *testing.T) {
			if got := call(t, split(c.args)...); got != (result{out: c.out, code: OK}) {
				t.Fatalf("got %+v, want %q", got, c.out)
			}
		})
	}
}

// The output of one run is a table that the next run reads.
func TestMain_composes(t *testing.T) {
	first := call(t, "select name, stars")
	second := piped(t, strings.NewReader(first.out), "where [stars] > 1000 | select name")
	if want := "name\nalpha\ngamma\n"; second.out != want {
		t.Fatalf("got %+v, want %q", second, want)
	}
}

// An error is one line on the error stream, and no output. The exit code is 2 only
// for the syntax of the query.
func TestMain_error(t *testing.T) {
	for args, c := range map[string]struct {
		want string
		code ExitCode
	}{
		"":                             {"missing required argument: query", Failure},
		"bogus":                        {"tq syntax error: line 1 column 0", BadQuery},
		"select name |\nbogus":         {"line 2 column 0", BadQuery},
		"bogus;missing.tsv":            {"tq syntax error", BadQuery},
		"select nope":                  {"unknown column", Failure},
		"where A1 > 1":                 {"reference", Failure},
		"--no-header;rename [1] as x":  {"header", Failure},
		"--strict;derive d = 1/0":      {"#DIV/0!", Failure},
		"--max-cells;7;select name":    {"cell ceiling", Failure},
		"--max-cells;-1;select name":   {"invalid usage: --max-cells is negative", Failure},
		"--at;2026-01-02;select name":  {"invalid --at time", Failure},
		"select name;missing.tsv":      {"failed to open file", Failure},
		"select name;a.tsv;b.tsv":      {"too many arguments: unexpected b.tsv", Failure},
		"--bogus;select name":          {"invalid usage", Failure},
		"--log-level;loud;select name": {"invalid usage: unknown log level", Failure},
		"--log-format;xml;select name": {"invalid usage: unknown log format", Failure},
		"--log-level;loud;man":         {"unknown log level", Failure},
		"man;extra":                    {"too many arguments: unexpected extra", Failure},
		"man;--bogus":                  {"invalid usage", Failure},
		"completion":                   {"missing required argument: shell", Failure},
		"completion;powershell":        {"unsupported shell: powershell", Failure},
		"completion;bash;extra":        {"too many arguments: unexpected extra", Failure},
		"help;bogus":                   {"No help topic", Failure},
	} {
		t.Run(args, func(t *testing.T) {
			got := call(t, split(args)...)
			if got.code != c.code || got.out != "" || !strings.Contains(got.err, c.want) ||
				!strings.Contains(got.err, "level=ERROR msg=tq error=") || strings.Count(got.err, "\n") != 1 {
				t.Fatalf("got %+v, want code %d and %q", got, c.code, c.want)
			}
		})
	}
}

// brokenPipe is a stream that fails.
type brokenPipe struct{}

// errPipe is the error of a broken pipe.
var errPipe = errors.New("broken pipe")

func (brokenPipe) Read([]byte) (int, error)  { return 0, errPipe }
func (brokenPipe) Write([]byte) (int, error) { return 0, errPipe }

func TestMain_streamErrors(t *testing.T) {
	if got := piped(t, brokenPipe{}, "select name"); got.code != Failure || !strings.Contains(got.err, "broken pipe") {
		t.Errorf("read: %+v", got)
	}
	for _, args := range []string{"select name", "man"} {
		var errOut bytes.Buffer
		env := Env{In: strings.NewReader(repos), Out: brokenPipe{}, Err: &errOut, Now: time.Now}
		if code := Main(t.Context(), env, []string{"tq", args}); code != Failure ||
			!strings.Contains(errOut.String(), "broken pipe") {
			t.Errorf("%s: code %d, errors %q", args, code, errOut.String())
		}
	}
}
