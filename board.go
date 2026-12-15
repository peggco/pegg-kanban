package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

type Column struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	AgentID   string `json:"agent_id,omitempty"`
	Trigger   bool   `json:"trigger,omitempty"`
	Worktree  bool   `json:"worktree,omitempty"`
	Merge     bool   `json:"merge,omitempty"`
	OnSuccess string `json:"on_success,omitempty"`
	Terminal  bool   `json:"terminal,omitempty"`
	WIP       int    `json:"wip,omitempty"`
}

type Agent struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Provider    string `json:"provider,omitempty"`
	Model       string `json:"model,omitempty"`
	Prompt      string `json:"prompt"`
	Builtin     bool   `json:"builtin,omitempty"`
	CreatedAt   string `json:"created_at,omitempty"`
	UpdatedAt   string `json:"updated_at,omitempty"`
}

type DiffStat struct {
	Files      int `json:"files"`
	Insertions int `json:"insertions"`
	Deletions  int `json:"deletions"`
	Commits    int `json:"commits,omitempty"`
}

type MergeState struct {
	Status     string `json:"status,omitempty"`
	Error      string `json:"error,omitempty"`
	Branch     string `json:"branch,omitempty"`
	Base       string `json:"base,omitempty"`
	Commit     string `json:"commit,omitempty"`
	StartedAt  string `json:"started_at,omitempty"`
	FinishedAt string `json:"finished_at,omitempty"`
}

type Activity struct {
	ID         string    `json:"id"`
	Kind       string    `json:"kind"`
	Author     string    `json:"author,omitempty"`
	AgentID    string    `json:"agent_id,omitempty"`
	AgentName  string    `json:"agent_name,omitempty"`
	Text       string    `json:"text,omitempty"`
	FromColumn string    `json:"from_column,omitempty"`
	ToColumn   string    `json:"to_column,omitempty"`
	RunID      string    `json:"run_id,omitempty"`
	Status     string    `json:"status,omitempty"`
	Provider   string    `json:"provider,omitempty"`
	Model      string    `json:"model,omitempty"`
	Prompt     string    `json:"prompt,omitempty"`
	ExitCode   int       `json:"exit_code,omitempty"`
	Error      string    `json:"error,omitempty"`
	Diff       *DiffStat `json:"diff,omitempty"`
	Branch     string    `json:"branch,omitempty"`
	Commit     string    `json:"commit,omitempty"`
	CreatedAt  string    `json:"created_at,omitempty"`
	UpdatedAt  string    `json:"updated_at,omitempty"`
}

type IssueRef struct {
	Provider string `json:"provider,omitempty"`
	Repo     string `json:"repo"`
	Number   int    `json:"number"`
	Key      string `json:"key,omitempty"`
	URL      string `json:"url"`
}

type WorktreeRef struct {
	Slug   string `json:"slug"`
	Path   string `json:"path"`
	Branch string `json:"branch"`
}

type RunState struct {
	Status     string `json:"status"`
	StartedAt  string `json:"started_at,omitempty"`
	FinishedAt string `json:"finished_at,omitempty"`
	ExitCode   int    `json:"exit_code,omitempty"`
	Log        string `json:"log,omitempty"`
	Error      string `json:"error,omitempty"`
	PID        int    `json:"pid,omitempty"`
}

type Card struct {
	ID        string       `json:"id"`
	Title     string       `json:"title"`
	Body      string       `json:"body,omitempty"`
	Column    string       `json:"column"`
	Position  int          `json:"position"`
	Priority  string       `json:"priority,omitempty"`
	Labels    []string     `json:"labels,omitempty"`
	Assignee  string       `json:"assignee,omitempty"`
	Source    string       `json:"source"`
	Issue     *IssueRef    `json:"issue,omitempty"`
	Context   *RunContext  `json:"context,omitempty"`
	Worktree  *WorktreeRef `json:"worktree,omitempty"`
	Run       RunState     `json:"run"`
	Merge     MergeState   `json:"merge,omitempty"`
	Activity  []Activity   `json:"activity,omitempty"`
	CreatedAt string       `json:"created_at"`
	UpdatedAt string       `json:"updated_at"`
}

type SyncState struct {
	LastSync   string `json:"last_sync,omitempty"`
	LastStatus string `json:"last_status,omitempty"`
	LastError  string `json:"last_error,omitempty"`
	Imported   int    `json:"imported,omitempty"`
	Updated    int    `json:"updated,omitempty"`
	Target     string `json:"target,omitempty"`
}

type Board struct {
	Version   int                  `json:"version"`
	ID        string               `json:"id"`
	Name      string               `json:"name"`
	Repo      string               `json:"repo,omitempty"`
	Columns   []Column             `json:"columns"`
	Agents    []Agent              `json:"agents,omitempty"`
	Cards     []Card               `json:"cards"`
	Sync      map[string]SyncState `json:"sync,omitempty"`
	CreatedAt string               `json:"created_at"`
	UpdatedAt string               `json:"updated_at"`
}

var (
	ErrCardNotFound   = errors.New("kanban: card not found")
	ErrColumnNotFound = errors.New("kanban: column not found")
	ErrAgentNotFound  = errors.New("kanban: agent not found")
	ErrInvalidInput   = errors.New("kanban: invalid input")
)

const BoardVersion = 2

const (
	ActivityComment  = "comment"
	ActivityRun      = "run"
	ActivityStatus   = "status"
	ActivityHandoff  = "handoff"
	ActivityWorktree = "worktree"
	ActivityMerge    = "merge"
	ActivityError    = "error"
)

const (
	MergeIdle      = "idle"
	MergeRunning   = "running"
	MergeSucceeded = "succeeded"
	MergeFailed    = "failed"
)

const (
	RunIdle      = "idle"
	RunQueued    = "queued"
	RunRunning   = "running"
	RunSucceeded = "succeeded"
	RunFailed    = "failed"
	RunCancelled = "cancelled"
)

func nowRFC3339() string {
	return time.Now().UTC().Format(time.RFC3339)
}

func newBoardID() string {
	return fmt.Sprintf("board-%d", time.Now().UnixNano())
}

func newCardID() string {
	buf := make([]byte, 2)
	if _, err := rand.Read(buf); err != nil {
		return fmt.Sprintf("card-%d-0000", time.Now().UnixNano())
	}
	return fmt.Sprintf("card-%d-%s", time.Now().UnixNano(), hex.EncodeToString(buf))
}

func newActivityID() string {
	buf := make([]byte, 3)
	if _, err := rand.Read(buf); err != nil {
		return fmt.Sprintf("act-%d", time.Now().UnixNano())
	}
	return fmt.Sprintf("act-%d-%s", time.Now().UnixNano(), hex.EncodeToString(buf))
}

func newAgentID() string {
	buf := make([]byte, 2)
	if _, err := rand.Read(buf); err != nil {
		return fmt.Sprintf("agent-%d", time.Now().UnixNano())
	}
	return fmt.Sprintf("agent-%d-%s", time.Now().UnixNano(), hex.EncodeToString(buf))
}

func defaultAgentPrompt() string {
	return `You are working on a Kanban card.

Card: {{title}} ({{id}})
Priority: {{priority}}
Labels: {{labels}}
Column: {{column}}

Description:
{{body}}

Repository: {{repo}}
{{environment_block}}
{{issue_block}}
{{comments_block}}

Instructions:
- {{environment_instruction}}
- Implement the task described on the card. If it came from a tracked issue, satisfy the issue.
- Run the relevant tests and fix failures you introduce.
- Commit your changes with a clear conventional-commit message.
- Push the branch to origin if a remote is configured.
- If this card has a tracked issue and the target is a git host, create a change request and reference the issue when appropriate.
- End with a short summary: changes, tests, files, follow-ups.`
}

func defaultAgents() []Agent {
	now := nowRFC3339()
	return []Agent{
		{
			ID:          "issue-solver",
			Name:        "Issue Solver",
			Description: "Implements the card end-to-end in the prepared worktree, commits changes and reports results.",
			Prompt: `You are the Issue Solver agent. Implement the Kanban card end-to-end.

Card: {{title}} ({{id}})
Priority: {{priority}}
Labels: {{labels}}
Column: {{column}}

Description:
{{body}}

Repository: {{repo}}
{{environment_block}}
{{issue_block}}
{{comments_block}}

Instructions:
- {{environment_instruction}}
- Read the relevant code before editing.
- Implement the task described on the card. If it came from a tracked issue, satisfy the issue.
- Run the relevant tests and fix failures you introduce.
- Commit your changes with a clear conventional-commit message.
- Push the branch to origin if a remote is configured.
- End with a short summary: changes, tests, files, follow-ups.`,
			Builtin:   true,
			CreatedAt: now,
			UpdatedAt: now,
		},
		{
			ID:          "review-agent",
			Name:        "Review Agent",
			Description: "Reviews the worktree diff, fixes issues it finds and runs tests before handing off.",
			Prompt: `You are the Review Agent. Review the changes for this Kanban card and make them production-ready.

Card: {{title}} ({{id}})
Priority: {{priority}}
Labels: {{labels}}
Column: {{column}}

Description:
{{body}}

Repository: {{repo}}
{{environment_block}}
{{issue_block}}
{{comments_block}}

Instructions:
- {{environment_instruction}}
- Inspect the current branch changes against the base branch and review correctness, edge cases, security and style.
- Fix clear bugs directly in this worktree and commit the fixes.
- Run the relevant tests and linters and fix failures you introduce.
- Do not rewrite unrelated code.
- End with a concise verdict: what you found, what you fixed, and test results.`,
			Builtin:   true,
			CreatedAt: now,
			UpdatedAt: now,
		},
		{
			ID:          "qa-agent",
			Name:        "QA Agent",
			Description: "Verifies the card with tests/build checks and reports concrete pass/fail evidence.",
			Prompt: `You are the QA Agent. Verify that this Kanban card has been implemented correctly.

Card: {{title}} ({{id}})
Priority: {{priority}}
Labels: {{labels}}
Column: {{column}}

Description:
{{body}}

Repository: {{repo}}
{{environment_block}}
{{issue_block}}
{{comments_block}}

Instructions:
- {{environment_instruction}}
- Run the project tests, build and lint checks relevant to the change.
- Add or adjust focused tests if coverage is missing for the card requirements.
- Report concrete pass/fail evidence with commands and output summaries.
- Do not make unrelated changes. Commit any test additions you make.
- End with a short QA summary: checks run, results, risks.`,
			Builtin:   true,
			CreatedAt: now,
			UpdatedAt: now,
		},
	}
}

func defaultColumns() []Column {
	return []Column{
		{ID: "backlog", Name: "Backlog"},
		{ID: "ready", Name: "Ready"},
		{ID: "in_progress", Name: "In Progress", AgentID: "issue-solver", Trigger: true, Worktree: true, OnSuccess: "review"},
		{ID: "review", Name: "Code Review", AgentID: "review-agent", Trigger: true, OnSuccess: "qa"},
		{ID: "qa", Name: "QA", AgentID: "qa-agent", Trigger: true, OnSuccess: "merge"},
		{ID: "merge", Name: "Merge", Merge: true, OnSuccess: "done"},
		{ID: "done", Name: "Done", Terminal: true},
	}
}

func defaultBoard() *Board {
	now := nowRFC3339()
	return &Board{
		Version:   BoardVersion,
		ID:        newBoardID(),
		Name:      "Kanban",
		Columns:   defaultColumns(),
		Agents:    defaultAgents(),
		Cards:     []Card{},
		CreatedAt: now,
		UpdatedAt: now,
	}
}

func issueDisplayKey(issue *IssueRef) string {
	if issue == nil {
		return ""
	}
	if strings.TrimSpace(issue.Key) != "" {
		return issue.Key
	}
	if issue.Number > 0 {
		return fmt.Sprintf("%d", issue.Number)
	}
	return ""
}

func cardDisplayKey(card Card) string {
	return issueDisplayKey(card.Issue)
}

func findIssueCard(b *Board, provider, target string, number int, key string) *Card {
	key = strings.TrimSpace(key)
	provider = strings.TrimSpace(provider)
	target = strings.TrimSpace(target)
	for i := range b.Cards {
		card := &b.Cards[i]
		issue := card.Issue
		if issue == nil {
			continue
		}
		if provider != "" && issue.Provider != "" && !strings.EqualFold(issue.Provider, provider) {
			continue
		}
		if target != "" && issue.Repo != "" && !strings.EqualFold(issue.Repo, target) {
			continue
		}
		if key != "" {
			if strings.EqualFold(strings.TrimSpace(issue.Key), key) {
				return card
			}
			continue
		}
		if number > 0 && issue.Number == number {
			return card
		}
	}
	return nil
}

func normalizeBoard(b *Board) {
	if b.Version == 0 {
		b.Version = 1
	}
	if b.Version < BoardVersion {
		if len(b.Agents) == 0 {
			b.Agents = defaultAgents()
		}
		migrateLegacyWorkflow(b)
		b.Version = BoardVersion
	}
	if b.ID == "" {
		b.ID = newBoardID()
	}
	if strings.TrimSpace(b.Name) == "" {
		b.Name = "Kanban"
	}
	if len(b.Columns) == 0 {
		b.Columns = defaultColumns()
	}
	if b.Cards == nil {
		b.Cards = []Card{}
	}
	if b.Sync == nil {
		b.Sync = map[string]SyncState{}
	}
	now := nowRFC3339()
	if b.CreatedAt == "" {
		b.CreatedAt = now
	}
	if b.UpdatedAt == "" {
		b.UpdatedAt = now
	}
	for i := range b.Agents {
		a := &b.Agents[i]
		if a.ID == "" {
			a.ID = newAgentID()
		}
		if strings.TrimSpace(a.Name) == "" {
			a.Name = a.ID
		}
		if a.CreatedAt == "" {
			a.CreatedAt = now
		}
		if a.UpdatedAt == "" {
			a.UpdatedAt = a.CreatedAt
		}
	}
	for i := range b.Cards {
		c := &b.Cards[i]
		if c.ID == "" {
			c.ID = newCardID()
		}
		if c.Column == "" {
			c.Column = b.Columns[0].ID
		}
		if c.Source == "" {
			c.Source = "manual"
		}
		if c.Run.Status == "" {
			c.Run.Status = RunIdle
		}
		if c.Merge.Status == "" {
			c.Merge.Status = MergeIdle
		}
		if c.CreatedAt == "" {
			c.CreatedAt = now
		}
		if c.UpdatedAt == "" {
			c.UpdatedAt = c.CreatedAt
		}
	}
}

func migrateLegacyWorkflow(b *Board) {
	if len(b.Columns) == 0 {
		return
	}
	for _, col := range b.Columns {
		if col.AgentID != "" || col.Worktree || col.Merge || col.OnSuccess != "" {
			return
		}
	}
	legacyDefault := len(b.Columns) == 5
	ids := map[string]int{}
	for i, col := range b.Columns {
		ids[col.ID] = i
	}
	if !legacyDefault {
		return
	}
	for _, id := range []string{"backlog", "ready", "in_progress", "review", "done"} {
		if _, ok := ids[id]; !ok {
			legacyDefault = false
			break
		}
	}
	if !legacyDefault {
		return
	}
	cols := make([]Column, 0, len(b.Columns)+2)
	for _, col := range b.Columns {
		switch col.ID {
		case "in_progress":
			col.AgentID = "issue-solver"
			col.Trigger = true
			col.Worktree = true
			col.OnSuccess = "review"
		case "review":
			col.Name = "Code Review"
			col.AgentID = "review-agent"
			col.Trigger = true
			col.OnSuccess = "qa"
		case "done":
			cols = append(cols,
				Column{ID: "qa", Name: "QA", AgentID: "qa-agent", Trigger: true, OnSuccess: "merge"},
				Column{ID: "merge", Name: "Merge", Merge: true, OnSuccess: "done"},
			)
		}
		cols = append(cols, col)
	}
	b.Columns = cols
}

type Store struct {
	path string

	mu          sync.Mutex
	subMu       sync.Mutex
	subscribers map[int]func(*Board)
	nextSub     int
}

func NewStore(path string) *Store {
	s := &Store{path: path, subscribers: map[int]func(*Board){}}
	_ = os.MkdirAll(filepath.Dir(path), 0o755)
	_ = os.MkdirAll(filepath.Join(filepath.Dir(path), "logs"), 0o755)
	return s
}

func (s *Store) Path() string {
	return s.path
}

func (s *Store) StateDir() string {
	return filepath.Dir(s.path)
}

func (s *Store) LogPath(cardID string) string {
	return filepath.Join(s.StateDir(), "logs", sanitizeFilename(cardID)+".log")
}

func sanitizeFilename(value string) string {
	var b strings.Builder
	for _, r := range value {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_', r == '.':
			b.WriteRune(r)
		default:
			b.WriteByte('-')
		}
	}
	out := strings.Trim(b.String(), "-.")
	if out == "" {
		return "card"
	}
	return out
}

func (s *Store) Subscribe(fn func(*Board)) func() {
	s.subMu.Lock()
	defer s.subMu.Unlock()
	id := s.nextSub
	s.nextSub++
	s.subscribers[id] = fn
	return func() {
		s.subMu.Lock()
		delete(s.subscribers, id)
		s.subMu.Unlock()
	}
}

func (s *Store) emit(b *Board) {
	s.subMu.Lock()
	subs := make([]func(*Board), 0, len(s.subscribers))
	for _, fn := range s.subscribers {
		subs = append(subs, fn)
	}
	s.subMu.Unlock()
	for _, fn := range subs {
		fn(b)
	}
}

func (s *Store) Load() (*Board, error) {
	data, err := os.ReadFile(s.path)
	if err != nil {
		if os.IsNotExist(err) {
			return defaultBoard(), nil
		}
		return nil, fmt.Errorf("read board: %w", err)
	}
	if len(strings.TrimSpace(string(data))) == 0 {
		return defaultBoard(), nil
	}
	var b Board
	if err := json.Unmarshal(data, &b); err != nil {
		return nil, fmt.Errorf("parse board: %w", err)
	}
	migrateLegacySync(data, &b)
	migrateLegacyWorktree(&b)
	normalizeBoard(&b)
	return &b, nil
}

type legacySyncState struct {
	LastSync   string `json:"last_sync"`
	LastStatus string `json:"last_status"`
	LastError  string `json:"last_error"`
	Imported   int    `json:"imported"`
	Updated    int    `json:"updated"`
	Repo       string `json:"repo"`
	Project    string `json:"project"`
}

func migrateLegacyWorktree(b *Board) {
	for i := range b.Cards {
		card := &b.Cards[i]
		if card.Context == nil && card.Worktree != nil {
			card.Context = &RunContext{
				Kind:   "worktree",
				Path:   card.Worktree.Path,
				Branch: card.Worktree.Branch,
				Label:  card.Worktree.Branch,
			}
		}
		card.Worktree = nil
	}
}

func migrateLegacySync(data []byte, b *Board) {
	if b.Sync == nil {
		b.Sync = map[string]SyncState{}
	}
	var legacy map[string]json.RawMessage
	if err := json.Unmarshal(data, &legacy); err != nil {
		return
	}
	for _, key := range []string{"github", "gitlab", "jira"} {
		raw, ok := legacy[key]
		if !ok || len(raw) == 0 || string(raw) == "null" {
			continue
		}
		var old legacySyncState
		if err := json.Unmarshal(raw, &old); err != nil {
			continue
		}
		if existing, ok := b.Sync[key]; ok && (existing.LastSync != "" || existing.LastStatus != "") {
			continue
		}
		target := old.Repo
		if target == "" {
			target = old.Project
		}
		if old.LastSync == "" && old.LastStatus == "" && old.LastError == "" && old.Imported == 0 && old.Updated == 0 && target == "" {
			continue
		}
		b.Sync[key] = SyncState{
			LastSync:   old.LastSync,
			LastStatus: old.LastStatus,
			LastError:  old.LastError,
			Imported:   old.Imported,
			Updated:    old.Updated,
			Target:     target,
		}
	}
}

func (s *Store) lock() (func(), error) {
	lockPath := s.path + ".lock"
	deadline := time.Now().Add(2 * time.Second)
	for {
		f, err := os.OpenFile(lockPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
		if err == nil {
			_ = f.Close()
			return func() { _ = os.Remove(lockPath) }, nil
		}
		if !os.IsExist(err) {
			return nil, fmt.Errorf("lock board: %w", err)
		}
		if fi, statErr := os.Stat(lockPath); statErr == nil && time.Since(fi.ModTime()) > 10*time.Second {
			_ = os.Remove(lockPath)
			continue
		}
		if time.Now().After(deadline) {
			return nil, fmt.Errorf("board is locked: %s", lockPath)
		}
		time.Sleep(25 * time.Millisecond)
	}
}

func (s *Store) write(b *Board) error {
	data, err := json.MarshalIndent(b, "", "  ")
	if err != nil {
		return fmt.Errorf("encode board: %w", err)
	}
	data = append(data, '\n')
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return fmt.Errorf("create board dir: %w", err)
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return fmt.Errorf("write board: %w", err)
	}
	if err := os.Rename(tmp, s.path); err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("replace board: %w", err)
	}
	return nil
}

func (s *Store) Update(fn func(*Board) error) (*Board, error) {
	s.mu.Lock()
	unlock, err := s.lock()
	if err != nil {
		s.mu.Unlock()
		return nil, err
	}
	defer func() {
		unlock()
		s.mu.Unlock()
	}()

	b, err := s.Load()
	if err != nil {
		return nil, err
	}
	if err := fn(b); err != nil {
		return nil, err
	}
	normalizeBoard(b)
	b.UpdatedAt = nowRFC3339()
	if err := s.write(b); err != nil {
		return nil, err
	}
	s.emit(b)
	return b, nil
}

func (s *Store) Card(id string) (*Card, error) {
	b, err := s.Load()
	if err != nil {
		return nil, err
	}
	for i := range b.Cards {
		if b.Cards[i].ID == id {
			c := b.Cards[i]
			return &c, nil
		}
	}
	return nil, ErrCardNotFound
}

func (s *Store) Add(card Card) (*Board, error) {
	b, err := s.Update(func(b *Board) error {
		now := nowRFC3339()
		if card.ID == "" {
			card.ID = newCardID()
		}
		if card.Column == "" {
			card.Column = b.Columns[0].ID
		}
		if _, ok := findColumn(b, card.Column); !ok {
			return fmt.Errorf("%w: %s", ErrColumnNotFound, card.Column)
		}
		if card.Source == "" {
			card.Source = "manual"
		}
		if card.Run.Status == "" {
			card.Run.Status = RunIdle
		}
		if card.CreatedAt == "" {
			card.CreatedAt = now
		}
		card.UpdatedAt = now
		card.Position = countColumn(b, card.Column)
		b.Cards = append(b.Cards, card)
		renumberColumn(b, card.Column)
		return nil
	})
	if err != nil {
		return nil, err
	}
	s.appendEvent("card.created", card.ID, map[string]any{"title": card.Title, "column": card.Column})
	return b, nil
}

func (s *Store) Move(id, column string, position int) (*Board, *Card, error) {
	var moved Card
	b, err := s.Update(func(b *Board) error {
		if _, ok := findColumn(b, column); !ok {
			return fmt.Errorf("%w: %s", ErrColumnNotFound, column)
		}
		idx := cardIndex(b, id)
		if idx < 0 {
			return ErrCardNotFound
		}
		oldColumn := b.Cards[idx].Column
		destIDs := columnIDs(b, column, id)
		if position < 0 || position > len(destIDs) {
			position = len(destIDs)
		}
		destIDs = insertString(destIDs, position, id)

		b.Cards[idx].Column = column
		b.Cards[idx].UpdatedAt = nowRFC3339()
		if oldColumn != column {
			appendActivity(&b.Cards[idx], Activity{
				Kind:       ActivityStatus,
				Author:     "system",
				FromColumn: oldColumn,
				ToColumn:   column,
			})
		}
		renumberColumn(b, column)
		renumberOrder(b, column, destIDs)
		if oldColumn != column {
			renumberColumn(b, oldColumn)
		}
		moved = b.Cards[idx]
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	s.appendEvent("card.moved", id, map[string]any{"column": column, "position": moved.Position})
	return b, &moved, nil
}

func (s *Store) Delete(id string) (*Board, error) {
	var deleted bool
	b, err := s.Update(func(b *Board) error {
		idx := cardIndex(b, id)
		if idx < 0 {
			return ErrCardNotFound
		}
		column := b.Cards[idx].Column
		b.Cards = append(b.Cards[:idx], b.Cards[idx+1:]...)
		renumberColumn(b, column)
		deleted = true
		return nil
	})
	if err != nil {
		return nil, err
	}
	if deleted {
		s.appendEvent("card.deleted", id, nil)
	}
	return b, nil
}

func (s *Store) SetRun(id string, fn func(*RunState)) (*Board, *Card, error) {
	var updated Card
	b, err := s.Update(func(b *Board) error {
		idx := cardIndex(b, id)
		if idx < 0 {
			return ErrCardNotFound
		}
		fn(&b.Cards[idx].Run)
		if b.Cards[idx].Run.Status == "" {
			b.Cards[idx].Run.Status = RunIdle
		}
		b.Cards[idx].UpdatedAt = nowRFC3339()
		updated = b.Cards[idx]
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	switch updated.Run.Status {
	case RunRunning:
		s.appendEvent("run.started", id, map[string]any{"pid": updated.Run.PID})
	case RunSucceeded, RunFailed, RunCancelled:
		s.appendEvent("run.finished", id, map[string]any{"status": updated.Run.Status, "exit_code": updated.Run.ExitCode})
	}
	return b, &updated, nil
}

func (s *Store) AddColumn(col Column) (*Board, error) {
	col.Name = strings.TrimSpace(col.Name)
	if col.Name == "" {
		return nil, fmt.Errorf("%w: column name is required", ErrInvalidInput)
	}
	if col.WIP < 0 {
		return nil, fmt.Errorf("%w: wip must be >= 0", ErrInvalidInput)
	}
	b, err := s.Update(func(b *Board) error {
		if col.ID == "" {
			col.ID = uniqueID(slugify(col.Name, "column"), func(id string) bool {
				_, ok := findColumn(b, id)
				return ok
			})
		} else {
			if slugify(col.ID, "") != col.ID {
				return fmt.Errorf("%w: invalid column id %q", ErrInvalidInput, col.ID)
			}
			if _, ok := findColumn(b, col.ID); ok {
				return fmt.Errorf("%w: column %s already exists", ErrInvalidInput, col.ID)
			}
		}
		if col.AgentID != "" {
			if _, ok := findAgent(b, col.AgentID); !ok {
				return fmt.Errorf("%w: %s", ErrAgentNotFound, col.AgentID)
			}
		}
		if col.OnSuccess != "" {
			if col.OnSuccess == col.ID {
				return fmt.Errorf("%w: column cannot hand off to itself", ErrInvalidInput)
			}
			if _, ok := findColumn(b, col.OnSuccess); !ok {
				return fmt.Errorf("%w: %s", ErrColumnNotFound, col.OnSuccess)
			}
		}
		b.Columns = append(b.Columns, col)
		return nil
	})
	if err != nil {
		return nil, err
	}
	s.appendEvent("column.created", "", map[string]any{"column": col.ID, "name": col.Name})
	return b, nil
}

func (s *Store) UpdateColumn(id string, fn func(*Column) error) (*Board, error) {
	b, err := s.Update(func(b *Board) error {
		idx := -1
		for i := range b.Columns {
			if b.Columns[i].ID == id {
				idx = i
				break
			}
		}
		if idx < 0 {
			return fmt.Errorf("%w: %s", ErrColumnNotFound, id)
		}
		if err := fn(&b.Columns[idx]); err != nil {
			return err
		}
		col := &b.Columns[idx]
		col.ID = id
		col.Name = strings.TrimSpace(col.Name)
		if col.Name == "" {
			return fmt.Errorf("%w: column name is required", ErrInvalidInput)
		}
		if col.WIP < 0 {
			return fmt.Errorf("%w: wip must be >= 0", ErrInvalidInput)
		}
		if col.AgentID != "" {
			if _, ok := findAgent(b, col.AgentID); !ok {
				return fmt.Errorf("%w: %s", ErrAgentNotFound, col.AgentID)
			}
		}
		if col.OnSuccess != "" {
			if col.OnSuccess == id {
				return fmt.Errorf("%w: column cannot hand off to itself", ErrInvalidInput)
			}
			if _, ok := findColumn(b, col.OnSuccess); !ok {
				return fmt.Errorf("%w: %s", ErrColumnNotFound, col.OnSuccess)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	s.appendEvent("column.updated", "", map[string]any{"column": id})
	return b, nil
}

func (s *Store) DeleteColumn(id, moveTo string) (*Board, error) {
	b, err := s.Update(func(b *Board) error {
		idx := -1
		for i := range b.Columns {
			if b.Columns[i].ID == id {
				idx = i
				break
			}
		}
		if idx < 0 {
			return fmt.Errorf("%w: %s", ErrColumnNotFound, id)
		}
		if len(b.Columns) == 1 {
			return fmt.Errorf("%w: cannot delete the last column", ErrInvalidInput)
		}
		target := moveTo
		if target == "" || target == id {
			for i, col := range b.Columns {
				if i == idx {
					continue
				}
				target = col.ID
				break
			}
		}
		if _, ok := findColumn(b, target); !ok || target == id {
			return fmt.Errorf("%w: move column %s", ErrColumnNotFound, target)
		}
		now := nowRFC3339()
		for i := range b.Cards {
			card := &b.Cards[i]
			if card.Column != id {
				continue
			}
			from := card.Column
			pos := countColumn(b, target)
			card.Column = target
			card.Position = pos
			card.UpdatedAt = now
			appendActivity(card, Activity{
				Kind:       ActivityStatus,
				Text:       fmt.Sprintf("Column %s was removed; card moved to %s", id, target),
				FromColumn: from,
				ToColumn:   target,
			})
		}
		b.Columns = append(b.Columns[:idx], b.Columns[idx+1:]...)
		for i := range b.Columns {
			if b.Columns[i].OnSuccess == id {
				b.Columns[i].OnSuccess = ""
			}
		}
		for i := range b.Columns {
			renumberColumn(b, b.Columns[i].ID)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	s.appendEvent("column.deleted", "", map[string]any{"column": id, "moved_to": moveTo})
	return b, nil
}

func (s *Store) ReorderColumns(ids []string) (*Board, error) {
	b, err := s.Update(func(b *Board) error {
		if len(ids) != len(b.Columns) {
			return fmt.Errorf("%w: reorder requires every column id", ErrInvalidInput)
		}
		byID := make(map[string]Column, len(b.Columns))
		for _, col := range b.Columns {
			byID[col.ID] = col
		}
		seen := make(map[string]bool, len(ids))
		ordered := make([]Column, 0, len(b.Columns))
		for _, id := range ids {
			col, ok := byID[id]
			if !ok {
				return fmt.Errorf("%w: unknown column %s", ErrColumnNotFound, id)
			}
			if seen[id] {
				return fmt.Errorf("%w: duplicate column %s", ErrInvalidInput, id)
			}
			seen[id] = true
			ordered = append(ordered, col)
		}
		b.Columns = ordered
		return nil
	})
	if err != nil {
		return nil, err
	}
	s.appendEvent("columns.reordered", "", nil)
	return b, nil
}

func (s *Store) AddAgent(agent Agent) (*Board, error) {
	agent.Name = strings.TrimSpace(agent.Name)
	if agent.Name == "" {
		return nil, fmt.Errorf("%w: agent name is required", ErrInvalidInput)
	}
	b, err := s.Update(func(b *Board) error {
		if agent.ID == "" {
			agent.ID = uniqueID(slugify(agent.Name, "agent"), func(id string) bool {
				_, ok := findAgent(b, id)
				return ok
			})
		} else {
			if slugify(agent.ID, "") != agent.ID {
				return fmt.Errorf("%w: invalid agent id %q", ErrInvalidInput, agent.ID)
			}
			if _, ok := findAgent(b, agent.ID); ok {
				return fmt.Errorf("%w: agent %s already exists", ErrInvalidInput, agent.ID)
			}
		}
		now := nowRFC3339()
		agent.Provider = strings.TrimSpace(agent.Provider)
		agent.Model = strings.TrimSpace(agent.Model)
		agent.Description = strings.TrimSpace(agent.Description)
		if strings.TrimSpace(agent.Prompt) == "" {
			agent.Prompt = defaultAgentPrompt()
		}
		if agent.CreatedAt == "" {
			agent.CreatedAt = now
		}
		agent.UpdatedAt = now
		b.Agents = append(b.Agents, agent)
		return nil
	})
	if err != nil {
		return nil, err
	}
	s.appendEvent("agent.created", "", map[string]any{"agent": agent.ID, "name": agent.Name})
	return b, nil
}

func (s *Store) UpdateAgent(id string, fn func(*Agent) error) (*Board, error) {
	b, err := s.Update(func(b *Board) error {
		idx := -1
		for i := range b.Agents {
			if b.Agents[i].ID == id {
				idx = i
				break
			}
		}
		if idx < 0 {
			return fmt.Errorf("%w: %s", ErrAgentNotFound, id)
		}
		if err := fn(&b.Agents[idx]); err != nil {
			return err
		}
		agent := &b.Agents[idx]
		agent.ID = id
		agent.Name = strings.TrimSpace(agent.Name)
		if agent.Name == "" {
			return fmt.Errorf("%w: agent name is required", ErrInvalidInput)
		}
		agent.Provider = strings.TrimSpace(agent.Provider)
		agent.Model = strings.TrimSpace(agent.Model)
		agent.Description = strings.TrimSpace(agent.Description)
		if strings.TrimSpace(agent.Prompt) == "" {
			agent.Prompt = defaultAgentPrompt()
		}
		agent.UpdatedAt = nowRFC3339()
		return nil
	})
	if err != nil {
		return nil, err
	}
	s.appendEvent("agent.updated", "", map[string]any{"agent": id})
	return b, nil
}

func (s *Store) DeleteAgent(id string) (*Board, error) {
	b, err := s.Update(func(b *Board) error {
		idx := -1
		for i := range b.Agents {
			if b.Agents[i].ID == id {
				idx = i
				break
			}
		}
		if idx < 0 {
			return fmt.Errorf("%w: %s", ErrAgentNotFound, id)
		}
		b.Agents = append(b.Agents[:idx], b.Agents[idx+1:]...)
		for i := range b.Columns {
			if b.Columns[i].AgentID == id {
				b.Columns[i].AgentID = ""
				b.Columns[i].Trigger = false
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	s.appendEvent("agent.deleted", "", map[string]any{"agent": id})
	return b, nil
}

func (s *Store) AddComment(cardID, text string) (*Board, *Card, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil, nil, fmt.Errorf("%w: comment text is required", ErrInvalidInput)
	}
	return s.AppendActivity(cardID, Activity{
		Kind:   ActivityComment,
		Author: "user",
		Text:   text,
	})
}

func (s *Store) AppendActivity(cardID string, a Activity) (*Board, *Card, error) {
	var updated Card
	b, err := s.Update(func(b *Board) error {
		idx := cardIndex(b, cardID)
		if idx < 0 {
			return ErrCardNotFound
		}
		card := &b.Cards[idx]
		id := appendActivity(card, a)
		_ = id
		card.UpdatedAt = nowRFC3339()
		updated = *card
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	return b, &updated, nil
}

func (s *Store) UpdateActivity(cardID, activityID string, fn func(*Activity)) (*Board, *Card, error) {
	var updated Card
	b, err := s.Update(func(b *Board) error {
		idx := cardIndex(b, cardID)
		if idx < 0 {
			return ErrCardNotFound
		}
		card := &b.Cards[idx]
		found := false
		for i := range card.Activity {
			if card.Activity[i].ID == activityID {
				fn(&card.Activity[i])
				card.Activity[i].UpdatedAt = nowRFC3339()
				found = true
				break
			}
		}
		if !found {
			return fmt.Errorf("%w: activity %s", ErrInvalidInput, activityID)
		}
		card.UpdatedAt = nowRFC3339()
		updated = *card
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	return b, &updated, nil
}

func (s *Store) SetMerge(id string, fn func(*MergeState)) (*Board, *Card, error) {
	var updated Card
	b, err := s.Update(func(b *Board) error {
		idx := cardIndex(b, id)
		if idx < 0 {
			return ErrCardNotFound
		}
		card := &b.Cards[idx]
		fn(&card.Merge)
		if card.Merge.Status == "" {
			card.Merge.Status = MergeIdle
		}
		card.UpdatedAt = nowRFC3339()
		updated = *card
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	return b, &updated, nil
}

const (
	maxActivityEntries = 250
	maxActivityText    = 24000
)

func appendActivity(card *Card, a Activity) string {
	if a.ID == "" {
		a.ID = newActivityID()
	}
	now := nowRFC3339()
	if a.CreatedAt == "" {
		a.CreatedAt = now
	}
	if a.UpdatedAt == "" {
		a.UpdatedAt = a.CreatedAt
	}
	a.Text = truncateActivityText(a.Text)
	if a.Prompt != "" && len(a.Prompt) > 4000 {
		a.Prompt = a.Prompt[:4000] + "\n…"
	}
	card.Activity = append(card.Activity, a)
	if len(card.Activity) > maxActivityEntries {
		card.Activity = append([]Activity(nil), card.Activity[len(card.Activity)-maxActivityEntries:]...)
	}
	return a.ID
}

func updateActivityByID(card *Card, id string, fn func(*Activity)) bool {
	if card == nil || id == "" {
		return false
	}
	for i := range card.Activity {
		if card.Activity[i].ID == id {
			fn(&card.Activity[i])
			card.Activity[i].UpdatedAt = nowRFC3339()
			return true
		}
	}
	return false
}

func truncateActivityText(text string) string {
	if len(text) <= maxActivityText {
		return text
	}
	return "…" + text[len(text)-maxActivityText:]
}

func findAgent(b *Board, id string) (Agent, bool) {
	for _, agent := range b.Agents {
		if agent.ID == id {
			return agent, true
		}
	}
	return Agent{}, false
}

func slugify(value, fallback string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	var b strings.Builder
	lastDash := false
	for _, r := range value {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
			lastDash = false
		default:
			if !lastDash && b.Len() > 0 {
				b.WriteByte('-')
				lastDash = true
			}
		}
	}
	out := strings.Trim(b.String(), "-")
	if out == "" {
		return fallback
	}
	return out
}

func uniqueID(base string, exists func(string) bool) string {
	if !exists(base) {
		return base
	}
	for i := 2; i < 10000; i++ {
		candidate := fmt.Sprintf("%s-%d", base, i)
		if !exists(candidate) {
			return candidate
		}
	}
	return fmt.Sprintf("%s-%d", base, time.Now().UnixNano())
}

func (s *Store) SetMeta(fn func(*Board) error) (*Board, error) {
	return s.Update(fn)
}

func (s *Store) appendEvent(kind, cardID string, data map[string]any) {
	entry := map[string]any{
		"time":    nowRFC3339(),
		"type":    kind,
		"card_id": cardID,
	}
	if data != nil {
		entry["data"] = data
	}
	line, err := json.Marshal(entry)
	if err != nil {
		return
	}
	f, err := os.OpenFile(filepath.Join(s.StateDir(), "events.jsonl"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	_, _ = f.Write(append(line, '\n'))
	_ = f.Close()
}

func findColumn(b *Board, id string) (Column, bool) {
	for _, col := range b.Columns {
		if col.ID == id {
			return col, true
		}
	}
	return Column{}, false
}

func cardIndex(b *Board, id string) int {
	for i := range b.Cards {
		if b.Cards[i].ID == id {
			return i
		}
	}
	return -1
}

func countColumn(b *Board, column string) int {
	n := 0
	for i := range b.Cards {
		if b.Cards[i].Column == column {
			n++
		}
	}
	return n
}

func columnIDs(b *Board, column, exclude string) []string {
	type positioned struct {
		id   string
		pos  int
		time string
	}
	var items []positioned
	for i := range b.Cards {
		if b.Cards[i].Column == column && b.Cards[i].ID != exclude {
			items = append(items, positioned{b.Cards[i].ID, b.Cards[i].Position, b.Cards[i].CreatedAt})
		}
	}
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].pos != items[j].pos {
			return items[i].pos < items[j].pos
		}
		return items[i].time < items[j].time
	})
	ids := make([]string, len(items))
	for i := range items {
		ids[i] = items[i].id
	}
	return ids
}

func renumberColumn(b *Board, column string) {
	renumberOrder(b, column, columnIDs(b, column, ""))
}

func renumberOrder(b *Board, column string, order []string) {
	pos := make(map[string]int, len(order))
	for i, id := range order {
		pos[id] = i
	}
	for i := range b.Cards {
		if b.Cards[i].Column != column {
			continue
		}
		if p, ok := pos[b.Cards[i].ID]; ok {
			b.Cards[i].Position = p
		}
	}
}

func insertString(items []string, index int, value string) []string {
	if index < 0 {
		index = 0
	}
	if index > len(items) {
		index = len(items)
	}
	items = append(items, "")
	copy(items[index+1:], items[index:])
	items[index] = value
	return items
}
