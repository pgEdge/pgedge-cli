# Creating Your First Control Plane Database

This walkthrough runs the Control Plane on your machine with Docker,
creates a one-node database and connects with `psql`. The
controlplane module has no sign-in step. It talks to the server URL
you give it.

## Before You Start

You need Docker running on your machine. Ports 3000 and 5432 must be
free, because the server and the database take them from the host.

## Creating the Database

Follow these steps in order:

1. Start the Control Plane server:

        CP_DATA="$HOME/cpdata"
        mkdir -p "$CP_DATA"
        printf '{"data_dir":"%s"}\n' "$CP_DATA" > config.json
        docker run -d --name cp --network host \
            -v /var/run/docker.sock:/var/run/docker.sock \
            -v "$CP_DATA:$CP_DATA" \
            -v "$(pwd)/config.json:/config.json:ro" \
            ghcr.io/pgedge/control-plane:latest run -c /config.json

    Keep `--network host` and the Docker socket mount. Without them,
    database creation fails later.

2. Point the CLI at the server and check that it answers:

        pgedge controlplane config set --base-url http://localhost:3000
        pgedge controlplane doctor

3. Initialize the cluster:

        pgedge controlplane cluster init

4. Find your host's ID in the `ID` column:

        pgedge controlplane host list

5. Write a one-node database spec to a file:

        pgedge controlplane database init --nodes 1 > mydb.yaml

6. Edit `mydb.yaml`. Replace both `CHANGE-ME` values: the admin
   password and the node's `host_ids` entry, which takes the host ID
   from step 4. Add `port: 5432` under the node, so the database
   accepts connections.

7. Create the database and wait until it is ready:

        pgedge controlplane database create mydb -f mydb.yaml --wait

8. Find the database's address and port in the `ADDRESSES` and
   `PORT` columns of the instances table:

        pgedge controlplane database get mydb

9. Connect to one of those addresses as the admin user, with the password you set in step 6.
   `my-database` is the `database_name` value in `mydb.yaml`:

        psql -h <address> -p <port> -U admin -d my-database

## Next Steps

These guides cover each part in full:

- [Stand up a local Control Plane](local-server.md) explains each
  requirement of the server command in step 1.
- [Manage Control Plane databases](databases.md) covers the spec,
  updates, upgrades and deletion.
