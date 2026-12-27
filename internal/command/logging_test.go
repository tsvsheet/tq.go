package command

import (
	"strings"
	"testing"
)

func TestLogging(t *testing.T) {
	for args, want := range map[string]string{
		"--log-format;json;bogus": `"level":"ERROR","msg":"tq","error":"tq syntax error`,
		"--log-level;debug;bogus": "level=ERROR msg=tq",
		"--log-format;json;--bad": `"error":"invalid usage`,
	} {
		if got := call(t, split(args)...); !strings.Contains(got.err, want) {
			t.Errorf("%s: %+v, want %q", args, got, want)
		}
	}
	t.Setenv("TQ_LOG_FORMAT", "json")
	if got := call(t, "bogus"); !strings.HasPrefix(got.err, "{") {
		t.Errorf("environment: %+v, want JSON", got)
	}
}
