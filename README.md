# dev

`dev` opens the Docker Sandbox for your current project and gives it a local hostname. You can run two copies of an app on port 3000 and switch between them by changing the hostname in your browser.

| Sandbox | Port inside the sandbox | URL on your Linux host |
| --- | --- | --- |
| `feature-auth` | `3000` | `http://feature-auth.test:3000` |
| `feature-cart` | `3000` | `http://feature-cart.test:3000` |

Each sandbox gets its own IPv4 loopback address. HTTP and WebSocket connections go directly to the published port, so development servers can use hot reload without a reverse proxy.

## Install or update

You need Linux, Bash, Go 1.24 or newer, a C compiler with CGO enabled for SQLite, and a working local Docker Sandboxes installation. The CLI targets `sbx` v0.55. Check that `sbx ls` works in your terminal before starting.

DNS setup requires systemd, systemd-resolved, iproute2 and sudo. The dashboard uses `xdg-open` to open links and `wl-copy` to copy them on Wayland.

From this repository, run the following command as your regular user to install or update.

```sh
make install
```

`make install` runs `./build.sh` followed by `./install.sh`. The installer checks the DNS service and routing for the configured suffix with `dev doctor --dns-only`. If both pass, it skips `dev setup` and avoids a sudo prompt. In either case, the installer runs `dev domains sync` with the newly installed `~/.local/bin/dev` before the full `dev doctor` check. This clears abandoned reservations after Docker confirms the sandbox is absent.

- If your shell cannot find `dev`, run `export PATH="$HOME/.local/bin:$PATH"`.
- To install just the executable, run `./install.sh --binary-only` after building. Run `dev setup` and `dev doctor` when you're ready to enable local domains.

## Open a project

Run `dev` in your project directory or any subdirectory.

```sh
cd ~/Projects/store
dev
```

The nearest directory containing `sbxenv.yaml` or `.git` is the project root. If neither exists, `dev` uses the current directory. It matches local sandboxes by their primary workspace, including stopped sandboxes.

| Matching sandboxes | What happens |
| --- | --- |
| None | Creates one from `sbxenv.yaml` if present. Otherwise, opens the creation wizard. |
| One | Starts or resumes the sandbox and opens its agent session. |
| Several | Shows a searchable list. Choose a sandbox or create another. |

The wizard asks one question at a time. It suggests the project folder name in lowercase, replacing spaces and unsupported characters with hyphens. If `store` is taken, it tries `store-2`, `store-3` and so on, reusing the first free number. Unnamed YAML environments and unnamed `dev sbx run` or `create` launches use the same rule. Explicit names are preserved.

In the selector, press **/** to search by name, agent, status, kit, domain or IP. When Docker omits kits, the selector uses the kit choices recorded at creation. An older sandbox may show **unknown**.

To try the wizard, run `dev new`, choose **Shell**, name the sandbox `store`, and enter `3000` under **Ports**. Inside the sandbox, start your app. For a quick check in a directory you want to serve, you can use Python 3.

```sh
python3 -m http.server 3000 --bind 0.0.0.0
```

Open `http://store.test:3000` on the host. Publishing a port forwards traffic to a listening process. You still need to start that process inside the sandbox.

## Everyday commands

Project commands accept `--name` to select a specific sandbox. Use it in scripts when several sandboxes share a workspace.

| Command | Purpose |
| --- | --- |
| `dev --name store` | Open a specific project sandbox. |
| `dev new` | Open the creation wizard, even if a project file already exists. |
| `dev config` | Edit the project’s saved sandbox defaults in the creation form. |
| `dev edit` | Change the hostname, add ports or remove selected mappings. |
| `dev list --json` | List sandboxes for the current project. |
| `dev exec --name store -- npm test` | Run a command inside a sandbox. |
| `dev publish 3000 8080:4000` | Expose port 3000 directly and map host port 8080 to sandbox port 4000. |
| `dev unpublish 8080:4000` | Remove that mapping. |
| `dev stop` | Stop the sandbox and keep its hostname and IP for next time. |
| `dev rm` | Ask for confirmation, remove the sandbox and release its registration. |
| `dev domains` | Browse registered sandboxes across all projects. |

### Edit a sandbox

Run `dev edit` to select a project sandbox or `dev edit --name store` to go directly to its settings. Each change takes effect when you press **Enter**. Choose **Done** to exit.

- **Add ports** accepts comma-separated mappings such as `3000, 8080:4000`.
- **Remove ports** lists TCP mappings on the registered IP. Use **Space** to select the ones to remove.
- **Change domain** takes the part before the configured suffix. Enter `shop` for `shop.test`. The IP stays the same. New sessions and `dev exec` receive the updated domain. Already running processes keep their original environment.

Port edits affect the live sandbox. For sandboxes managed by YAML, check the next Docker plan. It may restore ports from the configuration. Use `dev config` to save a change for the project.

### Use Docker Sandboxes commands directly

`dev sbx` wraps the native CLI. For example, run these commands from the same project in separate terminals, then start a server on port 3000 in each sandbox.

```sh
dev sbx run --name feature-auth -p 3000 codex .
dev sbx run --name feature-cart -p 3000 codex .
```

The URLs match the table above. Pass `--domain auth` at creation to use `auth.test` instead of `feature-auth.test`. The hostname persists across restarts. Reattaching with `dev sbx run --name feature-auth -p 8080:4000` publishes the additional mapping on the existing sandbox.

Applications can use these variables in logs. A sandbox named `store` might receive the following values.

```sh
DEV_SANDBOX_NAME=store
DEV_SANDBOX_DOMAIN=store.test
DEV_SANDBOX_IP=127.77.0.1
```

The IP is allocated automatically. The hostname and IP are for connections **from the host**. Inside another sandbox, a loopback address refers to that sandbox itself.

## Agents and kits

The wizard offers Codex, Claude Code, GitHub Copilot, Cursor, Devin, Docker Agent, Droid, Kiro, OpenCode and Shell. Choose **Other agent or workload kit** to enter a custom reference.

Under **Additional kits**, press **Space** to toggle GitHub CLI, Playwright, Git SSH signing, or an additional agent CLI such as Codex, Claude Code, Docker Agent or Pi. Press **Enter** to continue with your selections or skip kits entirely.

The presets use `sbx/*:latest`. Choose **Other kits** for local paths or pinned references, separated by commas. For example, enter `./local-kit, org/kit:1.0`. One-off launches pass each selection as a separate `--kit` flag.

## Configuration

### Personal defaults

Both sections are optional. The defaults in `~/.config/dev/config.toml` are shown below.

```toml
[domains]
suffix = "test"
network = "127.77.0.0/16"

[sandbox]
agent = "codex"
kits = []
ports = []
save_config = true
```

Set `kits = ["sbx/github-cli:latest"]` or `ports = [3000, 8080]` to preselect wizard options. Choose the network and suffix before creating sandboxes. Changing them does not migrate existing registrations. Rerun `dev setup` after changing the suffix.

### Custom agent kits

In `dev new` or `dev config`, choose **Shell**, then select **Codex CLI** and **Custom OpenCode CLI (YOLO, auto-approve)**. Docker's `sbx/codex-mixin:latest` handles ChatGPT sign-in, MCP integration, and Codex setup. It already sets `approval_policy = "never"` and `sandbox_mode = "danger-full-access"`. The custom OpenCode kit copies the Linux executable from Docker’s `sbx/opencode-mixin:2.6.7` image and wraps it with `--auto`, which respects explicit denials. It does not inherit the upstream credential requests or startup hooks. Leave the stock OpenCode mixin unchecked because it also claims the OpenAI credential.

Run `codex` or `opencode` inside the sandbox. Only use these kits with trusted workspaces. Both tools can change writable host files mounted into the sandbox.

**Custom Codex CLI** is a standalone alternative that passes `--dangerously-bypass-approvals-and-sandbox`. Select only one Codex kit. Custom Codex uses Docker's stored ChatGPT login (`sbx secret set openai --oauth` on the host) or OpenAI API key (`sbx secret set openai`). Docker keeps the credential on the host. With ChatGPT, Codex uses Docker's proxy and `codex login status` reports an API key placeholder. Without a host credential, you can sign in inside Codex. Custom OpenCode requests no credentials. It can use a shared OpenAI API key. The two custom kits omit Docker's MCP hooks.

The binary embeds the sources in `config/kits/`. On first selection, it installs missing kits under `~/.config/dev/kits/` (or `$XDG_CONFIG_HOME/dev/kits/`). One-off launches and saved projects use the same directories. Existing kit directories are preserved. The wizard saves absolute paths in `sbxenv.yaml`. If you move the project to a machine with a different configuration path, reselect the custom kits in `dev config`.

For these kits, `dev` defaults to `SBX_KIT_BUILDER=sandbox` unless already set. The first build downloads the CLI packages and creates Docker's shared `sbx-kit-builder` sandbox.

### Project settings

Run `dev config` from the project root or a subfolder. The form starts with the agent, kits, sandbox name, ports, workspace, additional paths and non-secret variables from `sbxenv.yaml`. Press **Enter** to keep each answer. Confirm the save at the end or choose **No** to discard changes. If there’s no file yet, the form starts with your personal defaults.

Saving leaves existing sandboxes untouched. Run `dev` to review the plan for a sandbox created from the file. Changing the saved name won’t rename an existing sandbox. Use `dev edit` for its local hostname.

The wizard can save a native `sbxenv.yaml` and leaves an existing project file untouched. This example starts Codex with GitHub CLI and publishes two ports.

```yaml
schemaVersion: "1"
name: store
agent: codex
workspace: .
kits:
  - sbx/github-cli:latest
ports:
  - sandbox: 3000
  - sandbox: 4000
    host: 8080
```

For environment-file launches, `dev` supplies `~/.sbxenv.yaml` if present, the project file, then a generated override with local bindings and environment variables. Machine-specific IPs stay out of the shared file.

Keep secrets out of project YAML. Review Docker's plan before approving host commands. Changes to kits or mounts can require recreation, so back up sandbox-only files before removing a sandbox.

## Domains and diagnostics

In the dashboard, press **Enter** to open a URL, **c** to copy, **/** to filter, **r** to refresh and **q** to quit. Piping `dev domains` prints a plain list. For scripts, use the JSON commands.

```sh
dev domains list --json
dev domains status store --json
dev doctor --json
```

| Symptom | What to check |
| --- | --- |
| The hostname does not resolve | Run `dev doctor`, `dev service status` and `resolvectl query store.test`. If only the browser fails, check whether its secure DNS setting bypasses the system resolver. |
| The hostname resolves but the page fails | Check `sbx port ls store`. Verify the app is listening on the sandbox interface and allows the requested hostname. |
| A port is occupied | A host process listening on all interfaces can block a loopback binding. Try `dev publish 3001:3000` and open port 3001. |
| A sandbox was created outside `dev` | Run `dev domains adopt store`. Adoption preserves existing bindings. Check which ports need to move to the assigned IP. |
| A registration is stale or creation was interrupted | Run `dev domains sync`. It checks Docker before releasing orphaned addresses. If the sandbox has no registration, use `dev domains adopt` with its name. |

### System changes and removal

Setup installs the user service `dev-dns.service` and a system routing unit at `/etc/systemd/system/dev-dns-route.service`. The routing unit creates the dummy interface `dev-dns0` at `192.0.2.53/32`. It sends queries for the configured suffix to the local DNS service on port 1053. Other domains use the host's existing resolver. This setup assumes one developer per Linux host.

Use `dev service start`, `stop`, `restart` or `status` to manage the DNS service. The SQLite registry defaults to `~/.local/state/dev/dev.db`.

To uninstall, remove the DNS integration before deleting the executable.

```sh
dev teardown
rm ~/.local/bin/dev
```

Teardown preserves sandboxes and registration data. Use `dev teardown --purge` instead to also delete the registry and generated overrides after confirmation.

## Development and testing

| Command | Coverage |
| --- | --- |
| `make build` | Run `./build.sh` and produce `bin/dev`. |
| `make test-core` | Check project discovery, inventory parsing, launch options and port mappings without downloading Go modules. |
| `make test` | Run the Go suite with race detection. Docker's environment plan is checked when `sbx` is available. |
| `make live` | Verify HTTP and WebSocket traffic on the same port across two loopback IPs using Docker directly. |
| `make live-domains` | After DNS setup, verify the wrapper, injected variables, host DNS answers and connections through both hostnames. |

Both live checks create two disposable shell sandboxes and remove them afterward. They require a working Docker Sandboxes session and Python 3 in the shell sandbox.

See the [glossary](GLOSSARY.md), [architecture decisions](docs/adr/) and [verification backlog](TODO.md).
