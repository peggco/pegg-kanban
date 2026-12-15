package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

type runProc struct {
	cardID     string
	activityID string
	runID      string
	cancel     chan struct{}
	cancelOne  sync.Once
	mu         sync.Mutex
	cmd        *exec.Cmd
	cancelled  bool
	done       chan struct{}
}

func (p *runProc) requestCancel() {
	p.cancelOne.Do(func() {
		p.mu.Lock()
		p.cancelled = true
		p.mu.Unlock()
		close(p.cancel)
	})
}

func (p *runProc) isCancelled() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.cancelled
}

type Runner struct {
	store       *Store
	settings    Settings
	sem         chan struct{}
	mu          sync.Mutex
	running     map[string]*runProc
	onChange    func()
	onSuccess   func(*Card, *RunContext)
	onOutput    func(cardID, runID, chunk string)
	onSucceeded func(cardID string)
	prepareRun  func(context.Context, *Card, string) (*RunContext, error)
	serverURL   string
	wg          sync.WaitGroup
}

func NewRunner(store *Store, settings Settings) *Runner {
	max := settings.MaxParallel
	if max <= 0 {
		max = 2
	}
	return &Runner{
		store:    store,
		settings: settings,
		sem:      make(chan struct{}, max),
		running:  map[string]*runProc{},
	}
}

func (r *Runner) SetOnChange(fn func()) {
	r.mu.Lock()
	r.onChange = fn
	r.mu.Unlock()
}

func (r *Runner) SetOnSuccess(fn func(*Card, *RunContext)) {
	r.mu.Lock()
	r.onSuccess = fn
	r.mu.Unlock()
}

func (r *Runner) SetOnOutput(fn func(cardID, runID, chunk string)) {
	r.mu.Lock()
	r.onOutput = fn
	r.mu.Unlock()
}

func (r *Runner) SetOnSucceeded(fn func(cardID string)) {
	r.mu.Lock()
	r.onSucceeded = fn
	r.mu.Unlock()
}

func (r *Runner) SetPrepareRun(fn func(context.Context, *Card, string) (*RunContext, error)) {
	r.mu.Lock()
	r.prepareRun = fn
	r.mu.Unlock()
}

func (r *Runner) SetServerURL(url string) {
	r.mu.Lock()
	r.serverURL = strings.TrimRight(url, "/")
	r.mu.Unlock()
}

func (r *Runner) notify() {
	r.mu.Lock()
	fn := r.onChange
	r.mu.Unlock()
	if fn != nil {
		fn()
	}
}

func (r *Runner) Trigger(cardID string) error {
	card, err := r.store.Card(cardID)
	if err != nil {
		return err
	}
	board, err := r.store.Load()
	if err != nil {
		return err
	}
	col, ok := findColumn(board, card.Column)
	if !ok {
		return fmt.Errorf("%w: %s", ErrColumnNotFound, card.Column)
	}
	if !columnRunAllowed(board, col, r.settings) {
		return fmt.Errorf("card %s is in column %q, not a trigger column with an attached agent", cardID, card.Column)
	}

	r.mu.Lock()
	if _, exists := r.running[cardID]; exists {
		r.mu.Unlock()
		return nil
	}
	p := &runProc{
		cardID: cardID,
		cancel: make(chan struct{}),
		done:   make(chan struct{}),
	}
	r.running[cardID] = p
	r.mu.Unlock()

	_, _, err = r.store.SetRun(cardID, func(rs *RunState) {
		*rs = RunState{
			Status: RunQueued,
			Log:    r.store.LogPath(cardID),
		}
	})
	if err != nil {
		r.forget(p)
		return err
	}
	go r.execute(p)
	r.notify()
	return nil
}

func (r *Runner) Retry(cardID string) error {
	card, err := r.store.Card(cardID)
	if err != nil {
		return err
	}
	board, err := r.store.Load()
	if err != nil {
		return err
	}
	trigger := r.triggerColumn(board)
	if card.Column != trigger {
		if col, ok := findColumn(board, card.Column); !ok || !columnRunAllowed(board, col, r.settings) {
			if _, _, moveErr := r.store.Move(cardID, trigger, -1); moveErr != nil {
				return moveErr
			}
		}
	}
	return r.Trigger(cardID)
}

func (r *Runner) Cancel(cardID string) error {
	r.mu.Lock()
	p := r.running[cardID]
	r.mu.Unlock()
	if p == nil {
		return fmt.Errorf("card %s is not queued or running", cardID)
	}
	p.requestCancel()

	p.mu.Lock()
	cmd := p.cmd
	p.mu.Unlock()
	if cmd == nil || cmd.Process == nil {
		select {
		case <-p.done:
		case <-time.After(2 * time.Second):
		}
		return nil
	}

	signalProcessGroup(cmd.Process.Pid, false)
	select {
	case <-p.done:
	case <-time.After(5 * time.Second):
		signalProcessGroup(cmd.Process.Pid, true)
		select {
		case <-p.done:
		case <-time.After(2 * time.Second):
		}
	}
	_, _, _ = r.store.SetRun(cardID, func(rs *RunState) {
		if rs.Status == RunRunning || rs.Status == RunQueued {
			rs.Status = RunCancelled
			rs.FinishedAt = nowRFC3339()
			rs.Error = "cancelled"
		}
	})
	r.notify()
	return nil
}

func (r *Runner) MarkInterrupted() error {
	_, err := r.store.Update(func(b *Board) error {
		now := nowRFC3339()
		for i := range b.Cards {
			card := &b.Cards[i]
			status := card.Run.Status
			if status == RunRunning || status == RunQueued {
				card.Run.Status = RunFailed
				card.Run.Error = "interrupted by server restart"
				card.Run.FinishedAt = now
				card.UpdatedAt = now
				for j := range card.Activity {
					activity := &card.Activity[j]
					if activity.Kind == ActivityRun && (activity.Status == RunRunning || activity.Status == RunQueued) {
						activity.Status = RunFailed
						activity.Error = "interrupted by server restart"
						activity.UpdatedAt = now
					}
				}
			}
			if card.Merge.Status == MergeRunning {
				card.Merge.Status = MergeFailed
				card.Merge.Error = "interrupted by server restart"
				card.Merge.FinishedAt = now
				card.UpdatedAt = now
				for j := range card.Activity {
					activity := &card.Activity[j]
					if activity.Kind == ActivityMerge && activity.Status == MergeRunning {
						activity.Status = MergeFailed
						activity.Error = "interrupted by server restart"
						activity.UpdatedAt = now
					}
				}
			}
		}
		return nil
	})
	return err
}

func (r *Runner) Shutdown() {
	r.mu.Lock()
	procs := make([]*runProc, 0, len(r.running))
	for _, p := range r.running {
		procs = append(procs, p)
	}
	r.mu.Unlock()
	for _, p := range procs {
		p.requestCancel()
		p.mu.Lock()
		cmd := p.cmd
		p.mu.Unlock()
		if cmd != nil && cmd.Process != nil {
			signalProcessGroup(cmd.Process.Pid, false)
		}
	}
	deadline := time.After(3 * time.Second)
	for _, p := range procs {
		select {
		case <-p.done:
		case <-deadline:
			return
		}
	}
	r.wg.Wait()
}

func (r *Runner) IsRunning(cardID string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	_, ok := r.running[cardID]
	return ok
}

func (r *Runner) Active() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]string, 0, len(r.running))
	for id := range r.running {
		out = append(out, id)
	}
	return out
}

func (r *Runner) execute(p *runProc) {
	var runContext *RunContext
	var card Card
	var logPath string
	succeeded := false
	defer func() {
		r.forget(p)
		if succeeded {
			r.notifySucceeded(p.cardID)
		}
		close(p.done)
		r.notify()
	}()

	select {
	case r.sem <- struct{}{}:
	case <-p.cancel:
		r.finish(p.cardID, RunCancelled, 0, "cancelled")
		return
	}
	defer func() { <-r.sem }()

	if p.isCancelled() {
		r.finish(p.cardID, RunCancelled, 0, "cancelled")
		return
	}

	current, err := r.store.Card(p.cardID)
	if err != nil {
		return
	}
	card = *current
	board, err := r.store.Load()
	if err != nil {
		r.finish(card.ID, RunFailed, -1, "load board: "+err.Error())
		return
	}
	agent := r.resolveAgent(board, card)

	repo := r.repoRoot(board)
	prepare := r.prepareRun
	if prepare != nil {
		runContext, err = prepare(context.Background(), &card, repo)
		if err != nil {
			r.finish(card.ID, RunFailed, -1, "prepare run: "+err.Error())
			return
		}
	}
	if runContext == nil {
		runContext = &RunContext{Kind: "repo", Path: repo, Base: r.settings.BaseBranch, Label: "repository"}
	}
	runDir := runContext.Path
	if strings.TrimSpace(runDir) == "" {
		runDir = repo
	}

	_, _, _ = r.store.SetRun(card.ID, func(rs *RunState) {
		rs.Log = r.store.LogPath(card.ID)
	})
	var stored *RunContext
	if runContext.Kind != "" && runContext.Kind != "repo" {
		copy := *runContext
		copy.Env = nil
		stored = &copy
	}
	_, _ = r.store.Update(func(b *Board) error {
		idx := cardIndex(b, card.ID)
		if idx >= 0 {
			b.Cards[idx].Context = stored
			b.Cards[idx].Worktree = nil
			b.Cards[idx].UpdatedAt = nowRFC3339()
		}
		return nil
	})

	prompt := buildPromptForAgent(card, repo, runContext, agent, r.settings.GoalSuffix)
	provider := firstNonEmpty(agent.Provider, r.settings.Provider)
	model := firstNonEmpty(agent.Model, r.settings.Model)

	logPath = r.store.LogPath(card.ID)
	if err := os.MkdirAll(filepath.Dir(logPath), 0o755); err != nil {
		r.finish(card.ID, RunFailed, -1, "create log dir: "+err.Error())
		return
	}
	logFile, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		r.finish(card.ID, RunFailed, -1, "open log: "+err.Error())
		return
	}
	defer logFile.Close()

	runID := newActivityID()
	activityID := newActivityID()
	p.mu.Lock()
	p.activityID = activityID
	p.runID = runID
	p.mu.Unlock()
	branch := ""
	if runContext != nil {
		branch = runContext.Branch
	}
	_, _ = r.store.Update(func(b *Board) error {
		idx := cardIndex(b, card.ID)
		if idx < 0 {
			return nil
		}
		appendActivity(&b.Cards[idx], Activity{
			ID:        activityID,
			Kind:      ActivityRun,
			RunID:     runID,
			AgentID:   agent.ID,
			AgentName: agent.Name,
			Provider:  provider,
			Model:     model,
			Prompt:    prompt,
			Branch:    branch,
			Status:    RunRunning,
			CreatedAt: nowRFC3339(),
		})
		b.Cards[idx].UpdatedAt = nowRFC3339()
		return nil
	})

	args := []string{"run", "--auto"}
	if provider != "" {
		args = append(args, "--provider", provider)
	}
	if model != "" {
		args = append(args, "--model", model)
	}
	args = append(args, r.settings.AgentArgs...)
	args = append(args, prompt)

	var stdinR, stdinW *os.File
	if r.settings.AutoAnswer {
		var pipeErr error
		stdinR, stdinW, pipeErr = os.Pipe()
		if pipeErr != nil {
			r.finishRun(card.ID, activityID, RunFailed, -1, "create stdin pipe: "+pipeErr.Error(), "", nil)
			return
		}
		defer stdinR.Close()
		defer stdinW.Close()
	}

	stream := &runLogWriter{
		file: logFile,
		onChunk: func(chunk string) {
			r.emitOutput(card.ID, runID, chunk)
		},
	}
	cmd := exec.Command(r.settings.PeggBinary, args...)
	cmd.Dir = runDir
	cmd.Stdout = stream
	cmd.Stderr = stream
	if stdinR != nil {
		cmd.Stdin = stdinR
	}
	configureProcessGroup(cmd)
	env := os.Environ()
	env = setEnv(env, "PEGG_KANBAN_SERVER", r.currentServerURL())
	env = setEnv(env, "PEGG_KANBAN_CARD", card.ID)
	env = setEnv(env, "PEGG_KANBAN_BOARD", r.store.Path())
	env = setEnv(env, "PEGG_KANBAN_AGENT", agent.ID)
	if r.settings.APIToken != "" {
		env = setEnv(env, "PEGG_KANBAN_TOKEN", r.settings.APIToken)
	}
	for key, value := range runContext.Env {
		env = setEnv(env, key, value)
	}
	cmd.Env = env

	p.mu.Lock()
	if p.cancelled {
		p.mu.Unlock()
		r.finishRun(card.ID, activityID, RunCancelled, 0, "cancelled", "", nil)
		return
	}
	if err := cmd.Start(); err != nil {
		p.mu.Unlock()
		r.finishRun(card.ID, activityID, RunFailed, -1, "start pegg run: "+err.Error(), "", nil)
		return
	}
	p.cmd = cmd
	p.mu.Unlock()

	if stdinW != nil {
		go r.autoAnswer(stdinW, p.done)
	}

	_, _, _ = r.store.SetRun(card.ID, func(rs *RunState) {
		rs.Status = RunRunning
		rs.StartedAt = nowRFC3339()
		rs.FinishedAt = ""
		rs.ExitCode = 0
		rs.Error = ""
		rs.PID = cmd.Process.Pid
		rs.Log = logPath
	})
	r.notify()

	waitErr := cmd.Wait()
	exitCode := 0
	if waitErr != nil {
		var exitErr *exec.ExitError
		if errors.As(waitErr, &exitErr) {
			exitCode = exitErr.ExitCode()
		} else {
			exitCode = -1
		}
	}

	output := cleanRunOutput(logPath, 200)
	var diff *DiffStat
	if runContext != nil && runContext.Kind == "worktree" && strings.TrimSpace(runContext.Branch) != "" {
		base := resolveBaseBranch(repo, firstNonEmpty(runContext.Base, r.settings.BaseBranch))
		diff = gitDiffStat(repo, base, runContext.Branch)
	}

	if p.isCancelled() {
		r.finishRun(card.ID, activityID, RunCancelled, exitCode, "cancelled", output, diff)
		return
	}
	if exitCode != 0 {
		r.finishRun(card.ID, activityID, RunFailed, exitCode, lastLines(logPath, 20), output, diff)
		return
	}

	r.finishRun(card.ID, activityID, RunSucceeded, 0, "", output, diff)
	succeeded = true
	if latest, err := r.store.Card(card.ID); err == nil {
		card = *latest
	}
	r.runSuccessHooks(card, runContext)
}

func (r *Runner) finish(cardID, status string, exitCode int, errText string) {
	errText = redactSecrets(errText)
	_, _, _ = r.store.SetRun(cardID, func(rs *RunState) {
		rs.Status = status
		rs.FinishedAt = nowRFC3339()
		rs.ExitCode = exitCode
		rs.Error = errText
	})
	r.notify()
}

func (r *Runner) finishRun(cardID, activityID, status string, exitCode int, errText, output string, diff *DiffStat) {
	errText = redactSecrets(errText)
	if activityID != "" {
		_, _, _ = r.store.UpdateActivity(cardID, activityID, func(a *Activity) {
			a.Status = status
			a.ExitCode = exitCode
			a.Error = errText
			if output != "" {
				a.Text = output
			}
			if diff != nil {
				a.Diff = diff
			}
			a.UpdatedAt = nowRFC3339()
		})
	}
	r.finish(cardID, status, exitCode, errText)
}

func (r *Runner) autoAnswer(w *os.File, done <-chan struct{}) {
	defer w.Close()
	value := strings.TrimSpace(r.settings.AutoAnswerValue)
	if value == "" {
		value = "1"
	}
	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-done:
			return
		case <-ticker.C:
			if _, err := w.WriteString(value + "\n"); err != nil {
				return
			}
		}
	}
}

func (r *Runner) runSuccessHooks(card Card, runContext *RunContext) {
	r.mu.Lock()
	fn := r.onSuccess
	r.mu.Unlock()
	if fn == nil {
		return
	}
	go fn(&card, runContext)
}

func (r *Runner) forget(p *runProc) {
	r.mu.Lock()
	delete(r.running, p.cardID)
	r.mu.Unlock()
}

func (r *Runner) triggerColumn(board *Board) string {
	for _, col := range board.Columns {
		if col.Trigger {
			return col.ID
		}
	}
	if _, ok := findColumn(board, r.settings.TriggerColumn); ok {
		return r.settings.TriggerColumn
	}
	return "in_progress"
}

func (r *Runner) repoRoot(board *Board) string {
	return resolveRepoRoot(r.settings, board)
}

func (r *Runner) currentServerURL() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.serverURL
}

func (r *Runner) resolveAgent(board *Board, card Card) Agent {
	if col, ok := findColumn(board, card.Column); ok && strings.TrimSpace(col.AgentID) != "" {
		if agent, ok := findAgent(board, col.AgentID); ok {
			return agent
		}
	}
	if agent, ok := findAgent(board, "issue-solver"); ok {
		return agent
	}
	if len(board.Agents) > 0 {
		return board.Agents[0]
	}
	now := nowRFC3339()
	return Agent{
		ID:        "default",
		Name:      "Agent",
		Prompt:    defaultAgentPrompt(),
		Builtin:   true,
		CreatedAt: now,
		UpdatedAt: now,
	}
}

func columnAutoRuns(board *Board, col Column, settings Settings) bool {
	if col.Trigger {
		return true
	}
	explicit := false
	for _, c := range board.Columns {
		if c.Trigger || c.AgentID != "" || c.Worktree || c.Merge || c.OnSuccess != "" {
			explicit = true
			break
		}
	}
	if explicit {
		return false
	}
	return col.ID == settings.TriggerColumn
}

func columnRunAllowed(board *Board, col Column, settings Settings) bool {
	if col.Trigger || strings.TrimSpace(col.AgentID) != "" {
		return true
	}
	return columnAutoRuns(board, col, settings)
}

func (r *Runner) emitOutput(cardID, runID, chunk string) {
	chunk = stripANSI(chunk)
	if strings.TrimSpace(chunk) == "" {
		return
	}
	r.mu.Lock()
	fn := r.onOutput
	r.mu.Unlock()
	if fn != nil {
		fn(cardID, runID, chunk)
	}
}

func (r *Runner) notifySucceeded(cardID string) {
	r.mu.Lock()
	fn := r.onSucceeded
	r.mu.Unlock()
	if fn != nil {
		r.wg.Add(1)
		go func() {
			defer r.wg.Done()
			fn(cardID)
		}()
		return
	}
	if r.settings.AutoMoveOnSuccess {
		_, _, _ = r.store.Move(cardID, r.settings.ReviewColumn, -1)
	}
}

type runLogWriter struct {
	mu      sync.Mutex
	file    *os.File
	onChunk func(string)
}

func (w *runLogWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	n, err := w.file.Write(p)
	cb := w.onChunk
	w.mu.Unlock()
	if cb != nil && n > 0 {
		cb(string(p[:n]))
	}
	return n, err
}

func buildPrompt(card Card, repo string, runContext *RunContext) string {
	return buildPromptForAgent(card, repo, runContext, Agent{
		ID:     "agent",
		Name:   "Agent",
		Prompt: defaultAgentPrompt(),
	}, true)
}

func buildPromptForAgent(card Card, repo string, runContext *RunContext, agent Agent, goalSuffix bool) string {
	priority := card.Priority
	if priority == "" {
		priority = "medium"
	}
	labels := strings.Join(card.Labels, ", ")
	if labels == "" {
		labels = "(none)"
	}
	environmentBlock := ""
	environmentInstruction := "Work inside the repository. Do not modify unrelated files."
	if runContext != nil && strings.TrimSpace(runContext.Kind) != "" && strings.TrimSpace(runContext.Kind) != "repo" {
		var lines []string
		lines = append(lines, "Environment: "+runContext.Kind)
		if label := strings.TrimSpace(runContext.Label); label != "" {
			lines = append(lines, "Label: "+label)
		}
		if path := strings.TrimSpace(runContext.Path); path != "" {
			lines = append(lines, "Path: "+path)
		}
		if branch := strings.TrimSpace(runContext.Branch); branch != "" {
			lines = append(lines, "Branch: "+branch)
		}
		environmentBlock = strings.Join(lines, "\n")
		environmentInstruction = "Work only inside this environment. Do not modify the main checkout."
	}
	issueBlock := ""
	issueNumber := ""
	if card.Issue != nil {
		if card.Issue.Number > 0 {
			issueNumber = fmt.Sprintf("%d", card.Issue.Number)
		}
		label := "issue"
		if provider := strings.TrimSpace(card.Issue.Provider); provider != "" {
			label = provider + " issue"
		}
		ref := strings.TrimSpace(card.Issue.Key)
		if ref == "" && card.Issue.Number > 0 {
			ref = fmt.Sprintf("%s#%d", card.Issue.Repo, card.Issue.Number)
		}
		if ref == "" {
			ref = card.Issue.URL
		}
		issueBlock = fmt.Sprintf("%s: %s %s", label, strings.TrimSpace(ref), card.Issue.URL)
		issueBlock = strings.TrimSpace(issueBlock)
	}
	var comments []string
	for _, activity := range card.Activity {
		if activity.Kind == ActivityComment {
			if text := strings.TrimSpace(activity.Text); text != "" {
				comments = append(comments, "- "+text)
			}
		}
	}
	if len(comments) > 12 {
		comments = comments[len(comments)-12:]
	}
	commentsBlock := ""
	if len(comments) > 0 {
		commentsBlock = "User comments / additional instructions:\n" + strings.Join(comments, "\n")
	}
	template := strings.TrimSpace(agent.Prompt)
	if template == "" {
		template = defaultAgentPrompt()
	}
	replacer := strings.NewReplacer(
		"{{title}}", card.Title,
		"{{id}}", card.ID,
		"{{priority}}", priority,
		"{{labels}}", labels,
		"{{column}}", card.Column,
		"{{body}}", card.Body,
		"{{repo}}", repo,
		"{{environment_block}}", environmentBlock,
		"{{environment_instruction}}", environmentInstruction,
		"{{issue_block}}", issueBlock,
		"{{issue_number}}", issueNumber,
		"{{comments_block}}", commentsBlock,
		"{{comments}}", commentsBlock,
		"{{agent_name}}", agent.Name,
		"{{agent_description}}", agent.Description,
	)
	result := replacer.Replace(template)
	if goalSuffix {
		result = appendGoalSuffix(result)
	}
	return result
}

func appendGoalSuffix(prompt string) string {
	trimmed := strings.TrimRight(prompt, " \t\r\n")
	if strings.HasSuffix(trimmed, "/goal") {
		return trimmed
	}
	return trimmed + " /goal"
}

var ansiEscapeRE = regexp.MustCompile(`\x1b\[[0-9;?]*[ -/]*[@-~]`)

func stripANSI(text string) string {
	return ansiEscapeRE.ReplaceAllString(text, "")
}

func cleanRunOutput(logPath string, lines int) string {
	text := lastLines(logPath, lines)
	text = stripANSI(text)
	return strings.TrimSpace(text)
}

func lastLines(path string, n int) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	lines := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
	for len(lines) > 0 && strings.TrimSpace(lines[len(lines)-1]) == "" {
		lines = lines[:len(lines)-1]
	}
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.Join(lines, "\n")
}
