# Register sandboxes through an sbx wrapper

`dev sbx` registers a sandbox hostname after successful creation and checks registration when running an existing sandbox. This ties registration to an explicit developer action and avoids continually scanning for new sandboxes. Unrelated commands pass through to `sbx` unchanged.

The wrapper needs the hostname and IP before launch to supply environment variables and port bindings. When creating a sandbox without an explicit name, it generates `<agent>-<workdir>` and passes it to `sbx`. It reserves the hostname and address before launch and activates DNS as soon as creation is confirmed, even while an interactive session is attached.

Release the reservation on confirmed creation failure. If creation succeeds but registration fails, preserve the sandbox and offer `dev domains sync` for repair.

Stopping a sandbox preserves its registration, including any custom hostname. Reject conflicting overrides on later runs. Removal releases the registration. Reconcile during pruning, before managed creation and on explicit sync. Only discard an orphaned registration when Docker confirms the sandbox is gone.
