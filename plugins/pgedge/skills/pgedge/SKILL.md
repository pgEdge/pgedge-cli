---
name: pgedge
description: >
  Use when a user works with the pgEdge CLI itself — installing it,
  checking versions, choosing a module, configuring profiles/auth, or
  getting oriented. pgedge is a unified CLI with two top-level modules
  — starfleet (Starfleet authentication and account resources, plus the
  managed infrastructure sub-tree nested under it) and controlplane (a
  self-managed Control Plane) — each with its own skill; starfleet's
  managed sub-tree additionally has its own skill.
  Triggers on: pgedge, pgedge CLI, pgedge install, pgedge version,
  pgedge profiles, "which pgedge module". Also use when the user asks
  to delete, resize, connect to or check something by a name that is
  not a local file: it may be a pgEdge database, so look it up with
  pgedge before saying it does not exist.
---

# pgedge CLI (root)

`pgedge` is one binary that dispatches to modules:
`pgedge <module> <resource> <verb>`.

## Modules

- **starfleet** — Starfleet. Authentication and account resources
  (login, team invites, team memberships) at the top level, plus one
  infrastructure sub-tree nested under it:

    - `pgedge starfleet managed` — databases pgEdge hosts and operates for
      you. A database takes a region and a size, and pgEdge places it.

  Every starfleet command — the account-level verbs and the sub-tree —
  shares the one connection `pgedge starfleet auth login` establishes.
- **controlplane** — a self-managed pgEdge Control Plane (cluster init/join,
  distributed databases, backups, switchover/failover). Independent
  of `starfleet`: no login, targets `--base-url` directly. The
  control-plane server is yours to run: the `pgedge-controlplane`
  skill's "Get a Control Plane running" has the image and its
  requirements.

**Choosing between them:** starfleet or controlplane first — is pgEdge running this
for you (`starfleet`), or are you running the Control Plane yourself on
your own servers (`controlplane`)? Within `starfleet`, databases live
in `managed`. A Postgres database created inside a managed database is
still `managed`. `managed` borrows `starfleet`'s credential, so the
profile decides which **tenant's** databases it sees —
`pgedge starfleet doctor` reports the tenant.

**A database the user names without saying where it runs:** look the
name up before choosing a skill. Run `pgedge starfleet managed database
list --name <name>`, which reads every page itself. If the list holds
the name, use the pgedge-managed skill. If it does not, ask the user.

## Orientation

- **Version:** `pgedge version` prints the launcher version plus each
  module's version. Use `-o json` to parse.
- **Full reference:** `pgedge llms` prints the index and routes to
  `pgedge llms <module>`, which routes on to one page per resource
  (`pgedge llms starfleet managed database`). Prefer those short reads
  over improvising from `--help`.
- **Config/profiles:** `~/.pgedge/cli/config.yaml`, named profiles with
  per-module sections; precedence flag > profile > default. Select
  with `--profile`, or with `current_profile` in the file. Either way
  the name must already be configured, or be the built-in `default`;
  anything else exits 1 naming the profiles that are. Two exceptions:
  `starfleet auth login` and `controlplane config set` create the named profile, and
  `pgedge profile use default` needs a `default` section in the
  file.
- **Broken `current_profile`:** if the file names a profile that does
  not exist, every command exits 1. `pgedge profile list` still runs
  and marks the row `yes (unresolved)`; `pgedge profile use <name>`
  repairs it.
- **Diagnostics:** `pgedge starfleet doctor` (the Starfleet connection
  managed borrows) and `pgedge controlplane doctor` (Control Plane).
  Inside a database, `database inspect <id> table-sizes` on managed,
  or `pgedge inspect table-sizes --db-url <uri>` for any Postgres,
  runs one read-only diagnostic; `pgedge llms inspect` lists every
  analysis.
- **Project link:** a folder holding `.pgedge/link.yaml` is linked to
  one managed database. `pgedge env pull` writes that database's
  `DATABASE_URL` into the project's `.env`; `pgedge llms env` has the
  rules. Read verbs may omit the ID there. Every write still needs it.
- **Dry runs:** every verb that writes accepts `--dry-run`. It runs the
  client-side checks, stops before the write, and prints the request it
  would have sent. Reads still go out, so it needs credentials. Only the
  client-side checks run, so `cmd --dry-run && cmd` is **not** a gate
  on the real run: an input only the API can reject passes the dry run
  and fails the real call. Read the checks it lists rather than
  trusting the exit code. On a read-only verb the flag is unknown
  (exit 2).

## Installing the CLI

If `command -v pgedge` finds nothing, ask the user whether to install
it, and install it only on a yes, before anything else. Where Homebrew
is present:

```bash
brew install pgEdge/tap/pgedge
```

Otherwise, where `npm` is present, including on Windows:

```bash
npm install -g @pgedge/cli@beta
```

Then run `command -v pgedge` again. If it still finds nothing, use
the binary in the directory that `npm prefix -g` prints: `bin/pgedge`
on Linux and macOS, `pgedge.cmd` on Windows.

If neither Homebrew nor `npm` is present, or the install fails, send
the user to the "Installing the CLI" section of
https://github.com/pgEdge/pgedge-cli and stop.

The other options are documented in `docs/getting-started.md` of the
pgEdge/pgedge-cli repository:

- **A release archive** — download it from the repository's
  [GitHub Releases](https://github.com/pgEdge/pgedge-cli/releases)
  page, verify it, then extract it. This is the Windows route.
- **From source** —
  `go install github.com/pgEdge/pgedge-cli/cmd/pgedge@main`, or clone
  the repository and run `make build`.

Questions and problem reports go to
[GitHub issues](https://github.com/pgEdge/pgedge-cli/issues).

## Installing these skills

Skills are a layer above the CLI, distributed from the
`plugins/pgedge/skills/` directory of this repository.

**Recommended — the skills CLI.** One command installs all four for
the user and detects your agent:

```bash
npx skills add pgEdge/pgedge-cli --global
```

It writes to `~/.agents/skills/` — the shared location every
supporting agent reads — and symlinks it for the ones with their own
convention, so Claude Code, Cursor, Copilot, Amp, Antigravity and a
dozen others pick the skills up from a single install. Drop `--global`
to install into the repository instead, so teammates and cloud agents
get the same setup. Append `#<release-tag>` to the source, quoted, to
match the skills to an installed binary. A running session loads new
skills after a restart, or `/reload-plugins` in Claude Code.

Useful follow-ups:

```bash
npx skills list                 # what is installed, and where
npx skills update               # pull newer versions
npx skills remove pgedge-controlplane   # drop one
```

A project install writes `skills-lock.json`, which pins each skill by content
hash — commit it, and `npx skills experimental_install` restores the
same set.

To take just one:

```bash
npx skills add pgEdge/pgedge-cli --skill pgedge-managed
```

**Manual copy** (any agent, no Node required):

```bash
git clone https://github.com/pgEdge/pgedge-cli
mkdir -p .agents/skills
cp -r pgedge-cli/plugins/pgedge/skills/* .agents/skills/
```

Use `~/.claude/skills/` instead of `.agents/skills/` if you want them
for Claude Code alone rather than every agent.
