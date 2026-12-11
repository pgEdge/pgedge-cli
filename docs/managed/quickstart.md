# Creating Your First pgEdge Starfleet Managed Database

This walkthrough signs you in, creates a small Managed database and
connects to it with `psql`. Each step is one command.

## Before You Start

Your tenant needs a Managed plan. The account also needs a payment
method, because the API refuses a create without one.

## Creating the Database

Follow these steps in order:

1. Sign in. The CLI opens your browser on the pgEdge sign-in page:

        pgedge starfleet auth login

    On a machine with no browser, such as an SSH session, add
    `--device` and follow the code it prints.

2. List the sizes and regions you can choose from:

        pgedge starfleet managed size list
        pgedge starfleet managed region list

3. Create the database, allow your own address, and wait until it is
   ready:

        pgedge starfleet managed database create --name mydb --size small --my-ip --wait

    If step 2 does not list `small`, use a size it lists. If step 2
    lists more than one region, add `--region <region>`.

    `--my-ip` fails when the API sees an IPv6 address. In that case,
    replace it with `--allow <your-ip>`, using your public IPv4
    address. With neither flag, no address can connect to the new
    database.

4. Find the database's ID in the `ID` column:

        pgedge starfleet managed database list

5. Write the connection details to a new file that only you can
   read. The file holds the password, so the password stays off the
   command line:

        (umask 077; set -C; pgedge starfleet managed database connection-string <db-id> --format env > mydb.env)

    `set -C` stops the shell from overwriting a file. If `mydb.env`
    already exists, the command fails and leaves that file alone. In
    that case, pick another name and use it in the next step.

6. Load the file and connect:

        . ./mydb.env
        export PGHOST PGPORT PGDATABASE PGUSER PGPASSWORD PGSSLMODE
        psql

    If `psql` fails with `SSL error: unexpected eof while reading`,
    your connection comes from an address the allowlist lacks. Add
    that public IPv4 address, then connect again:

        pgedge starfleet managed database allowlist add <db-id> <your-ip> --wait

## Deleting the Database

When you finish, delete `mydb.env` and the database. The CLI asks you to
confirm, and a deleted database cannot be recovered:

    rm mydb.env
    pgedge starfleet managed database delete <db-id>

## Next Steps

These guides cover the rest of the database's life:

- [Provision a managed database](provision.md) covers sizes, regions,
  statuses, resizing and deletion.
- [Controlling Network Access to a pgEdge Starfleet Managed Database](network-access.md)
  covers the allowlist.
- [Connecting an Application to a pgEdge Starfleet Managed Database](connect-an-application.md)
  covers getting the connection details into your application.
