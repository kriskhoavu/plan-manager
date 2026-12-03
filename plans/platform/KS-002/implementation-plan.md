# Implementation Plan: KS-002 - Coding CLIs in the image

## Overview

Three phases, one commit per repository each, prefix `KS-002:`. A phase passes `make verify` in each repository it
changes. Run `git pull` in the deployment repository first. The Kode Stream commit of a phase marks it in `plan.yaml`
(`in-progress` after the first, `done` after the last).

## Execution Flow

```text
C1 the image ──▶ C2 the release build ──▶ C3 docs
```

## Phases Summary

| Phase | Name              | Repository              | Status  | Verification                       |
|-------|-------------------|-------------------------|---------|------------------------------------|
| C1    | The image         | Kode Stream             | Done    | `make verify`, `make image-check`  |
| C2    | The release build | deployment              | Done    | `make verify`                      |
| C3    | Docs              | Kode Stream, deployment | Done    | `make verify` in each              |

## Terminology Lock

- Dockerfile `deploy/docker/image/kode-stream/Dockerfile`. Build argument `RUNTIME_BASE`.
- Release image `fen-kode-stream`. Target `make image-check`.

---

## Phase C1 — The image

### Deliverables

- [x] The Dockerfile's runtime stage starts `FROM ${RUNTIME_BASE}`, default `debian:bookworm-slim` pinned by digest,
      and installs Git, curl and bash with `apt-get`.
- [x] Node 24 copied from the official `node:24-bookworm-slim` image, pinned by digest. Claude Code and Codex installed
      with npm at `ARG CLAUDE_CODE_VERSION` and `ARG CODEX_VERSION`, the latest published when the phase runs.
- [x] User 10001, shell `/bin/bash`, home `/home/kode-stream`. `ENV`, `EXPOSE`, `HEALTHCHECK` and `ENTRYPOINT`
      unchanged. `BUILD_VERSION`, `COMMIT_SHA` and `BUILD_TIMESTAMP` become OCI labels.
- [x] `make image-check`: builds with the default base and with a JDK 25 base, for `linux/amd64` and for the host's
      native platform, and runs each probe from the README as uid 10001 on the native build. Claude Code's native
      binary hangs under QEMU, so an amd64 build is probed only on an amd64 host. It runs one `codex sandbox` command
      and prints whether the sandbox works, without failing on it.
- [x] `make up STACK=local` and `make up STACK=cloud` still start. The Cloud stack keeps its fake `claude`, mounted
      over the real one.
- [x] Record the image sizes and the sandbox result in the commit body.

## Phase C2 — The release build

### Deliverables

- [x] `scripts/ci/images.sh`: an optional fourth column of `KEY=VALUE` build arguments, passed as `--build-arg`. Add
      `kode-stream deploy/docker/image/kode-stream/Dockerfile fen-kode-stream RUNTIME_BASE=eclipse-temurin:25-jdk@<digest>`
      and `kode-stream` to `FEN_REPOSITORIES`.
- [x] `scripts/ci/fen-build.sh` passes the column. `fen-promote.sh` needs no change: it retags every name.
- [x] `jenkinsPipelines/ci/Jenkinsfile` checks Kode Stream out from its GitHub URL at `master`, with no credential,
      into `planes/kode-stream`.
- [x] `scripts/verify/render/release.sh` expects 11 images.

## Phase C3 — Docs

### Deliverables

- [x] Kode Stream `deploy/headless-harness.md`, **The Image**: the path is `deploy/docker/image/kode-stream/`, the image
      holds both CLIs, and `RUNTIME_BASE` adds a toolchain.
- [x] Kode Stream `deploy/README.md` (**The Image**) and the Local stack's README: what works in a container with and without a
      credential, per mode.
- [x] Deployment `README.md`: `fen-kode-stream` in **Building a version**, and the build-argument column.
- [x] Mark the plan done.

## Stop Points

- Never push. Never run Jenkins. Never touch a cluster.
- Kode Stream's commits reach the release image only after a push to GitHub, which needs the user's yes.
- Stop and ask if Codex's sandbox fails in a way the README's risk does not cover, or if a phase needs a decision the
  README does not settle.
