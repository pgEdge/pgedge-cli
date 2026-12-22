package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/pgEdge/pgedge-cli/internal/cli"
	"github.com/pgEdge/pgedge-cli/internal/module"
	"github.com/pgEdge/pgedge-cli/internal/output"
	"github.com/pgEdge/pgedge-cli/internal/starfleet/connstr"
	"github.com/pgEdge/pgedge-cli/internal/starfleet/managed/api"
	"github.com/spf13/cobra"
)

// postgrestKeyMaxName is CreatePostgRESTKeyRequest.name's maxLength.
const postgrestKeyMaxName = 64

// postgrestKeyNameTaken is the API's 409 message for a duplicate name.
const postgrestKeyNameTaken = "a key with that name already exists"

// postgrestTokenChars is a key token's alphabet: a pgedge_pk_ or
// pgedge_sk_ prefix on a JWT. A token outside it is refused rather
// than escaped, since an escaped credential no longer works.
var postgrestTokenChars = regexp.MustCompile(`^[A-Za-z0-9_.-]+$`)

// postgrestKeyIDChars refuses a key ID that would change the request
// path; the spec types it as a free string, so nothing tighter.
var postgrestKeyIDChars = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

var postgrestKeyColumns = []string{
	"ID", "NAME", "KIND", "ROLE", "STATUS", "CREATED",
}

// keyTarget names whose keys a command manages; branch is uuid.Nil
// for a database's own keys.
type keyTarget struct {
	database, branch uuid.UUID
}

// postgrestKeyScope is what differs between a database's keys and a
// branch's: the arguments naming the target, the endpoints, the help
// text, and what --wait polls.
type postgrestKeyScope struct {
	noun string // "database" or "branch"
	args string // usage words naming the target
	argc int

	groupLong, listLong, createLong, revokeLong string

	// listTarget, when set, reads the target for list, which alone may
	// take its database from a linked folder.
	listTarget func(rt *module.Runtime, args []string) (keyTarget, error)

	list func(context.Context, *api.ClientWithResponses, keyTarget) (
		int, []byte, *[]api.PostgRESTKey, error)
	create func(context.Context, *api.ClientWithResponses, keyTarget,
		api.CreatePostgRESTKeyRequest) (int, []byte, *api.CreatedPostgRESTKey, error)
	revoke func(context.Context, *api.ClientWithResponses, keyTarget,
		string) (int, []byte, *api.RevokedPostgRESTKey, error)
	settle func(*api.ClientWithResponses, keyTarget) settleTarget
}

// parseTarget reads the scope's UUID arguments from args.
func (s postgrestKeyScope) parseTarget(args []string) (keyTarget, error) {
	var t keyTarget
	var err error
	if t.database, err = parseUUIDArg(args[0], "database ID"); err != nil {
		return t, err
	}
	if s.argc == 2 {
		t.branch, err = parseUUIDArg(args[1], "branch ID")
	}
	return t, err
}

// NewDatabasePostgRESTKeyCmd builds `database postgrest key`, which
// manages the API keys that authenticate PostgREST requests.
func NewDatabasePostgRESTKeyCmd(rt *module.Runtime) *cobra.Command {
	return newPostgRESTKeyGroupCmd(rt, databaseKeyScope)
}

// newBranchPostgRESTKeyCmd builds `database branch postgrest key`.
func newBranchPostgRESTKeyCmd(rt *module.Runtime) *cobra.Command {
	return newPostgRESTKeyGroupCmd(rt, branchKeyScope)
}

func newPostgRESTKeyGroupCmd(
	rt *module.Runtime, scope postgrestKeyScope,
) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "key",
		Aliases: []string{"keys"},
		Short:   fmt.Sprintf("Manage a %s's PostgREST API keys", scope.noun),
		Long:    scope.groupLong,
		Args:    cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error {
			return c.Help()
		},
	}
	cmd.AddCommand(
		newPostgRESTKeyListCmd(rt, scope),
		newPostgRESTKeyCreateCmd(rt, scope),
		newPostgRESTKeyRevokeCmd(rt, scope),
	)
	return cmd
}

// --- list ---

func newPostgRESTKeyListCmd(
	rt *module.Runtime, scope postgrestKeyScope,
) *cobra.Command {
	use, args := "list "+scope.args, cobra.ExactArgs(scope.argc)
	if scope.argc == 1 {
		use, args = "list [<database_id>]", cobra.MaximumNArgs(1)
	}
	cmd := &cobra.Command{
		Use:   use,
		Short: fmt.Sprintf("List a %s's PostgREST API keys", scope.noun),
		Long:  scope.listLong,
		Args:  args,
		RunE: func(cmd *cobra.Command, args []string) error {
			parse := scope.listTarget
			if parse == nil {
				parse = func(_ *module.Runtime, a []string) (keyTarget, error) {
					return scope.parseTarget(a)
				}
			}
			t, err := parse(rt, args)
			if err != nil {
				return err
			}
			client, err := clientFromCmd(rt, cmd)
			if err != nil {
				return err
			}
			status, body, keys, err := scope.list(
				context.Background(), client, t)
			if err != nil {
				return fmt.Errorf("list PostgREST keys: %w", err)
			}
			if err := checkResponse(status, string(body)); err != nil {
				return err
			}

			if rt.Output.Structured() {
				return rt.Output.Print(keys, nil)
			}
			if keys == nil || len(*keys) == 0 {
				fmt.Fprintln(rt.Stderr, "No PostgREST keys found.")
				return nil
			}
			rows := make([]output.Row, 0, len(*keys))
			for _, k := range *keys {
				rows = append(rows, postgrestKeyRowFrom(k))
			}
			if err := rt.Output.Print(rows, postgrestKeyColumns); err != nil {
				return err
			}
			for _, k := range *keys {
				if k.Status == api.PostgRESTKeyStatusRefused &&
					k.StatusMessage != nil {
					fmt.Fprintf(rt.Stderr, "Key %s is refused: %s\n",
						output.Sanitize(k.Name),
						output.Sanitize(*k.StatusMessage))
				}
			}
			return nil
		},
	}
	return cmd
}

// --- create ---

func newPostgRESTKeyCreateCmd(
	rt *module.Runtime, scope postgrestKeyScope,
) *cobra.Command {
	var name, kind, role string
	cmd := &cobra.Command{
		Use:   "create " + scope.args,
		Short: "Create a PostgREST API key",
		Long:  scope.createLong,
		Args:  cobra.ExactArgs(scope.argc),
		RunE: func(cmd *cobra.Command, args []string) error {
			t, err := scope.parseTarget(args)
			if err != nil {
				return err
			}
			body, err := postgrestKeyRequest(name, kind, role,
				cmd.Flags().Changed("role"))
			if err != nil {
				return err
			}
			client, err := clientFromCmd(rt, cmd)
			if err != nil {
				return err
			}
			status, respBody, key, err := scope.create(
				context.Background(), client, t, body)
			if err != nil {
				return fmt.Errorf("create PostgREST key: %w", err)
			}
			// The shared 409 reading is "busy, retry", which a taken
			// name never clears; a busy target answers 409 too.
			if status == http.StatusConflict &&
				strings.Contains(string(respBody), postgrestKeyNameTaken) {
				return newExitError(fmt.Sprintf("this %s already "+
					"has a PostgREST key named %q; choose another --name",
					scope.noun, name), ExitGeneral)
			}
			if err := checkResponse(status, string(respBody)); err != nil {
				return err
			}
			if key == nil {
				return fmt.Errorf("create PostgREST key: the API " +
					"returned no key")
			}
			if err := printCreatedPostgRESTKey(rt, key); err != nil {
				return err
			}
			return awaitKeyChange(rt, client, scope.settle(client, t),
				key.TaskId)
		},
	}
	f := cmd.Flags()
	f.StringVar(&name, "name", "", fmt.Sprintf(
		"Name for the key, unique among the %s's keys "+
			"(1-%d characters)", scope.noun, postgrestKeyMaxName))
	f.StringVar(&kind, "kind", "",
		"Key kind: publishable (acts as anon) or secret (acts as --role)")
	f.StringVar(&role, "role", "",
		"Role a secret key acts as; not accepted for a publishable key")
	_ = cmd.MarkFlagRequired("name")
	_ = cmd.MarkFlagRequired("kind")
	addWaitFlags(cmd)
	cli.MarkMutating(cmd)
	return cmd
}

// postgrestKeyRequest checks the create flags against the spec before
// the client is built, so a mistake the caller can see answers exit 2
// rather than exit 5 with no credentials configured.
func postgrestKeyRequest(
	name, kind, role string, roleSet bool,
) (api.CreatePostgRESTKeyRequest, error) {
	var body api.CreatePostgRESTKeyRequest
	if n := utf8.RuneCountInString(name); n < 1 || n > postgrestKeyMaxName {
		return body, newExitError(fmt.Sprintf(
			"--name must be 1 to %d characters, got %d",
			postgrestKeyMaxName, n), ExitUsage)
	}
	k := api.PostgRESTKeyKind(strings.ToLower(kind))
	switch k {
	case api.Publishable:
		if roleSet {
			return body, newExitError("--role is not accepted with "+
				"--kind publishable, which always acts as anon",
				ExitUsage)
		}
	case api.Secret:
		if role == "" {
			return body, newExitError("--kind secret needs --role, "+
				"the role the key acts as", ExitUsage)
		}
		body.Role = &role
	default:
		return body, newExitError(fmt.Sprintf(
			"--kind must be publishable or secret, got %q", kind),
			ExitUsage)
	}
	body.Name = name
	body.Kind = k
	return body, nil
}

// printCreatedPostgRESTKey puts the token alone on stdout in text mode,
// so `> file` captures exactly the key, and the description on stderr.
func printCreatedPostgRESTKey(
	rt *module.Runtime, k *api.CreatedPostgRESTKey,
) error {
	if k.Kind == api.Secret && connstr.StdoutIsTerminal(rt) {
		fmt.Fprintln(rt.Stderr, "Warning: this output carries a "+
			"secret key's token, which is shown only once.")
	}
	if k.Token == nil || !postgrestTokenChars.MatchString(*k.Token) {
		return fmt.Errorf("create PostgREST key: key %s was created, "+
			"but the API returned no usable token; revoke it with "+
			"'postgrest key revoke'", output.Sanitize(k.Id))
	}
	if rt.Output.Structured() {
		return rt.Output.Print(k, nil)
	}
	fmt.Fprintf(rt.Stderr, "Created %s key %s (id: %s), acting as %s, "+
		"status %s.\n", output.Sanitize(string(k.Kind)),
		output.Sanitize(k.Name), output.Sanitize(k.Id),
		output.Sanitize(k.Role), output.Sanitize(string(k.Status)))
	_, err := fmt.Fprintln(rt.Stdout, *k.Token)
	return err
}

// --- revoke ---

func newPostgRESTKeyRevokeCmd(
	rt *module.Runtime, scope postgrestKeyScope,
) *cobra.Command {
	var force bool
	cmd := &cobra.Command{
		Use:   "revoke " + scope.args + " <key_id>",
		Short: "Revoke a PostgREST API key",
		Long:  scope.revokeLong,
		Args:  cobra.ExactArgs(scope.argc + 1),
		RunE: func(cmd *cobra.Command, args []string) error {
			t, err := scope.parseTarget(args)
			if err != nil {
				return err
			}
			keyID := args[scope.argc]
			if !postgrestKeyIDChars.MatchString(keyID) {
				return newExitError(fmt.Sprintf("key ID %q is not one "+
					"'key list' shows", keyID), ExitUsage)
			}
			prompt := fmt.Sprintf("Revoke PostgREST key %s? This cannot "+
				"be undone.", output.Sanitize(keyID))
			if err := cli.Confirm(rt, prompt, force); err != nil {
				return err
			}
			client, err := clientFromCmd(rt, cmd)
			if err != nil {
				return err
			}
			status, body, revoked, err := scope.revoke(
				context.Background(), client, t, keyID)
			if err != nil {
				return fmt.Errorf("revoke PostgREST key: %w", err)
			}
			if err := checkResponse(status, string(body)); err != nil {
				return err
			}
			if rt.Output.Structured() && revoked != nil {
				if err := rt.Output.Print(revoked, nil); err != nil {
					return err
				}
			}
			fmt.Fprintf(rt.Stderr, "PostgREST key %s revoked.\n",
				output.Sanitize(keyID))
			var taskID *string
			if revoked != nil {
				taskID = revoked.TaskId
			}
			return awaitKeyChange(rt, client, scope.settle(client, t), taskID)
		},
	}
	cmd.Flags().BoolVar(&force, "force", false,
		"Skip the confirmation prompt")
	addWaitFlags(cmd)
	cli.MarkMutating(cmd)
	return cmd
}

// readRevokeResponse reads revoke's 200, which names a task, and an
// empty 204 alike; the generated parser fails the second (see
// checkEmptyBodyResponse). A body it cannot read names no task, since
// the revoke itself succeeded.
func readRevokeResponse(resp *http.Response) (
	status int, body []byte, revoked *api.RevokedPostgRESTKey, err error,
) {
	defer func() { _ = resp.Body.Close() }()
	body, err = io.ReadAll(resp.Body)
	if err != nil {
		return 0, nil, nil, fmt.Errorf("read the response: %w", err)
	}
	var r api.RevokedPostgRESTKey
	if resp.StatusCode/100 != 2 || json.Unmarshal(body, &r) != nil ||
		r.TaskId == nil {
		return resp.StatusCode, body, nil, nil
	}
	return resp.StatusCode, body, &r, nil
}

// --- wait ---

func addAvailableAgainWaitFlags(cmd *cobra.Command, noun string) {
	addWaitFlags(cmd)
	cmd.Flags().Lookup("wait").Usage =
		"Wait until the " + noun + " is available again"
	cmd.Flags().Lookup("follow").Usage = "Same as --wait"
}

// awaitKeyChange follows the task delivering a key change, then waits
// for the target to be available again. The API names no task when
// another operation holds the target; the change goes out after it,
// so the target's status is all there is to wait on.
func awaitKeyChange(rt *module.Runtime, client *api.ClientWithResponses,
	target settleTarget, taskID *string,
) error {
	named := taskID != nil && *taskID != ""
	if !waitFlag && !followFlag {
		if named && !rt.Output.Structured() {
			fmt.Fprintf(rt.Stderr, "Monitor with: pgedge starfleet "+
				"managed task wait %s\n", output.Sanitize(*taskID))
		}
		return nil
	}
	if !named {
		fmt.Fprintf(rt.Stderr, "No task was queued for this change; it "+
			"is delivered after the operation holding the %s. Waiting "+
			"for the %s to be available again.\n",
			output.Sanitize(target.Noun), output.Sanitize(target.Noun))
		return awaitAvailableAgain(rt, target)
	}
	deadline := time.Now().Add(time.Duration(waitTimeoutFlag) * time.Second)
	if err := waitForTaskID(rt, client, target.ID, *taskID,
		waitTimeoutFlag, waitIntervalFlag, followFlag); err != nil {
		return err
	}
	return awaitSettled(rt, target, deadline, waitTimeoutFlag,
		time.Duration(max(waitIntervalFlag, 1))*time.Second)
}

// awaitAvailableAgain waits on the database or branch alone, for a
// change the API answers without a task.
func awaitAvailableAgain(rt *module.Runtime, target settleTarget) error {
	if !waitFlag && !followFlag {
		return nil
	}
	deadline := time.Now().Add(time.Duration(waitTimeoutFlag) * time.Second)
	return awaitSettled(rt, target, deadline, waitTimeoutFlag,
		time.Duration(max(waitIntervalFlag, 1))*time.Second)
}

// --- row adapter ---

type postgrestKeyRow struct {
	id, name, kind, role, status, created string
}

func (r postgrestKeyRow) Columns() []string {
	return []string{
		r.id, r.name, r.kind, r.role,
		output.ColorStatus(r.status), r.created,
	}
}

func postgrestKeyRowFrom(k api.PostgRESTKey) postgrestKeyRow {
	return postgrestKeyRow{
		id:      k.Id,
		name:    k.Name,
		kind:    string(k.Kind),
		role:    k.Role,
		status:  string(k.Status),
		created: output.FormatTime(k.CreatedAt.Format(time.RFC3339)),
	}
}
