# Deploy managed services

A managed database can run three services beside Postgres, and this
page describes deploying, reaching and removing them. The MCP server
gives an LLM a query interface over the database. The RAG server
answers questions from retrieval pipelines built over the database's
own tables. PostgREST serves the database's schemas as a REST API,
and each request carries an API key.

A service is addressed by type rather than by an identifier, because a
database carries at most one of each. The read commands and `remove`
live under `database service`, and the write commands live under
`database mcp`, `database rag` and `database postgrest`. A deployed
service is closed to every address until you allow one, and
[Allowing a client to reach a service](#allowing-a-client-to-reach-a-service)
says how.

## Before You Start

You need a tenant with a managed plan. You also need the full UUID
of a database that reports `available`, named `<database-id>` below.
`pgedge starfleet managed database list` shows the UUID. A name from
that list is refused at exit status 2. Every services write requires
that status, and a busy database refuses one.

## The commands

The following table lists the service commands.

| Command | What it does |
|---|---|
| `database service list <db>` | Lists the deployed services as SERVICE ID, TYPE, STATE and ENDPOINT. |
| `database service get <db> <type>` | Shows one service, named by type. |
| `database service remove <db> <type>` | Tears one down. Destructive, and prompts unless `--force` is given. |
| `database mcp deploy <db>` | Creates the MCP service. |
| `database mcp update <db>` | Reconfigures the deployed MCP service. |
| `database rag deploy <db>` | Creates the RAG service. |
| `database rag update <db>` | Reconfigures the deployed RAG service. |
| `database mcp apply <db>` | Creates the MCP service, or reconfigures the deployed one. |
| `database rag apply <db>` | Creates the RAG service, or reconfigures the deployed one. |
| `database postgrest deploy <db>` | Creates the PostgREST service. |
| `database postgrest update <db>` | Reconfigures the deployed PostgREST service. |
| `database postgrest key list <db>` | Lists the PostgREST API keys, oldest first. |
| `database postgrest key create <db>` | Creates a PostgREST API key and prints its token. |
| `database postgrest key revoke <db> <key-id>` | Revokes one PostgREST API key. Destructive, and prompts unless `--force` is given. |

Every write above except the `key` commands is asynchronous and takes
`--wait`, `--follow`, `--wait-timeout` and `--wait-interval`. An
unknown type, or a malformed database identifier, is refused at exit
status 2 before any request leaves. The unknown-type refusal
names the three types the CLI knows.

Every write also takes `--dry-run`, which runs the client-side checks,
reports the request it would have sent, and stops. The
deploy-versus-update guard reports into it, so a dry run tells you
which of the two the CLI thinks you are doing. The
[Dry runs](../dry-run.md) page describes what a dry run checks and
what it leaves to the API.

## Deploy versus update

`deploy` refuses to run when a service of that type is already
deployed, and `update` refuses when none is. Both checks are
client-side over a read the command has already made, so a refusal
sends no write. `deploy` exits at exit status 1, naming `update` as
the fix, and `update` exits at exit status 1, appending the `deploy`
command to run instead.

A second `deploy` therefore fails. To do either job in one command,
run `apply`, which deploys when the database has no service of that
type and updates the deployed one otherwise:

    pgedge starfleet managed database mcp apply <db-id> \
        --allow-writes --wait

`apply` reads the database first. A read that fails ends the command
with that read's exit status and sends no write, so an authentication
failure or a network error never becomes a deploy. On a deployed
service only the flags you pass change, as with `update`. A new RAG
service needs every flag `rag deploy` requires.

A new service's endpoint is closed. On `deploy`, and on an `apply`
that deploys, `--allow <cidr>`, `--my-ip` and `--open` set its
allowlist in the same request, as they do for `database create`. On a
deployed service `apply` refuses them at exit status 2. Change its
rules with `database allowlist add <db-id> --service <type>`.

`service remove` on an absent type also exits at exit status 4. Its
message and `update`'s open with the same words, so read the exit
code, not the message text.

## Configuring the MCP server

Every MCP flag is optional. A deploy with none of them set yields a
read-only server with an API-generated bearer token.

Every secret on this page is a plain string flag with no file or
`stdin` alternative, on both services: `--embedding-api-key`,
`--init-tokens`, `--init-users`, `--embedding-llm-api-key` and
`--completion-llm-api-key`. A value typed on the command line lands in
your shell history. That value also stays visible in `ps` to anyone on
the same host for as long as the command runs. Read each one from the
environment instead, as the examples below do. Export each one from
something that is not a shell history file.

The following table lists the MCP configuration flags and marks the
ones the API treats as secrets.

| Flag | Secret | Notes |
|---|---|---|
| `--allow-writes` | No | Grants the LLM insert, update and delete access through the query tool. Off by default. |
| `--embedding-provider` | No | Accepts `openai` or `voyage`. Any other value is exit status 2 before any request. |
| `--embedding-model` | No | The API requires it alongside the provider, and refuses a deploy without it at exit status 1. |
| `--embedding-api-key` | Yes | Required whenever `--embedding-provider` is passed. With no key passed or already stored, `deploy` and `update` both fail at exit status 2 before the change is sent. On `update`, omit the flag to reuse the stored key. |
| `--init-tokens` | Yes | Bearer token forwarded to the server as INIT_TOKENS. The API generates one when the flag is omitted. |
| `--init-users` | Yes | Comma-separated `username:password` pairs forwarded as INIT_USERS. |

`update` changes only the flags you pass, and reads everything else
back from the deployed service. `--allow-writes` is a boolean, so turn
write access on by passing it and off with `--allow-writes=false`.
Omitting the flag leaves the current access level alone, so an
unrelated change cannot quietly revoke writes.

Deploying an MCP server with the embedding tool enabled takes the
provider triple together:

    pgedge starfleet managed database mcp deploy <database-id> \
        --embedding-provider openai \
        --embedding-model text-embedding-3-small \
        --embedding-api-key "$OPENAI_API_KEY" \
        --wait

## Configuring the RAG server

`rag deploy` requires seven flags: both LLM triples and a pipeline
file. The API rejects a partial configuration outright, so the CLI
refuses one first.

The following table lists the RAG configuration flags and marks the
ones the API treats as secrets.

| Flag | Secret | Notes |
|---|---|---|
| `--embedding-llm-provider` | No | `openai` or `voyage`. Required on deploy. |
| `--embedding-llm-model` | No | Required on deploy. |
| `--embedding-llm-api-key` | Yes | Required on deploy. The stored key is reused when the flag is omitted on update. `rag deploy` requires every field together, so a key is already stored before any update runs. |
| `--completion-llm-provider` | No | `openai` or `anthropic`. Required on deploy. |
| `--completion-llm-model` | No | Required on deploy. |
| `--completion-llm-api-key` | Yes | Required on deploy. The stored key is reused when the flag is omitted on update. `rag deploy` requires every field together, so a key is already stored before any update runs. |
| `--pipeline-config` | No | Path to a JSON file holding the pipeline definitions. Required on deploy. |
| `--top-n` | No | Default number of results retrieved per pipeline. A zero counts as an explicit zero. |
| `--token-budget` | No | Default maximum completion tokens across all pipelines. A zero counts as an explicit zero. |

The embedding provider is `openai` or `voyage`, and the completion
provider is `openai` or `anthropic`. The CLI checks each name against
its own side's list, so `--embedding-llm-provider anthropic` is exit
status 2 before any request.

`--pipeline-config` takes a file holding either a bare array of
pipelines or an object with a `pipelines` key. The second shape is the
one the API returns. A configuration read back from `database get` can
therefore be written to a file and passed straight back.

A minimal pipeline file names one pipeline over one table:

    {
      "pipelines": [
        {
          "name": "support",
          "tables": [
            {
              "table": "public.documents",
              "text_column": "body",
              "vector_column": "embedding"
            }
          ]
        }
      ]
    }

The CLI validates that file before sending anything. The checks
require at least one pipeline, a name on each, no duplicate names, and
`_default` refused as reserved. The file also needs at least one table
per pipeline, with `table`, `text_column` and `vector_column` set on
every table. Each is exit status 2, the code an unreadable path or
unparsable JSON also gets, and no write goes out. A pipeline naming a
table that does not exist still deploys, so create the tables first.

`system_prompt`, `top_n`, `token_budget`, `min_similarity`,
`hybrid_enabled` and `vector_weight` tune retrieval per pipeline, and
each table entry also accepts `filter` and `id_column`.
[The managed OpenAPI spec](https://api.pgedge.com/managed/v1/openapi.json)
has the shapes and defaults.

A RAG deploy reads its keys from the environment:

    pgedge starfleet managed database rag deploy <database-id> \
        --embedding-llm-provider openai \
        --embedding-llm-model text-embedding-3-small \
        --embedding-llm-api-key "$OPENAI_API_KEY" \
        --completion-llm-provider anthropic \
        --completion-llm-model claude-sonnet-5 \
        --completion-llm-api-key "$ANTHROPIC_API_KEY" \
        --pipeline-config pipelines.json \
        --wait

`rag update` changes only the flags you pass. `--pipeline-config` is
the complete pipeline list the CLI sends, and a pipeline absent from
the file is dropped. Include every pipeline you want to keep. Pass an
API key only to rotate one. The API keeps the stored key when the flag
is omitted.

The RAG server's CORS policy has no CLI flag. A browser client calling
a pipeline from another origin needs the `cors` block set through the
API.

### Who can reach a RAG pipeline

A deployed pipeline answers requests that carry no Authorization
header. A plain `curl` with no credential answers 200, quoting the
database's own rows. The MCP service at the same hostname answers 401
to the same request instead. Beyond the RAG endpoint's own allowlist,
the only barrier is the randomly generated hostname. Pipeline names
are enumerable, because an unknown name answers 404 where a real one
answers 200. Every request spends the tenant's own embedding and
completion credits, on the keys supplied at deploy time. Point a
pipeline only at data you would publish to every address you allow.

## Serving a REST API with PostgREST

PostgREST answers HTTP requests against the tables in the schemas it
serves. Every request carries an API key, and the key decides which
Postgres role the request runs as. There are two kinds of key:

- A publishable key acts as the `anon` role and is meant for code that
  runs in a browser.
- A secret key acts as a role you create and is meant for your own
  servers.

A request can do only what its role is granted in the database. Grant
`anon` and each secret key's role USAGE on every served schema, plus
only the table privileges that key needs. A request outside those
privileges answers 403 with `permission denied for table`.

PostgREST has no `apply` command, so run `deploy` once and `update`
after that. A branch of the database runs PostgREST with its own keys,
as
[Branching a pgEdge Starfleet Managed Database](branching.md)
describes.

To set up a working endpoint:

1.  Deploy the service and wait for it:

        pgedge starfleet managed database postgrest deploy \
            <database-id> --wait

    `--served-schemas` defaults to `public`. The first schema listed is
    served when a request names none.
2.  Open the service's allowlist, which starts closed, to your
    address:

        pgedge starfleet managed database allowlist add <database-id> \
            --my-ip --service postgrest --wait

3.  For a secret key, create its role first. The `app` role cannot
    create roles, so follow
    [Creating and Managing Roles on a pgEdge Starfleet Managed Database](roles.md).
    A secret key cannot act as `admin`, `app`, `postgres`,
    <!-- doc-gate: deliberately-wrong pgedge_admin — a reserved
    Postgres role name, not an API field -->
    <!-- doc-gate: deliberately-wrong pgedge_postgrest — a reserved
    Postgres role name, not an API field -->
    `pgedge_admin` or `pgedge_postgrest`.
4.  Create a key and write its token to a file:

        umask 077
        set -C
        pgedge starfleet managed database postgrest key create \
            <database-id> --name server --kind secret \
            --role <role> --wait > server.key || exit 1

    `set -C` stops the shell from overwriting an existing key file.
    The token goes to stdout alone, and a summary goes to stderr. A
    secret key's token appears only in this output, so a lost file
    means creating a new key. For a publishable key, pass
    `--kind publishable` and omit `--role`.

    `--wait` returns when the database is available again. Until
    then, a deploy, an update, an allowlist write or a service
    removal is refused as busy. Key creates and revokes are not
    refused.
5.  Check the key's status:

        pgedge starfleet managed database postgrest key list \
            <database-id>

    STATUS reads `pending` until the database has checked the role,
    then `active` or `refused`. A refused key's reason prints on
    stderr. A refused key stays refused, so fix the cause and create a
    new key.
6.  Read the endpoint, shown as ENDPOINT:

        pgedge starfleet managed database service get <database-id> \
            postgrest

A key name is 1 to 64 characters and unique among the database's
keys, and a database holds at most 100 keys. A name already taken
fails at exit status 1.

### Calling the PostgREST Endpoint

Send the key in the `apikey` header, or as `Authorization: Bearer
<key>`. This request reads one table, where `<endpoint>` is the
ENDPOINT value from step 6:

    curl -sS "<endpoint>/<table>" \
        -H "apikey: $(cat server.key)"

A request with no key, or with a key the database does not hold,
answers 401. To read a served schema other than the first, name it in
the `Accept-Profile` header. A schema that is not served answers 406
with code PGRST106.

### Changing Served Schemas and CORS

`postgrest update` changes only the flags you pass. `--served-schemas`
and `--cors-allowed-origins` each replace the whole list, so name
every value to keep:

    pgedge starfleet managed database postgrest update <database-id> \
        --served-schemas public,api --wait

`--cors` lets a web page on another origin call the API, from the
origins `--cors-allowed-origins` lists. Each origin is
`scheme://host[:port]` as a browser sends it, with no wildcard or
path, no default port (`:443` on https, `:80` on http), and a
non-ASCII hostname in its punycode (`xn--`) form:

    pgedge starfleet managed database postgrest update <database-id> \
        --cors --cors-allowed-origins https://app.example.com --wait

`--cors=false` turns CORS off and keeps the origin list. An update
keeps the service's allowlist rules.
`--served-schemas` takes 1 to 16 schema names, and
`--cors-allowed-origins` at most 32 origins. The CLI checks both
before any request, so `--served-schemas ""` is exit status 2.

### Recovering From a Refused Configuration

The database can refuse a PostgREST configuration that the API
accepted, such as a served schema that does not exist. The task still
succeeds. The service's state becomes `refused`, and the service keeps
serving its previous configuration.

With `--wait`, `postgrest deploy` and `postgrest update` read the
service afterward and fail at exit status 1 with "the database
refused this PostgREST configuration and is still serving the previous
one", followed by the reason. `--follow` does the same. Without
either flag, the CLI checks nothing. `service get` and `service list` print the reason on stderr
as "postgrest is refused: <reason>".

To recover, create each schema you serve as `app`, then run
`postgrest update` with the corrected configuration:

    pgedge starfleet managed database postgrest update <database-id> \
        --served-schemas public --wait

### Revoking a PostgREST Key

Revoking stops one key and leaves the others working. The command
prompts before it acts, and `<key-id>` is the ID column of `key list`:

    pgedge starfleet managed database postgrest key revoke \
        <database-id> <key-id> --wait

A revoked key cannot be restored, so a client still using it fails
until it gets a new key. With `--wait`, the command returns once
requests carrying the key are refused and the database is available
for other changes. Without it, the key keeps working for a short
while, and other changes are refused as busy until the database is
available again.

### Removing PostgREST

`service remove <database-id> postgrest` revokes every key, and the
endpoint then answers 404. Every client loses access at that point. A
later `deploy` starts with no keys and a closed allowlist, and the old
keys never work again.

## Allowing a client to reach a service

Each service has its own allowlist: the IPv4 addresses and blocks that
may open a connection to its endpoint. That list is independent of the
Postgres endpoint's list and of every other service's. A service
starts closed when it is deployed, and refuses every client until you
add a rule. Add the client's address to that service's list:

    pgedge starfleet managed database allowlist add <database-id> \
        <cidr> --service mcp --wait

`<cidr>` is a bare IPv4 address, which the API stores as a `/32`, or a
CIDR block. The CLI sends it as typed, so a malformed or IPv6 value
fails at exit status 1 with an API error. The write needs the
database `available`, moves it through `modifying`, and takes the same
wait flags as the writes above.

`--service` takes `mcp`, `rag` or `postgrest`, and a type not deployed
on the database is exit status 4 with nothing sent. Without
`--service` the command edits the Postgres endpoint's list instead.
`mcp update`, `rag update` and `postgrest update` leave the
service's rules unchanged.
Removing a service also removes its rules. `--my-ip` in place of
`<cidr>` adds the address the API sees this command arrive from. That
address may differ from the address your client connects from. The
other `allowlist` commands are on
[Controlling Network Access to a pgEdge Starfleet Managed
Database](network-access.md).

## Where the secrets show

MCP's secrets come back from a read, and RAG's never do. A PostgREST
secret key's token appears once, when the key is created. The
following table lists where each one appears.

| Field | Service | Returned by |
|---|---|---|
| `mcp_config.init_tokens` | MCP | The single-database GET, so `database get`, `service get` or `service list` under `-o json`, and `mcp connection`. |
| `mcp_config.init_users` | MCP | As above. |
| `mcp_config.embedding_api_key` | MCP | As above. |
| The RAG LLM API keys | RAG | Nothing. Both are write-only. |
| A publishable key's `token` | PostgREST | `postgrest key create`, and `postgrest key list` under `-o json` or `-o yaml`. |
| A secret key's `token` | PostgREST | Only the `postgrest key create` that makes the key. |

`database list` omits them, so a configuration built from a list entry
arrives with its secrets blank. That blank looks the same as a service
that has none set. Read a single database before building a
configuration from one. A secret appears only under `-o json` or
`-o yaml`, or in the output of `mcp connection`, so a working MCP call
reads one of those.

## The endpoint to dial

Every service answers outside the CLI, at the URL the API reports in
the service's `uri`. `service list`, `service get` and `database get`
all print that value as ENDPOINT, and `-o json` carries the field
itself. Ask the API for it instead of assembling it, because the path
segment is the platform's to choose. PostgREST, for instance, routes
under `rest`, not under its own type name.

A reported `uri` carries the service's version segment, so it reads
`https://<domain>/mcp/v1`, `https://<domain>/rag/v1` or
`https://<domain>/rest/v1`. The URL has no
port, because a managed service is always reached over HTTPS on 443.
The field is nullable, and the API omits it until the database's
domain is assigned. The CLI then composes a fallback from the
database's domain and the service's path segment, with no version
segment. ENDPOINT is empty when neither value is available.

MCP speaks streamable-HTTP at the `uri` itself, so a client posts to
`<uri>` with the bearer token from `mcp_config.init_tokens`. A RAG
pipeline answers one segment below, at `POST <uri>/pipelines/<name>`,
where `<name>` is the pipeline's name from the configuration file, and
it answers without a credential.

## Verify a deployed MCP server

Exit status 0 on a deploy means the API accepted the write, not that
the server answers. The endpoint returns 503 while it starts, and an
`initialize` call that succeeds is the only readiness signal. The
transport wants an `Accept` header naming both JSON and the event
stream. The first request on a connection must be `initialize`,
because a cold `tools/list` is a lifecycle violation.
The server may answer with an `Mcp-Session-Id` header, which later
requests on the same session echo back.

This reads the endpoint and the token, stops if the read fails, then
opens a session:

    mcp=$(pgedge starfleet managed database mcp connection \
        <database-id> -o json)
    rc=$?
    if [ "$rc" -ne 0 ]; then
        exit "$rc"
    fi
    uri=$(printf '%s' "$mcp" | jq -r .uri)
    token=$(printf '%s' "$mcp" | jq -r .token)
    curl -sS --fail "$uri" \
        -H "Authorization: Bearer $token" \
        -H "Content-Type: application/json" \
        -H "Accept: application/json, text/event-stream" \
        -d '{"jsonrpc":"2.0","id":1,"method":"initialize",
             "params":{"protocolVersion":"2024-11-05",
             "capabilities":{},"clientInfo":{"name":"curl-example",
             "version":"1.0"}}}'

`--fail` makes this a readiness check. Without `--fail`, `curl` exits
0 on the 503 a starting server returns, and a retry loop would stop on
the first attempt. `mcp connection` exits with status 1 when the
database has no MCP service or no token, so the script stops before
`curl` runs. `notifications/initialized` and `tools/list` follow on the
same session when `initialize` succeeds.

## MCP query limits

The query tool takes a `limit`, defaulting to 100 and topping out at
1000, and an `offset` to continue from. The server appends both to a
query that does not already carry them. A truncated response says more
is available and names the offset to continue from. A complete result
of the same size reports only its row count.

The check for an existing limit is a substring test over the query
text. Any occurrence of `LIMIT`, including a column name or alias such
as `unlimited`, stops the server appending anything, and silences the
truncation notice too. Pass `limit` as a parameter rather than writing
the clause into the SQL.

The query tool is named `query_database`, and a `tools/call` request
sends the SQL text and the limit as separate arguments.
<!-- doc-gate: deliberately-wrong query_database — an MCP tool name
from openapi/managed.yaml, not a CLI struct field -->
This call reuses the `uri` and `token` read in the readiness check
above:

    curl -sS "$uri" \
        -H "Authorization: Bearer $token" \
        -H "Content-Type: application/json" \
        -H "Accept: application/json, text/event-stream" \
        -d '{"jsonrpc":"2.0","id":2,"method":"tools/call",
             "params":{"name":"query_database","arguments":{
             "query":"SELECT * FROM public.documents","limit":50}}}'

## Waiting and service state

A services write moves the database to `modifying` for the duration
and settles it back to `available`, or to `degraded` when the work
fails. A write that fails outright can leave the row at `modifying`
without settling, and every other write is refused while the row sits
there.

Each write spawns a task named `update-managed`, and `--wait` finds
that task by subject. The CLI records the database's newest task before the write,
and tracks the first one that differs. Without `--wait` the command exits at
exit status 0 the moment the API accepts the change. In text output, the
command then prints the `task list --subject-id <database-id>` call to
monitor with. Under `-o json` or `-o yaml` the command prints nothing
there, so a script has to build that call itself. Either way, that
call followed by `task get` is how a failed write explains itself. The
[Tasks and async operations](../tasks-and-async.md) page describes the
wait flags and task inspection.

Under `-o json` or `-o yaml` a services write prints the updated
database on stdout. A script can read back the new service id and
assigned port from that output sooner than from any other read.

A task reaching `succeeded` means the API-side work finished, not that
the running server reflects it, for an `mcp deploy`, an `mcp update`
and a `rag update` alike. A script that writes and immediately queries
should tolerate briefly seeing the old configuration, or a 503 from
the endpoint. To test a `rag deploy` for readiness, call the pipeline
endpoint.

The service `state` field reads `running` as soon as the write
completes, while the server is still answering 503. A service `state` and its database `status` can also disagree. Act on
`failed`, and read `running` as a report that a write finished, not as
permission to dial.

## Removing a service

`service remove` takes the database and the type. Removal is
destructive, because the service's configuration and credentials are
unrecoverable, so the command prompts before it acts. The other
service types on the database survive:

    pgedge starfleet managed database service remove <database-id> mcp

`--force` skips the prompt. The prompt comes before the existence
check, so removing a type that is not deployed asks first and then
exits at exit status 4. The endpoint keeps answering for a few seconds
after the command returns. An immediate check can therefore still
reach a service on its way out.

## Next steps

- The [Output formats and paging](../output-and-paging.md) page owns
  the `.status` and `.state` vocabularies.
- The [Exit codes](../exit-codes.md) page explains what exit status 4
  tells you about a missing service.
- The [CI and automation](../ci.md) page describes running these
  writes unattended, including bounding a wait.
- The [pgedge starfleet managed command reference](../reference/starfleet-managed.md)
  lists every flag.
