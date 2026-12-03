# KS-004: One card per key

## Overview

The board shows one piece of work three ways. A ticket comes from a task source, a plan from the checkout's `plans/`
folder, and a run from the harness's database. Tasks and Plans are two boards, and a plan the harness writes lives on
its run's branch, so the Plans board never shows it.

This ticket makes the key the only concept. One card holds the ticket, the plan and the run of one key, whichever
exist. Plans come from every branch that matches the workspace's patterns, local and remote, so a plan written in a
harness worktree or on a person's feature branch shows on the board before it merges.

```text
ticket (task source) ─┐
plan  (Git, any branch)─┼──▶ card SANDBOX-3 ──▶ item page: Plan tab · Run tab
run   (harness DB)    ─┘
```

## Motivating Gap

- The Plans board reads one branch, the checkout. Plans live on `harness/<KEY>-…` while the harness works and on
  `feature/<KEY>-…` when a person works with skills and agents. Neither shows until it merges.
- The Tasks board shows the run's plan through the run, so the Tasks board doubles as a plan view, and a plan that
  joins a task shows on both boards.
- Two detail pages: the item page for a plan and the run page for a ticket without one. Opening a run sometimes lands
  on one and sometimes on the other.
- Two configuration dialogs, **Config source items** for plans and **Configure AI & harness** for tasks.
- When a plan for the key already exists, the Planner writes a new one from the baseline branch.

## Decisions

### The card

- One card per key. The key joins the three layers, case-insensitively, as `harnessJoin` does today.

  | Layer  | Source                                   | Shows                                           |
  |--------|------------------------------------------|-------------------------------------------------|
  | Ticket | The harness's task source (Jira, local…) | Kind and key, title, description                |
  | Plan   | `plans/<scope>/<KEY>/` on one branch     | Title, summary, phases, the branch it is on     |
  | Run    | The harness database                     | Stage, progress, who works, waits on you, cost  |

- The card is today's plan card with today's run overlay: the pulse while an agent works, the amber ring when it waits
  on a person, the pipeline and the progress. A card without a run has no overlay. Nothing of the running card's
  behavior is lost.
- The ticket label names the task's source: "Jira ticket", "Local folder ticket", "GitHub issue", "Bitbucket issue".

### One status

| The key has                | Column                                                                  |
|----------------------------|-------------------------------------------------------------------------|
| A ticket only              | To do                                                                   |
| A plan                     | The plan's `status`; Draft when `plan.yaml` has none                    |
| A run that is not finished | The run's stage: Draft, then In Progress, then Review                   |

A run is in Draft until its plan is approved, In Progress while it is built and tested, and in Review while it waits
for hand-off.

The columns are To do, Draft, In Progress, Review and Done. A plan whose `status` the board does not know shows in
Draft with a warning on the card.

Moves:

- Dragging a card with an unstarted task from To do to Draft starts it, as today.
- Dragging a card without an active run writes its plan's `status`, only when the plan is on the checkout.
- While a run is active, the harness owns the column. The card does not drag.

### Plans on every branch

- A workspace's sources gain branch patterns, `planBranches`. The default is `harness/*` and `feature/*`. Each pattern
  matches local branches and the same names on `origin` (`origin/feature/*`).
- The scan reads each matching branch with the Git tree reader, without a checkout, and caches it by commit, as branch
  scans are cached today. Only a branch with a new commit is read again.
- One key, several branches: the checkout wins, then the branch with the newest commit.
- A plan on the checkout is editable. A plan on another branch is read only and names its branch.
- **Refresh** fetches `origin` with `--prune` before the scan, so remote branches are current. The checkout then
  fast-forwards as it does now (Local), or resets to `origin/<baseline>` (hosted).

### The item page

One page per key, with two tabs that keep today's screens:

- **Plan**: today's item page.
- **Run**: today's run view (`HarnessRunTab`, full width with `view=run`).

The header holds the key, the ticket link, the plan's branch and the pull request.

| The key has                           | Opens on        | The other tab                                       |
|---------------------------------------|-----------------|-----------------------------------------------------|
| A run that waits on you or is running | Run             | Plan, read from the run's branch                    |
| A plan, no run                        | Plan            | Run holds **Run with the harness**                  |
| A run, no plan                        | Run             | Plan shows the ticket and "The harness writes it"   |
| A plan on another person's branch     | Plan, read only | None. The header names the branch                   |

`/harness/runs/{id}` opens the key's page on the Run tab. `HarnessRunPage` and `HarnessRunRedirect` go.

### Configure workspace

One dialog, **Configure workspace**, opened from the board's header, with two sections:

- **Sources**: plan folders, as today, and `planBranches`.
- **AI & Harness**: task sources, roles, engines and models, as today.

Both sections save to the same places as today. A section the person cannot change is read only, as now.

### The harness continues a plan

When a run starts and a plan for its key exists on a branch other than the checkout, the worktree starts from that
branch instead of the baseline, and the brief tells the Planner to continue the plan in place. With no plan, or a plan
on the checkout, nothing changes. The run still pushes its own `feature/<KEY>-…` branch and never pushes to the branch
it started from.

### Storage

- `datadir` keeps the board: plans on every branch, the item page's Plan tab, Configure workspace's Sources. Tickets
  and runs come from the harness, which needs SQLite or Postgres, so a `datadir` board has plan cards only.
- Turning the harness on under `datadir` offers to switch to SQLite with the existing `datadir_to_database` copy.
  SQLite is one file in the data dir and needs no server.

## Non-Goals

- No change to the harness's stages, roles, approvals or engines.
- No change to how plans are written or to the plan format.
- No pull request lookup: branch order is the checkout, then the newest commit.
- No harness on `datadir`.

## Risks

- **Scan cost.** A repository with many `feature/*` branches reads many trees. The commit cache bounds the cost to
  branches that changed. A workspace narrows its patterns if it is still slow.
- **Fetch on Refresh.** A large remote makes Refresh slower. The fetch has the two-minute limit Refresh already has.
- **Stale remote plans.** A merged branch that is not deleted keeps its plan on the board until the plan's `status`
  says done.

## Glossary

| Term          | Meaning                                              | Maps To (code)                  |
|---------------|------------------------------------------------------|---------------------------------|
| Key           | The identifier that joins ticket, plan and run       | `itemJoinKey`, `taskJoinKey`    |
| Card          | One key on the board                                 | `PlanCard`, `harnessJoin`       |
| Plan branches | The patterns whose branches the scan reads for plans | `planBranches` on the sources   |
| Item page     | One key's page, with Plan and Run tabs               | `ItemWorkspacePage`             |

## Documents

- [Implementation Plan](implementation-plan.md)
