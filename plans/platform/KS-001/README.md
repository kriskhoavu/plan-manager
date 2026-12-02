# KS-001: Headless Cloud harness

## Overview

The harness runs only in Local mode, on the coding CLIs signed in on the person's own machine. A team that wants one
shared runner, driven from a chat bot, has nowhere to host it: every Local-mode instance is one person's, and a bot
cannot reach a laptop.

This ticket adds a Cloud profile, `headless`, in which Kode Stream is that shared runner. It runs as a service
identity, like a CI user. People watch and decide on the board. Agents run headless. Nobody gets a shell.

```text
chat bot ──/api/harness/bot/*──▶ Kode Stream (Cloud, headless) ──claude -p / codex exec──▶ harness/* worktrees
   ▲                               │  hosted checkouts, Postgres            │
   └──── signed webhook ───────────┘                                        └─▶ draft pull request
people ──oauth2-proxy──▶ board: read, Start, approve, Hand off
```

## Motivating Gap

- `Service.mutable` refuses every harness change outside Local mode (`internal/harness/harness.go`), and
  `cloudHostedExecutionRoute` answers 503 for `/harness/` (`internal/server/api/cloud_command.go`).
- Cloud workspaces are `agent_backed` (command delivery not built) or `remote_snapshot` (read only). The harness needs a
  writable checkout on the server.
- Cloud roles grant `terminal`, `ai`, `git`, `write`, `runtime` and `verification` to editors. On a shared server that
  holds a model credential and a push token, a person's shell would reach every secret.
- The engines take only the environment names on their allow-list. Claude Code's list has no
  `CLAUDE_CODE_OAUTH_TOKEN` or `ANTHROPIC_AUTH_TOKEN`, so a server without a signed-in CLI cannot run it.
- The bot contract reads and decides work, but cannot create a task.

## Decisions

### The `headless` profile

`KODE_STREAM_CLOUD_PROFILE=headless` selects it. It needs Cloud mode, oauth2-proxy and Postgres, and refuses to start
without them.

| Capability                                                   | Viewer | Editor | Admin |
|--------------------------------------------------------------|--------|--------|-------|
| `read`                                                       | yes    | yes    | yes   |
| `harness`                                                    | no     | yes    | yes   |
| `system`                                                     | no     | no     | yes   |
| `terminal`, `ai`, `git`, `write`, `runtime`, `verification`  | no     | no     | no    |
| `workspace_registration`                                     | no     | no     | no    |

The server refuses a route whose capability is off with 403, for every role. Hiding the control in the UI is not the
check.

### Hosted workspaces

A new access mode, `hosted`. Workspaces are declared in a file (`KODE_STREAM_WORKSPACES_FILE`), never registered on
the board:

- id, name, remote URL, default branch
- verification commands
- harness sources (Jira query and the like)
- each role's engine, model, turn limit, skill and track

At start the server clones each workspace into its data directory, or fetches it if already there. A run fetches the
default branch before it cuts its worktree. Declared settings are read-only on the board.

### Engine credentials

- Claude Code's allow-list gains `CLAUDE_CODE_OAUTH_TOKEN` and `ANTHROPIC_AUTH_TOKEN`.
- In the `headless` profile, every engine a workspace uses must find exactly one credential:

  | Engine      | One of                                                                                             |
  |-------------|----------------------------------------------------------------------------------------------------|
  | Claude Code | `CLAUDE_CODE_OAUTH_TOKEN`, `ANTHROPIC_AUTH_TOKEN`, `ANTHROPIC_API_KEY`, `CLAUDE_CODE_USE_BEDROCK`, `CLAUDE_CODE_USE_VERTEX` |
  | Codex       | `OPENAI_API_KEY`                                                                                   |
  | OpenCode    | `ANTHROPIC_API_KEY`, `OPENAI_API_KEY`                                                              |

  None, or more than one, fails readiness. The server does not rely on a CLI's own sign-in, because no person signs in
  on a server.
- Local mode is unchanged. A token is optional there.
- An agent run that fails authentication marks the engine `unavailable`. The harness starts no run on it and emits
  `engine.unavailable` to the webhook. A new credential and a restart clear it.

### Cost

- A run that authenticates with a subscription token records its cost as estimated. An API key's cost is billed.
- `KODE_STREAM_HARNESS_DAILY_BUDGET_USD` stops new agent runs once the day's billed cost reaches it. Running agents
  finish. Each CLI's own `--max-budget-usd` stays the per-run limit.

### Review without a session

The Review step's embedded session (`POST /api/harness/runs/{id}/review-session`) needs `terminal`, so the `headless`
profile has none. A person decides at Review from the run page:

- **Hand off** opens the draft pull request.
- **Back to Build** and **Back to Plan** send their words as a must-fix finding.
- To edit by hand, a person checks the `harness/*` branch out on their own machine.

### The bot creates tasks

`POST /api/harness/bot/tasks` takes a workspace, a Jira key, an idempotency key and the person. It calls
`CreateTask` with channel `webex` and actor `webex:<personId>`, and starts the task when the body asks. The harness reads
the ticket itself through the workspace's source. The bot sends no ticket text.

## Non-Goals

- No interactive terminal, AI session, Git action or file write on a Cloud server.
- No change to Local mode.
- No container image or chart. A deployment builds an image with the CLIs and toolchains its workspaces need.
- No per-person model credential. The server is one service identity.
- No agent-plane dependency. The harness has no model runtime of its own.

## Glossary

| Term              | Meaning                                                                  | Maps To (code)                         |
|-------------------|--------------------------------------------------------------------------|----------------------------------------|
| Headless profile  | Cloud mode with only `read`, `harness` and `system`, agents run headless | `KODE_STREAM_CLOUD_PROFILE=headless`   |
| Hosted workspace  | A checkout the server clones and owns, declared in a file                | access mode `hosted`                   |
| Engine credential | The one token or key an engine authenticates with on a server            | each engine's `DefaultEnv`             |
| Engine readiness  | Each used engine has exactly one credential and has not failed auth      | `engine.unavailable`                   |
| Daily budget      | The billed cost after which no agent run starts that day                 | `KODE_STREAM_HARNESS_DAILY_BUDGET_USD` |

## Documents

- [Implementation Plan](implementation-plan.md)
