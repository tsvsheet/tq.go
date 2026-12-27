package command

import "testing"

// Each flag has an environment variable, and the flag is the stronger one.
func TestOptions_environment(t *testing.T) {
	formula := file(t, "f\n=1+1\n")
	for name, c := range map[string]struct {
		value, args, out string
		code             ExitCode
	}{
		"TQ_NO_HEADER":  {"true", "select [1] | limit 1", "name\n", OK},
		"TQ_STRICT":     {"true", "derive d = 1/0", "", Failure},
		"TQ_RAW":        {"true", "select f;" + formula, "f\n=1+1\n", OK},
		"TQ_MAX_CELLS":  {"1", "select name", "", Failure},
		"TQ_AT":         {"2001-02-03T04:05:06Z", "derive y = year(now()) | select y | limit 1", "y\n2001\n", OK},
		"TQ_LOG_LEVEL":  {"loud", "select name", "", Failure},
		"TQ_LOG_FORMAT": {"xml", "--log-format;text;select name | limit 1", "name\nalpha\n", OK},
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv(name, c.value)
			if got := call(t, split(c.args)...); got.out != c.out || got.code != c.code {
				t.Fatalf("got %+v, want %q and code %d", got, c.out, c.code)
			}
		})
	}
}
