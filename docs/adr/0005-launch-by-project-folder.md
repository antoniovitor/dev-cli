# Launch an existing sandbox before considering creation

Running `dev` in a project folder opens its only sandbox or presents a selection when several exist. This keeps repeated launches predictable even when a project configuration is present.

Starting in the current directory, use the nearest ancestor (including the current directory) containing `sbxenv.yaml` or marking a Git root. Fall back to the current directory. Compare canonical paths against the primary host workspace of every local sandbox, including stopped and unmanaged ones. Additional mounts alone do not establish membership.

With no matches, create and launch from the project's `sbxenv.yaml` when present. Otherwise ask a series of questions with suggested defaults. Developers can explicitly request another sandbox through `dev new` or the selector. Offer adoption for unmanaged sandboxes without changing existing bindings.
