# Headless Harness Server

A headless server runs the engineering harness for a team. No person has a shell on it. It clones the team's
repositories, runs the coding CLIs as one service identity, and takes decisions from the board and the chat bot.
[Cloud deployment](cloud-deployment.md) covers OAuth2Proxy, Postgres and the network. This page covers what the
`headless` profile adds.

## The Image

The stock image in `docker/image/kode-stream/` holds Kode Stream, Git and curl. A headless deployment builds its own
image from it and adds:

- The coding CLIs its workspaces use: Claude Code (`claude`), Codex (`codex`) or OpenCode (`opencode`).
- Each workspace's toolchain, so the harness can run the workspace's tests. A Go workspace needs Go, for example.

The image holds no credential. The deployment passes each one as an environment variable.

## Environment

| Variable                                  | Value                                                                    |
|-------------------------------------------|--------------------------------------------------------------------------|
| `KODE_STREAM_MODE`                        | `cloud`                                                                  |
| `KODE_STREAM_CLOUD_PROFILE`               | `headless`. Start fails without Cloud mode, `oauth2_proxy` and Postgres |
| `KODE_STREAM_WORKSPACES_FILE`             | The path of the workspaces file                                          |
| `KODE_STREAM_HARNESS_BOT_TOKEN`           | The bearer token of the chat bot's routes                                |
| `KODE_STREAM_HARNESS_BOT_WEBHOOK_URL`     | Where the harness posts its events                                       |
| `KODE_STREAM_HARNESS_BOT_WEBHOOK_SECRET`  | The key of each post's HMAC signature                                    |
| `KODE_STREAM_HARNESS_DAILY_BUDGET_USD`    | Optional. No agent run starts once the day's billed cost reaches it      |
| `GITHUB_TOKEN` or `BITBUCKET_TOKEN`       | The token Git and the pull-request adapter use for the provider          |
| One engine credential per engine          | See the table below                                                      |

The workspaces file declares each workspace: its id, name, remote URL, default branch and harness settings. The
harness settings take the shape of `.kode-stream/settings.yaml`. An unknown key fails start. A remote URL never holds
a token.

```yaml
version: 1
workspaces:
  - id: shop
    name: Shop
    remoteUrl: https://github.com/team/shop.git
    defaultBranch: main
    harness:
      tests: [make verify]
      sources:
        - {kind: jira, enabled: true, query: project = SHOP AND status = Ready}
      models:
        planner: {engine: claudecode, model: opus}
```

## Engine Credentials

Each engine a workspace uses needs exactly one credential. None, or more than one, stops that engine, and the board's
**Needs you** names the engine and the variables found.

| Engine      | One of                                                                                                                      | Cost      |
|-------------|-----------------------------------------------------------------------------------------------------------------------------|-----------|
| Claude Code | `CLAUDE_CODE_OAUTH_TOKEN`, `ANTHROPIC_AUTH_TOKEN`, `ANTHROPIC_API_KEY`, `CLAUDE_CODE_USE_BEDROCK`, `CLAUDE_CODE_USE_VERTEX` | Estimated for `CLAUDE_CODE_OAUTH_TOKEN`, else billed |
| Codex       | `OPENAI_API_KEY`                                                                                                            | Billed    |
| OpenCode    | `ANTHROPIC_API_KEY`, `OPENAI_API_KEY`                                                                                       | Billed    |

The daily budget counts billed cost only.

## Rotate An Engine Credential

A credential the provider refuses stops its engine. The harness sends `engine.unavailable` to the chat bot and starts
no run on that engine until a restart. Queued agent runs wait.

1. Create the new credential at the provider.
2. Replace the variable's value in the deployment's secret store.
3. Restart the server. It clears the stop and starts the queued runs.
4. Revoke the old credential.

## Try It On One Machine

`make up STACK=cloud PROFILE=headless` runs the profile with the harness sandbox and a fake engine. See
[the local Cloud stack](docker/local/cloud-mode/README.md).
