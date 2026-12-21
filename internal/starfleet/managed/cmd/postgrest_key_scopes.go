package cmd

import (
	"context"

	"github.com/pgEdge/pgedge-cli/internal/module"
	"github.com/pgEdge/pgedge-cli/internal/starfleet/managed/api"
)

var databaseKeyScope = postgrestKeyScope{
	noun: "database",
	args: "<database_id>",
	argc: 1,

	groupLong: `key manages the API keys that authenticate requests to a
managed database's PostgREST API. A request carries a key in the
apikey header or as "Authorization: Bearer <key>".

A publishable key acts as the anon role and is meant for browsers.
A secret key acts as a role you created and is meant for your own
servers. PostgREST must be deployed on the database first.

Example:
  pgedge starfleet managed database postgrest key create <database_id> \
    --name browser --kind publishable
  pgedge starfleet managed database postgrest key list <database_id>`,

	listLong: `list shows a database's PostgREST API keys, oldest first.
Revoked keys are not listed.

STATUS is "active" once the database accepts the key's role,
"pending" until the role has been checked, and "refused" when it is
not accepted. The text output prints each refusal's reason on
stderr. A refused key stays refused: fix what the reason names, then
create a new key for the role.

Under -o json or -o yaml, a publishable key carries its token. A
secret key's token is never listed.

The argument takes a full UUID. In a folder linked with 'database
link', the ID can be left out. A folder linked to a branch lists the
source database's keys, which do not work on the branch; use 'branch
postgrest key list' for the branch's own.

Example:
  pgedge starfleet managed database postgrest key list <database_id>
  pgedge starfleet managed database postgrest key list <database_id> -o json`,

	createLong: `create makes a named API key for a database's PostgREST API
and prints its token on stdout.

--kind publishable makes a key that acts as the anon role, for
browsers. --kind secret makes a key that acts as --role, for your own
servers. The role must already exist. Create it from a role manager,
not as admin or app, and grant it only what the key should be able
to do. The admin, app, app_read_only and anon roles, and roles
Postgres or the platform reserves, are refused; a key that acts as
anon is --kind publishable.

A secret key's token is shown only in this output, so store it now.
The CLI warns on stderr when stdout is a terminal. A publishable
key's token can be read again with 'key list -o json'.

A new secret key is "pending" until the database has checked its
role, then "active" or "refused"; 'key list' shows which. Names are
unique among a database's keys, and a database holds at most 100
keys. A key works on this database only, never on its branches.

Creating a key leaves the database modifying until the key reaches
it, and other changes to the database are refused as busy until
then. --wait prints the token, then follows the task delivering the
key until the database is available again: exit 0, exit 1 if the
task fails or the database settles on another status, exit 3 if
--wait-timeout passes first. --follow also streams the task's steps.
Without --wait, stderr names the task. When another operation holds
the database, the API queues no task, and --wait waits on the
database alone.

The argument takes a full UUID.

Example:
  pgedge starfleet managed database postgrest key create <database_id> \
    --name browser --kind publishable
  (umask 077; set -C; pgedge starfleet managed database postgrest key \
    create <database_id> --name server --kind secret --role api_writer \
    > server.key)`,

	revokeLong: `revoke stops a PostgREST API key from working. Other keys
are unaffected, including the copies a branch received when it was
created. A revoked key cannot be restored; create a new one instead.

The API accepts the revoke at once, and requests carrying the key
are refused once the change reaches the database. Until then the
database is modifying, and other changes to it are refused as busy.
--wait follows the task delivering the revoke until the database is
available again, when the key no longer works: exit 0, exit 1 if the
task fails or the database settles on another status, exit 3 if
--wait-timeout passes first. --follow also streams the task's steps.
Without --wait, stderr names the task, and -o json prints it as
task_id.

Revoking is destructive, so it prompts for confirmation unless
--force is given. The database ID takes a full UUID, and the key ID
is the ID column of 'key list'.

Example:
  pgedge starfleet managed database postgrest key revoke <database_id> <key_id> \
    --wait`,

	listTarget: func(rt *module.Runtime, args []string) (keyTarget, error) {
		id, _, err := databaseArg(rt, args, 0)
		return keyTarget{database: id}, err
	},
	list: func(ctx context.Context, c *api.ClientWithResponses,
		t keyTarget) (int, []byte, *[]api.PostgRESTKey, error) {
		resp, err := c.ListPostgRESTKeysWithResponse(ctx, t.database)
		if err != nil {
			return 0, nil, nil, err
		}
		return resp.StatusCode(), resp.Body, resp.JSON200, nil
	},
	create: func(ctx context.Context, c *api.ClientWithResponses,
		t keyTarget, body api.CreatePostgRESTKeyRequest,
	) (int, []byte, *api.CreatedPostgRESTKey, error) {
		resp, err := c.CreatePostgRESTKeyWithResponse(ctx, t.database, body)
		if err != nil {
			return 0, nil, nil, err
		}
		return resp.StatusCode(), resp.Body, resp.JSON201, nil
	},
	revoke: func(ctx context.Context, c *api.ClientWithResponses,
		t keyTarget, keyID string) (int, []byte, *api.RevokedPostgRESTKey, error) {
		resp, err := c.RevokePostgRESTKey(ctx, t.database, keyID)
		if err != nil {
			return 0, nil, nil, err
		}
		return readRevokeResponse(resp)
	},
	settle: func(c *api.ClientWithResponses, t keyTarget) settleTarget {
		return databaseSettle(c, t.database.String(), "available")
	},
}

var branchKeyScope = postgrestKeyScope{
	noun: "branch",
	args: "<database_id> <branch_id>",
	argc: 2,

	groupLong: `key manages the API keys that authenticate requests to a
branch's PostgREST API. A request carries a key in the apikey header
or as "Authorization: Bearer <key>".

A branch has its own keys. 'branch create' makes one for each key
the source database had, with the same name, kind and role, and
prints their tokens. The source database's keys never work on the
branch, and the branch's keys never work on the source.

A publishable key acts as the anon role and is meant for browsers.
A secret key acts as a role you created and is meant for your own
servers. The branch must run PostgREST, which it does when its
source database ran it when the branch was created.

Example:
  pgedge starfleet managed database branch postgrest key list \
    <database_id> <branch_id>
  pgedge starfleet managed database branch postgrest key create \
    <database_id> <branch_id> --name browser --kind publishable`,

	listLong: `list shows a branch's PostgREST API keys, oldest first.
Revoked keys are not listed.

STATUS is "active" once the branch accepts the key's role, "pending"
until the role has been checked, and "refused" when it is not
accepted. The text output prints each refusal's reason on stderr. A
refused key stays refused: fix what the reason names, then create a
new key for the role.

Under -o json or -o yaml, a publishable key carries its token. A
secret key's token is never listed.

Both arguments take a full UUID.

Example:
  pgedge starfleet managed database branch postgrest key list \
    <database_id> <branch_id>
  pgedge starfleet managed database branch postgrest key list \
    <database_id> <branch_id> -o json`,

	createLong: `create makes a named API key for a branch's PostgREST API and
prints its token on stdout.

--kind publishable makes a key that acts as the anon role, for
browsers. --kind secret makes a key that acts as --role, for your own
servers. The role must already exist on the branch. Create it from a
role manager, not as admin or app, and grant it only what the key
should be able to do. The admin, app, app_read_only and anon roles,
and roles Postgres or the platform reserves, are refused; a key that
acts as anon is --kind publishable.

A secret key's token is shown only in this output, so store it now.
The CLI warns on stderr when stdout is a terminal. A publishable
key's token can be read again with 'key list -o json'.

A new secret key is "pending" until the branch has checked its role,
then "active" or "refused"; 'key list' shows which. Names are unique
among a branch's keys, and a branch holds at most 100 keys.

Creating a key leaves the branch modifying until the key reaches it,
and other changes to the branch are refused as busy until then.
--wait prints the token, then follows the task delivering the key
until the branch is available again: exit 0, exit 1 if the task fails
or the branch settles on another status, exit 3 if --wait-timeout
passes first. --follow also streams the task's steps. Without --wait,
stderr names the task. When another operation holds the branch, the
API queues no task, and --wait waits on the branch alone.

Both arguments take a full UUID.

Example:
  pgedge starfleet managed database branch postgrest key create \
    <database_id> <branch_id> --name browser --kind publishable --wait
  (umask 077; set -C; pgedge starfleet managed database branch \
    postgrest key create <database_id> <branch_id> --name server \
    --kind secret --role api_writer > server.key)`,

	revokeLong: `revoke stops a branch's PostgREST API key from working.
Other keys, and the source database's keys, are unaffected. A
revoked key cannot be restored; create a new one instead.

The API accepts the revoke at once, and requests carrying the key
are refused once the change reaches the branch. Until then the
branch is modifying, and other changes to it are refused as busy.
--wait follows the task delivering the revoke until the branch is
available again, when the key no longer works: exit 0, exit 1 if the
task fails or the branch settles on another status, exit 3 if
--wait-timeout passes first. --follow also streams the task's steps.
Without --wait, stderr names the task, and -o json prints it as
task_id.

Revoking is destructive, so it prompts for confirmation unless
--force is given. Both IDs take a full UUID, and the key ID is the
ID column of 'key list'.

Example:
  pgedge starfleet managed database branch postgrest key revoke \
    <database_id> <branch_id> <key_id> --wait`,

	list: func(ctx context.Context, c *api.ClientWithResponses,
		t keyTarget) (int, []byte, *[]api.PostgRESTKey, error) {
		resp, err := c.ListBranchPostgRESTKeysWithResponse(
			ctx, t.database, t.branch)
		if err != nil {
			return 0, nil, nil, err
		}
		return resp.StatusCode(), resp.Body, resp.JSON200, nil
	},
	create: func(ctx context.Context, c *api.ClientWithResponses,
		t keyTarget, body api.CreatePostgRESTKeyRequest,
	) (int, []byte, *api.CreatedPostgRESTKey, error) {
		resp, err := c.CreateBranchPostgRESTKeyWithResponse(
			ctx, t.database, t.branch, body)
		if err != nil {
			return 0, nil, nil, err
		}
		return resp.StatusCode(), resp.Body, resp.JSON201, nil
	},
	revoke: func(ctx context.Context, c *api.ClientWithResponses,
		t keyTarget, keyID string) (int, []byte, *api.RevokedPostgRESTKey, error) {
		resp, err := c.RevokeBranchPostgRESTKey(
			ctx, t.database, t.branch, keyID)
		if err != nil {
			return 0, nil, nil, err
		}
		return readRevokeResponse(resp)
	},
	settle: func(c *api.ClientWithResponses, t keyTarget) settleTarget {
		return branchSettle(c, t.database.String(), t.branch.String(),
			"available")
	},
}
