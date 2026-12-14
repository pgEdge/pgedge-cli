package cmd

import (
	"context"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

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

// NewDatabasePostgRESTKeyCmd builds `database postgrest key`, which
// manages the API keys that authenticate PostgREST requests.
func NewDatabasePostgRESTKeyCmd(rt *module.Runtime) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "key",
		Aliases: []string{"keys"},
		Short:   "Manage a database's PostgREST API keys",
		Long: `key manages the API keys that authenticate requests to a
managed database's PostgREST API. A request carries a key in the
apikey header or as "Authorization: Bearer <key>".

A publishable key acts as the anon role and is meant for browsers.
A secret key acts as a role you created and is meant for your own
servers. PostgREST must be deployed on the database first.

Example:
  pgedge starfleet managed database postgrest key create <database_id> \
    --name browser --kind publishable
  pgedge starfleet managed database postgrest key list <database_id>`,
		Args: cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error {
			return c.Help()
		},
	}
	cmd.AddCommand(
		newPostgRESTKeyListCmd(rt),
		newPostgRESTKeyCreateCmd(rt),
		newPostgRESTKeyRevokeCmd(rt),
	)
	return cmd
}

// --- list ---

func newPostgRESTKeyListCmd(rt *module.Runtime) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list [<database_id>]",
		Short: "List a database's PostgREST API keys",
		Long: `list shows a database's PostgREST API keys, oldest first.
Revoked keys are not listed.

STATUS is "active" once the database accepts the key's role,
"pending" until the role has been checked, and "refused" when it is
not accepted. The text output prints each refusal's reason on
stderr. A refused key stays refused: fix what the reason names, then
create a new key for the role.

Under -o json or -o yaml, a publishable key carries its token. A
secret key's token is never listed.

The argument takes a full UUID. In a folder linked with 'database
link', the ID can be left out.

Example:
  pgedge starfleet managed database postgrest key list <database_id>
  pgedge starfleet managed database postgrest key list <database_id> -o json`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, _, err := databaseArg(rt, args, 0)
			if err != nil {
				return err
			}
			client, err := clientFromCmd(rt, cmd)
			if err != nil {
				return err
			}
			resp, err := client.ListPostgRESTKeysWithResponse(
				context.Background(), id)
			if err != nil {
				return fmt.Errorf("list PostgREST keys: %w", err)
			}
			if err := checkResponse(resp.StatusCode(),
				string(resp.Body)); err != nil {
				return err
			}

			if rt.Output.Structured() {
				return rt.Output.Print(resp.JSON200, nil)
			}
			keys := resp.JSON200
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

func newPostgRESTKeyCreateCmd(rt *module.Runtime) *cobra.Command {
	var name, kind, role string
	cmd := &cobra.Command{
		Use:   "create <database_id>",
		Short: "Create a PostgREST API key",
		Long: `create makes a named API key for a database's PostgREST API
and prints its token on stdout.

--kind publishable makes a key that acts as the anon role, for
browsers. --kind secret makes a key that acts as --role, for your own
servers. The role must already exist. Create it from a role manager,
not as admin or app, and grant it only what the key should be able
to do. The admin and app roles, and roles the platform reserves,
are refused.

A secret key's token is shown only in this output, so store it now.
The CLI warns on stderr when stdout is a terminal. A publishable
key's token can be read again with 'key list -o json'.

A new secret key is "pending" until the database has checked its
role, then "active" or "refused"; 'key list' shows which. Names are
unique among a database's keys, and a database holds at most 100
keys.

Creating a key leaves the database modifying until the key reaches
it, and other changes to the database are refused as busy until
then. --wait (or --follow, which reports the same) prints the token,
then polls until the database is available again: exit 0, exit 1 if
it settles on another status, exit 3 if --wait-timeout passes first.

The argument takes a full UUID.

Example:
  pgedge starfleet managed database postgrest key create <database_id> \
    --name browser --kind publishable
  (umask 077; set -C; pgedge starfleet managed database postgrest key \
    create <database_id> --name server --kind secret --role api_writer \
    > server.key)`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := parseUUIDArg(args[0], "database ID")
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
			resp, err := client.CreatePostgRESTKeyWithResponse(
				context.Background(), id, body)
			if err != nil {
				return fmt.Errorf("create PostgREST key: %w", err)
			}
			// The shared 409 reading is "busy, retry", which a taken
			// name never clears; a busy database answers 409 too.
			if resp.StatusCode() == http.StatusConflict &&
				strings.Contains(string(resp.Body), postgrestKeyNameTaken) {
				return newExitError(fmt.Sprintf("this database already "+
					"has a PostgREST key named %q; choose another --name",
					name), ExitGeneral)
			}
			if err := checkResponse(resp.StatusCode(),
				string(resp.Body)); err != nil {
				return err
			}
			key := resp.JSON201
			if key == nil {
				return fmt.Errorf("create PostgREST key: the API " +
					"returned no key")
			}
			if err := printCreatedPostgRESTKey(rt, key); err != nil {
				return err
			}
			return awaitPostgRESTKeyDelivery(rt, client, id.String())
		},
	}
	f := cmd.Flags()
	f.StringVar(&name, "name", "", fmt.Sprintf(
		"Name for the key, unique among the database's keys "+
			"(1-%d characters)", postgrestKeyMaxName))
	f.StringVar(&kind, "kind", "",
		"Key kind: publishable (acts as anon) or secret (acts as --role)")
	f.StringVar(&role, "role", "",
		"Role a secret key acts as; not accepted for a publishable key")
	_ = cmd.MarkFlagRequired("name")
	_ = cmd.MarkFlagRequired("kind")
	addPostgRESTKeyWaitFlags(cmd)
	cli.MarkMutating(cmd)
	return cmd
}

// postgrestKeyRequest checks the create flags against the spec before
// the client is built, so a mistake the caller can see answers exit 2
// rather than exit 5 with no credentials configured.
func postgrestKeyRequest(
	name, kind, role string, roleSet bool,
) (api.CreatePostgRESTKeyJSONRequestBody, error) {
	var body api.CreatePostgRESTKeyJSONRequestBody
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
func printCreatedPostgRESTKey(rt *module.Runtime, k *api.PostgRESTKey) error {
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

func newPostgRESTKeyRevokeCmd(rt *module.Runtime) *cobra.Command {
	var force bool
	cmd := &cobra.Command{
		Use:   "revoke <database_id> <key_id>",
		Short: "Revoke a PostgREST API key",
		Long: `revoke stops a PostgREST API key from working. Other keys
are unaffected. A revoked key cannot be restored; create a new one
instead.

The API accepts the revoke at once, and requests carrying the key
are refused once the change reaches the database. Until then the
database is modifying, and other changes to it are refused as busy.
--wait (or --follow, which reports the same) polls until the
database is available again, when the key no longer works: exit 0,
exit 1 if it settles on another status, exit 3 if --wait-timeout
passes first.

Revoking is destructive, so it prompts for confirmation unless
--force is given. The database ID takes a full UUID, and the key ID
is the ID column of 'key list'.

Example:
  pgedge starfleet managed database postgrest key revoke <database_id> <key_id> \
    --wait`,
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := parseUUIDArg(args[0], "database ID")
			if err != nil {
				return err
			}
			keyID := args[1]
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
			resp, err := client.RevokePostgRESTKey(
				context.Background(), id, keyID)
			if err != nil {
				return fmt.Errorf("revoke PostgREST key: %w", err)
			}
			if err := checkEmptyBodyResponse(
				resp, "revoke PostgREST key"); err != nil {
				return err
			}
			fmt.Fprintf(rt.Stderr, "PostgREST key %s revoked.\n",
				output.Sanitize(keyID))
			return awaitPostgRESTKeyDelivery(rt, client, id.String())
		},
	}
	cmd.Flags().BoolVar(&force, "force", false,
		"Skip the confirmation prompt")
	addPostgRESTKeyWaitFlags(cmd)
	cli.MarkMutating(cmd)
	return cmd
}

// --- wait ---

func addPostgRESTKeyWaitFlags(cmd *cobra.Command) {
	addWaitFlags(cmd)
	cmd.Flags().Lookup("wait").Usage =
		"Wait until the database is available again"
	cmd.Flags().Lookup("follow").Usage = "Same as --wait"
}

// awaitPostgRESTKeyDelivery waits on the database, not the key: the
// key request marks the database modifying before it answers, and a
// publishable key reads active while delivery is still running.
func awaitPostgRESTKeyDelivery(
	rt *module.Runtime, client *api.ClientWithResponses, id string,
) error {
	if !waitFlag && !followFlag {
		return nil
	}
	deadline := time.Now().Add(time.Duration(waitTimeoutFlag) * time.Second)
	return awaitSettled(rt, databaseSettle(client, id, "available"),
		deadline, waitTimeoutFlag,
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
