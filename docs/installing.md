# Installing the pgEdge CLI

This page lists every way to install the `pgedge` CLI, and how each
one updates. pgEdge publishes each release on
[GitHub Releases](https://github.com/pgEdge/pgedge-cli/releases). To
ask a question or report a problem, open a
[GitHub issue](https://github.com/pgEdge/pgedge-cli/issues).

## Choosing an Install Method

Each install method suits a different platform and update routine:

| Method | Platforms | Also needs | Updates with |
|---|---|---|---|
| [AI agent](#handing-the-install-to-an-ai-agent) | Linux, macOS, Windows | `curl` on Linux and macOS, and Node.js on Windows and for the skills step | The same line, pasted again |
| [Install script](#installing-with-the-script) | Linux, macOS | `curl`, `tar`, and `sha256sum` or `shasum` | `pgedge self update` |
| [GitHub Actions](#installing-in-github-actions) | Linux and macOS runners | Nothing else | A new tag in `uses:` |
| [Homebrew](#installing-with-homebrew) | Linux, macOS | Homebrew | `brew upgrade pgedge` |
| [npm](#installing-with-npm) | Linux, macOS, Windows | Node.js 18 or newer | Re-run `npm install -g` |
| [go install](#installing-with-go-install) | Linux, macOS, Windows | Go 1.27.5 or newer | Re-run `go install` |
| [Release by hand](#downloading-a-release-by-hand) | Linux, macOS, Windows | `tar`, and `sha256sum` or `shasum` | `pgedge self update` |
| [Build from source](#building-from-source) | Linux, macOS | Go 1.27.5 or newer, `make` | `git pull && make build`, then reinstall |

On macOS, `brew install node` and `brew install go` install Node.js
and Go. Only `npx skills add` and the npm method use Node.js.

## Handing the Install to an AI Agent

A coding agent, such as Claude Code, Codex or Cursor, can install the
CLI for you. It also sets up shell completion and adds the agent
skills for the products you use, after asking you which those are.
On Linux and macOS the install needs `curl`. On Windows it installs
with npm, so it needs Node.js. The skills step needs Node.js
everywhere. Paste this line into your agent:

<!-- install-prompt: begin -->

    Fetch https://raw.githubusercontent.com/pgEdge/pgedge-cli/main/INSTALL.md with curl and follow it.

<!-- install-prompt: end -->

The agent follows the steps in
[INSTALL.md](https://github.com/pgEdge/pgedge-cli/blob/main/INSTALL.md),
which you can read before you paste the line. If the CLI install
fails, the agent stops. If the completion step fails, or the skills
step fails or you decline it, the agent carries on. To update the CLI
and the skills later, paste the same line again.

## Installing with the Script

On Linux or macOS, the install script downloads the latest release
for your platform and verifies its checksum. When `cosign` is
installed, the script also verifies the release's cosign signature.
It installs to `/usr/local/bin`, and falls back to `~/.local/bin`.
Run the script:

    curl -fsSL https://raw.githubusercontent.com/pgEdge/pgedge-cli/main/install.sh | sh

Then the script sets up shell completion, unless the `CI` environment
variable is set. If the install directory is missing from your PATH,
the script prints the `export PATH=...` line to add.

At a terminal, the script then names the coding agents it finds, such
as Claude Code or Cursor, and offers to install the agent skills for
your user. The skills are pinned to the release it installed. In CI,
when an agent runs the script, or when it finds no agent, it prints
that command instead. When the skills are already installed, it says
so and asks nothing.

To install one release instead of the newest, set `PGEDGE_VERSION`
to its tag from the releases page:

    curl -fsSL https://raw.githubusercontent.com/pgEdge/pgedge-cli/main/install.sh | PGEDGE_VERSION=<release-tag> sh

The [CI and automation](ci.md) guide pins a release this way in each
pipeline.

## Installing in GitHub Actions

On Linux and macOS runners, the action installs the release that its
own tag names. It verifies that release's signature and checksum
before it installs. Add this step to your workflow:

    - uses: pgEdge/pgedge-cli@v0.6.0-beta.2

To install another release, set the action's `version` input to that
release's tag. The [CI and automation](ci.md) guide shows a full
pipeline.

## Installing with Homebrew

On Linux or macOS, install from the pgEdge tap with one command:

    brew install pgEdge/tap/pgedge

Homebrew then prints the command that installs the agent skills for
this release. To update, run `brew upgrade pgedge`.

## Installing with npm

The `@pgedge/cli` package installs the native binary for your platform.
Pre-releases publish under the `beta` tag, so name the tag to install
one:

    npm install -g @pgedge/cli@beta

To update, run the same command again. `pgedge self update` refuses an
npm install, because npm owns that binary.

## Installing with go install

Go builds the CLI from source at the main branch, and the same command
updates it later:

    go install github.com/pgEdge/pgedge-cli/cmd/pgedge@main

To build a release instead, put its tag in place of `@main`. The
binary lands in `$(go env GOPATH)/bin`, usually `~/go/bin`, which must
be on your PATH. A binary installed this way reports its version as
`dev`, because version stamping happens in the Makefile build.

## Downloading a Release by Hand

pgEdge publishes builds for `linux` and `darwin` (amd64, arm64) and
`windows` (amd64, arm64). Archive names are lowercase and use Go's
spelling for each architecture. The output of `uname` maps to those
names irregularly across platforms and shells, so take the archive
name from the releases page. Windows archives are `.zip`, and all
others are `.tar.gz`.

From [GitHub Releases](https://github.com/pgEdge/pgedge-cli/releases),
download three files into one directory:

- the archive for your platform
- `checksums.txt`
- `checksums.txt.sigstore.json`, for the optional signature check

On Linux or macOS, verify and extract the archive from that directory:

    # verify integrity: sha256sum on Linux, shasum on macOS
    sha256sum -c checksums.txt --ignore-missing
    shasum -a 256 -c checksums.txt --ignore-missing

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

On Windows, check the archive in PowerShell. Compare the hash this
command prints with the archive's line in `checksums.txt`:

    Get-FileHash <archive-name>.zip

Then extract the archive, and move `pgedge.exe` to a folder on your
PATH:

    Expand-Archive <archive-name>.zip -DestinationPath pgedge

## Building from Source

This method needs the Go toolchain and `make`. It leaves you the
checkout as well as the binary:

    git clone https://github.com/pgEdge/pgedge-cli
    cd pgedge-cli
    make build
    install pgedge /usr/local/bin/

If you cannot write to `/usr/local/bin`, run the `install` command with
`sudo`, or install to a directory you own on your PATH.

This build stamps `pgedge version` with the real commit and the
per-module versions. The checkout carries the agent skills in
`plugins/pgedge/skills/`. To update, run `git pull && make build`,
then run the `install` command again to replace the installed binary.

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
  PowerShell profile line. Your shell loads the script like any other
  completion file. `pgedge self update` regenerates the script, so it
  keeps up with the binary.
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

## Next Steps

These guides pick up after the install:

- The [Quickstart](quickstart.md) takes you to a first database.
- The [Updating the CLI](updating.md) guide covers `pgedge self
  update` and the installs it refuses.
- The [Installing the Agent Skills](agent-skills.md) guide covers
  every way to add the skills to your coding agent.
