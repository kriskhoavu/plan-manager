# Implementation Plan: KS-004 - One card per key

## Overview

Six phases, one commit each, prefix `KS-004:`. Each passes `make verify`, plus `make test-postgres` for phases that
touch storage. The commit of a phase marks it in `plan.yaml` (`in-progress` after the first, `done` after the last).
Code that the new shape replaces is deleted, never kept behind a flag.

## Execution Flow

```text
B1 plans on every branch ──▶ B2 one card ──▶ B3 item page
                         ──▶ B4 configure workspace ──▶ B5 harness continues ──▶ B6 docs
```

## Phases Summary

| Phase | Name                     | Track    | Status  | Verification                              |
|-------|--------------------------|----------|---------|-------------------------------------------|
| B1    | Plans on every branch    | Backend  | Done    | `make verify`, `make test-postgres`       |
| B2    | One card                 | Frontend | Done    | `make verify`                             |
| B3    | The item page            | Frontend | Done    | `make verify`                             |
| B4    | Configure workspace      | Both     | Pending | `make verify`                             |
| B5    | The harness continues    | Backend  | Pending | `make verify`, a Cloud stack run          |
| B6    | Docs and wiki            | Docs     | Pending | `make verify`, both local stacks          |

## Terminology Lock

- Key, card, item page, plan branches (`planBranches`), Configure workspace.
- Never "Tasks board" or "Plans board" after B2.

---

## Phase B1 — Plans on every branch

### Deliverables

- [x] `WorkspaceSource` gains `planBranches`, default `harness/*` and `feature/*`. The registry, the workspaces file
      and both storage backends keep it. A pattern matches local branches and `origin/<pattern>`.
- [x] The checkout load scans each matching branch with the Git tree reader, cached per branch and commit like today's
      branch scans, and merges plans by key: the checkout first, then the newest commit.
- [x] Each item carries its branch and whether it is editable. Writes to an item off the checkout are refused.
- [x] Refresh fetches `origin --prune` before the existing pull or reset, when the workspace has an `origin`.
- [x] Tests: a plan on `harness/X` and one on `origin/feature/Y` show; the checkout wins over a branch; the newest
      branch wins between branches; an unchanged branch is not read again; a write off the checkout is refused.

## Phase B2 — One card

### Deliverables

- [x] Remove the Tasks · Plans toggle, `boardKind` and its preference. The board shows one card per key from the plans,
      the harness tasks and the runs.
- [x] Columns To do, Draft, In Progress, Review, Done, set by the rule in the README. An unknown plan `status` shows in
      Draft with a warning.
- [x] One card component: the plan or ticket content, with today's run overlay (pulse, amber ring, pipeline, progress).
- [x] The ticket label names the source kind. The plan names its branch when it is not the checkout.
- [x] Drag: an unstarted task from To do to Draft starts it; a card without an active run writes its plan's `status`
      when the plan is on the checkout; a card with an active run does not drag.
- [x] The list layout keeps the Task Queue's order and wait reasons for cards with a task.
- [x] Tests for the column rule, the drags and the overlay. If a changed file is vendored into the console, stop: the
      console re-syncs in its own commit.

## Phase B3 — The item page

### Deliverables

- [x] `ItemWorkspacePage` holds the Plan and Run tabs and the shared header: key, ticket link, plan branch and pull
      request.
- [x] It opens on the tab the README's table names. A plan off the checkout is read only and names its branch.
- [x] A key with a run and no plan opens the same page, its Plan tab showing the ticket.
- [x] `/harness/runs/{id}` opens the key's page on the Run tab. Delete `HarnessRunPage` and `HarnessRunRedirect`.
- [x] Tests for each row of the README's table and for the run route.

## Phase B4 — Configure workspace

### Deliverables

- [ ] One **Configure workspace** dialog from the board's header, with Sources (plan folders, `planBranches`)
      and AI & Harness (today's harness settings). Delete `SourceItemsDialog` and the separate harness dialog entry.
- [ ] Under `datadir`, AI & Harness explains that the harness needs SQLite and offers the `datadir_to_database` copy.
- [ ] A hosted workspace's declared settings stay read only.

## Phase B5 — The harness continues

### Deliverables

- [ ] When a run starts and the key's plan is on a branch other than the checkout, the worktree starts from that branch.
      The run still creates and pushes its own branch.
- [ ] The Planner's brief names the existing plan folder and asks it to continue the plan in place.
- [ ] Tests: start point with a plan on a branch, on the checkout, and with none.
- [ ] A Cloud stack run: a sandbox task whose plan is on `feature/<KEY>` continues that plan.

## Phase B6 — Docs and wiki

### Deliverables

- [ ] Wiki: `harness.md` (the board, the item page), `storage-reference.md` (the board under `datadir`),
      `cloud-runtime-reference.md`; regenerate `wiki/index.md` and lint.
- [ ] READMEs and the local stacks' READMEs. Both local stacks start and show the merged board.
- [ ] Mark the plan done.

## Stop Points

- Never push. Never commit a token, a key or a transcript.
- Stop and ask if a phase needs a decision the README does not settle, or if merging the boards removes a behavior the
  README does not name.
