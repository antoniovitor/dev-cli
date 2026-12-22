# Resolve sandbox hostnames through a local DNS server

The CLI should register and remove names without elevated permissions on every change. We accept a running DNS service and initial resolver setup to avoid repeated edits to `/etc/hosts`.

By default, derive the hostname from the lowercase effective sandbox name. A developer can override the name with `--domain auth` to register `auth.test`. Reject collisions. Default to `.test` so developers can open plain HTTP services directly at addresses such as `http://feature-auth.test:3000`. The public `.dev` suffix would require HTTPS in browsers.

Ship the DNS server in the `dev` binary and manage it through systemd. Setup configures split DNS through systemd-resolved with elevated privileges once. Routine sandbox operations run as the developer. Route only the configured suffix to the local server. Return NXDOMAIN for unknown names under that suffix and leave unrelated domains to the existing resolver.
