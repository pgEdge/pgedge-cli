package cmd

import (
	"strings"
	"testing"

	"github.com/pgEdge/pgedge-cli/internal/starfleet/managed/api"
	"github.com/pgEdge/pgedge-cli/internal/testsupport"
)

func TestPrintTaskDetailEscapesErrorText(t *testing.T) {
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
			rt, out, _ := testsupport.NewRuntime(t, "", "text")
			task := api.Task{Status: "failed", Error: &tc.errText}
			if err := printTaskDetail(rt, &task); err != nil {
				t.Fatalf("printTaskDetail: %v", err)
			}
			got := out.String()
			if strings.ContainsAny(got, "\x1b\r") || strings.Contains(got, "\xff") {
				t.Errorf("raw control character in %q", got)
			}
			if !strings.HasSuffix(got, tc.want) {
				t.Errorf("got %q, want suffix %q", got, tc.want)
			}
		})
	}
}
