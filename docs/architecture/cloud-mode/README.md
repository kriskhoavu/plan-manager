# Cloud Mode Architecture

Cloud mode is the headless server. It clones the workspaces that its workspaces file declares, runs the harness in
them, and serves a board where people read and decide. It authenticates people through OAuth2Proxy and stores shared
app state in Postgres.

```mermaid
flowchart TB
  browser[Authenticated browser] --> gateway[OAuth2Proxy / identity provider]
  bot[Chat bot] -->|Bearer token| api
  gateway --> api[Kode Stream Cloud API]
  api --> postgres[(Postgres\napp-owned state)]
  file[Workspaces file] --> hosted[Hosted workspaces\ncloned and owned by the server]
  api --> hosted
  api --> harness[Harness]
  harness --> engine[Coding CLI in a worktree]
  engine --> hosted
  hosted -->|Hand off pushes a branch| remote[Git host]
```

Sources: [cloud-mode.mmd](cloud-mode.mmd), [postgres-storage.mmd](postgres-storage.mmd).

| Mode  | Users                      | Storage  | Workspaces                       | People can                                   |
|-------|----------------------------|----------|----------------------------------|----------------------------------------------|
| Local | One, no sign-in            | SQLite   | Paths on the machine             | Everything                                   |
| Cloud | Many, through OAuth2Proxy  | Postgres | Hosted, from the workspaces file | Read, run the harness, administer (`system`) |

Cloud start needs:

- `KODE_STREAM_AUTH_MODE=oauth2_proxy`.
- `KODE_STREAM_STORAGE_OPTION=database` with `KODE_STREAM_STORAGE_DRIVER=postgres` and a secret-managed
  `KODE_STREAM_DATABASE_URL`.
- `KODE_STREAM_WORKSPACES_FILE`.

If one is missing, start fails and names it.

Every role reads. Editors and admins run the harness. Admins hold `system`. No person opens a terminal, an AI session,
a Git action or a file write, and nobody registers a workspace from the browser. Every list of workspaces shows the
hosted workspaces to everyone.

What Cloud can do is in the [Cloud runtime reference](../../../wiki/platform/cloud-runtime-reference.md). Environment,
authentication, troubleshooting and upgrades are in [Cloud deployment](../../../deploy/cloud-deployment.md). The harness
setup is in [Headless harness](../../../deploy/headless-harness.md).
