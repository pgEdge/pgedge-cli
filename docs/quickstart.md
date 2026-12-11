# Quickstart

This page installs the `pgedge` CLI. It then sends you to a short
walkthrough for your product. Each walkthrough ends with a database
you can connect to.

## Installing the CLI

To have a coding agent, such as Claude Code or Cursor, do the install,
paste this line into it. On Windows, the agent installs with npm, so
it needs Node.js:

<!-- install-prompt: begin -->

    Fetch https://raw.githubusercontent.com/pgEdge/pgedge-cli/main/INSTALL.md with curl and follow it.

<!-- install-prompt: end -->

To install by hand on macOS or Linux, run the install script:

    curl -fsSL https://raw.githubusercontent.com/pgEdge/pgedge-cli/main/install.sh | sh

If you use Homebrew, run this command instead:

    brew install pgEdge/tap/pgedge

Confirm that the CLI runs:

    pgedge version

For Windows and the other install methods, see
[Installing the pgEdge CLI](installing.md).

## Choosing Your Product

Pick the walkthrough for the product you use:

- [Creating Your First pgEdge Starfleet Managed Database](managed/quickstart.md):
  pgEdge runs the database for you.
- [Creating Your First pgEdge Starfleet BYOC Database](byoc/quickstart.md):
  the database runs in your own cloud account.
- [Creating Your First Control Plane Database](controlplane/quickstart.md):
  you run the Control Plane and the database on your own hosts.
