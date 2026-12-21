# Networking and TLS

Two questions decide whether an application can use a pgEdge database:
who can reach it, and how the connection is encrypted. A pgEdge
Starfleet Managed database runs on infrastructure the platform owns.
The commands that change reachability are `database create` and the
`database allowlist` commands.

## Network access on Managed

A Managed database listens on an externally reachable host and port,
its Postgres endpoint, and each service deployed on the database
listens on an endpoint of its own. An allowlist on each endpoint
decides which addresses can open a new connection to it. Only an
address matching a rule connects, and a rule is an IPv4 address or CIDR
block. Each endpoint has its own list and nothing is shared between
them. An endpoint with no rules is closed and admits nobody.

A new database starts closed: `database create` sends no rules unless
you pass `--allow`, `--my-ip` or `--open`, and nothing connects until a
rule is added. `database allowlist get`
reads one endpoint's rules, `add`, `remove`, `set`, `open` and `clear`
change them, and `--service` names a service's own list. The
[Controlling Network Access to a pgEdge Starfleet Managed
Database](managed/network-access.md)
guide describes each command.

## Transport encryption

Connections to a pgEdge database are encrypted in transit, and the
connection strings the CLI prints ask for that explicitly. `database
connection-string` always appends sslmode=require to the URI it prints
on Managed, and `--format env` prints the same value
as PGSSLMODE. Managed hosts serve TLS with a certificate that verifies,
so require works from every client. Keep the query string on the end
of the URI, because a string trimmed back to its host and database
drops the setting without saying so.

### What require verifies

sslmode is a libpq setting, and every driver on the
[ORM and framework integration](orm-and-frameworks.md) page reads it
the same way, whether it takes the whole URI or the discrete parameters
the env format prints. At require, a driver refuses a connection the
server will not encrypt, which protects the session from an observer on
the network path. The driver does not check the server's certificate
against a certificate authority, and does not check that the
certificate matches the host it dialled. Thus require encrypts the
connection without proving that the server on the other end is the one
you meant to reach.

### Stricter verification modes

Two stricter libpq modes, verify-ca and verify-full, add the checks
that require leaves out. Both need the client to trust the authority
that signed the server's certificate, and a stricter mode is yours to
add on the client side. There is no separate CA certificate to fetch
from the CLI or the API, and a certificate that verifies against the
client's own trust store needs none. The connect an application
guide for [Managed](managed/connect-an-application.md) describes where
the setting goes in the connection string, the connection-string
command's flags, and how to handle the live password its output holds.

## Next steps

- The [ORM and framework integration](orm-and-frameworks.md) guide
  describes where each framework reads the URI and the TLS setting on
  the end of it.
- The [Rotate a managed database password](managed/rotate-credentials.md)
  guide describes changing the role passwords that guard a database.
