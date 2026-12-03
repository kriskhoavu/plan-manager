# Implementation Plan: KS-003 - Cloud is headless

## Overview

Five phases, one commit each, prefix `KS-003:`. Each passes `make verify`, plus `make test-postgres` for phases that
touch storage. The commit of a phase marks it in `plan.yaml` (`in-progress` after the first, `done` after the last).
Code is deleted, never commented out or kept behind a flag.

## Execution Flow

```text
R1 Cloud is headless ──▶ R2 remove agent-backed ──▶ R3 remove remote snapshot ──▶ R4 UI ──▶ R5 stack, docs, wiki
```

## Phases Summary

| Phase | Name                     | Track    | Status  | Verification                        |
|-------|--------------------------|----------|---------|-------------------------------------|
| R1    | Cloud is headless        | Backend  | Done    | `make verify`                       |
| R2    | Remove agent-backed      | Backend  | Done    | `make verify`                       |
| R3    | Remove remote snapshot   | Backend  | Pending | `make verify`, `make test-postgres` |
| R4    | UI                       | Frontend | Pending | `make verify`                       |
| R5    | Stack, docs and wiki     | Docs     | Pending | `make verify`, a Cloud stack run    |

## Terminology Lock

- Cloud mode is the headless server. Never "headless profile" or "default profile" after R1.
- Hosted workspace, workspaces file `KODE_STREAM_WORKSPACES_FILE`.

---

## Phase R1 — Cloud is headless

### Deliverables

- [x] Remove `CloudProfile` and `KODE_STREAM_CLOUD_PROFILE`. A set `KODE_STREAM_CLOUD_PROFILE` fails start, naming it.
- [x] Cloud start needs `oauth2_proxy`, Postgres and `KODE_STREAM_WORKSPACES_FILE`, and fails naming the missing one.
- [x] `roleCapabilities` takes the role only, with KS-001's headless table. Every `Profile ==` branch becomes the Cloud
      branch or goes.
- [x] Tests: start refuses each missing requirement and a set profile; the route inventory gives 403 for every
      `terminal`, `ai`, `git`, `write`, `runtime`, `verification` and `workspace_registration` route in Cloud mode.

## Phase R2 — Remove agent-backed

### Deliverables

- [x] Delete `internal/agent/`, `runAgent` and the `agent` subcommand in `cmd/kode-stream/main.go`.
- [x] Delete `/api/agents/channel`, `/api/agents/connect-token`, `/api/agents`, `/api/workspaces/from-agent` and
      `POST /api/workspaces/:id/commands`, with their handlers, the agent store and the command envelope.
- [x] Delete `agent_backed`, `cloud_agent` and their branches in `action_capabilities.go`, `registry_validate.go`,
      `canvas/projector.go` and the API.
- [x] Update the route inventory test.

## Phase R3 — Remove remote snapshot

### Deliverables

- [ ] Delete the three snapshot routes, `cloud_snapshot.go`, the snapshot adapter, `createCloudRemoteSnapshotWorkspace`
      and browser registration of a Cloud workspace.
- [ ] Delete the per-person provider registry and connection store, and the per-user Cloud workspace store. Cloud
      lists, reads and authorizes against the hosted workspaces.
- [ ] Delete `remote_snapshot`, `cloud_remote_snapshot` and `workspaceAccessAdapter`. Hosted code calls the hosted
      service directly.
- [ ] A new migration drops `cloud_workspaces`, `cloud_agents`, `cloud_agent_enrollment_tokens`,
      `cloud_provider_instances` and `cloud_provider_connections`. Their repository methods go.
- [ ] Tests: the migration on a database that holds the tables and on a fresh one; Cloud lists the hosted workspaces.

## Phase R4 — UI

### Deliverables

- [ ] Remove the agent and snapshot views, the agent connect flow and the Cloud registration form from
      `AppNavigation.tsx`, `WorkspaceManagerShell.tsx`, `WorkspaceDetailSections.tsx`, `normalizeWorkspace.ts` and
      `lib/types/workspace.ts`, with their tests.
- [ ] The UI reads Cloud mode, not a profile, to hide terminal, AI session, Git and file-write controls.
- [ ] If a changed file is in the set vendored into the console, stop: the console re-syncs in its own commit.

## Phase R5 — Stack, docs and wiki

### Deliverables

- [ ] `deploy/docker/local/cloud-mode/`: the headless stack becomes the Cloud stack. Merge `compose.headless.yaml`
      into `compose.yaml` and remove `PROFILE` from `run.sh` and the Makefile. `make up STACK=cloud` reaches Review.
- [ ] Docs: rewrite `docs/architecture/cloud-mode/README.md` and `cloud-mode.mmd`; delete `agent-backed.mmd` and
      `agentless-remote-snapshot.mmd`; update `deployment-adapters.md`, `overview.md`, `deploy/cloud-deployment.md` and
      `deploy/headless-harness.md`.
- [ ] Wiki: `cloud-runtime-reference.md`, `harness.md`, `terminal-canvas.md`, `branch-context-reference.md`; regenerate
      `wiki/index.md` and lint.
- [ ] `AGENTS.md` and READMEs: two modes, Cloud is headless.
- [ ] Mark the plan done.

## Stop Points

- Never push. Never commit a token, a key or a transcript.
- Stop and ask if removing a part breaks a Local-mode feature, or if a phase needs a decision the README does not
  settle.
