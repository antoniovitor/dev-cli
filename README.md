# dev

Open the Docker Sandbox for a project, publish ports and reach local services by hostname. Two sandboxes can both use port 3000 because each gets its own loopback IP.

## Install or update

Use Linux with Go 1.24 or later, a C compiler for SQLite, systemd-resolved, iproute2, sudo and a working local Docker Sandboxes session. The wrapper targets the sbx v0.55 CLI. The dashboard uses xdg-open and wl-copy.

Run both scripts from the repository as your regular user.

```sh
./build.sh
./install.sh
```

`./build.sh` produces `bin/dev`. The installer copies that executable to `~/.local/bin/dev`, configures DNS with `dev setup` and runs `dev doctor`. Only DNS setup requests sudo. Rerun both scripts to update. Use `./install.sh --binary-only` to skip DNS and diagnostics.

## Build and verify

```sh
make test
make build
./bin/dev --help
```

For an offline check with only the Go toolchain, run `make test-core`. It exercises project discovery, inventory parsing, launch options and port mappings.

The optional `make live` probe creates two disposable, mountless shell sandboxes, publishes the same host port on two loopback addresses, checks HTTP and a WebSocket reload message, and removes the sandboxes. It requires Python 3 in the shell sandbox. It exercises Docker directly and can run before DNS setup.

## Set up local DNS

The installer handles setup by default. After a binary-only installation, run the following commands to enable DNS and verify it. The user service runs the installed executable.

```sh
dev setup
dev doctor
make live-domains
```

The optional `make live-domains` check creates two disposable sandboxes through `bin/dev sbx`, checks the injected variables and host DNS answers, then connects over HTTP and WebSockets using both hostnames on the same port. It removes both sandboxes and their registrations on completion.

Setup installs a user DNS service and uses sudo to install a system routing unit at `/etc/systemd/system/dev-dns-route.service`. The unit creates a dummy interface named `dev-dns0` with address `192.0.2.53/32` and directs the configured suffix to port 1053 over UDP and TCP. The DNS process runs as the developer. This design assumes one developer per Linux host. Check for conflicts with existing DNS routes or interfaces before setup. Browsers using a separate secure DNS resolver may bypass system resolution.

`dev service status` reports the user service. Other operations are `start`, `stop` and `restart`. Use `dev teardown` to remove the units and DNS routing. It keeps sandbox data and the registry. The optional `--purge` prompts before deleting the registry and generated overrides.

## Open a project

Run `dev` from the project or a subdirectory. The nearest directory containing `sbxenv.yaml` or `.git` wins. Otherwise the current directory is used.

- One matching sandbox opens immediately. Stopped sandboxes resume.
- Multiple matches open a filterable selector. Use `dev --name NAME` to select directly.
- With no match, dev uses the project environment file or opens a creation wizard. The wizard can save native YAML and never overwrites an existing project file.
- An unmanaged sandbox can be adopted. Existing port bindings keep their original addresses. Inspect them with `sbx port ls NAME` before migrating them.

```sh
dev new
dev list --json
dev publish 3000 8080:4000
dev exec -- printenv DEV_SANDBOX_DOMAIN
dev unpublish 8080:4000
dev stop
dev rm
```

For direct control, use the wrapper.

```sh
dev sbx run --name feature-auth -p 3000 codex .
dev sbx run --name feature-cart -p 3000 codex .
dev sbx run --name feature-auth -p 8080:4000
dev sbx port unpublish feature-auth 8080:4000
```

The first two services are reachable at `http://feature-auth.test:3000` and `http://feature-cart.test:3000` while their sandboxes and servers are running. Use `--domain auth` on creation for `auth.test`. Servers may need to allow the new hostname in their host checks. Explicit mappings use the host port in the URL. Apps receive `DEV_SANDBOX_NAME`, `DEV_SANDBOX_DOMAIN` and `DEV_SANDBOX_IP`. The address is for access from the host. DNS inside the sandbox is outside this release.

## Configuration

Optional defaults live in `~/.config/dev/config.toml`.

```toml
[domains]
suffix = "test"
network = "127.77.0.0/16"

[sandbox]
agent = "codex"
ports = []
save_config = true
```

Choose the suffix and range before registering sandboxes. Changing them does not migrate existing assignments. Rerun setup after changing DNS configuration.

A minimal project `sbxenv.yaml` looks like this.

```yaml
schemaVersion: "1"
agent: codex
workspace: .
ports:
  - sandbox: 3000
```

The launcher supplies user defaults when present, project YAML and a generated override in that order. It uses Docker's environment plan and approval flow. Review host commands before approving them. Use literal port numbers and names for managed bindings. Only save nonsecret variables in project YAML. If Docker requires recreation, review the plan and back up sandbox-only files before removing anything.

## Inspect and repair

```sh
dev domains
dev domains list --json
dev domains status feature-auth --json
dev domains adopt existing-sandbox
dev domains sync
dev doctor --json
```

The dashboard shows an entry per published HTTP port. Enter opens a URL, c copies it, / filters, r refreshes and q quits. Piping the output gives a plain list.

The SQLite registry defaults to `~/.local/state/dev/dev.db`. A stop retains the registration. Sync checks Docker before releasing stale addresses. If registration fails after creation, keep the sandbox and run `dev domains sync`. Use `dev domains adopt NAME` for sandboxes created outside the wrapper.

See [architecture decisions](docs/adr/), the [glossary](GLOSSARY.md) and [verification backlog](TODO.md).
