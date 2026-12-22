# Give each sandbox a dedicated loopback address

On Linux, each sandbox gets a distinct IPv4 loopback address from `127.77.0.0/16`. The wrapper uses explicit `sbx` publish flags to bind requested ports on that address, preserving explicit host port numbers.

The wrapper must reserve the address before creation so it can supply the binding to `sbx`. An existing wildcard listener can still block a port. Report the conflict and suggest an explicit mapping such as `-p 3001:3000` so the developer controls any URL change.
