package clitest

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/pgEdge/pgedge-cli/internal/cli"
	"github.com/pgEdge/pgedge-cli/internal/module"
)

// A flag value the caller got wrong is a bad invocation, so it exits 2
// and nothing is sent.
//
// EVERY ROW IS RUN TWICE, and the second run is what makes the first
// mean anything. A row whose other required flags are wrong would exit
// 2 from cobra, and the bad-value assertion would pass having tested
// nothing. So each row also runs with a VALID value for the flag under
// test and asserts the result is NOT 2 — reaching the auth failure or
// the network instead, which only happens once the command is
// otherwise well-formed.
//
// The runs need no credentials because every validation here happens
// BEFORE the client is built.
var flagValueCases = []struct {
	// args is the command path plus every OTHER required flag.
	args []string
	flag string
	// bad values must each exit 2; good must not.
	bad  []string
	good string
}{
	{
		args: []string{"starfleet", "managed", "backup", "list"},
		flag: "--created-after",
		bad:  []string{"notatime", ""},
		good: "2026-08-01T00:00:00Z",
	},
	{
		args: []string{"starfleet", "managed", "backup", "list"},
		flag: "--created-before",
		bad:  []string{"notatime", ""},
		good: "2026-08-01T00:00:00Z",
	},
}

// TestAMalformedFlagValueIsAUsageError is the mechanical gate over the
// whole set: it fails when a row regresses.
//
// What it cannot do is find a site nobody enumerated, and it cannot
// hold a PROPERTY either: substitute every row's empty-value case for
// another malformed string and both counts below still pass while the
// empty-is-absent mutation survives. TestApplyCreatedRange in
// internal/starfleet/conn is where that property lives, and it kills
// the mutation with this table thinned.
func TestAMalformedFlagValueIsAUsageError(t *testing.T) {
	// Both counts, because a row count alone does not pin coverage:
	// dropping "" from a row's bad slice leaves the row count
	// untouched and lets the empty-value mutation of
	// ApplyCreatedRange live, which only the "" cases kill.
	if len(flagValueCases) < 2 {
		t.Fatalf("flagValueCases has %d rows; a shrinking list is how "+
			"this gate stops covering the sweep it pins",
			len(flagValueCases))
	}
	cases := 0
	for _, c := range flagValueCases {
		cases += len(c.bad)
	}
	if cases < 4 {
		t.Fatalf("flagValueCases carries %d bad values across %d rows; "+
			"a row whose cases were thinned still counts as a row",
			cases, len(flagValueCases))
	}
	for _, c := range flagValueCases {
		name := strings.Join(c.args, " ") + " " + c.flag
		for _, bad := range c.bad {
			t.Run(name+"="+bad, func(t *testing.T) {
				args := append(append([]string{}, c.args...), c.flag, bad)
				if got := runForExit(t, args...); got != cli.ExitUsage {
					t.Errorf("exit = %d, want %d for %s %q",
						got, cli.ExitUsage, c.flag, bad)
				}
			})
		}
		t.Run(name+" (valid value is not a usage error)", func(t *testing.T) {
			args := append(append([]string{}, c.args...), c.flag, c.good)
			if got := runForExit(t, args...); got == cli.ExitUsage {
				t.Errorf("exit = 2 for a VALID %s %q — the row's other "+
					"flags are wrong, so its bad-value cases prove "+
					"nothing", c.flag, c.good)
			}
		})
	}
}

// The profile timeout and cert checks live in cp, whose validation
// runs with no server and no credentials for a different reason:
// these are read before any connection is resolved at all. They are
// here so the gate covers the set it claims, not only internal/controlplane/cmd's unit tests.
func TestControlplaneProfileAndCertValuesAreUsageErrors(t *testing.T) {
	t.Run("a malformed profile timeout", func(t *testing.T) {
		home := t.TempDir()
		writeControlplaneTimeoutProfile(t, home, "10 minutes")
		if got := runForExitInHome(t, home,
			"controlplane", "cluster", "info"); got != cli.ExitUsage {
			t.Errorf("exit = %d, want %d", got, cli.ExitUsage)
		}
	})
	// The escape hatch, and the precedence rule it rests on: a
	// --timeout on the command line has already replaced whatever the
	// profile says, so the bad value must not still be fatal.
	t.Run("--timeout overrides it", func(t *testing.T) {
		home := t.TempDir()
		writeControlplaneTimeoutProfile(t, home, "10 minutes")
		if got := runForExitInHome(t, home, "controlplane", "config", "view",
			"--timeout", "30s"); got == cli.ExitUsage {
			t.Error("exit = 2 with --timeout given; the flag must " +
				"beat the profile, or a bad profile cannot be worked " +
				"around")
		}
	})
	// doctor and config view diagnose the profile, so they report the
	// bad value rather than refusing to print anything.
	for _, args := range [][]string{
		{"controlplane", "doctor"}, {"controlplane", "config", "view"},
	} {
		t.Run(strings.Join(args, " ")+" still reports", func(t *testing.T) {
			home := t.TempDir()
			writeControlplaneTimeoutProfile(t, home, "10 minutes")
			if got := runForExitInHome(t, home, args...); got != 0 {
				t.Errorf("exit = %d, want 0: this is the command an "+
					"operator runs to find out what is wrong", got)
			}
		})
	}
	t.Run("an unreadable cert path", func(t *testing.T) {
		home := t.TempDir()
		got := runForExitInHome(t, home, "controlplane", "config", "set",
			"--base-url", "https://cp:3000",
			"--ca-cert", home+"/not-there.pem")
		if got != cli.ExitUsage {
			t.Errorf("exit = %d, want %d", got, cli.ExitUsage)
		}
	})
}

func runForExitInHome(t *testing.T, home string, args ...string) int {
	t.Helper()
	t.Setenv("HOME", home)

	rt := &module.Runtime{Stdin: strings.NewReader("")}
	root := cli.NewRootCmd(rt)
	for _, m := range Modules() {
		c, err := m.Command(rt)
		if err != nil {
			t.Fatal(err)
		}
		root.AddCommand(c)
	}
	root.SetArgs(args)
	root.SetOut(io.Discard)
	root.SetErr(io.Discard)
	return cli.ExitCode(root.Execute())
}

// writeControlplaneTimeoutProfile plants a config whose controlplane profile carries the
// given timeout: value, and a base URL that refuses instantly so no
// case here can reach a real Control Plane -- one may be running on
// localhost:3000 on a developer's machine.
func writeControlplaneTimeoutProfile(t *testing.T, home, timeout string) {
	t.Helper()
	dir := filepath.Join(home, ".pgedge", "cli")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	body := "current_profile: default\nprofiles:\n  default:\n" +
		"    controlplane:\n      base_url: http://127.0.0.1:1\n" +
		"      timeout: \"" + timeout + "\"\n"
	if err := os.WriteFile(
		filepath.Join(dir, "config.yaml"), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}
