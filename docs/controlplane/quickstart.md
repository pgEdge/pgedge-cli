# Creating Your First Control Plane Database

This walkthrough runs the Control Plane on your machine with Docker,
creates a one-node database and connects with `psql`. The
controlplane module has no sign-in step. It talks to the server URL
you give it.

## Before You Start

You need Docker running on your machine. Ports 3000 and 5432 must be
free, because the server and the database take them from the host.

On Docker Desktop, host networking needs version 4.34 or later. Turn
it on in **Settings > Resources > Network** with **Enable host
networking**. Without it, the server does not answer on
`localhost:3000`.

## Creating the Database

Run every step from the same new, empty directory, because steps 2
and 6 write files into it:

1. Turn on Docker Swarm mode, which the Control Plane needs to create
   databases:

        docker swarm init

    If Docker reports that this node is already part of a swarm, go on
    to the next step. If it reports that it could not choose an IP
    address, add `--advertise-addr <host-ip>`, using one of this
    machine's IP addresses.

2. Start the Control Plane server:

        CP_DATA="$(pwd)/cpdata"
        mkdir "$CP_DATA"
        printf '{"data_dir":"%s"}\n' "$CP_DATA" > config.json
        docker run -d --name cp --network host \
            -v /var/run/docker.sock:/var/run/docker.sock \
            -v "$CP_DATA:$CP_DATA" \
            -v "$(pwd)/config.json:/config.json:ro" \
            ghcr.io/pgedge/control-plane:latest run -c /config.json

    Keep `--network host` and the Docker socket mount. Without them,
    database creation fails later. The server keeps its data in
    `cpdata`, inside this directory.

3. Point the CLI at the server and check that it answers:

        pgedge controlplane config set --base-url http://localhost:3000
        pgedge controlplane doctor

    Until you finish step 4, `doctor` reports the cluster as
    uninitialized. That error is expected here.

4. Initialize the cluster:

        pgedge controlplane cluster init

5. Find your host's ID in the `ID` column:

        pgedge controlplane host list

6. Write a one-node database spec to a file:

        (umask 077; pgedge controlplane database init --nodes 1 > mydb.yaml)

    The `umask` keeps the file readable only by you, because step 7
    puts the admin password in it.

7. Edit `mydb.yaml`. Replace both `CHANGE-ME` values: the admin
   password and the node's `host_ids` entry, which takes the host ID
   from step 5. Add `port: 5432` under the node, so the database
   accepts connections.

8. Create the database and wait until it is ready:

        pgedge controlplane database create mydb -f mydb.yaml --wait

9. Connect on `localhost` as the admin user, with the password you
   set in step 7. `my-database` is the `database_name` value in
   `mydb.yaml`:

        psql -h localhost -p 5432 -U admin -d my-database

    Use `localhost` rather than an address in the `ADDRESSES` column
    of `pgedge controlplane database get mydb`. On Docker Desktop,
    those addresses belong to Docker's virtual machine, which your
    machine cannot reach.

## Removing the Control Plane

When you finish, delete the database. The CLI asks you to confirm,
and a deleted database cannot be recovered:

    pgedge controlplane database delete mydb --wait

After the delete task reports `completed`, remove the server, its data
and the files from steps 2 and 6. Run these from the same directory:

    docker rm -f cp
    rm -rf cpdata
    rm mydb.yaml config.json

If `rm` reports permission denied for `cpdata`, run that command with
`sudo`.

If step 1 turned on swarm mode and nothing else on your machine uses
it, turn it off:

    docker swarm leave --force

## Next Steps

These guides cover each part in full:

- [Stand up a local Control Plane](local-server.md) explains each
  requirement of the server command in step 2.
- [Manage Control Plane databases](databases.md) covers the spec,
  updates, upgrades and deletion.
