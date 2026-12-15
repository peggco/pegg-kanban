package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/peggco/pegg/pkg/plugin/hooks"
)

const maxWorkflowDepth = 12

func (s *Service) repoRoot(board *Board) string {
	return resolveRepoRoot(s.settings, board)
}

func (s *Service) afterCardEntered(cardID, fromColumn string, depth int) {
	if depth > maxWorkflowDepth {
		s.appendErrorActivity(cardID, "workflow stopped: maximum handoff depth reached")
		return
	}
	card, err := s.store.Card(cardID)
	if err != nil {
		return
	}
	board, err := s.store.Load()
	if err != nil {
		return
	}
	col, ok := findColumn(board, card.Column)
	if !ok {
		return
	}
	if col.Worktree {
		need := card.Context == nil || card.Context.Kind != "worktree" || strings.TrimSpace(card.Context.Path) == ""
		if !need {
			if fi, err := os.Stat(card.Context.Path); err != nil || !fi.IsDir() {
				need = true
			}
		}
		if need {
			if err := s.ensureWorktreeForCard(cardID); err != nil {
				log.Printf("kanban: worktree for %s: %v", cardID, err)
			}
			if reloaded, err := s.store.Card(cardID); err == nil {
				card = reloaded
			}
		}
	}
	if col.Merge {
		go s.mergeCard(cardID, depth)
		return
	}
	if !columnAutoRuns(board, col, s.settings) {
		return
	}
	if s.runner.IsRunning(cardID) {
		return
	}
	agent := s.runner.resolveAgent(board, *card)
	_, _, _ = s.store.AppendActivity(cardID, Activity{
		Kind:      ActivityHandoff,
		Author:    "system",
		AgentID:   agent.ID,
		AgentName: agent.Name,
		Text:      fmt.Sprintf("Handed to %s and started a run", agent.Name),
	})
	if err := s.runner.Trigger(cardID); err != nil {
		s.appendErrorActivity(cardID, "trigger agent: "+err.Error())
	}
}

func (s *Service) moveCardWorkflow(cardID, target string, depth int) error {
	if depth > maxWorkflowDepth {
		s.appendErrorActivity(cardID, "workflow stopped: maximum handoff depth reached")
		return fmt.Errorf("workflow depth exceeded")
	}
	card, err := s.store.Card(cardID)
	if err != nil {
		return err
	}
	board, err := s.store.Load()
	if err != nil {
		return err
	}
	if _, ok := findColumn(board, target); !ok {
		s.appendErrorActivity(cardID, "handoff target column not found: "+target)
		return fmt.Errorf("%w: %s", ErrColumnNotFound, target)
	}
	if target == card.Column {
		return nil
	}
	from := card.Column
	if _, _, err := s.store.Move(cardID, target, -1); err != nil {
		return err
	}
	if updated, err := s.store.Card(cardID); err == nil {
		s.broadcastCard(updated)
	}
	s.afterCardEntered(cardID, from, depth)
	return nil
}

func (s *Service) ensureWorktreeIfNeeded(cardID string) {
	card, err := s.store.Card(cardID)
	if err != nil {
		return
	}
	board, err := s.store.Load()
	if err != nil {
		return
	}
	col, ok := findColumn(board, card.Column)
	if !ok || !col.Worktree {
		return
	}
	if card.Context != nil && card.Context.Kind == "worktree" && strings.TrimSpace(card.Context.Path) != "" {
		if fi, err := os.Stat(card.Context.Path); err == nil && fi.IsDir() {
			return
		}
	}
	if err := s.ensureWorktreeForCard(cardID); err != nil {
		log.Printf("kanban: worktree for %s: %v", cardID, err)
	}
}

func (s *Service) ensureWorktreeForCard(cardID string) error {
	card, err := s.store.Card(cardID)
	if err != nil {
		return err
	}
	board, err := s.store.Load()
	if err != nil {
		return err
	}
	repo := s.repoRoot(board)
	ctx, created, err := ensureCardWorktree(repo, card, s.settings.BaseBranch, s.settings.WorktreeRoot)
	if err != nil {
		msg := redactSecrets(err.Error())
		_, _ = s.store.Update(func(b *Board) error {
			idx := cardIndex(b, cardID)
			if idx < 0 {
				return nil
			}
			appendActivity(&b.Cards[idx], Activity{
				Kind:   ActivityWorktree,
				Author: "system",
				Status: MergeFailed,
				Error:  msg,
				Text:   "Could not open worktree: " + msg,
			})
			b.Cards[idx].UpdatedAt = nowRFC3339()
			return nil
		})
		return err
	}
	text := "Reusing worktree " + ctx.Path + " (" + ctx.Branch + ")"
	if created {
		text = "Opened worktree " + ctx.Path + " (" + ctx.Branch + ")"
	}
	_, _ = s.store.Update(func(b *Board) error {
		idx := cardIndex(b, cardID)
		if idx < 0 {
			return nil
		}
		card := &b.Cards[idx]
		card.Context = ctx
		card.Worktree = nil
		card.UpdatedAt = nowRFC3339()
		appendActivity(card, Activity{
			Kind:   ActivityWorktree,
			Author: "system",
			Status: MergeSucceeded,
			Branch: ctx.Branch,
			Text:   text,
		})
		return nil
	})
	return nil
}

func (s *Service) mergeCard(cardID string, depth int) {
	card, err := s.store.Card(cardID)
	if err != nil {
		return
	}
	if card.Merge.Status == MergeRunning {
		return
	}
	board, err := s.store.Load()
	if err != nil {
		return
	}
	col, ok := findColumn(board, card.Column)
	if !ok || !col.Merge {
		return
	}
	repo := s.repoRoot(board)
	var ctx *RunContext
	if card.Context != nil && card.Context.Kind == "worktree" {
		copy := *card.Context
		ctx = &copy
	}
	branch := ""
	base := ""
	if ctx != nil {
		branch = strings.TrimSpace(ctx.Branch)
		base = resolveBaseBranch(repo, firstNonEmpty(ctx.Base, s.settings.BaseBranch))
	} else {
		base = resolveBaseBranch(repo, s.settings.BaseBranch)
	}
	started := nowRFC3339()
	actID := newActivityID()
	alreadyRunning := false
	_, _ = s.store.Update(func(b *Board) error {
		idx := cardIndex(b, cardID)
		if idx < 0 {
			return nil
		}
		c := &b.Cards[idx]
		if c.Merge.Status == MergeRunning {
			alreadyRunning = true
			return nil
		}
		c.Merge = MergeState{
			Status:    MergeRunning,
			Branch:    branch,
			Base:      base,
			StartedAt: started,
		}
		c.UpdatedAt = started
		text := "Merging " + branch + " into " + base
		if branch == "" {
			text = "Preparing merge"
		}
		appendActivity(c, Activity{
			ID:        actID,
			Kind:      ActivityMerge,
			Author:    "system",
			Status:    MergeRunning,
			Branch:    branch,
			Text:      text,
			CreatedAt: started,
		})
		return nil
	})
	if alreadyRunning {
		return
	}

	fail := func(message string) {
		message = redactSecrets(message)
		finished := nowRFC3339()
		_, _ = s.store.Update(func(b *Board) error {
			idx := cardIndex(b, cardID)
			if idx < 0 {
				return nil
			}
			c := &b.Cards[idx]
			c.Merge.Status = MergeFailed
			c.Merge.Error = message
			c.Merge.FinishedAt = finished
			c.UpdatedAt = finished
			if !updateActivityByID(c, actID, func(a *Activity) {
				a.Status = MergeFailed
				a.Error = message
				a.Text = "Merge failed: " + message
				a.UpdatedAt = finished
			}) {
				appendActivity(c, Activity{
					Kind:   ActivityMerge,
					Author: "system",
					Status: MergeFailed,
					Error:  message,
					Text:   "Merge failed: " + message,
				})
			}
			return nil
		})
		if updated, err := s.store.Card(cardID); err == nil {
			s.broadcastCard(updated)
		}
		log.Printf("kanban: merge %s: %s", cardID, message)
	}

	if branch == "" {
		fail("card has no worktree branch to merge")
		return
	}
	if card.Run.Status == RunRunning || card.Run.Status == RunQueued {
		fail("agent run is still active")
		return
	}
	if card.Run.Status == RunFailed {
		fail("latest agent run failed; retry the card before merging")
		return
	}

	merged := false
	commit := ""
	message := ""
	if s.settings.AutoMergeMode == "provider" {
		handled := false
		if s.hookRunner != nil {
			timeout := time.Duration(s.settings.HooksTimeout) * time.Second
			if timeout <= 0 {
				timeout = 90 * time.Second
			}
			hookCtx, cancel := context.WithTimeout(context.Background(), timeout)
			req := CardMerge{
				Card:                  *card,
				Context:               ctx,
				Repo:                  repo,
				BaseBranch:            base,
				Branch:                branch,
				ChangeRequestProvider: s.resolveChangeRequestProvider(hookCtx, card),
			}
			outcome, err := s.hookRunner.FilterInto(hookCtx, HookCardMerge, req, &req)
			cancel()
			if err != nil && !errors.Is(err, hooks.ErrNoHandler) && !errors.Is(err, hooks.ErrNoHostDispatcher) {
				fail("provider merge: " + err.Error())
				return
			}
			if err == nil {
				if len(outcome.Errors) > 0 {
					fail("provider merge: " + strings.Join(outcome.Errors, "; "))
					return
				}
				if req.Handled {
					handled = true
					if !req.Merged {
						msg := strings.TrimSpace(req.Message)
						if msg == "" {
							msg = "provider merge failed"
						}
						fail(msg)
						return
					}
					merged = true
					commit = req.Commit
					message = req.Message
				}
			}
		}
		if !handled {
			fail("no provider handled merge for branch " + branch)
			return
		}
	} else {
		commit, err = mergeLocalBranch(repo, base, branch)
		if err != nil {
			fail(err.Error())
			return
		}
		merged = true
	}

	if !merged {
		fail("merge did not complete")
		return
	}
	cleanupErr := removeCardWorktree(repo, ctx, true)
	finished := nowRFC3339()
	text := fmt.Sprintf("Merged %s into %s", branch, base)
	if commit != "" {
		short := commit
		if len(short) > 7 {
			short = short[:7]
		}
		text += " (" + short + ")"
	}
	if message != "" {
		text += ": " + message
	}
	if cleanupErr != nil {
		text += " · cleanup warning: " + redactSecrets(cleanupErr.Error())
	}
	_, _ = s.store.Update(func(b *Board) error {
		idx := cardIndex(b, cardID)
		if idx < 0 {
			return nil
		}
		c := &b.Cards[idx]
		c.Merge = MergeState{
			Status:     MergeSucceeded,
			Branch:     branch,
			Base:       base,
			Commit:     commit,
			StartedAt:  started,
			FinishedAt: finished,
		}
		c.Context = nil
		c.Worktree = nil
		c.UpdatedAt = finished
		if !updateActivityByID(c, actID, func(a *Activity) {
			a.Status = MergeSucceeded
			a.Text = text
			a.Commit = commit
			a.UpdatedAt = finished
		}) {
			appendActivity(c, Activity{
				Kind:   ActivityMerge,
				Author: "system",
				Status: MergeSucceeded,
				Branch: branch,
				Commit: commit,
				Text:   text,
			})
		}
		return nil
	})
	if updated, err := s.store.Card(cardID); err == nil {
		s.broadcastCard(updated)
	}
	if col.OnSuccess != "" {
		if current, err := s.store.Card(cardID); err == nil && current.Column == col.ID {
			_ = s.moveCardWorkflow(cardID, col.OnSuccess, depth+1)
		}
	}
}

func (s *Service) handleRunSucceeded(cardID string) {
	card, err := s.store.Card(cardID)
	if err != nil {
		return
	}
	board, err := s.store.Load()
	if err != nil {
		return
	}
	col, ok := findColumn(board, card.Column)
	if !ok {
		return
	}
	workflowConfigured := false
	for _, c := range board.Columns {
		if c.OnSuccess != "" {
			workflowConfigured = true
			break
		}
	}
	if col.OnSuccess != "" {
		if col.OnSuccess != card.Column {
			if err := s.moveCardWorkflow(cardID, col.OnSuccess, 1); err != nil {
				log.Printf("kanban: handoff %s -> %s: %v", cardID, col.OnSuccess, err)
			}
		}
		return
	}
	if !workflowConfigured && s.settings.AutoMoveOnSuccess {
		target := s.settings.ReviewColumn
		if target != "" && target != card.Column {
			if _, ok := findColumn(board, target); ok {
				if err := s.moveCardWorkflow(cardID, target, 1); err != nil {
					log.Printf("kanban: auto-move %s -> %s: %v", cardID, target, err)
				}
			}
		}
	}
}

func (s *Service) appendErrorActivity(cardID, message string) {
	message = redactSecrets(strings.TrimSpace(message))
	if message == "" {
		return
	}
	_, _, _ = s.store.AppendActivity(cardID, Activity{
		Kind:   ActivityError,
		Author: "system",
		Status: MergeFailed,
		Error:  message,
		Text:   message,
	})
}
