<div align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/img/pgedge-labs-dark.svg">
    <img alt="pgEdge Labs" src="docs/img/pgedge-labs-light.svg" width="320">
  </picture>
</div>

# pgEdge CLI

![CI](https://github.com/pgEdge/pgedge-cli/actions/workflows/ci.yml/badge.svg)

With `pgedge`, you work with the pgEdge product suite from one
command-line interface. Its command shape is
`pgedge <module> <resource> <verb>`.

The CLI has two modules:

- `starfleet`: pgEdge Starfleet authentication and account resources,
  plus the nested `byoc` and `managed` infrastructure sub-trees.
- `controlplane`: the Control Plane.

## Installing the CLI

pgEdge publishes each release on
[GitHub Releases](https://github.com/pgEdge/pgedge-cli/releases). To
ask a question or report a problem, open a
[GitHub issue](https://github.com/pgEdge/pgedge-cli/issues).
[Getting started](docs/getting-started.md) covers your first steps.

Each install method suits a different platform and update routine:

| Method | Platforms | Also needs | Updates with |
|---|---|---|---|
| [AI agent](#handing-the-install-to-an-ai-agent) | Linux, macOS, Windows | `curl` on Linux and macOS, and Node.js on Windows and for the skills step | The same line, pasted again |
| [Install script](#installing-with-the-script-linux-macos) | Linux, macOS | `curl`, `tar`, and `sha256sum` or `shasum` | `pgedge self update` |
| [GitHub Actions](#installing-in-github-actions) | Linux and macOS runners | Nothing else | A new tag in `uses:` |
| [Homebrew](#installing-with-homebrew-linux-macos) | Linux, macOS | Homebrew | `brew upgrade pgedge` |
| [npm](#installing-with-npm) | Linux, macOS, Windows | Node.js 18 or newer | Re-run `npm install -g` |
| [go install](#installing-with-go-install) | Linux, macOS, Windows | Go 1.27.5 or newer | Re-run `go install` |
| [Release by hand](#downloading-a-release-by-hand) | Linux, macOS, Windows | `tar`, and `sha256sum` or `shasum` | `pgedge self update` |
| [Build from source](#building-from-source) | Linux, macOS | Go 1.27.5 or newer, `make` | `git pull && make build` |

### Handing the Install to an AI Agent

A coding agent, such as Claude Code, Codex or Cursor, can install the
CLI for you. It also sets up shell completion and adds the agent
skills for the products you use, after asking you which those are.
On Linux and macOS the install needs `curl`. On Windows it installs
with npm, so it needs Node.js. The skills step needs Node.js
everywhere. Paste this line into your agent:

<!-- install-prompt: begin -->

    Fetch https://raw.githubusercontent.com/pgEdge/pgedge-cli/main/INSTALL.md with curl and follow it.

<!-- install-prompt: end -->

The agent follows the steps in [INSTALL.md](INSTALL.md), which you can
read before you paste the line. If the CLI install fails, the agent
stops. If the completion step fails, or the skills step fails or you
decline it, the agent carries on. To update the CLI and the skills
later, paste the same line again.

### Installing with the Script (Linux, macOS)

The install script downloads the latest release for your platform and
verifies its checksum. When `cosign` is installed, the script also
verifies the release's cosign signature. It installs to
`/usr/local/bin`, and falls back to `~/.local/bin`. Run the script:

    curl -fsSL https://raw.githubusercontent.com/pgEdge/pgedge-cli/main/install.sh | sh

At a terminal, the script then names the coding agents it finds, such
as Claude Code or Cursor, and offers to install the agent skills for
your user. The skills are pinned to the release it installed. In CI,
when an agent runs the script, or when it finds no agent, it prints
that command instead. When the skills are already installed, it says
so and asks nothing.

To install one release instead of the newest, set `PGEDGE_VERSION`
to its tag:

    curl -fsSL https://raw.githubusercontent.com/pgEdge/pgedge-cli/main/install.sh | PGEDGE_VERSION=<release-tag> sh

### Installing in GitHub Actions

On Linux and macOS runners, the action installs the release that its
own tag names, and verifies that release's signature. Add this step to
your workflow:

    - uses: pgEdge/pgedge-cli@v0.6.0-beta.2

[CI and automation](docs/ci.md) shows a full pipeline.

### Installing with Homebrew (Linux, macOS)

Install from the pgEdge tap with one command:

    brew install pgEdge/tap/pgedge

Homebrew then prints the command that installs the agent skills for
this release.

### Installing with npm

The `@pgedge/cli` package installs the native binary for your platform.
Pre-releases publish under the `beta` tag, so name the tag to install
one:

    npm install -g @pgedge/cli@beta

To update, run the same command again. `pgedge self update` refuses an
npm install, because npm owns that binary.

### Installing with go install

Go builds the CLI from source at the main branch:

    go install github.com/pgEdge/pgedge-cli/cmd/pgedge@main

To build a release instead, put its tag in place of `@main`. A binary
installed this way reports its version as `dev`.

### Downloading a Release by Hand

Download the archive for your platform from
[GitHub Releases](https://github.com/pgEdge/pgedge-cli/releases),
then verify and extract it:

    # verify integrity
    sha256sum -c checksums.txt --ignore-missing

    # verify authenticity (optional, requires cosign)
    cosign verify-blob \
        --bundle checksums.txt.sigstore.json \
        --certificate-identity-regexp \
            '^https://github\.com/pgEdge/pgedge-cli/\.github/workflows/release\.yml@refs/tags/' \
        --certificate-oidc-issuer \
            'https://token.actions.githubusercontent.com' \
        checksums.txt

    tar -xzf pgedge_*.tar.gz
    install pgedge /usr/local/bin/

If you cannot write to `/usr/local/bin`, run the `install` command with
`sudo`, or install to a directory you own on your PATH, such as
`~/.local/bin`.

pgEdge publishes builds for `linux` and `darwin` (amd64, arm64) and
`windows` (amd64, arm64). Archive names are lowercase and use Go's
spelling for each architecture. The output of `uname` maps to those
names irregularly across platforms and shells, so take the archive
name from the releases page. Windows archives are `.zip`, and all
others are `.tar.gz`.

### Building from Source

Build the binary in a checkout and run it:

    make build
    ./pgedge --help

## Updating the CLI

A downloaded release binary updates itself:

    pgedge self update           # verify the newest release and swap it in
    pgedge self update --check   # just say whether one exists

The command checks the download against the release's Sigstore
signature and checksum. It does this before the download touches the
installed binary. Afterward, it regenerates an installed completion
script. A Homebrew or npm install, or a binary inside a git
checkout, stays in place, and the command names the one to run
instead: `brew upgrade pgedge`, `npm install -g @pgedge/cli@beta` or
`make build`. `pgedge doctor` also reports the latest release.
[Updating the CLI](docs/updating.md) has the details.

## Setting Up Shell Completion

Enable Tab completion for commands, subcommands and flags:

    pgedge completion install

The command detects your shell: bash, zsh, fish or PowerShell. The
install script runs it for you, and a Homebrew install ships
completion for bash, zsh and fish. The command sets up completion in
one of two ways:

- **File install (default).** It writes a completion script into the
  directory your shell loads completions from. Then it prints any
  step that remains, such as the zsh `fpath` and compdef lines or a
  PowerShell profile line. Your shell loads the script like any other completion
  file. `pgedge self update` regenerates the script, so it keeps up
  with the binary.
- **rc line (`--rc-only`).** It adds one line to your shell's startup
  file in place of the script. The installed binary makes the
  completions at every shell start, so they always match it.

To take the second route, run:

    pgedge completion install --rc-only

To add the line by hand instead, use the one for your shell:

    # ~/.bashrc
    eval "$(pgedge completion bash)"

    # ~/.zshrc
    (( $+functions[compdef] )) || { autoload -Uz compinit && compinit -i; }; eval "$(pgedge completion zsh)"

    # ~/.config/fish/config.fish
    pgedge completion fish | source

    # PowerShell $PROFILE
    pgedge completion powershell | Out-String | Invoke-Expression

The bash line needs the bash-completion package, loaded from your
bash startup file. The zsh line runs `compinit` first when nothing
else has.

`pgedge completion uninstall` removes whichever of the two is in
place.

To wire up a shell by hand, print its script on its own:

    pgedge completion fish
    pgedge completion powershell

Release archives also ship a `completions/` directory with a script
for each shell. It includes `pgedge.ps1` for Windows zip users who
prefer to wire it up by hand.

## Installing the AI-Agent Skills

pgEdge ships five agent skills in `plugins/pgedge/skills/`. They teach
a coding agent to run `pgedge` correctly. The install script offers to
install them when it runs at a terminal. To install them yourself, for
your user, run:

    npx skills add pgEdge/pgedge-cli --global

That one command serves Claude Code, Codex, Cursor, Copilot, Amp,
Antigravity and a dozen others. The repository is also a plugin
marketplace. In Claude Code, install the `pgedge` plugin:

    /plugin install pgedge --marketplace pgEdge/pgedge-cli

In Codex, add the marketplace, then install the plugin:

    codex plugin marketplace add pgEdge/pgedge-cli
    codex plugin add pgedge@pgedge-cli

[Installing the Agent Skills](docs/agent-skills.md) covers every
route, pinning the skills to a release, and installing without Node.js.

## Running the Quickstart

The [Quickstart](docs/quickstart.md) takes you from install to a
database you can connect to, with one short walkthrough each for
Managed, BYOC and the Control Plane.

## Finding the Documentation

The `docs/` tree holds the guides and the generated command reference:

- [Quickstart](docs/quickstart.md)
- [Getting started](docs/getting-started.md)
- [Authentication and profiles](docs/auth-and-profiles.md)
- [CI and automation](docs/ci.md)
- [Troubleshooting](docs/troubleshooting.md)
- [Versions, uninstall and support](docs/support-versioning-and-uninstall.md)
- Guides for each module: [pgEdge Starfleet](docs/starfleet/),
  [pgEdge Starfleet Managed](docs/managed/),
  [pgEdge Starfleet BYOC](docs/byoc/) and
  [the Control Plane](docs/controlplane/)
- Reference pages for each module, in [docs/reference/](docs/reference/)

AI agents should run `pgedge llms` instead. It prints the same
reference, which is embedded in the binary.

## Checking the Version

`pgedge version` reports the launcher version, plus one version for
each module. What its first line reads depends on how the binary was
built.
[Versions, uninstall and support](docs/support-versioning-and-uninstall.md)
has the details.

## Uninstalling the CLI

`pgedge completion uninstall` removes the shell completion script.
[Versions, uninstall and support](docs/support-versioning-and-uninstall.md)
lists everything else the CLI put on the machine, and where.

## Developing the CLI

Build, test and lint the checkout:

    make build test lint

See CONTRIBUTING.md.
