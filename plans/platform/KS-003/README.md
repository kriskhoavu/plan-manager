# KS-003: Cloud is headless

## Overview

Cloud mode has two profiles. The default profile is a control plane over two workspace access modes. Nobody uses
either:

- **Agent-backed.** Each person runs `kode-stream agent` on their machine. It connects out to the Cloud API and keeps the
  checkout, terminal and CLIs local. The Cloud API was to send it commands, but command delivery was never built.
- **Remote snapshot.** The Cloud API reads a repository at one commit through the Git provider's API, with each person's
  provider token. It is read only: no Git, terminal, verification or harness.

The `headless` profile (KS-001) replaced them. The server clones its declared workspaces itself and runs the harness in
them. Its hosted workspaces read code and also run agents.

This ticket removes the default profile and both access modes. Cloud mode then has one shape: hosted workspaces, the
harness, and a board where people read and decide.

| Mode  | Users                       | Storage  | Workspaces                       | People can                                           |
|-------|-----------------------------|----------|----------------------------------|------------------------------------------------------|
| Local | One, no sign-in             | SQLite   | Paths on the machine             | Everything                                           |
| Cloud | Many, through oauth2-proxy  | Postgres | Hosted, from the workspaces file | Read, run the harness, administer (`system`)         |

## Motivating Gap

- `KODE_STREAM_CLOUD_PROFILE` doubles every Cloud decision: about 27 branches on the profile beside 29 on the mode.
- The default profile serves only the two unused access modes, so a Cloud server without `headless` can do almost
  nothing.
- The agent-backed path ships a CLI subcommand, a WebSocket channel, enrollment tokens and a command envelope with no
  receiver.
- The remote-snapshot path stores each person's Git provider token, encrypted, in Postgres. It is a credential store
  that nothing needs.

## Decisions

### Cloud means headless

- `KODE_STREAM_MODE=cloud` is the headless server. `KODE_STREAM_CLOUD_PROFILE` is removed. A server that still sets it
  fails start, naming the variable, so a stale setting is not silently ignored.
- Cloud start needs oauth2-proxy, Postgres and `KODE_STREAM_WORKSPACES_FILE`, and fails naming the missing one.
- Cloud capabilities are KS-001's headless table: `read` for every role, `harness` for editors and admins, `system` for
  admins, nothing else.

### What is removed

| Part              | Removed                                                                                                             |
|-------------------|---------------------------------------------------------------------------------------------------------------------|
| Agent-backed      | `internal/agent/`, the `kode-stream agent` subcommand, `/api/agents/channel`, `/api/agents/connect-token`, `/api/agents`, `/api/workspaces/from-agent` |
| Commands          | `POST /api/workspaces/:id/commands` and the command envelope                                                        |
| Remote snapshot   | `/api/workspaces/:id/snapshot`, `/snapshot/tree`, `/snapshot/files`, the snapshot adapter, browser registration of a Cloud workspace |
| Provider tokens   | The per-person provider registry and connection store. The server's own provider token, from the environment, stays |
| Per-person workspaces | The per-user Cloud workspace store. Cloud lists the hosted workspaces to everyone                               |
| Models            | Access modes `agent_backed` and `remote_snapshot`, locations `cloud_agent` and `cloud_remote_snapshot`, `CloudProfile` |
| Tables            | `cloud_workspaces`, `cloud_agents`, `cloud_agent_enrollment_tokens`, `cloud_provider_instances`, `cloud_provider_connections`, dropped by a new migration |
| UI                | Agent and snapshot views, the agent connect flow, the Cloud workspace registration form                             |
| Docs              | `agent-backed.mmd`, `agentless-remote-snapshot.mmd`, and every section about either mode                           |

- The access-mode adapter (`workspaceAccessAdapter`) goes when `hosted` is its only implementation. Hosted code calls the
  hosted service directly.
- No data is migrated. Both modes hold only metadata and tokens nobody uses.

### What stays

- Local mode, unchanged.
- Hosted workspaces, the harness, the bot contract, engine readiness and the daily budget from KS-001.
- The local Cloud stack, which becomes the headless one: `make up STACK=cloud`, with no `PROFILE`.

## Non-Goals

- No change to Local mode, the harness or the bot contract.
- No change to the image (KS-002).
- No new Cloud capability.

## Glossary

| Term             | Meaning                                                             | Maps To (code)                     |
|------------------|---------------------------------------------------------------------|------------------------------------|
| Cloud mode       | The headless server: hosted workspaces, the harness, the board      | `KODE_STREAM_MODE=cloud`           |
| Hosted workspace | A checkout the server clones and owns, declared in a file           | `KODE_STREAM_WORKSPACES_FILE`      |
| Agent-backed     | Removed. Cloud workspaces served by an agent on a person's machine  | —                                  |
| Remote snapshot  | Removed. Read-only Cloud workspaces read through a provider's API   | —                                  |

## Documents

- [Implementation Plan](implementation-plan.md)
