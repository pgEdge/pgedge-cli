---
name: pgedge-starfleet
description: >-
  Use this skill when the user wants to authenticate with
  pgEdge Starfleet, diagnose a broken Starfleet connection, or manage
  the account itself through the pgedge CLI: API clients, the tenant,
  team invites or team memberships. Triggers on: pgedge starfleet,
  pgedge starfleet auth login, Starfleet authentication, a rejected
  credential, starfleet doctor, creating an API client, inviting a
  teammate, team membership, or calling a Starfleet API path directly.
  The managed sub-tree borrows this skill's one connection; for
  databases and services once authenticated, use the pgedge-managed
  skill.
---

# pgEdge Starfleet Skill

The CLI embeds the reference for its own version, and that reference
is the source of every command, flag, output field and behavior this
skill relies on. This skill routes you to the right page and names the
rules an agent must not miss. The pages carry the detail.

## If the CLI is missing

Every step below runs `pgedge`. If `command -v pgedge` finds nothing,
ask the user whether to install it, and install it only on a yes:
`brew install pgEdge/tap/pgedge` where Homebrew is present, otherwise
`npm install -g @pgedge/cli@beta`. If `command -v pgedge` still finds
nothing afterwards, use the binary under the tool's own prefix: `bin/pgedge`
in the directory `brew --prefix` prints, or in the one `npm prefix -g`
prints (`pgedge.cmd` there on Windows). If neither tool is present or
the install fails, send the user to the "Installing the CLI" section of
https://github.com/pgEdge/pgedge-cli and stop.

## Read the reference first

Before you run a starfleet command, read the index:

```bash
pgedge llms starfleet
```

The index carries credential precedence, the token cache, exit codes,
IDs and the team onboarding sequence. Then read the one page your task
needs, from the table below. The reference states refusals and edge
cases that `--help` omits, so work from it rather than from `--help`
or memory.

## Set up

Confirm the binary runs, then sign in and check the connection:

```bash
pgedge version
pgedge starfleet auth login
pgedge starfleet doctor
```

`auth login` with no flags opens the browser and signs the user in
as themselves. Only the user can complete that page, so ask them to
run it. Where the terminal's machine has no browser the user can
reach (SSH, Codespaces, dev containers, hosted IDEs), use
`auth login --device`: it prints a URL and a short code on stderr,
and the user opens the URL in a browser on any device and confirms
the code. In an SSH session with no display forwarded, or any SSH
session on macOS or Windows, login does this without `--device`;
`--browser` overrides that. Relay both, and tell the user to confirm
only a sign-in they started. For CI and unattended runs, sign in with an API client
instead: `--client-id` with `--client-secret-file <path>` or
`--client-secret-stdin`, or the `PGEDGE_CLIENT_ID` /
`PGEDGE_CLIENT_SECRET` pair. `--client-secret` still works, but it
puts the secret in the process list and shell history.

`--profile <name>` selects the profile on any command. An API client
belongs to one tenant, so its profile is a tenant. A browser session
acts in the profile's tenant, and `--tenant <id>` picks another of
the user's tenants for one command.

## Find the page for your task

Each page prints with `pgedge llms starfleet <page>`:

| Task | Page |
|---|---|
| Log in, check what is configured, see who the API accepts, log out | `auth` |
| Diagnose a broken connection or read the tenant's plan | `doctor` |
| Create, list, read, update or delete an API client | `client` |
| Send, list or delete a team invite | `invite` |
| List team members, or remove one | `membership` |
| Read or rename the tenant | `tenant` |
| Call a Starfleet API path that no verb covers | `api` |
| Manage Managed databases | the pgedge-managed skill |

## Rules an agent must not miss

Each rule is stated in full on the page named beside it.

- **Credentials come from flags, then the `PGEDGE_CLIENT_ID` /
  `PGEDGE_CLIENT_SECRET` pair, then the profile.** No other `PGEDGE_*`
  variable is read. The pair ignores the profile's API URL, and
  `--profile` alongside it is exit status 2. The token cache is bound to the
  credential and the API URL together. See the index.
- **A browser session renews itself while in use and ends after a
  period without use or a fixed maximum.** Once it ends, every command exits 5 and names
  the `auth login` command to run; ask the user to run it. `--tenant` with an API client is exit 2.
  See the index.
- **`auth status` proves only that credentials resolved.** A wrong
  secret still reports `authenticated: true`. `auth status --verify`
  makes a real read and exits 5 when the server rejects the
  credential. See `auth`.
- **Gate on `doctor --strict`, or read `verdict`.** Plain `doctor`
  exits 0 even when authentication is broken. `--strict` exits
  non-zero unless `verdict` is `ready`. See `doctor`.
- **`client create` shows the new secret once.** Pass
  `--secret-file <path>` to write it to a new file instead of the
  output, which keeps it out of the transcript. If that write fails
  after the client exists, the secret goes to stderr once. To replace a
  secret, create a client and delete the old one. See `client`.
- **`invite create` needs a browser sign-in.** With an API client it
  exits 5 without sending anything. `invite accept` always exits 5;
  the member accepts from the invitation email. See `invite`.
- **Membership is the signal that an invite was accepted.** Look a
  person up with `membership list --email <addr>` or
  `invite get --email <addr>`: exit 4 means no match, and any other
  non-zero exit means the read failed. See `invite` and `membership`.
