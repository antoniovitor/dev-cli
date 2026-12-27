# Development CLI

Work test-first in vertical slices. Verify simultaneous loopback bindings first, then build the CLI and configuration, registry, DNS integration, sandbox lifecycle, diagnostics and dashboard. Finish with end-to-end HTTP, WebSocket and hot reload checks. Run each slice's tests before advancing.

## Verification status

The binary builds with Go 1.27.5. The following checks passed locally.

- [x] Build, module verification, `go vet ./...` and the race-enabled test suite.
- [x] Project discovery, stopped sandbox selection, named selection and ambiguous noninteractive launches with an sbx stand-in.
- [x] SQLite allocation under concurrency, collision handling, release and reuse, and DNS visibility before and after activation.
- [x] Hostname activation during an attached simulated session, reattachment with a new port and rejection of a conflicting hostname.
- [x] Generated YAML and runtime overrides accepted by Docker Sandboxes v0.55.0 through `sbx env plan`.

The host run of `make live` passed on December 22, 2026. Two sandboxes served the same host port on separate loopback IPs. Each returned its own identity over HTTP and a WebSocket reload message. This check used Docker directly.

After `dev setup`, use `make live-domains` to verify the wrapper, injected variables, host resolution and traffic through both hostnames.

## Sandbox lifecycle

- [ ] Test bare `dev` in folders with zero, one and multiple sandboxes, including stopped sandboxes. Run the only match or open a selector for multiple matches.
- [ ] Create and launch from `sbxenv.yaml` when no sandbox matches. Without a project file, prompt with defaults using Huh.
- [ ] Test nearest project discovery from subdirectories, symlinks, Git roots and folders without markers. Match canonical primary workspaces and offer adoption for unmanaged sandboxes.
- [ ] Show name, agent and status in a filterable Bubble Tea selector. Support arrow keys, Enter, Escape and a create-new option.
- [ ] Add project commands `dev new`, `dev list`, `dev stop`, `dev rm`, `dev exec -- COMMAND`, `dev publish` and `dev unpublish`. Allow `--name` to bypass selection. Confirm removal.
- [ ] Default the wizard to Codex, `<folder> (then <folder>-2, <folder>-3, …)`, the derived hostname, the project workspace, no ports, no extra mounts or user variables, and saving configuration. Read optional `[sandbox]` defaults for `agent`, `ports` and `save_config` from the global TOML file.
- [ ] Verify saved YAML works directly with Docker. Test runtime overrides, user defaults, configuration change previews and approval before recreation or host commands.
- [ ] Publish and unpublish ports on existing sandboxes using their assigned addresses. Support new publish requests on reattach even though native `sbx run` ignores them.
- [ ] Make setup and teardown idempotent. Preserve sandboxes and registration data on teardown. Require confirmation for `dev teardown --purge` before deleting CLI-owned state.

## Networking and CLI

- [ ] Allocate available addresses sequentially from `127.77.0.1` in SQLite at `$XDG_STATE_HOME/dev/dev.db` (default `~/.local/state/dev/dev.db`). Test concurrent creation and address reuse after removal.
- [ ] Register names even without published ports. Reuse the address for later publications and reject non-loopback bindings.
- [ ] Inject `DEV_SANDBOX_NAME`, `DEV_SANDBOX_DOMAIN` and `DEV_SANDBOX_IP` through native environment flags on wrapped create, run and exec. Verify logs can display the hostname without requiring DNS inside the sandbox.
- [ ] Keep the sandbox if registration fails, report the error and support repair with `dev domains sync`.
- [ ] Support optional `[domains]` settings in `~/.config/dev/config.toml` with defaults `suffix = "test"` and `network = "127.77.0.0/16"`.
- [ ] Implement `dev setup`, `dev teardown` and `dev service start|stop|restart|status` for local DNS.
- [ ] Try starting DNS when unavailable. If recovery fails, stop before sandbox creation and suggest `dev service start` and `dev doctor`.
- [ ] Make `dev doctor` check sbx installation and daemon access, DNS service and routing, loopback availability, database access and registration consistency.
- [ ] Support `dev domains adopt NAME` without recreating the sandbox or changing existing port mappings. Report mappings requiring migration.
- [ ] Accept an optional `--domain` override in the wrapper and use the resulting hostname in DNS and `DEV_SANDBOX_DOMAIN`.
- [x] Verify two local Linux sandboxes can publish the same port on distinct loopback addresses through sbx.
- [ ] Build local HTTP and WebSocket support, including hot reload and automatic hostname registration through `dev sbx`. Use explicit publish flags and isolate Linux networking code for future macOS support.
- [ ] Support both scriptable commands and an interactive dashboard in Go using Cobra, Bubble Tea, Lip Gloss, Bubbles and Huh.
- [ ] Provide `--json` for `dev domains list`, `dev domains status NAME` and `dev doctor`. Use predictable exit codes and disable colors and interactive rendering when piped.
- [ ] Preserve sbx terminal interaction, output and exit codes where possible. Verify DNS activates before interactive sessions exit and failed creation releases reservations.
- [ ] Test generated names, custom hostname persistence, conflicting overrides, occupied ports and cleanup after direct `sbx rm`. Keep registrations if Docker is unavailable.
- [ ] Show sandbox, hostname, IP, ports and status in `dev domains`. Support Enter to open, c to copy a URL, / to filter, r to refresh and q to quit. Keep destructive actions in explicit commands.

## After HTTP and WebSockets

- [ ] Add raw TCP services and verify that two sandboxes running PostgreSQL on port 5432 can be reached independently.
- [ ] Add sandbox-to-sandbox connectivity using registered hostnames. Initial support covers access from the host only.
- [ ] Support manual domain registration for local services outside sandboxes.
