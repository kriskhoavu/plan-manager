# KS-002: Coding CLIs in the image

## Overview

The mode and the packaging are independent. Kode Stream runs in Local or Cloud mode, as a binary or as a container, on
a laptop or in a cluster. One image serves every combination.

The image lacks the coding CLIs, so a container can run no harness agent and no AI session in either mode. This ticket
puts Claude Code and Codex in the image, and lets a deployment add its workspaces' toolchain to it. The platform's
release builds it as `fen-kode-stream`.

```text
deploy/docker/image/kode-stream/Dockerfile ──▶ kode-stream · git · bash · Node · claude · codex
        ARG RUNTIME_BASE (default debian:bookworm-slim; a JDK image adds Java)
```

## Motivating Gap

- The image installs no `claude` and no `codex`. The engines find no binary, so the harness and AI sessions do not
  work in a container. The headless stack works only because it mounts a fake `claude` script.
- The image's user has `/usr/sbin/nologin` as its shell and `/app`, which it cannot write, as its home. Claude Code
  runs its tools in a shell, and both CLIs write their state under `$HOME`.
- A coder or QA role runs the workspace's tests, so the workspace's toolchain must be in the image. It differs per
  workspace.
- The platform's release builds images from repositories on one private Git host. Kode Stream is public on GitHub only.

## Decisions

### One image for every mode

- The stock Dockerfile, `deploy/docker/image/kode-stream/Dockerfile`, gains the CLIs. No second image, no second
  Dockerfile.
- The mode is set at run time by `KODE_STREAM_MODE`, as today. The image has no mode of its own.
- What works depends on what the image and the environment hold, not on the mode:

  | The container has                           | Harness and AI sessions                                   |
  |---------------------------------------------|-----------------------------------------------------------|
  | No CLI                                      | Unavailable. Each engine reports its binary missing       |
  | The CLI, signed in (Local mode)             | Work. A mounted CLI home or a token signs it in           |
  | The CLI and one credential (Cloud headless) | Work. KS-001's engine readiness checks the credential     |

### Contents

| Part         | Version                                     | Why                                              |
|--------------|---------------------------------------------|--------------------------------------------------|
| Kode Stream  | the checkout                                | The server                                       |
| Git, curl    | the base's                                  | Checkouts, the health check                      |
| bash         | the base's                                  | Claude Code runs its tools in a shell            |
| Node         | 24, copied from the official image          | Both CLIs                                        |
| Claude Code  | pinned, `@anthropic-ai/claude-code@<x.y.z>` | Engine `claudecode`                              |
| Codex        | pinned, `@openai/codex@<x.y.z>`             | Engine `codex`                                   |

- Every third-party image is pinned by digest. Each CLI is pinned by version in an `ARG`. A new CLI version is a
  commit, so one tag always holds the same CLIs.
- The user is uid 10001 with shell `/bin/bash` and home `/home/kode-stream`, which it owns. The data directory stays
  `/var/lib/kode-stream`.
- The image holds no credential and no workspace.

### The toolchain is the runtime base

`ARG RUNTIME_BASE` names the runtime stage's base image, `debian:bookworm-slim` by default. A deployment whose
workspace builds with a JDK passes a Debian or Ubuntu JDK image, such as `eclipse-temurin:25-jdk`. The runtime stage
installs Git, curl and bash with `apt-get`, so any apt-based base works. Gradle is not installed: a workspace's wrapper
fetches its own.

### The release build

- `fen-build` clones Kode Stream from its public GitHub repository at `master`, without credentials, and builds the stock
  Dockerfile as `fen-kode-stream` with `RUNTIME_BASE` set to a JDK 25 image. `COMMIT_SHA` records the commit.
- `images.sh` gains an optional fourth column: build arguments for that image.
- Kode Stream commits reach the image only once they are on GitHub.

### Checking the image

`make image-check` builds the image and runs, as uid 10001, `kode-stream` (its usage text: the binary has no version
flag), `claude --version`, `codex --version`, `node --version`, `git --version`, `bash -c true` and a write to `$HOME`.
It runs once with the default base and once with a JDK base, which also runs `java -version`. It builds `linux/amd64`
always and probes the host's native platform only: Claude Code's native binary hangs under QEMU. On an arm64 host the
amd64 build is checked to build, and `fen-build` on an amd64 agent runs it. It is not part of `make verify`, because it
needs Docker and takes minutes.

## Non-Goals

- No change to Kode Stream's code, its modes, or its local stacks beyond the image they build.
- No chart, Postgres, oauth2-proxy, volume or secret. Running the image in a namespace is the next ticket.
- No OpenCode. A later commit can add it the same way.
- No Gradle or npm dependency cache in the image.

## Risks

- **Codex's sandbox.** `codex exec --sandbox` uses Linux kernel features a container may refuse. The image check runs
  one sandboxed command and records the result. If it fails, the deployment ticket decides between pod security
  settings and a Codex-free workspace.
- **Dependencies at run time.** The wrapper and the build fetch Gradle, Maven and npm packages when a role runs tests.
  The namespace must reach those hosts. The deployment ticket settles it.
- **Size.** Node and two CLIs add a few hundred MB, and a JDK base more.

## Glossary

| Term         | Meaning                                                     | Maps To (code)                               |
|--------------|-------------------------------------------------------------|----------------------------------------------|
| Image        | Kode Stream with the coding CLIs, for every mode            | `deploy/docker/image/kode-stream/Dockerfile` |
| Runtime base | The image the runtime stage starts from; brings a toolchain | `ARG RUNTIME_BASE`                           |
| Image check  | Builds the image and runs each tool in it                   | `make image-check`                           |

## Documents

- [Implementation Plan](implementation-plan.md)
