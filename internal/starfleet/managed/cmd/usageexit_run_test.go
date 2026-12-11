package cmd

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/pgEdge/pgedge-cli/internal/starfleet/conn"
	"github.com/pgEdge/pgedge-cli/internal/testsupport"
)

// usageExitUUID is a well-formed database ID, so a case reaches the
// refusal under test rather than stopping at parseUUIDArg.
const usageExitUUID = "7f3a5c1e-3333-4000-8000-000000000abc"

// TestManagedClientSideRefusalsExitTwo is managed's half of the
// PostgREST contract. It is a separate test from byoc's because the
// two implementations are deliberately duplicated over different
// generated types, so a fix to one does not fix the other.
//
// Each case runs with no credentials, so a check left after
// clientFromCmd answers ExitAuth (5) rather than the usage code; the
// positive control proves the runner reaches that 5.
func TestManagedClientSideRefusalsExitTwo(t *testing.T) {
	cases := []struct {
		name string
		args []string
		want string
	}{
		{
			name: "postgrest deploy, --served-schemas explicitly empty",
			args: []string{"database", "postgrest", "deploy", usageExitUUID,
				"--served-schemas", ""},
			want: "--served-schemas takes 1 to 16 schemas, got 0",
		},
		{
			name: "postgrest deploy, --served-schemas bad name",
			args: []string{"database", "postgrest", "deploy", usageExitUUID,
				"--served-schemas", "public,My-Schema"},
			want: `"My-Schema" is not a schema name the API accepts`,
		},
		{
			name: "postgrest deploy, --cors-allowed-origins over 255",
			args: []string{"database", "postgrest", "deploy", usageExitUUID,
				"--cors", "--cors-allowed-origins",
				"https://" + strings.Repeat("a", 248)},
			want: "an origin is at most 255 characters, got 256",
		},
		{
			name: "database create, --replicas above range",
			args: []string{"database", "create", "--name", "mydb",
				"--size", "small", "--replicas", "3"},
			want: "--replicas must be between 0 and 2, got 3",
		},
		{
			name: "database create, --synchronous-replication without 2",
			args: []string{"database", "create", "--name", "mydb",
				"--size", "small", "--replicas", "1",
				"--synchronous-replication"},
			want: "--synchronous-replication is accepted only with --replicas 2",
		},
		{
			name: "database update, --synchronous-replication with 1",
			args: []string{"database", "update", usageExitUUID,
				"--replicas", "1", "--synchronous-replication"},
			want: "--synchronous-replication can be turned on only with 2 replicas",
		},
		{
			name: "database update, --replicas below range",
			args: []string{"database", "update", usageExitUUID,
				"--replicas", "-1"},
			want: "--replicas must be between 0 and 2, got -1",
		},
		{
			name: "rag update, --embedding-llm-provider anthropic",
			args: []string{"database", "rag", "update", usageExitUUID,
				"--embedding-llm-provider", "anthropic"},
			want: `unknown --embedding-llm-provider "anthropic"`,
		},
		{
			name: "rag update, --completion-llm-provider voyage",
			args: []string{"database", "rag", "update", usageExitUUID,
				"--completion-llm-provider", "voyage"},
			want: `unknown --completion-llm-provider "voyage"`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rt, _, _ := testsupport.NewRuntime(t, "", "text")
			var out bytes.Buffer
			err := runManaged(t, rt, &out, tc.args...)
			if err == nil {
				t.Fatal("want a refusal, got nil")
			}
			var ee *conn.ExitError
			if !errors.As(err, &ee) {
				t.Fatalf("err = %v, want *conn.ExitError", err)
			}
			if ee.Code() != conn.ExitUsage {
				t.Errorf("code = %d, want ExitUsage (%d); err = %v",
					ee.Code(), conn.ExitUsage, err)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Errorf("err = %q, want it to contain %q",
					err.Error(), tc.want)
			}
		})
	}

	t.Run("control: a complete postgrest deploy reaches credentials",
		func(t *testing.T) {
			rt, _, _ := testsupport.NewRuntime(t, "", "text")
			var out bytes.Buffer
			err := runManaged(t, rt, &out, "database", "postgrest",
				"deploy", usageExitUUID, "--served-schemas", "public")
			if err == nil {
				t.Fatal("want a credential failure, got nil")
			}
			var ee *conn.ExitError
			if !errors.As(err, &ee) {
				t.Fatalf("err = %v, want *conn.ExitError", err)
			}
			if ee.Code() != conn.ExitAuth {
				t.Fatalf("code = %d, want ExitAuth (%d); err = %v",
					ee.Code(), conn.ExitAuth, err)
			}
		})
}
