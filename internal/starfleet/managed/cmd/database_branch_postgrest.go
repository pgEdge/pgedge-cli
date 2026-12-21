package cmd

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/pgEdge/pgedge-cli/internal/cli"
	"github.com/pgEdge/pgedge-cli/internal/module"
	"github.com/pgEdge/pgedge-cli/internal/output"
	"github.com/pgEdge/pgedge-cli/internal/starfleet/connstr"
	"github.com/pgEdge/pgedge-cli/internal/starfleet/managed/api"
	"github.com/spf13/cobra"
)

// newDatabaseBranchPostgRESTCmd builds `database branch postgrest`.
func newDatabaseBranchPostgRESTCmd(rt *module.Runtime) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "postgrest",
		Short: "Manage PostgREST on a branch",
		Long: `postgrest manages the PostgREST API on a branch. A branch runs
PostgREST when its source database ran it when the branch was
created, with the source's settings and its own API keys.

update changes the browser origins allowed to call the branch's API,
the one setting a branch can change. key manages the branch's keys.

Example:
  pgedge starfleet managed database branch postgrest update \
    <database_id> <branch_id> --cors-allowed-origins https://app.example.com
  pgedge starfleet managed database branch postgrest key list \
    <database_id> <branch_id>`,
		Args: cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error {
			return c.Help()
		},
	}
	cmd.AddCommand(
		newBranchPostgRESTUpdateCmd(rt),
		newBranchPostgRESTKeyCmd(rt),
	)
	return cmd
}

func newBranchPostgRESTUpdateCmd(rt *module.Runtime) *cobra.Command {
	var origins []string
	cmd := &cobra.Command{
		Use:   "update <database_id> <branch_id>",
		Short: "Update PostgREST on a branch",
		Long: `update replaces the list of browser origins allowed to call
a branch's PostgREST API. The source database and its other branches
are unaffected.

--cors-allowed-origins takes the whole list. CORS is on while the
list has an origin and off when it is empty, so pass
--cors-allowed-origins "" to block every browser origin. Write each
origin as the browser sends it: lowercase scheme://host[:port], with
no path, no wildcard and no default port (:443 on https, :80 on
http), and a non-ASCII hostname in its punycode (xn--) form.

The change leaves the branch modifying until it is applied, and
other changes to the branch are refused as busy until then. --wait
(or --follow, which reports the same) polls until the branch is
available again: exit 0, exit 1 if it settles on another status,
exit 3 if --wait-timeout passes first.

Both arguments take a full UUID.

Example:
  pgedge starfleet managed database branch postgrest update \
    <database_id> <branch_id> --cors-allowed-origins https://app.example.com
  pgedge starfleet managed database branch postgrest update \
    <database_id> <branch_id> --cors-allowed-origins "" --wait`,
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			t, err := branchKeyScope.parseTarget(args)
			if err != nil {
				return err
			}
			if err := validateBranchOrigins(origins); err != nil {
				return err
			}
			client, err := clientFromCmd(rt, cmd)
			if err != nil {
				return err
			}
			// Non-nil, so an empty flag sends [] rather than null,
			// which the API refuses.
			body := api.SetBranchPostgRESTOriginsJSONRequestBody{
				AllowedOrigins: append([]string{}, origins...),
			}
			resp, err := client.SetBranchPostgRESTOriginsWithResponse(
				context.Background(), t.database, t.branch, body)
			if err != nil {
				return fmt.Errorf("update branch PostgREST: %w", err)
			}
			if err := checkResponse(resp.StatusCode(),
				string(resp.Body)); err != nil {
				return err
			}
			if rt.Output.Structured() && resp.JSON202 != nil {
				if err := rt.Output.Print(resp.JSON202, nil); err != nil {
					return err
				}
			}
			fmt.Fprintf(rt.Stderr, "Branch %s PostgREST origins update "+
				"requested.\n", output.Sanitize(t.branch.String()))
			return awaitAvailableAgain(rt, branchKeyScope.settle(client, t))
		},
	}
	cmd.Flags().StringSliceVar(&origins, "cors-allowed-origins", nil,
		fmt.Sprintf("Exact origins allowed, as scheme://host[:port] "+
			"with no default port, comma-separated (at most %d); "+
			"empty blocks every origin",
			postgrestMaxOrigins))
	_ = cmd.MarkFlagRequired("cors-allowed-origins")
	addAvailableAgainWaitFlags(cmd, "branch")
	cli.MarkMutating(cmd)
	return cmd
}

// validateBranchOrigins checks SetPostgRESTOriginsRequest's bounds,
// and the uniqueness the API also refuses, before the client is built.
func validateBranchOrigins(origins []string) error {
	if n := len(origins); n > postgrestMaxOrigins {
		return newExitError(fmt.Sprintf(
			"--cors-allowed-origins takes at most %d origins, got %d",
			postgrestMaxOrigins, n), ExitUsage)
	}
	seen := map[string]bool{}
	for _, o := range origins {
		if n := utf8.RuneCountInString(o); n > postgrestMaxOriginLen {
			return newExitError(fmt.Sprintf(
				"--cors-allowed-origins: an origin is at most %d "+
					"characters, got %d", postgrestMaxOriginLen, n),
				ExitUsage)
		}
		if seen[o] {
			return newExitError(fmt.Sprintf(
				"--cors-allowed-origins lists %q twice",
				output.Sanitize(o)), ExitUsage)
		}
		seen[o] = true
	}
	return nil
}

// --- the keys branch create mints ---

var branchCreatedKeyColumns = []string{
	"ID", "NAME", "KIND", "ROLE", "STATUS", "TOKEN",
}

type branchCreatedKeyRow struct {
	id, name, kind, role, status, token string
}

func (r branchCreatedKeyRow) Columns() []string {
	return []string{
		r.id, r.name, r.kind, r.role, output.ColorStatus(r.status), r.token,
	}
}

// printBranchCreatedKeys shows the keys branch create minted, whose
// secret tokens no later read returns. Text mode puts them on stdout as
// a table; structured mode already printed them inside the branch.
func printBranchCreatedKeys(
	rt *module.Runtime, branchID string, keys *[]api.PostgRESTKey,
) error {
	if keys == nil || len(*keys) == 0 {
		return nil
	}
	var unusable []string
	rows := make([]output.Row, 0, len(*keys))
	secret := false
	for _, k := range *keys {
		secret = secret || k.Kind == api.Secret
		if k.Token == nil || !postgrestTokenChars.MatchString(*k.Token) {
			unusable = append(unusable, output.Sanitize(k.Id))
			continue
		}
		rows = append(rows, branchCreatedKeyRow{
			id: k.Id, name: k.Name, kind: string(k.Kind), role: k.Role,
			status: string(k.Status), token: *k.Token,
		})
	}
	if secret && connstr.StdoutIsTerminal(rt) {
		fmt.Fprintln(rt.Stderr, "Warning: this output carries the "+
			"branch's secret key tokens, which are shown only once.")
	}
	if !rt.Output.Structured() && len(rows) > 0 {
		fmt.Fprintln(rt.Stderr, "The branch's PostgREST keys:")
		if err := rt.Output.Print(rows, branchCreatedKeyColumns); err != nil {
			return err
		}
	}
	if len(unusable) > 0 {
		return fmt.Errorf("create branch: branch %s was created, but "+
			"the API returned no usable token for PostgREST key %s; "+
			"revoke it with 'branch postgrest key revoke'",
			output.Sanitize(branchID), strings.Join(unusable, ", "))
	}
	return nil
}
