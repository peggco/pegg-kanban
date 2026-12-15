package main

import peggplugin "github.com/peggco/pegg/pkg/plugin"

func kanbanSkill() peggplugin.SkillSpec {
	return peggplugin.SkillSpec{
		Name:        "kanban",
		Description: "Operate the local Kanban board through the kanban_* tools. Cards move through dynamic workflow columns with attached agents, worktrees and auto-merge.",
		WhenToUse:   "Use when the user asks about the board, wants to add or move cards, start or cancel an agent run, inspect run logs, or sync issues from integration hooks onto the board.",
		ToolBundles: []string{toolBundle},
		Context:     "inline",
		AllowedTools: []string{
			"kanban_status", "kanban_list", "kanban_add", "kanban_update", "kanban_move",
			"kanban_run", "kanban_cancel", "kanban_log", "kanban_sync",
			"kanban_config",
		},
		Instructions: `# Kanban

The Kanban board is a local, file-backed task board at <workdir>/.pegg/kanban/board.json.
One board belongs to one project/repository. The starter board has columns backlog, ready,
in_progress (Issue Solver agent + worktree + trigger), review (Review Agent), qa (QA Agent),
merge (auto-merge) and done (terminal). Columns are dynamic: users can add, edit, reorder
and delete them from the web UI. Agents are defined on the board with name, description,
provider, model and prompt template; columns attach one primary agent.

## Workflow semantics

- Every prompt built for an agent ends with " /goal" by default (goal_suffix=true).
- Agent provider/model are passed to "pegg run --provider ... --model ..." (agent values
  fall back to global provider/model settings).
- Moving a card into a column with trigger=true (or entering it through on_success)
  queues its attached agent. A column with an agent can also be run manually.
- Entering a column with worktree=true creates/reuses a git worktree at
  <repo>/.pegg-worktrees/<slug> on pegg/<slug>. Later columns reuse card.context.
- On agent success, the run activity records output and diff stats, kanban.card.succeeded
  runs, and the card moves to the column's on_success column (automatic handoff chain).
  Legacy auto_move_on_success/review_column only applies when no column sets on_success.
- Entering a merge column auto-merges the worktree branch into the base branch (local git
  merge, or provider merge via kanban.card.merge when auto_merge_mode=provider), removes
  the worktree/branch, then follows on_success. A failed run or conflict keeps the card in
  the merge column with card.merge.status=failed and the error for retry.
- Only max_parallel runs execute at once; extra cards wait with run.status=queued.
- Cancel kills the whole process group. Retry re-queues the current runnable column (or
  the legacy trigger column). Comments added in the card activity panel are included in
  the next prompt.
- Run output is stored as chat-style card activity and streamed live over SSE (run.log).

## Working the board

1. Call kanban_status or kanban_list to see the current state.
2. Add work with kanban_add. Include a clear title and enough description for an
   isolated agent to finish the task without follow-up questions.
3. Move cards with kanban_move. Use kanban_update for editable fields.
4. Start explicitly with kanban_run; inspect progress with kanban_log (tail), then
   cancel with kanban_cancel if the run is wrong.
5. When a run finishes, review the output/diff and let the workflow hand off, or move
   the card back if the result needs another pass.

## Issue sync

kanban_sync imports issues from the providers registered through the
'kanban.providers' and 'kanban.issues.fetch' hooks. Use provider=all to sync every
available provider, or pass a provider id. Imported cards carry issue.provider,
issue.repo/target, issue.number or issue.key, and issue.url. Integration plugins own
credentials and provider settings. When a linked card succeeds, the
'kanban.card.succeeded' action hook lets the matching integration comment on the issue,
transition it, or open a change request.

## Server and tools modes

- "pegg kanban" starts a detached local server and opens the web UI.
- Inside a card's agent run, PEGG_KANBAN_SERVER is set and the kanban_* tools proxy to
  that live server. Outside a run, the tools operate on the local board file directly.
- Never print API tokens. kanban_config is already sanitized.
`,
	}
}
