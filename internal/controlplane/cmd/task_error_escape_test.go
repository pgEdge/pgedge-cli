package cmd

import (
	"strings"
	"testing"

	"github.com/pgEdge/pgedge-cli/internal/controlplane/api"
)

func TestPrintTaskErrorEscapesControlCharacters(t *testing.T) {
	tests := []struct {
		name, errText, want string
	}{
		{
			"ANSI sequence",
			"failed:\n  \x1b[2Jcleared",
			"\nError\nfailed:\n  " + `\x1b[2Jcleared` + "\n",
		},
		{
			"carriage return",
			"plan failed\rforged line\nsecond",
			"\nError\nplan failed" + `\r` + "forged line\nsecond\n",
		},
		{
			"invalid UTF-8",
			"bad\xff byte\nnext",
			"\nError\nbad" + `\xff` + " byte\nnext\n",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rt, out, _ := newTestRuntime(t, "", "text")
			task := api.Task{Error: &tc.errText}
			if err := printTaskError(rt, task); err != nil {
				t.Fatalf("printTaskError: %v", err)
			}
			got := out.String()
			if strings.ContainsAny(got, "\x1b\r") || strings.Contains(got, "\xff") {
				t.Errorf("raw control character in %q", got)
			}
			if got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}
