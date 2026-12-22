# Development sandboxes

Developers choose a sandbox for a project and reach its services even when other sandboxes use the same ports.

## Language

**Sandbox**:
An isolated development environment in which a developer runs one or more services.

**Project folder**:
The local directory that identifies a project. Several sandboxes can share a **Project folder** as their primary workspace.

**Sandbox port**:
The port a service listens on inside a **Sandbox**. Different sandboxes can use the same port number.

**Host port**:
The port on the developer’s machine that forwards connections to a **Sandbox port**.
_Avoid_: Public port

**Sandbox hostname**:
The local name assigned to a **Sandbox**, such as `feature-auth.test`. Services in the same sandbox share this name.

**Registration**:
The association between a **Sandbox**, its **Sandbox hostname** and its dedicated local IP address. It survives a stop and ends when the sandbox is removed.

**Reservation**:
A temporary claim on a **Sandbox hostname** and local IP address during creation. It becomes a **Registration** once creation is confirmed.

**Adoption**:
The explicit registration of an existing **Sandbox** created outside the wrapper. Its existing port mappings remain intact.

**Service URL**:
The address a developer opens to reach a service. It uses the **Sandbox hostname** and the **Host port**, which defaults to the **Sandbox port** unless the developer specifies a different mapping.
