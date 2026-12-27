package command

import (
	"strings"
	"testing"
)

func TestCompletionScript(t *testing.T) {
	for _, shell := range []string{"bash", "zsh", "fish"} {
		got := call(t, "completion", shell)
		if got.code != OK || got.err != "" || !strings.Contains(got.out, "tq") {
			t.Errorf("completion %s = %+v", shell, got)
		}
	}
}
