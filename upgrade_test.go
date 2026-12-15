package main

import (
	"bufio"
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestStarterBoardHasAgentsAndWorkflowColumns(t *testing.T) {
	store := newTestStore(t)
	board, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	agents := map[string]Agent{}
	for _, agent := range board.Agents {
		agents[agent.ID] = agent
	}
	for _, id := range []string{"issue-solver", "review-agent", "qa-agent"} {
		agent, ok := agents[id]
		if !ok || !agent.Builtin || strings.TrimSpace(agent.Prompt) == "" {
			t.Fatalf("missing builtin agent %s: %+v", id, agent)
		}
	}
	cols := map[string]Column{}
	for _, col := range board.Columns {
		cols[col.ID] = col
	}
	if !cols["in_progress"].Trigger || !cols["in_progress"].Worktree || cols["in_progress"].AgentID != "issue-solver" {
		t.Fatalf("in_progress = %+v", cols["in_progress"])
	}
	if cols["in_progress"].OnSuccess != "review" || cols["review"].AgentID != "review-agent" || cols["qa"].AgentID != "qa-agent" {
		t.Fatalf("starter workflow columns invalid: %+v", board.Columns)
	}
	if !cols["merge"].Merge || cols["merge"].OnSuccess != "done" || !cols["done"].Terminal {
		t.Fatalf("merge/done columns invalid: %+v", board.Columns)
	}
}

func TestColumnAndAgentCRUD(t *testing.T) {
	store := newTestStore(t)
	if _, err := store.AddColumn(Column{Name: "Custom", AgentID: "missing"}); err == nil {
		t.Fatal("expected unknown agent error")
	}
	if _, err := store.AddColumn(Column{Name: "Custom", AgentID: "qa-agent", WIP: 2}); err != nil {
		t.Fatalf("add column: %v", err)
	}
	board, _ := store.Load()
	var customID string
	for _, col := range board.Columns {
		if col.Name == "Custom" {
			customID = col.ID
		}
	}
	if customID != "custom" {
		t.Fatalf("custom id = %q", customID)
	}
	if _, err := store.UpdateColumn(customID, func(col *Column) error {
		col.Name = "Verify"
		col.Worktree = true
		col.OnSuccess = "done"
		col.Trigger = true
		return nil
	}); err != nil {
		t.Fatalf("update column: %v", err)
	}
	card := addTestCard(t, store, "Move me", "backlog")
	if _, err := store.DeleteColumn("backlog", "ready"); err != nil {
		t.Fatalf("delete column: %v", err)
	}
	moved, _ := store.Card(card.ID)
	if moved.Column != "ready" {
		t.Fatalf("card after column delete = %s", moved.Column)
	}
	if len(moved.Activity) == 0 || moved.Activity[len(moved.Activity)-1].Kind != ActivityStatus {
		t.Fatalf("expected move activity, got %+v", moved.Activity)
	}

	if _, err := store.AddAgent(Agent{Name: "Custom QA", Description: "tests", Provider: "evren", Model: "clef", Prompt: "Check {{title}}"}); err != nil {
		t.Fatalf("add agent: %v", err)
	}
	board, _ = store.Load()
	agent := board.Agents[len(board.Agents)-1]
	if agent.ID != "custom-qa" || agent.Provider != "evren" || agent.Model != "clef" {
		t.Fatalf("agent = %+v", agent)
	}
	if _, err := store.UpdateAgent(agent.ID, func(a *Agent) error {
		a.Model = "new-model"
		a.Prompt = "Updated {{title}}"
		return nil
	}); err != nil {
		t.Fatalf("update agent: %v", err)
	}
	if _, err := store.DeleteAgent("qa-agent"); err != nil {
		t.Fatalf("delete agent: %v", err)
	}
	board, _ = store.Load()
	for _, col := range board.Columns {
		if col.AgentID == "qa-agent" {
			t.Fatalf("column still references deleted agent: %+v", col)
		}
	}

	if _, err := store.ReorderColumns([]string{"done", "backlog"}); err == nil {
		t.Fatal("expected reorder validation error")
	}
	ids := make([]string, len(board.Columns))
	for i, col := range board.Columns {
		ids[len(board.Columns)-1-i] = col.ID
	}
	if _, err := store.ReorderColumns(ids); err != nil {
		t.Fatalf("reorder: %v", err)
	}
	board, _ = store.Load()
	if board.Columns[0].ID != ids[0] {
		t.Fatalf("reorder not persisted")
	}
}

func TestLegacyBoardMigratesToAgentsAndMergeColumns(t *testing.T) {
	store := newTestStore(t)
	legacy := map[string]any{
		"version": 1,
		"id":      "board-legacy",
		"name":    "Legacy",
		"columns": []map[string]any{
			{"id": "backlog", "name": "Backlog"},
			{"id": "ready", "name": "Ready"},
			{"id": "in_progress", "name": "In Progress", "trigger": true},
			{"id": "review", "name": "Review"},
			{"id": "done", "name": "Done", "terminal": true},
		},
		"cards": []map[string]any{
			{"id": "card-legacy", "title": "Legacy card", "column": "done", "source": "manual", "run": map[string]any{"status": "idle"}},
		},
	}
	data, _ := json.MarshalIndent(legacy, "", "  ")
	if err := os.MkdirAll(filepath.Dir(store.Path()), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(store.Path(), data, 0o644); err != nil {
		t.Fatal(err)
	}
	board, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if board.Version != BoardVersion {
		t.Fatalf("version = %d", board.Version)
	}
	if len(board.Agents) < 3 {
		t.Fatalf("agents not seeded: %+v", board.Agents)
	}
	cols := map[string]Column{}
	for _, col := range board.Columns {
		cols[col.ID] = col
	}
	if cols["in_progress"].AgentID != "issue-solver" || !cols["in_progress"].Worktree || cols["in_progress"].OnSuccess != "review" {
		t.Fatalf("in_progress migration = %+v", cols["in_progress"])
	}
	if _, ok := cols["qa"]; !ok {
		t.Fatalf("qa column not added")
	}
	if merge, ok := cols["merge"]; !ok || !merge.Merge || merge.OnSuccess != "done" {
		t.Fatalf("merge column migration = %+v", cols["merge"])
	}
	if len(board.Cards) != 1 || board.Cards[0].ID != "card-legacy" {
		t.Fatalf("cards not preserved: %+v", board.Cards)
	}
}

func TestCommentsAreStoredInActivity(t *testing.T) {
	store := newTestStore(t)
	card := addTestCard(t, store, "Commented", "backlog")
	if _, _, err := store.AddComment(card.ID, "  please add tests  "); err != nil {
		t.Fatalf("comment: %v", err)
	}
	if _, _, err := store.AddComment(card.ID, "   "); err == nil {
		t.Fatal("expected empty comment error")
	}
	updated, _ := store.Card(card.ID)
	if len(updated.Activity) != 1 || updated.Activity[0].Kind != ActivityComment || updated.Activity[0].Text != "please add tests" || updated.Activity[0].Author != "user" {
		t.Fatalf("activity = %+v", updated.Activity)
	}
}

func TestEnsureWorktreeReuseMergeAndCleanup(t *testing.T) {
	repo := initTestRepo(t)
	card := Card{ID: "card-1", Title: "Fix Login"}
	ctx, created, err := ensureCardWorktree(repo, &card, "main", ".pegg-worktrees")
	if err != nil {
		t.Fatalf("ensure worktree: %v", err)
	}
	if !created || ctx.Kind != "worktree" || !strings.HasPrefix(ctx.Branch, "pegg/fix-login") {
		t.Fatalf("context = %+v created=%v", ctx, created)
	}
	if fi, err := os.Stat(ctx.Path); err != nil || !fi.IsDir() {
		t.Fatalf("worktree path missing: %v", err)
	}
	if err := os.WriteFile(filepath.Join(ctx.Path, "feature.txt"), []byte("hello\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := gitRun(ctx.Path, "add", "."); err != nil {
		t.Fatal(err)
	}
	if _, err := gitRun(ctx.Path, "commit", "-m", "feat: add file"); err != nil {
		t.Fatal(err)
	}
	card.Context = ctx
	again, createdAgain, err := ensureCardWorktree(repo, &card, "main", ".pegg-worktrees")
	if err != nil || createdAgain || again.Path != ctx.Path || again.Branch != ctx.Branch {
		t.Fatalf("reuse = %+v created=%v err=%v", again, createdAgain, err)
	}
	stat := gitDiffStat(repo, "main", ctx.Branch)
	if stat == nil || stat.Files != 1 || stat.Insertions != 1 || stat.Commits != 1 {
		t.Fatalf("diff stat = %+v", stat)
	}
	commit, err := mergeLocalBranch(repo, "main", ctx.Branch)
	if err != nil {
		t.Fatalf("merge: %v", err)
	}
	if commit == "" {
		t.Fatal("merge commit empty")
	}
	if _, err := os.Stat(filepath.Join(repo, "feature.txt")); err != nil {
		t.Fatalf("merged file missing: %v", err)
	}
	if err := removeCardWorktree(repo, ctx, true); err != nil {
		t.Fatalf("remove worktree: %v", err)
	}
	if _, err := os.Stat(ctx.Path); !os.IsNotExist(err) {
		t.Fatalf("worktree still exists: %v", err)
	}
	if _, err := gitRun(repo, "rev-parse", "--verify", ctx.Branch); err == nil {
		t.Fatal("branch should be deleted")
	}
}

func TestMergeLocalConflictAborts(t *testing.T) {
	repo := initTestRepo(t)
	card := Card{ID: "card-2", Title: "Conflict"}
	ctx, _, err := ensureCardWorktree(repo, &card, "main", ".pegg-worktrees")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(ctx.Path, "README.md"), []byte("branch\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := gitRun(ctx.Path, "commit", "-am", "branch change"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo, "README.md"), []byte("main\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := gitRun(repo, "commit", "-am", "main change"); err != nil {
		t.Fatal(err)
	}
	if _, err := mergeLocalBranch(repo, "main", ctx.Branch); err == nil {
		t.Fatal("expected merge conflict")
	}
	if _, err := gitRun(repo, "rev-parse", "--verify", "MERGE_HEAD"); err == nil {
		t.Fatal("merge state not aborted")
	}
}

func customRunnerService(t *testing.T, repo, script string) *Service {
	t.Helper()
	clearKanbanEnv(t)
	settings := defaultSettings()
	settings.Workdir = repo
	settings.BaseBranch = "main"
	settings.Port = 0
	settings.AutoOpen = false
	settings.PeggBinary = script
	settings.MaxParallel = 1
	svc, err := NewService(settings)
	if err != nil {
		t.Fatalf("new service: %v", err)
	}
	svc.hookRunner = &fakeHookRunner{}
	t.Cleanup(svc.runner.Shutdown)
	return svc
}

func TestPromptEndsWithGoalAndPassesProviderModel(t *testing.T) {
	repo := initTestRepo(t)
	script := writeFakePegg(t, `for a in "$@"; do printf '%s\0' "$a"; done > args.bin
echo "agent output here"
exit 0
`)
	svc := customRunnerService(t, repo, script)
	if _, err := svc.store.Update(func(b *Board) error {
		b.Agents = append(b.Agents, Agent{ID: "custom-agent", Name: "Custom Agent", Provider: "evp", Model: "mdl-1", Prompt: "Handle {{title}} for {{agent_name}}.\n{{comments_block}}"})
		for i := range b.Columns {
			b.Columns[i].Worktree = false
			b.Columns[i].OnSuccess = ""
			b.Columns[i].Merge = false
			b.Columns[i].Trigger = false
			if b.Columns[i].ID == "in_progress" {
				b.Columns[i].AgentID = "custom-agent"
				b.Columns[i].Trigger = true
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	card := addTestCard(t, svc.store, "Custom prompt card", "in_progress")
	if _, _, err := svc.store.AddComment(card.ID, "remember edge cases"); err != nil {
		t.Fatal(err)
	}
	if err := svc.runner.Trigger(card.ID); err != nil {
		t.Fatalf("trigger: %v", err)
	}
	final := waitRunStatus(t, svc.store, card.ID, RunSucceeded, 15*time.Second)
	data, err := os.ReadFile(filepath.Join(repo, "args.bin"))
	if err != nil {
		t.Fatal(err)
	}
	rawArgs := strings.Split(strings.TrimSuffix(string(data), "\x00"), "\x00")
	joined := strings.Join(rawArgs, "\n")
	if !strings.Contains(joined, "--provider\nevp") || !strings.Contains(joined, "--model\nmdl-1") {
		t.Fatalf("args missing provider/model:\n%s", joined)
	}
	prompt := rawArgs[len(rawArgs)-1]
	if !strings.HasSuffix(prompt, " /goal") {
		t.Fatalf("prompt does not end with /goal:\n%s", prompt)
	}
	if !strings.Contains(prompt, "Handle Custom prompt card for Custom Agent.") || !strings.Contains(prompt, "remember edge cases") {
		t.Fatalf("prompt missing template/comment:\n%s", prompt)
	}
	foundRun := false
	for _, a := range final.Activity {
		if a.Kind == ActivityRun {
			foundRun = true
			if a.AgentID != "custom-agent" || a.AgentName != "Custom Agent" || a.Provider != "evp" || a.Model != "mdl-1" || a.Status != RunSucceeded {
				t.Fatalf("run activity = %+v", a)
			}
			if !strings.Contains(a.Text, "agent output here") {
				t.Fatalf("run activity text = %q", a.Text)
			}
		}
	}
	if !foundRun {
		t.Fatalf("no run activity recorded: %+v", final.Activity)
	}
}

func TestWorkflowCreatesWorktreeChainsAgentsAndMerges(t *testing.T) {
	repo := initTestRepo(t)
	script := writeFakePegg(t, `echo "$PEGG_KANBAN_AGENT ran in $(pwd)" >> agent-runs.txt
git add -A >/dev/null 2>&1
git commit --allow-empty -m "agent $PEGG_KANBAN_AGENT" >/dev/null
echo "done by $PEGG_KANBAN_AGENT"
exit 0
`)
	svc := customRunnerService(t, repo, script)
	card := addTestCard(t, svc.store, "Ship workflow", "backlog")
	if _, _, err := svc.store.Move(card.ID, "in_progress", -1); err != nil {
		t.Fatal(err)
	}
	svc.afterCardEntered(card.ID, "backlog", 0)

	deadline := time.Now().Add(20 * time.Second)
	var final *Card
	for time.Now().Before(deadline) {
		current, err := svc.store.Card(card.ID)
		if err == nil {
			final = current
			if current.Column == "done" && current.Merge.Status == MergeSucceeded && current.Run.Status == RunSucceeded {
				break
			}
		}
		time.Sleep(25 * time.Millisecond)
	}
	if final == nil || final.Column != "done" || final.Merge.Status != MergeSucceeded {
		t.Fatalf("workflow did not finish: %+v", final)
	}
	if final.Context != nil {
		t.Fatalf("worktree context not cleared after merge: %+v", final.Context)
	}
	if final.Merge.Commit == "" || final.Merge.Branch == "" || final.Merge.Base != "main" {
		t.Fatalf("merge state = %+v", final.Merge)
	}
	if _, err := os.Stat(filepath.Join(repo, "agent-runs.txt")); err != nil {
		t.Fatalf("merged agent output missing: %v", err)
	}
	var agentRuns int
	var sawWorktree, sawMerge bool
	for _, a := range final.Activity {
		if a.Kind == ActivityRun && a.Status == RunSucceeded {
			agentRuns++
			if a.Diff == nil || a.Diff.Commits < 1 {
				t.Fatalf("run activity missing diff stats: %+v", a)
			}
		}
		if a.Kind == ActivityWorktree && a.Status == MergeSucceeded {
			sawWorktree = true
		}
		if a.Kind == ActivityMerge && a.Status == MergeSucceeded {
			sawMerge = true
		}
	}
	if agentRuns != 3 || !sawWorktree || !sawMerge {
		t.Fatalf("activity counts runs=%d worktree=%v merge=%v: %+v", agentRuns, sawWorktree, sawMerge, final.Activity)
	}
}

func TestMergeRefusesFailedRun(t *testing.T) {
	repo := initTestRepo(t)
	svc := customRunnerService(t, repo, writeFakePegg(t, "exit 1\n"))
	card := addTestCard(t, svc.store, "Failed merge", "backlog")
	ctx, _, err := ensureCardWorktree(repo, card, "main", ".pegg-worktrees")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = svc.store.Update(func(b *Board) error {
		idx := cardIndex(b, card.ID)
		b.Cards[idx].Context = ctx
		b.Cards[idx].Run.Status = RunFailed
		return nil
	})
	if _, _, err := svc.store.Move(card.ID, "merge", -1); err != nil {
		t.Fatal(err)
	}
	svc.afterCardEntered(card.ID, "backlog", 0)
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		updated, _ := svc.store.Card(card.ID)
		if updated != nil && updated.Merge.Status == MergeFailed {
			if !strings.Contains(updated.Merge.Error, "failed") {
				t.Fatalf("merge error = %q", updated.Merge.Error)
			}
			if updated.Column != "merge" {
				t.Fatalf("failed merge moved card to %s", updated.Column)
			}
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("timed out waiting for merge failure")
}

func TestServerColumnAgentCommentEndpoints(t *testing.T) {
	svc, ts := newTestService(t, nil)
	_ = svc
	status, body := doJSON(t, "POST", ts.URL+"/api/agents", map[string]any{
		"name": "Security Agent", "description": "audits", "provider": "evren", "model": "clef", "prompt": "Audit {{title}}",
	}, nil)
	if status != 201 {
		t.Fatalf("create agent = %d: %s", status, body)
	}
	var agent Agent
	if err := json.Unmarshal(body, &agent); err != nil {
		t.Fatal(err)
	}
	if agent.ID != "security-agent" || agent.Provider != "evren" || agent.Model != "clef" {
		t.Fatalf("agent = %+v", agent)
	}
	status, body = doJSON(t, "PATCH", ts.URL+"/api/agents/"+agent.ID, map[string]any{"model": "clef-2"}, nil)
	if status != 200 || !strings.Contains(string(body), "clef-2") {
		t.Fatalf("patch agent = %d: %s", status, body)
	}

	status, body = doJSON(t, "POST", ts.URL+"/api/columns", map[string]any{
		"name": "Security Review", "agent_id": agent.ID,
	}, nil)
	if status != 201 {
		t.Fatalf("create column = %d: %s", status, body)
	}
	var col Column
	if err := json.Unmarshal(body, &col); err != nil {
		t.Fatal(err)
	}
	if col.ID != "security-review" || col.AgentID != agent.ID {
		t.Fatalf("column = %+v", col)
	}
	status, body = doJSON(t, "PATCH", ts.URL+"/api/columns/"+col.ID, map[string]any{
		"wip": 2, "on_success": "done", "worktree": false,
	}, nil)
	if status != 200 || !strings.Contains(string(body), `"on_success":"done"`) {
		t.Fatalf("patch column = %d: %s", status, body)
	}

	status, body = doJSON(t, "POST", ts.URL+"/api/cards", map[string]any{"title": "Review auth", "column": "ready"}, nil)
	if status != 201 {
		t.Fatalf("create card = %d: %s", status, body)
	}
	var card Card
	_ = json.Unmarshal(body, &card)
	status, body = doJSON(t, "POST", ts.URL+"/api/cards/"+card.ID+"/comments", map[string]any{"text": "check tokens"}, nil)
	if status != 201 || !strings.Contains(string(body), "check tokens") {
		t.Fatalf("comment = %d: %s", status, body)
	}

	status, body = doJSON(t, "POST", ts.URL+"/api/cards/"+card.ID+"/move", map[string]any{"column": col.ID, "position": 0}, nil)
	if status != 200 {
		t.Fatalf("move to custom column = %d: %s", status, body)
	}
	status, body = doJSON(t, "DELETE", ts.URL+"/api/columns/"+col.ID+"?move_to=backlog", nil, nil)
	if status != 200 {
		t.Fatalf("delete column = %d: %s", status, body)
	}
	status, body = doJSON(t, "GET", ts.URL+"/api/cards/"+card.ID, nil, nil)
	if status != 200 {
		t.Fatalf("get card = %d: %s", status, body)
	}
	_ = json.Unmarshal(body, &card)
	if card.Column != "backlog" {
		t.Fatalf("card column after delete = %s", card.Column)
	}

	status, body = doJSON(t, "POST", ts.URL+"/api/cards/"+card.ID+"/merge", nil, nil)
	if status != 409 {
		t.Fatalf("merge outside merge column = %d: %s", status, body)
	}
	status, body = doJSON(t, "DELETE", ts.URL+"/api/agents/"+agent.ID, nil, nil)
	if status != 200 {
		t.Fatalf("delete agent = %d: %s", status, body)
	}
	status, body = doJSON(t, "GET", ts.URL+"/api/config", nil, nil)
	if status != 200 || !strings.Contains(string(body), "agent_providers") {
		t.Fatalf("config = %d: %s", status, body)
	}
}

func TestProviderMergeHookUsed(t *testing.T) {
	repo := initTestRepo(t)
	svc := customRunnerService(t, repo, writeFakePegg(t, "exit 0\n"))
	svc.settings.AutoMergeMode = "provider"
	fake := &fakeHookRunner{cardMerge: &CardMerge{Handled: true, Merged: true, Message: "merged via provider", Commit: "deadbeef"}}
	svc.hookRunner = fake
	card := addTestCard(t, svc.store, "Provider merge", "backlog")
	ctx, _, err := ensureCardWorktree(repo, card, "main", ".pegg-worktrees")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(ctx.Path, "provider.txt"), []byte("provider\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := gitRun(ctx.Path, "add", "."); err != nil {
		t.Fatal(err)
	}
	if _, err := gitRun(ctx.Path, "commit", "-m", "provider change"); err != nil {
		t.Fatal(err)
	}
	_, _ = svc.store.Update(func(b *Board) error {
		idx := cardIndex(b, card.ID)
		b.Cards[idx].Context = ctx
		b.Cards[idx].Run.Status = RunSucceeded
		return nil
	})
	if _, _, err := svc.store.Move(card.ID, "merge", -1); err != nil {
		t.Fatal(err)
	}
	svc.afterCardEntered(card.ID, "backlog", 0)
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		updated, _ := svc.store.Card(card.ID)
		if updated != nil && updated.Merge.Status == MergeSucceeded && updated.Column == "done" {
			if updated.Merge.Commit != "deadbeef" || !strings.Contains(updated.Merge.Error, "") {
				t.Fatalf("merge state = %+v", updated.Merge)
			}
			if _, err := os.Stat(ctx.Path); !os.IsNotExist(err) {
				t.Fatalf("worktree not cleaned after provider merge: %v", err)
			}
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	final, _ := svc.store.Card(card.ID)
	t.Fatalf("provider merge did not complete: %+v", final)
}

func TestSettingsNewDefaults(t *testing.T) {
	clearKanbanEnv(t)
	settings := defaultSettings()
	if !settings.GoalSuffix || settings.WorktreeRoot != ".pegg-worktrees" || settings.AutoMergeMode != "local" {
		t.Fatalf("defaults = %+v", settings)
	}
	settings.GoalSuffix = false
	if got := buildPromptForAgent(Card{ID: "c", Title: "T"}, "/repo", nil, Agent{Prompt: "Do it"}, settings.GoalSuffix); strings.HasSuffix(got, "/goal") {
		t.Fatalf("goal suffix should be disabled: %q", got)
	}
}

func TestServerSSEStreamsRunLog(t *testing.T) {
	repo := initTestRepo(t)
	script := writeFakePegg(t, `echo "stream chunk one"
sleep 0.05
echo "stream chunk two"
sleep 0.05
echo "stream chunk three"
exit 0
`)
	svc, ts := newTestService(t, func(settings *Settings) {
		settings.Workdir = repo
		settings.PeggBinary = script
		settings.MaxParallel = 1
		settings.AutoMoveOnSuccess = false
	})
	svc.hookRunner = &fakeHookRunner{}
	svc.runner.settings.AutoMoveOnSuccess = false
	if _, err := svc.store.Update(func(b *Board) error {
		b.Columns = []Column{
			{ID: "backlog", Name: "Backlog"},
			{ID: "in_progress", Name: "In Progress", AgentID: "issue-solver", Trigger: true},
			{ID: "done", Name: "Done", Terminal: true},
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, ts.URL+"/api/events", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("open SSE: %v", err)
	}
	defer resp.Body.Close()
	reader := bufio.NewReader(resp.Body)

	status, body := doJSON(t, "POST", ts.URL+"/api/cards", map[string]any{"title": "Stream card", "column": "in_progress"}, nil)
	if status != 201 {
		t.Fatalf("create card = %d: %s", status, body)
	}
	var card Card
	_ = json.Unmarshal(body, &card)
	status, body = doJSON(t, "POST", ts.URL+"/api/cards/"+card.ID+"/run", nil, nil)
	if status != 202 {
		t.Fatalf("run card = %d: %s", status, body)
	}

	var eventName string
	var sawLog bool
	var seen []string
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			if sawLog {
				return
			}
			t.Fatalf("read SSE: %v (seen %v)", err, seen)
		}
		line = strings.TrimRight(line, "\r\n")
		if strings.HasPrefix(line, "event: ") {
			eventName = strings.TrimPrefix(line, "event: ")
			seen = append(seen, eventName)
		}
		if strings.HasPrefix(line, "data: ") && eventName == "run.log" {
			data := strings.TrimPrefix(line, "data: ")
			if strings.Contains(data, "stream chunk") {
				sawLog = true
				cancel()
				return
			}
		}
	}
}

func TestRunnerWorksWithoutHostDispatcher(t *testing.T) {
	repo := initTestRepo(t)
	script := writeFakePegg(t, `echo standalone okay
exit 0
`)
	clearKanbanEnv(t)
	settings := defaultSettings()
	settings.Workdir = repo
	settings.BaseBranch = "main"
	settings.Port = 0
	settings.AutoOpen = false
	settings.PeggBinary = script
	settings.MaxParallel = 1
	settings.AutoMoveOnSuccess = false
	svc, err := NewService(settings)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(svc.runner.Shutdown)
	if _, err := svc.store.Update(func(b *Board) error {
		b.Columns = []Column{
			{ID: "in_progress", Name: "In Progress", AgentID: "issue-solver", Trigger: true},
			{ID: "done", Name: "Done", Terminal: true},
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	card := addTestCard(t, svc.store, "Standalone card", "in_progress")
	if err := svc.runner.Trigger(card.ID); err != nil {
		t.Fatalf("trigger: %v", err)
	}
	final := waitRunStatus(t, svc.store, card.ID, RunSucceeded, 15*time.Second)
	if !strings.Contains(string(mustReadFile(t, final.Run.Log)), "standalone okay") {
		t.Fatalf("log = %q", string(mustReadFile(t, final.Run.Log)))
	}
}

func mustReadFile(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return data
}
