# Implementation Plan: KS-001 - Headless Cloud harness

## Overview

Six phases, one commit each, prefix `KS-001:`. Each passes `make verify`, plus `make test-postgres` for phases that
touch storage. The commit of a phase marks it done in `plan.yaml` (`in-progress` after the first, `done` after the
last).

## Execution Flow

```text
H1 headless profile ──▶ H2 hosted workspaces ──▶ H3 harness in Cloud ──▶ H5 bot creates tasks
                                     H4 engine credentials ─┘                     │
                                                                    H6 stack, wiki, docs
```

## Phases Summary

| Phase | Name                    | Track    | Status  | Verification                        |
|-------|-------------------------|----------|---------|-------------------------------------|
| H1    | Headless profile        | Backend  | Done    | `make verify`                       |
| H2    | Hosted workspaces       | Backend  | Done    | `make verify`, `make test-postgres` |
| H3    | Harness in Cloud        | Full     | Done    | `make verify`, `make test-postgres` |
| H4    | Engine credentials      | Backend  | Done    | `make verify`                       |
| H5    | Bot creates tasks       | Backend  | Done    | `make verify`                       |
| H6    | Stack, wiki and docs    | Docs     | Planned | `make verify`, a headless stack run |

## Terminology Lock

- Profile `headless`, set by `KODE_STREAM_CLOUD_PROFILE`. Any other value fails start.
- Access mode `hosted`. Workspaces file `KODE_STREAM_WORKSPACES_FILE`.
- Event `engine.unavailable`. Budget `KODE_STREAM_HARNESS_DAILY_BUDGET_USD`.
- Route `POST /api/harness/bot/tasks`.

---

## Phase H1 — Headless profile

### Deliverables

- [x] Runtime configuration reads `KODE_STREAM_CLOUD_PROFILE`. `headless` requires Cloud mode, `oauth2_proxy` and the
      Postgres provider, and start fails naming the missing one.
- [x] `roleCapabilities` takes the profile. Under `headless`: `read` for every role, `harness` for editor and admin,
      `system` for admin, every other capability off for every role.
- [x] `/api/system/capabilities` (or the route the UI reads them from) reports the profile, so the UI hides terminal,
      AI session, Git and file-write controls.
- [x] Tests: the route inventory under `headless` gives 403 for each `terminal`, `ai`, `git`, `write`, `runtime`,
      `verification` and `workspace_registration` route for an admin; the default Cloud profile is unchanged.

## Phase H2 — Hosted workspaces

### Deliverables

- [x] Access mode `hosted` beside `agent_backed` and `remote_snapshot`, with its adapter behind
      `workspaceAccessAdapter`. No feature code branches on the mode.
- [x] `KODE_STREAM_WORKSPACES_FILE` (YAML): id, name, remote URL, default branch, verification commands, harness
      sources, and per role engine, model, turn limit, skill and track. Unknown keys fail start.
- [x] At start: clone each workspace into the data directory, or fetch it if present. Git authenticates with the
      provider token the server already reads for pull requests. A workspace that fails to clone is reported unready;
      the others start.
- [x] Declared settings are applied on every start and read-only on the board (`PUT /harness/settings` refuses a
      declared field with 409, naming it).
- [x] Tests: file parsing (valid, unknown key, duplicate id); clone then fetch against a local bare remote; a declared
      field refused on `PUT`.

## Phase H3 — Harness in Cloud

### Deliverables

- [x] `Service.mutable` allows changes in Cloud mode when the profile is `headless`. Every other Cloud profile keeps
      `ErrUnavailable`.
- [x] `cloudHostedExecutionRoute` stops refusing `/harness/` for a `hosted` workspace under `headless`.
- [x] Before a run cuts its worktree, it fetches the workspace's default branch.
- [x] `harnessActor` uses the Cloud session's user. Decisions record channel `dashboard` and that actor.
- [x] `POST /api/harness/runs/{id}/review-session` needs `terminal`, so it gives 403 under `headless`. The run page
      hides **Open session** when the capability is off and keeps Hand off, Back to Build and Back to Plan.
- [x] Tests: create, start, approve and hand off a task under `headless` against a fake engine and a local bare remote;
      the review-session refusal; the default Cloud profile still refuses harness changes.

## Phase H4 — Engine credentials

### Deliverables

- [x] Claude Code `DefaultEnv` gains `CLAUDE_CODE_OAUTH_TOKEN` and `ANTHROPIC_AUTH_TOKEN`.
- [x] Engine readiness under `headless`: each engine a workspace uses finds exactly one credential from the README's
      table. None or several fails readiness, naming the engine and the names found, never a value.
- [x] An agent run whose output shows an authentication failure marks its engine `unavailable`, emits
      `engine.unavailable` (outbox and webhook), and the dispatcher starts no run on that engine until restart.
- [x] The agent run records whether its cost is billed or estimated. A subscription token is estimated.
- [x] `KODE_STREAM_HARNESS_DAILY_BUDGET_USD`: when the day's billed cost reaches it, no agent run starts; the board's
      **Needs you** says why. Unset means no daily stop.
- [x] Tests: readiness with none, one and two credentials; the allow-list passes the token and nothing else; an auth
      failure marks the engine and stops dispatch; the budget stop.

## Phase H5 — Bot creates tasks

### Deliverables

- [x] `POST /api/harness/bot/tasks`: `workspaceId`, `key`, `startNow`, `idempotencyKey`, `person`. Bearer
      `KODE_STREAM_HARNESS_BOT_TOKEN` as the other bot routes. Calls `CreateTask` with channel `webex` and actor
      `webex:<personId>`.
- [x] The same idempotency key returns the same task. An unknown workspace is 404. A key the workspace's source cannot
      read is 422.
- [x] The webhook carries `task.created` for a bot-created task.
- [x] Tests: create, replay, unknown workspace, missing person, wrong token.

## Phase H6 — Stack, wiki and docs

### Deliverables

- [ ] `deploy/docker/local/cloud-mode/`: a `headless` variant (`make up STACK=cloud PROFILE=headless`) with Postgres,
      oauth2-proxy, a workspaces file pointing at the harness sandbox's bare remote, and a fake engine. A run reaches
      Review.
- [ ] `deploy/` README: the image a deployment builds (Kode Stream, the CLIs, the workspaces' toolchains), the
      environment names, and rotating an engine credential.
- [ ] Wiki: `harness.md` (where the harness runs, Review without a session), `harness-bot-contract.md` (the new route
      and `engine.unavailable`), `cloud-runtime-reference.md` (the profile and its capabilities); regenerate
      `wiki/index.md` and lint.
- [ ] `AGENTS.md`: the harness runs in Local mode and in the Cloud `headless` profile.
- [ ] Mark the plan done.

## Stop Points

- Never push. Never commit a token, a key or a transcript.
- Stop and ask if a phase needs a decision the README does not settle.
