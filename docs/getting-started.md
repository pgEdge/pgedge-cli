# Getting Started

This guide shows you how to install the `pgedge` CLI and run your first
command. Each release is published on
[GitHub Releases](https://github.com/pgEdge/pgedge-cli/releases).

## Installing the Binary

On Linux or macOS, the install script is the quickest route. It needs
only `curl`:

    curl -fsSL https://raw.githubusercontent.com/pgEdge/pgedge-cli/main/install.sh | sh

A coding agent can also do the install. Paste this line into the
agent:

<!-- install-prompt: begin -->

    Fetch https://raw.githubusercontent.com/pgEdge/pgedge-cli/main/INSTALL.md with curl and follow it.

<!-- install-prompt: end -->

For Windows and every other method, see
[Installing the pgEdge CLI](installing.md).

Before you go further, confirm that the binary is on your PATH and
runs:

    pgedge version

## Running Your First Commands

Sign in once per profile. Login opens your browser on the pgEdge
sign-in page, and from then on the CLI works as you, in your tenant.
The session renews itself while you use it, and ends after a period
without use or after a fixed maximum. Run login again to start a new
one. Login saves the
profile in `~/.pgedge/cli/config.yaml`:

    pgedge starfleet auth login --profile dev

This login creates the `dev` profile. Login is the one command that
accepts a new `--profile` name. Every other command accepts only a
configured profile name, or the built-in `default`.

When your terminal runs on a machine with no browser you can use,
such as an SSH session, a Codespace or a dev container, add
`--device`. Login prints a URL and a short code. Open the URL in a
browser on any device, check that it shows the same code, and
confirm. Confirm a code only when you started that sign-in yourself.

For unattended use, such as CI, sign in with an API client instead:
pass `--client-id` and `--client-secret-file <path>`, which reads the
secret from a file. Login then saves the secret
in the OS keychain. [CI and automation](ci.md) covers that path.

One sign-in serves the whole `starfleet` module. That covers its
account-level commands, byoc and managed, because all three share one
connection and one token.

To check the installation and the connection, run:

    pgedge doctor
    pgedge starfleet doctor --profile dev

Then run a real command. To pick the output format, add
`-o text|json|yaml`:

    pgedge starfleet tenant list --profile dev
    pgedge profile list

That is the whole loop: install, log in, run a command. The
[Output formats and paging](output-and-paging.md) guide covers the
three formats. The [Exit codes](exit-codes.md) guide explains what a
non-zero status means.

## Setting Up Shell Completion

Shell completion is optional. It covers bash, zsh, fish and
PowerShell. To install it, run:

    pgedge completion install

That command writes a completion script into the directory your shell
loads completions from.

The `--rc-only` flag is the other route. It appends one line to your
shell's startup file in place of the script. Each time your shell
starts, it asks the installed binary for completions, so they always
match that binary:

    pgedge completion install --rc-only

To remove completion after either route, run
`pgedge completion uninstall`.

## Setting Up Your AI Agent

Install the pgedge skills for your user, so every project has them.
Claude Code, Codex, Cursor, Copilot, Amp and a dozen others read the same
location:

    npx skills add pgEdge/pgedge-cli --global

This command clones the repository itself, so it also works when you
installed the binary with `go install` or from a release archive. An
agent session that is already running loads the skills after a
restart, or after `/reload-plugins` in Claude Code.

[Installing the Agent Skills](agent-skills.md) covers sharing the
skills with teammates, the Claude Code and Codex plugins, and copying
the skills by hand for agents without Node.js.

## Reading the AI-Agent Reference

`pgedge llms` prints the machine-readable reference that ships inside
the binary. It covers global flags, profiles and exit codes. It also
carries routing tables of the modules and of the top-level command
pages, such as `pgedge llms inspect`.

`pgedge llms <module>` prints one module's index. That index routes
on to one page per resource, such as `pgedge llms starfleet byoc
cluster`. Point an AI agent at these pages first, because they are
generated from the live command tree.

In a checkout, agents should also read
`plugins/pgedge/skills/pgedge/SKILL.md`. It is the entry point for the
bundled Claude Code skills.

## Keeping the CLI Up to Date

A binary you downloaded from a release updates itself:

    pgedge self update

The command looks up the newest release on GitHub. Before it touches
the installed binary, it verifies the release's Sigstore signature and
the archive's checksum. Then it swaps the new binary into place.

To see whether an update exists, run `pgedge self update --check`. It
reports the answer and leaves the installed binary in place. The
"Latest version" row of `pgedge doctor` reports the same answer.

`self update` refuses a Homebrew install. For that install, run
`brew upgrade pgedge`.

The [Updating the CLI](updating.md) guide covers the rest. That
includes the two-rung GitHub lookup, the exit codes and deadlines, and
where the CLI caches the Sigstore trust root. It also names the two
installs the command refuses, and says what happens to your completion
scripts after a swap.

## Running in CI and Containers

Set `PGEDGE_CLIENT_ID` and `PGEDGE_CLIENT_SECRET` from your pipeline's
secret store. Every invocation then authenticates from that pair and
leaves the disk as it found it.

The [CI and automation](ci.md) guide covers the pair in CI, Docker and
Kubernetes. It covers skipping prompts with `--force`, and scripting
against the exit-code contract. It also carries two complete pipelines
you can copy.

## Next Steps

These guides pick up where this one ends:

- The [Authentication and profiles](auth-and-profiles.md) guide covers
  how credentials resolve and what a profile holds. It also covers how
  the token cache is bound to the connection that minted it.
- The
  [Connecting an Application to a pgEdge Starfleet Managed Database](managed/connect-an-application.md)
  and
  [Connecting an Application to a pgEdge Starfleet BYOC Database](byoc/connect-an-application.md)
  guides cover getting a database's host, port and credentials out of
  the CLI and into an application.
- The
  [Linking a Project Folder to a pgEdge Starfleet Managed Database](managed/link-a-project.md)
  guide covers writing a managed database's `DATABASE_URL` into your
  project's `.env`.
- The [CI and automation](ci.md) guide covers unattended runs. It
  carries worked GitHub Actions and GitLab CI pipelines.
- The [Telemetry and privacy](telemetry-and-privacy.md) guide covers
  what the binary contacts over the network. It also covers what the
  binary writes to local disk.
