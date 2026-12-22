# Keep project configuration usable by Docker Sandboxes

The creation wizard offers to save a native `sbxenv.yaml` so the project can also launch directly with `sbx env run`. Supply machine-specific loopback bindings and generated environment variables in a separate runtime override. This keeps local assignments out of shared project files and requires the launcher to preserve Docker's configuration merge behavior.

Show changes to existing environments before offering to apply them. Require explicit approval for recreation and host commands.
