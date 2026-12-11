# Creating Your First pgEdge Starfleet BYOC Database

This walkthrough signs you in, builds a one-node BYOC cluster in your
own cloud account, creates a database on it and connects with `psql`.
The commands use AWS values. Your cloud provider bills for the cluster
until you delete it.

## Creating the Cluster and Database

Follow these steps in order:

1. Sign in. The CLI opens your browser on the pgEdge sign-in page:

        pgedge starfleet auth login

    On a machine with no browser, such as an SSH session, add
    `--device` and follow the code it prints.

2. Find your cloud account's ID in the `ID` column:

        pgedge starfleet byoc cloud-account list

    If the list is empty, follow
    [Register a BYOC cloud account](cloud-accounts.md), then return
    here.

3. Create a backup store, which a cluster needs to host a database:

        pgedge starfleet byoc backup-store create --name my-store \
            --cloud-account-id <cloud-account-id> --region us-west-2 --wait

4. Find the backup store's ID in the `ID` column:

        pgedge starfleet byoc backup-store list

5. Create the cluster and wait until it is ready. Replace `<your-ip>`
   with your public IPv4 address:

        pgedge starfleet byoc cluster create --name my-cluster \
            --cloud-account-id <cloud-account-id> \
            --regions us-west-2 \
            --node-location public \
            --backup-store-id <backup-store-id> \
            --node name=n1,instance-type=r7g.medium,volume-size=30 \
            --network cidr=10.4.0.0/16,public-subnets=10.4.1.0/24 \
            --firewall-rule name=postgres,port=5432,sources=<your-ip>/32 \
            --wait --wait-timeout 3600

    Pick a CIDR that no other cluster in the account uses.

6. Find the cluster's ID in the `ID` column:

        pgedge starfleet byoc cluster list

7. Create the database on the cluster and wait until it is ready:

        pgedge starfleet byoc database create --name mydb \
            --cluster-id <cluster-id> --wait

8. Find the database's ID in the `ID` column:

        pgedge starfleet byoc database list

9. Write the connection details to a new file that only you can
   read. The file holds the password, so the password stays off the
   command line:

        (umask 077; set -C; pgedge starfleet byoc database connection-string <db-id> --format env > mydb.env)

    `set -C` stops the shell from overwriting a file. If `mydb.env`
    already exists, the command fails and leaves that file alone. In
    that case, pick another name and use it in the next step.

10. Load the file and connect:

        . ./mydb.env
        export PGHOST PGPORT PGDATABASE PGUSER PGPASSWORD PGSSLMODE
        psql

## Deleting the Cluster

When you finish, delete `mydb.env`, then the cluster and the database on
it. The CLI asks you to confirm, and the database cannot be recovered
afterward:

    rm mydb.env
    pgedge starfleet byoc cluster delete <cluster-id> --cascade --wait --wait-timeout 3600

The backup store and its backups stay in your cloud account after the
cluster is gone. To remove them, follow
[Delete a backup store](backup-restore.md#delete-a-backup-store).

## Next Steps

These guides cover each part in full:

- [Provision a BYOC cluster and database](provision.md) covers the
  same sequence with scripted checks.
- [Manage BYOC clusters](clusters.md) covers node location, subnets
  on each cloud, firewall rules and sizing.
- [Manage BYOC databases](databases.md) covers the database's
  lifecycle and its built-in roles.
