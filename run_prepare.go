package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/peggco/pegg/pkg/plugin/hooks"
)

func (s *Service) prepareRun(ctx context.Context, card *Card, repo string) (*RunContext, error) {
	if card == nil {
		return nil, nil
	}
	base := s.settings.BaseBranch
	initial := RunContext{
		Kind:  "repo",
		Path:  repo,
		Base:  base,
		Label: "repository",
	}
	prepared := false
	if card.Context != nil && strings.TrimSpace(card.Context.Path) != "" {
		copy := *card.Context
		if strings.TrimSpace(copy.Kind) == "" {
			if strings.TrimSpace(copy.Branch) != "" {
				copy.Kind = "worktree"
			} else {
				copy.Kind = "repo"
			}
		}
		initial = copy
		prepared = copy.Kind != "repo"
	}
	if s.hookRunner == nil {
		if prepared {
			return &initial, nil
		}
		return nil, nil
	}
	req := RunPrepare{
		Card:                  *card,
		Repo:                  repo,
		BaseBranch:            s.settings.BaseBranch,
		ChangeRequestProvider: s.resolveChangeRequestProvider(ctx, card),
		Context:               initial,
		Prepared:              prepared,
	}
	outcome, err := s.hookRunner.FilterInto(ctx, HookRunPrepare, req, &req)
	if err != nil {
		if errors.Is(err, hooks.ErrNoHandler) || errors.Is(err, hooks.ErrNoHostDispatcher) {
			if prepared {
				return &initial, nil
			}
			return nil, nil
		}
		return nil, err
	}
	if len(outcome.Errors) > 0 {
		return nil, errors.New(strings.Join(outcome.Errors, "; "))
	}
	if prepared && strings.TrimSpace(req.Context.Path) != initial.Path {
		merged := initial
		if len(req.Context.Env) > 0 {
			merged.Env = req.Context.Env
		}
		if len(req.Context.Meta) > 0 {
			merged.Meta = req.Context.Meta
		}
		req.Context = merged
	}
	if strings.TrimSpace(req.Context.Path) == "" {
		req.Context.Path = repo
	}
	if strings.TrimSpace(req.Context.Kind) == "" {
		req.Context.Kind = "repo"
	}
	if _, err := os.Stat(req.Context.Path); err != nil {
		return nil, fmt.Errorf("run context path %s: %w", req.Context.Path, err)
	}
	return &req.Context, nil
}
