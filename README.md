<div align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/img/pgedge-labs-dark.svg">
    <img alt="pgEdge Labs" src="docs/img/pgedge-labs-light.svg" width="320">
  </picture>
</div>

# pgEdge CLI

![CI](https://github.com/pgEdge/pgedge-cli/actions/workflows/ci.yml/badge.svg)

Use `pgedge` to work with the pgEdge product suite from one command
line. Each command has the shape `pgedge <module> <resource> <verb>`.

The CLI has two modules:

- `starfleet`: pgEdge Starfleet sign-in and account resources, plus
  the `byoc` and `managed` sub-trees.
- `controlplane`: the Control Plane.

## Running the Quickstart

The [Quickstart](docs/quickstart.md) takes you from install to a
database you can connect to. It has a short walkthrough for each of
Managed, BYOC and the Control Plane.

## Installing the CLI

A coding agent, such as Claude Code or Cursor, can do the install for
you. Paste this line into it:

<!-- install-prompt: begin -->

    Fetch https://raw.githubusercontent.com/pgEdge/pgedge-cli/main/INSTALL.md with curl and follow it.

<!-- install-prompt: end -->

To install by hand on Linux or macOS, run the install script:

    curl -fsSL https://raw.githubusercontent.com/pgEdge/pgedge-cli/main/install.sh | sh

If you use Homebrew, run this command instead:

    brew install pgEdge/tap/pgedge

For Windows and every other method, see
[Installing the pgEdge CLI](docs/installing.md).

## Updating the CLI

A binary from the script or a release updates itself:

    pgedge self update

For a Homebrew or npm install, the command names the one to run
instead.
[Updating the CLI](docs/updating.md) has the details.

## Installing the AI-Agent Skills

The agent skills teach a coding agent to run `pgedge` well. To add
them for your user, run:

    npx skills add pgEdge/pgedge-cli --global

[Installing the Agent Skills](docs/agent-skills.md) covers the other
ways to add them.

## Finding the Documentation

The `docs/` tree holds the guides and the command reference:

- [Quickstart](docs/quickstart.md)
- [Installing the pgEdge CLI](docs/installing.md)
- [Getting started](docs/getting-started.md)
- [Authentication and profiles](docs/auth-and-profiles.md)
- [CI and automation](docs/ci.md)
- [Troubleshooting](docs/troubleshooting.md)
- [Versions, uninstall and support](docs/support-versioning-and-uninstall.md)
- Guides for [pgEdge Starfleet](docs/starfleet/),
  [pgEdge Starfleet Managed](docs/managed/),
  [pgEdge Starfleet BYOC](docs/byoc/) and
  [the Control Plane](docs/controlplane/)
- The command reference, in [docs/reference/](docs/reference/)

AI agents should run `pgedge llms` instead. It prints the same
reference from inside the binary.

## Checking the Version

`pgedge version` reports the launcher version, plus one version for
each module. Its first line depends on how the binary was built.
[Versions, uninstall and support](docs/support-versioning-and-uninstall.md)
has the details.

## Uninstalling the CLI

`pgedge completion uninstall` removes the shell completion script.
[Versions, uninstall and support](docs/support-versioning-and-uninstall.md)
lists the other files the CLI writes, and where.

## Developing the CLI

Build, test and lint the checkout:

    make build test lint

See CONTRIBUTING.md.
