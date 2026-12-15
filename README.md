<div align="center">

<img src="https://cdn.pegg.dev/logo/infinity.gif" alt="Pegg" width="420" />

# Pegg Kanban

### A board that runs your agent.

A workflow Kanban board with a local web UI that runs your own agents. Define agents (provider, model, prompt), attach them to dynamic columns, and let columns open worktrees, run agents in sequence, and auto-merge. Every prompt ends with `/goal` by default; integration plugins add issue sync and change requests through hooks.

[Plugins docs](https://docs.pegg.dev/pegg/configurations/plugins/) · [Releases](https://github.com/peggco/pegg-kanban/releases) · [Website](https://pegg.dev) · [Discussions](https://github.com/peggco/pegg/discussions)

[![Latest release](https://img.shields.io/github/v/release/peggco/pegg-kanban?style=flat-square&sort=semver)](https://github.com/peggco/pegg-kanban/releases)
[![Go 1.26.5+](https://img.shields.io/badge/go-1.26.5%2B-00ADD8?style=flat-square&logo=go&logoColor=white)](https://github.com/peggco/pegg-kanban)
[![Plugin protocol v2](https://img.shields.io/badge/plugin%20protocol-v2-black?style=flat-square)](https://docs.pegg.dev/pegg/configurations/plugins/)
[![License: Apache-2.0](https://img.shields.io/badge/license-Apache--2.0-black?style=flat-square)](https://github.com/peggco/pegg-kanban/blob/HEAD/LICENSE)

**Install**

```bash
pegg plugins install peggco/pegg-kanban
```

Then load the `kanban` skill with `/kanban` before the first board tool call.
</div>

## Features

- Single-project board per repository; starter columns: `backlog`, `ready`, `in_progress` (Issue Solver + worktree + trigger), `review` (Review Agent), `qa` (QA Agent), `merge` (auto-merge), `done` (terminal).
- Dynamic columns with full UI/API CRUD: add, edit, reorder, delete (cards move to a chosen column). Per-column workflow settings: attached agent, auto-run on enter, open worktree on enter, auto-merge on enter, next column on success, WIP, terminal.
- Per-board agents with name, description, provider, model, and prompt template. Builtin starter agents (`issue-solver`, `review-agent`, `qa-agent`) are editable and more can be added/deleted.
- Prompts built from the attached agent's template plus card/issue/comments; every prompt ends with ` /goal` by default (`goal_suffix`, default `true`).
- Agent provider/model passed to `pegg run --provider` / `--model` (agent values, falling back to `provider`/`model` settings).
- Core git worktrees under `<repo>/.pegg-worktrees/<slug>` on `pegg/<slug>` branches; reused across later columns and cleaned up after merge.
- Automatic merge into the base branch on entering a `merge` column (`auto_merge_mode: local`, or `provider` via `kanban.card.merge` hook); conflicts/failed runs leave the card in the merge column with error details.
- Chat-style card activity feed (comments, agent runs with diff stats/files/commits, handoffs, worktree and merge events) with live SSE log streaming (`run.log`).
- Drag-and-drop cards/columns, optimistic updates, toasts, search, accessible fallback controls.
- Bounded parallel agent runs (`max_parallel`), per-card logs, process-group cancel, cancel/retry/merge-retry endpoints.
- Board stored at `<workdir>/.pegg/kanban/board.json` with a file lock and atomic rename (v1 boards migrate automatically to v2 starter workflow).
- SSE live updates (`/api/events`) with automatic reconnect and polling fallback.
- Provider-neutral issue sync, feedback, transitions, and change requests through hooks.
- No provider names, credentials, or API clients inside the Kanban plugin.
- Dark/light theme toggle, responsive down to narrow screens, visible focus rings, `Escape` closes dialogs, `n` opens the new-card dialog.

## Build and install

```bash
cd pegg-kanban
go build -o bin/pegg-kanban .
mkdir -p ~/.pegg/plugins
cp bin/pegg-kanban ~/.pegg/plugins/pegg-kanban
chmod +x ~/.pegg/plugins/pegg-kanban
```

`go.mod` requires `github.com/peggco/pegg v0.2.4`.

Verify:

```bash
pegg plugins list --runtime   # kanban should load
pegg kanban status
```

The orchestrator installs the binary after verification; this repository does not
install itself.

## Quick start

```bash
cd /path/to/a/git/repo
pegg-kanban add "Fix the login redirect" --column ready --body "Reproduce and fix it"
pegg-kanban start
pegg-kanban list
pegg-kanban move <card-id> in_progress
pegg-kanban logs <card-id> --tail 100
pegg-kanban stop
```

Or through Pegg:

```bash
pegg kanban                  # detached server + browser
pegg kanban add "Smoke test" --column ready
pegg kanban list
pegg kanban stop
```

The board belongs to the current workspace (`--workdir`, default `$PWD`). Run the
commands from the repository you want the agent to edit, or pass `--workdir`.

The TUI and desktop settings pages start the board as an **embedded** server owned by the
Pegg window. Closing that window stops the server. If a healthy server for the same board
is already running, the window reuses it instead of starting another. The `pegg kanban
start` CLI command still starts a detached server that survives the CLI; stop it with
`pegg kanban stop`.

## Configuration

Options live under `plugins.options["kanban"]` in `~/.pegg/pegg.json`, or under the
plugin `Deps.Options`. Environment overrides are applied last.

```json
{
  "plugins": {
    "enabled": true,
    "options": {
      "kanban": {
        "enabled": true,
        "host": "127.0.0.1",
        "port": 7878,
        "api_token": "",
        "auto_open": true,
        "pegg_binary": "",
        "agent_args": [],
        "provider": "",
        "model": "",
        "max_parallel": 2,
        "trigger_column": "in_progress",
        "review_column": "review",
        "auto_move_on_success": true,
        "auto_answer": true,
        "auto_answer_value": "1",
        "base_branch": "",
        "sync_column": "backlog",
        "sync_minutes": 0,
        "sync_update_existing": true,
        "sync_labels": [],
        "sync_limit": 50,
        "sync_state": "",
        "feedback": true,
        "create_change_request": true,
        "change_request_provider": "",
        "change_request_providers": {},
        "transition_on_success": "",
        "goal_suffix": true,
        "worktree_root": ".pegg-worktrees",
        "auto_merge_mode": "local",
        "hooks_timeout_seconds": 90
      }
    }
  }
}
```

| Option | Default | Meaning |
|---|---|---|
| `enabled` | `true` | Disable tools, skills, and commands |
| `host` | `127.0.0.1` | Bind address; non-loopback requires a token |
| `port` | `7878` | HTTP port |
| `api_token` | empty | Require `X-PegG-Token` or `Authorization: Bearer` on `/api/*` |
| `auto_open` | `true` | Open the browser when starting detached |
| `pegg_binary` | resolved | `$PEGG_BIN`, `~/.pegg/bin/pegg`, then `pegg` on `PATH` |
| `agent_args` | `[]` | Extra arguments inserted before the prompt, e.g. `["--model","x"]` |
| `provider` / `model` | empty | Fallback provider/model passed to `pegg run --provider/--model` when an agent does not set its own |
| `max_parallel` | `2` | Concurrent agent runs |
| `trigger_column` | `in_progress` | Legacy fallback trigger column when no column defines workflow flags |
| `review_column` | `review` | Legacy fallback success column when no column defines `on_success` |
| `auto_move_on_success` | `true` | Legacy fallback: move succeeded cards to `review` when no column uses `on_success` |
| `auto_answer` | `true` | Feed `auto_answer_value` to pegg's interactive prompts so autonomous runs never hang |
| `auto_answer_value` | `1` | Answer written to stdin (`1` = Allow / first option) |
| `base_branch` | empty | Base branch passed to the optional worktree hook |
| `sync_column` | `backlog` | Import destination column |
| `sync_minutes` | `0` | Scheduled sync interval; `0` disables. Providers that report `sync_minutes` in `kanban.providers` also start a loop |
| `sync_update_existing` | `true` | Refresh titles/bodies/labels for non-trigger, non-terminal cards |
| `sync_labels` | `[]` | Default issue label filter |
| `sync_limit` | `50` | Maximum issues per provider sync |
| `sync_state` | empty | Default issue state; the provider may override it |
| `feedback` | `true` | Ask integration plugins to comment after a successful run |
| `create_change_request` | `true` | Ask integration plugins to open a PR/MR after a successful run |
| `change_request_provider` | empty | Change-request provider for cards with no issue (or no route) |
| `change_request_providers` | `{}` | Route issue provider → change-request provider, e.g. `{"jira":"bitbucket"}` |
| `transition_on_success` | empty | Status to pass to integrations that support transitions |
| `goal_suffix` | `true` | Append ` /goal` to the end of every agent prompt |
| `worktree_root` | `.pegg-worktrees` | Relative (to repo) or absolute root for core-created worktrees |
| `auto_merge_mode` | `local` | `local` merges the worktree branch with git; `provider` asks the `kanban.card.merge` hook |
| `hooks_timeout_seconds` | `90` | Timeout for hook dispatch calls |

Environment overrides:

| Variable | Meaning |
|---|---|
| `PEGG_KANBAN_HOST` | Bind host |
| `PEGG_KANBAN_PORT` | Bind port |
| `PEGG_KANBAN_TOKEN` | API token |
| `PEGG_KANBAN_MAX_PARALLEL` | Concurrency |
| `PEGG_KANBAN_PEGG_BIN` | Agent binary |
| `PEGG_HOOKS_TIMEOUT` | Hook timeout in seconds |
| `PEGG_KANBAN_BOARD` | Absolute board path override |
| `PEGG_KANBAN_SERVER` | Live server URL used by tools inside an agent run |
| `PEGG_KANBAN_SYNC_COLUMN` | Import destination column |
| `PEGG_KANBAN_SYNC_MINUTES` | Scheduled sync interval |
| `PEGG_KANBAN_SYNC_UPDATE_EXISTING` | `true`/`false` |
| `PEGG_KANBAN_SYNC_LABELS` | Comma-separated labels |
| `PEGG_KANBAN_SYNC_LIMIT` | Maximum issues per sync |
| `PEGG_KANBAN_SYNC_STATE` | Default issue state |
| `PEGG_KANBAN_FEEDBACK` | `true`/`false` |
| `PEGG_KANBAN_CREATE_CHANGE_REQUEST` | `true`/`false` |
| `PEGG_KANBAN_CHANGE_REQUEST_PROVIDER` | Default change-request provider |
| `PEGG_KANBAN_CHANGE_REQUEST_PROVIDERS` | JSON object of issue provider → change-request provider |
| `PEGG_KANBAN_TRANSITION_ON_SUCCESS` | Status for integrations |
| `PEGG_KANBAN_GOAL_SUFFIX` | `true`/`false` for appending ` /goal` |
| `PEGG_KANBAN_WORKTREE_ROOT` | Worktree root directory |
| `PEGG_KANBAN_AUTO_MERGE_MODE` | `local` or `provider` |
| `PEGG_KANBAN_BASE` | Base branch for worktrees/merge and hooks |
| `PEGG_KANBAN_AUTO_OPEN` | `true`/`false` |
| `PEGG_KANBAN_AUTO_ANSWER` | `true`/`false` |
| `PEGG_KANBAN_AUTO_ANSWER_VALUE` | Answer written to stdin |
| `PEGG_KANBAN_OPTIONS` | Internal JSON settings snapshot used by detached start |

Direct `pegg-kanban` invocations load `~/.pegg/pegg.json` (`plugins.options.kanban`),
then apply environment, then flags. When commands run through the Pegg host, the
effective host options are forwarded to the detached server. The internal
`PEGG_KANBAN_OPTIONS` variable carries that JSON snapshot (without the token; the
token uses `PEGG_KANBAN_TOKEN`).

`GET /api/config` and `kanban_config` return a sanitized view: the token is replaced by
`token_configured: true`.

## Files on disk

```text
<workdir>/.pegg/kanban/
├── board.json          # board, agents, columns, cards, activity, run/merge state, sync metadata
├── board.json.lock     # O_CREATE|O_EXCL lock, 25 ms retries, 2 s timeout, 10 s stale
├── events.jsonl        # append-only events (card.created, card.moved, run.*, sync.completed)
├── logs/<card-id>.log  # latest combined stdout/stderr of the agent run
├── server.json         # server metadata {pid,host,port,url,started_at,workdir,board,embedded}
└── server.log          # detached server stdout/stderr
```

`NewStore` creates the directory and `logs/`. Every write reloads under the lock,
applies the mutation, updates `updated_at`, writes `board.json.tmp`, and renames it over
`board.json`. Positions are zero-based and renumbered per column.

## Web UI

`http://127.0.0.1:7878/` serves `web/index.html`, `web/app.js`, and `web/style.css` from
`go:embed` (plain vanilla HTML/CSS/JS, no build step). The UI shell has a slim icon rail, a project sidebar (repo identity, workflow summary showing the worktree/merge columns, agents list, column counts), the board, and a right-hand card activity panel.

- **Top bar**: board/repo name, live server state, search, Sync, Add column, New card.
- **Columns**: header with count/WIP, attached-agent chip (click to change), `+` add card, menu to edit/move/delete; an Add column tile closes the board. Column editor exposes name, agent, auto-run, worktree, auto-merge, on-success handoff, WIP, terminal.
- **Cards**: issue/repo key, working/merge status, title, labels/priority, agent chip, relative time.
- **Drag and drop**: drops POST `/api/cards/{id}/move`; the UI updates optimistically and reconciles with the server response. Entering a flagged column opens a worktree, starts the attached agent, or runs the merge workflow.
- **Activity panel**: chat-style timeline from `card.activity` — user comments with composer, agent run messages with live streamed logs (SSE `run.log`), diff stat cards (files, `+`/`-`, commits), handoff/status/worktree/merge rows, errors. Actions: Run/Retry, Cancel, Merge retry, Edit, Delete.
- **Agent manager**: create/edit/delete agents with name, description, provider (select from configured pegg providers or custom), model, and prompt template.
- **Card modal & column modal**: all card/column fields.
- **Issue sync**: provider, target, labels, state, limit, query; shows imported/updated counts or per-provider errors.
- **Live updates**: `/api/events` SSE (`board`, `card`, `run.log`). After three failures the UI polls every 10 s and keeps retrying SSE with backoff.
- **Keyboard**: `Escape` closes the topmost dialog/drawer/panel, `n` opens the new-card dialog when focus is not in a form. Cards open with Enter/Space.

If an API token is configured, `pegg kanban open` appends `?token=...` to the browser URL
so the page can authenticate its fetches and EventSource connection. The token is never
printed by commands or tools.

## Runner lifecycle

1. A card enters a column (move/patch or automatic handoff). Entering a column with `worktree: true` creates or reuses `<repo>/.pegg-worktrees/<slug>` on `pegg/<slug>` from the base branch. Entering a column with `trigger: true` (or a legacy trigger column when no column defines workflow flags) queues a run for the column's attached agent. Entering a column with `merge: true` starts the merge flow instead of a run.
2. The runner marks the card `queued` and waits for the `max_parallel` semaphore.
3. When a slot is free it calls the `kanban.run.prepare` filter with the existing/prepared context (`prepared: true` for core worktrees). If no handler changes the context, the run uses that context or the repository root. It writes `logs/<card-id>.log` and marks the run `running` with `started_at` and `pid`.
4. It spawns:

   ```text
   <pegg_binary> run --auto [--provider <p>] [--model <m>] [agent_args...] <prompt>
   ```

   Provider/model come from the attached agent, falling back to the global `provider`/`model` settings. The prompt uses the agent's prompt template (falling back to the default template), includes card/issue/run-environment/comments, and ends with ` /goal` unless `goal_suffix` is disabled. Agent runs append a `run` activity entry that is updated on completion with output, exit code, and worktree diff stats (`files`, `insertions`, `deletions`, `commits`).

   with `cmd.Dir` set to the worktree or repository root, `SysProcAttr{Setpgid: true}`,
   and stdout+stderr
   redirected to the card log. The child environment includes the inherited environment
   plus:

   ```text
   PEGG_KANBAN_SERVER=http://127.0.0.1:<port>
   PEGG_KANBAN_CARD=<card id>
   PEGG_KANBAN_BOARD=<absolute board.json path>
   PEGG_KANBAN_AGENT=<agent id>
   PEGG_KANBAN_TOKEN=<token, when configured>
   ```

   With `auto_answer` enabled, stdin is a pipe and the runner writes
   `auto_answer_value` (default `1` = Allow / first option) at most once every 200 ms.
   This keeps pegg's interactive permission and ask prompts from stalling or rejecting an
   autonomous run. The writer stops when the child exits.

5. Exit code `0` means success: the run activity is marked `succeeded`, the `kanban.card.succeeded` action runs, and the card moves to the column's `on_success` column (falling back to legacy `auto_move_on_success` → `review_column` only when no column defines `on_success`). Entering the next column immediately applies its worktree/trigger/merge workflow, producing automatic agent handoffs (for example Issue Solver → Code Review → QA → Merge → Done). Non-zero keeps the card in the column with `run.status=failed`, `exit_code`, and the last 20 log lines in `run.error`.
6. Cancel sends `SIGTERM` to the process group, waits 5 s, then `SIGKILL`, and marks the card/run activity `cancelled`. Retry re-queues the card in its current runnable column, or the legacy trigger column.
7. Entering a `merge` column checks that no run is active, the latest run is not failed, and a worktree branch exists. In `local` mode it merges `branch` into the base branch with `git merge --no-ff` (aborting cleanly on conflict), removes the worktree and branch, records diff/merge activity, and hands off to the column's `on_success` column. In `provider` mode it dispatches the `kanban.card.merge` filter and lets a git-host plugin merge the PR/MR. Failures update `card.merge` (`failed` + error) and leave the card in the merge column for retry.
8. On server start, any `queued` or `running` card/run activity is marked `failed` with `error = "interrupted by server restart"`.

Comments posted in the card activity panel are stored as `comment` activities and included in the next prompt as additional user instructions.

## Optional run environments

Kanban core creates git worktrees for columns flagged `worktree: true` and records them in `card.context`. Integrations can still change the working directory, branch, environment, and display metadata through the generic `kanban.run.prepare` filter. Core passes `prepared: true` and the prepared `context`; plugins should return that context unchanged instead of creating a second worktree:

```json
{
  "card": {"id": "card-...", "title": "Fix login"},
  "repo": "/abs/path/to/repo",
  "base_branch": "main",
  "context": {
    "kind": "repo",
    "path": "/abs/path/to/repo",
    "base": "main",
    "label": "repository"
  },
  "prepared": false
}
```

A handler returns the same value with a modified `context`. The GitHub plugin sets a
worktree context:

```json
{
  "context": {
    "kind": "worktree",
    "path": "/abs/path/.pegg-worktrees/card-...",
    "branch": "pegg/card-...",
    "base": "main",
    "label": "card-..."
  }
}
```

`kind` is free-form: `worktree`, `container`, `sandbox`, or anything else. Kanban uses
`path` as `cmd.Dir`, `branch` in the prompt, and merges `env` into the child process
environment. If no handler is registered, or `path` is empty, the run uses the repository
root. If a handler returns an error, the run fails with that error. Kanban stores a
sanitized `card.context` for display and for the success hook; `env` is never persisted.

## Integration hooks

Kanban contains no provider names, credentials, API clients, or bridge binaries. Issue
integrations register handlers for these hooks through the Pegg plugin SDK:

| Hook | Kind | Payload | Result |
|---|---|---|---|
| `kanban.providers` | filter | `[]ProviderInfo` | handlers append their provider |
| `kanban.issues.fetch` | filter | `IssueFetch` | handlers append normalized issues |
| `kanban.run.prepare` | filter | `RunPrepare` | handlers change the run context (skip when `prepared` is true) |
| `kanban.card.succeeded` | action | `CardSucceeded` | optional JSON output |
| `kanban.card.merge` | filter | `CardMerge` | git-host plugins merge the open PR/MR; sets `handled`/`merged` |
| `kanban.change_request.routes` | filter | `map[string]string` | handlers add default issue → change-request routes |

`ProviderInfo`:

```json
{
  "id": "provider-id",
  "label": "Display name",
  "enabled": true,
  "available": true,
  "authenticated": true,
  "detail": "actionable status",
  "target": "default repo or project",
  "sync_minutes": 0
}
```

`IssueFetch` / `HookIssue`:

```json
{
  "provider": "provider-id",
  "target": "acme/widgets",
  "labels": ["bug"],
  "state": "open",
  "limit": 50,
  "query": "",
  "issues": [
    {
      "external_id": "42",
      "number": 42,
      "key": "",
      "title": "Fix login",
      "body": "broken",
      "url": "https://example.test/issues/42",
      "labels": ["bug"],
      "assignees": ["dev"],
      "state": "open",
      "priority": "high",
      "created_at": "...",
      "updated_at": "..."
    }
  ]
}
```

`CardSucceeded`:

```json
{
  "card": {"id": "...", "title": "...", "issue": {"provider": "provider-id", "repo": "acme/widgets", "number": 42, "url": "..."}},
  "context": {"kind": "worktree", "path": "...", "branch": "pegg/...", "base": "main", "label": "..."},
  "summary": "truncated agent output",
  "feedback": true,
  "create_change_request": true,
  "change_request_provider": "provider-id",
  "transition_on_success": "",
  "base_branch": "main"
}
```

`CardMerge`:

```json
{
  "card": {"id": "...", "title": "..."},
  "context": {"kind": "worktree", "path": "...", "branch": "pegg/...", "base": "main"},
  "repo": "/abs/path/to/repo",
  "base_branch": "main",
  "branch": "pegg/...",
  "change_request_provider": "provider-id",
  "handled": false,
  "merged": false,
  "message": "",
  "commit": "",
  "url": ""
}
```

A plugin that handles the merge for its resolved provider sets `handled: true` and `merged: true|false` with a message/commit/URL. Unhandled payloads stay unchanged so Kanban can report that no provider handled the merge.

`RunPrepare` carries `prepared` plus the same `change_request_provider` field so the plugin that will open the change request is also the one that prepares the worktree when core has not already done so.

### Change-request routing

The issue source and the change-request target are independent. Kanban resolves a
`change_request_provider` for every card and passes it to `kanban.run.prepare` and
`kanban.card.succeeded`:

1. If `change_request_providers` maps the card's issue provider, use that value
   (an empty value disables the change request for that provider).
2. Otherwise use the issue provider itself.
3. For cards with no issue, use `change_request_provider`.

Default routes come from the `kanban.change_request.routes` filter, so Kanban itself
stays provider-agnostic. `kanban-bitbucket` contributes `{"jira": "bitbucket"}` by
default, which keeps the Jira → Bitbucket flow working out of the box. User config in
`change_request_providers` always wins over plugin defaults.

Example: GitHub issues open GitHub PRs, GitLab issues open GitLab MRs, and Jira issues
open Bitbucket PRs:

```json
{
  "plugins": {
    "options": {
      "kanban": {
        "create_change_request": true,
        "change_request_providers": {"jira": "bitbucket"}
      }
    }
  }
}
```

Each git-host plugin handles `kanban.run.prepare` and `kanban.card.succeeded` only when
it is the resolved `change_request_provider`. Issue commenting and transitions stay
gated on the issue's own provider, so a Jira issue routed to Bitbucket is still
commented and transitioned by `kanban-jira`.

### Dispatch

Kanban invokes hooks through `github.com/peggco/pegg/pkg/plugin/hooks`. The client sends
each call to the Pegg host over the plugin RPC connection the host already serves, so no
extra `pegg` process is started and no hooks binary needs to be configured. The host
dispatches to every integration plugin that handles the hook and skips Kanban's own
handlers, which prevents hook recursion. Handler errors are returned per plugin in
`errors`; one broken integration does not stop the others.

Hook dispatch requires a Pegg host that serves the plugin hook dispatcher. Kanban reports
`hooks: no host dispatcher available` when it runs outside such a host (for example a
detached server started without the plugin runtime).

For manual debugging, the host CLI can still apply a single hook:

```text
pegg hooks apply <name> --kind filter|action --value - --json
```

### Behavior

- `kanban.providers` drives `/api/config`, the web provider picker, the TUI page, the
  sync loop, and `kanban_status`.
- `kanban.issues.fetch` runs once per selected provider. New issues become cards with
  `source=<provider>`, `issue.provider`, `issue.repo/target`, `issue.number` or
  `issue.key`, and `issue.url`. Existing cards are deduplicated by provider + target +
  number/key and refreshed when `sync_update_existing` is on and the card is not in the
  trigger or terminal column.
- `board.sync[<provider>]` stores `last_sync`, `last_status`, `last_error`, `imported`,
  `updated`, and `target`.
- After a successful run, `kanban.card.succeeded` receives the card, optional worktree, truncated
  log summary, and the generic `feedback`, `create_change_request`,
  `change_request_provider`, `transition_on_success`, and `base_branch` settings. Each
  integration decides whether to comment, transition, or open a PR/MR.

### Without integration plugins

Kanban is fully usable with no integration plugin installed: manual cards, drag and drop,
optional worktrees, agent runs, logs, cancel/retry, SSE, and CLI/TUI actions all work offline. The
provider picker shows no providers and sync is disabled until a plugin registers
`kanban.providers`.

The integration plugins are separate hooks-only binaries.

**Issue providers**

- `pegg-kanban-github` — GitHub issues, worktree run prep, comment + pull request
- `pegg-kanban-gitlab` — GitLab issues, worktree run prep, comment + merge request
- `pegg-kanban-jira` — Jira issues, comment + status transition

**Code-host integrations**

- `pegg-kanban-bitbucket` — Bitbucket Cloud/Data Center worktree run prep and pull
  requests. It does not fetch issues; pair it with Jira, GitHub, or GitLab as the
  issue provider.

Each owns its credentials, repository/project defaults, labels where applicable,
state, API client, and redaction. They expose no agent tools or skills; kanban is the
only agent-facing surface and only sees normalized hook JSON.

## Tools

Bundle `kanban`, group `Kanban`. Read-only tools are permission `allow`; the rest are
`semi-judge`.

| Tool | Type | Purpose |
|---|---|---|
| `kanban_status` | read-only | Server/board status, columns, counts, active runs |
| `kanban_list` | read-only | List cards, optionally by column/run status |
| `kanban_add` | write | Create a card; optional issue reference |
| `kanban_update` | write | Edit title/body/priority/labels/assignee/column |
| `kanban_move` | write | Move to a column/position; entering the trigger starts a run |
| `kanban_run` | write | Start a card explicitly |
| `kanban_cancel` | write | Cancel a queued/running card |
| `kanban_log` | read-only | Tail a card log |
| `kanban_sync` | write | Import/update issues from hook providers |
| `kanban_config` | read-only | Sanitized configuration |

When `PEGG_KANBAN_SERVER` is set, all tools call the live HTTP API. Otherwise they use
the local store and runner directly (the plugin process is long-lived, so runs persist).
The skill `kanban` documents board semantics, trigger behavior, optional worktrees, logs,
hook-driven issue sync, and the one-card/one-agent-run rule.

## Commands

```text
pegg kanban                  Start detached, open the browser, print the URL
pegg kanban start            Start detached
pegg kanban stop             SIGTERM a detached server, wait up to 5 s; embedded servers are stopped by closing their Pegg window
pegg kanban status           Health + board summary
pegg kanban add <title>      --column --body --priority --labels --assignee
pegg kanban list             --column; lists all columns
pegg kanban move <id> <col>  Uses the live server when running, otherwise local + trigger
pegg kanban sync             --provider --target --query --labels --state --limit
pegg kanban logs <id>        --tail (default 200)
pegg kanban open             Start if needed and open the browser
```

Direct CLI for debugging:

```bash
./bin/pegg-kanban serve --foreground --host 127.0.0.1 --port 7878 \
  --workdir /path/to/repo --pegg-bin /path/to/pegg --max-parallel 2 --open
./bin/pegg-kanban add "Title" --column ready --workdir /path/to/repo
./bin/pegg-kanban status --workdir /path/to/repo
```

`pegg kanban start` spawns a detached `pegg-kanban serve --foreground` with `Setsid`,
writes `.pegg/kanban/server.log` and `.pegg/kanban/server.json`, then polls `/api/health`
for up to 5 seconds. A healthy server for the same board is reused. TUI/desktop starts
instead use an embedded server in the plugin process; `server.json` marks it
`embedded: true`, and the plugin stops it on close.

## HTTP API

All API responses are JSON unless noted. If `api_token` is set, requests need
`X-PegG-Token`, `Authorization: Bearer`, or (for EventSource) `?token=`.

| Method | Path | Result |
|---|---|---|
| GET | `/api/health` | `{ok,version,pid,url,board}` |
| GET | `/api/board` | full board |
| POST | `/api/cards` | create; `201` + card |
| GET | `/api/cards/{id}` | card or `404` |
| PATCH | `/api/cards/{id}` | update; column change can trigger |
| DELETE | `/api/cards/{id}` | `{ok:true}` |
| POST | `/api/cards/{id}/move` | `{column,position}`; `200` + card |
| POST | `/api/cards/{id}/run` | `202` + card |
| POST | `/api/cards/{id}/cancel` | `200`; `409` if not active |
| POST | `/api/cards/{id}/retry` | `202` + card |
| POST | `/api/cards/{id}/comments` | `{text}`; `201` + card with new comment activity |
| POST | `/api/cards/{id}/merge` | retry/start merge in a merge column; `202` + card, `409` outside merge column |
| GET | `/api/cards/{id}/log?tail=200` | `text/plain` tail |
| POST | `/api/columns` | create column; `201` + column |
| PATCH | `/api/columns/{id}` | partial `{name,agent_id,trigger,worktree,merge,on_success,terminal,wip}` |
| DELETE | `/api/columns/{id}?move_to=<col>` | delete column, move its cards; `{ok:true}` |
| POST | `/api/columns/reorder` | `{ids:[...]}` reorder all columns |
| POST | `/api/agents` | create agent `{name,description,provider,model,prompt}`; `201` + agent |
| PATCH | `/api/agents/{id}` | partial agent fields |
| DELETE | `/api/agents/{id}` | delete agent and detach it from columns |
| POST | `/api/sync` | `{provider,target,labels,state,limit,query}` → stats or per-provider results |
| GET | `/api/events` | SSE `event: board` / `event: card` / `event: run.log`, 25 s heartbeat |
| GET | `/api/config` | sanitized settings including `agent_providers` |

Limits: 1 MiB request bodies (`413` when exceeded), panic recovery, `nosniff` and
`DENY` frame headers, and per-request logging to the plugin's stderr.

## Security

- Binds loopback by default. A non-loopback bind without `api_token` is refused.
- Tokens are never printed, logged, returned by `/api/config`, or included in tool output.
- Error text from hooks is redacted for `token`, `Authorization`, `Bearer`, `ghp_*`,
  `github_pat_*`, and `glpat-*`.
- Log filenames are sanitized; card IDs cannot escape the state directory.
- Integration plugins resolve their own credentials; Kanban never reads or passes them.

## Testing

```bash
gofmt -l .          # empty
go vet ./...
go test ./...
go test -race ./...
go build -o bin/pegg-kanban .
```

Tests never call a real model:

- `runner_test.go` uses a fake `pegg` shell script that writes marker files, exits `0`/`3`,
  or traps `TERM` for the cancel test.
- `hooks_test.go` uses a fake hook runner for provider discovery, import/update, error
  isolation, run-success payloads, and board migration.
- `server_test.go` uses `httptest` with a temporary board.
- `upgrade_test.go` covers starter agents/columns, column/agent CRUD and migration,
  worktree create/reuse/merge/conflict cleanup, prompt `/goal` suffix and provider/model
  flags, activity history/diff stats, full worktree → agents → merge workflow chain,
  provider merge hook, merge refusal after failed runs, and the new HTTP endpoints.

Coverage includes default board creation, position renumbering, lock contention between
two stores, atomic writes, event log entries, config precedence and sanitization, CRUD and
auth, SSE first event, oversized bodies, log tailing, core worktree/merge behavior, optional
worktree hook usage, runner success/failure/cancel/interrupt, agent handoff chains,
hook-driven import/dedupe/update, and legacy board migration.

## Limitations

- Linux/macOS process-group semantics are assumed (`Setpgid`, negative PID signals,
  `xdg-open`/`open`). Windows browser launching is present, but process-group cancel is
  POSIX-specific.
- One primary agent per column. Multi-step flows use multiple columns with `on_success` handoffs.
- Local auto-merge checks out the base branch in the repository and requires no uncommitted tracked changes in the main checkout; it aborts cleanly on conflicts and leaves the card in the merge column. Provider mode requires a git-host plugin implementing `kanban.card.merge`.
- Core worktrees use `pegg/<slug>` branches under `worktree_root`; existing integration plugins are updated to reuse core-prepared worktrees instead of creating duplicates.
- Scheduled sync runs only while the server process is alive; intervals come from `sync_minutes` or a provider's `sync_minutes`.
- The web UI deliberately has no build step, bundler, or external dependency. It favors a
  small, readable plain-JS client over a framework.

## License

Apache-2.0. See [LICENSE](https://github.com/peggco/pegg-kanban/blob/HEAD/LICENSE).
