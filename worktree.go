package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const defaultWorktreeRoot = ".pegg-worktrees"

func resolveRepoRoot(settings Settings, board *Board) string {
	if board != nil && strings.TrimSpace(board.Repo) != "" {
		if fi, err := os.Stat(board.Repo); err == nil && fi.IsDir() {
			if root, err := gitRepoRoot(board.Repo); err == nil {
				return root
			}
		}
	}
	if root, err := gitRepoRoot(settings.Workdir); err == nil {
		return root
	}
	return settings.Workdir
}

func worktreeRootPath(repo, configured string) string {
	root := strings.TrimSpace(configured)
	if root == "" {
		root = defaultWorktreeRoot
	}
	if root == "~" || strings.HasPrefix(root, "~/") {
		return expandHome(root)
	}
	if filepath.IsAbs(root) {
		return root
	}
	return filepath.Join(repo, root)
}

func cardWorktreeSlug(card Card) string {
	if key := strings.TrimSpace(cardDisplayKey(card)); key != "" {
		if slug := slugify(key, ""); slug != "" {
			return slug
		}
	}
	base := slugify(card.Title, "")
	if base == "" {
		base = slugify(card.ID, "card")
	}
	if len(base) > 48 {
		base = strings.TrimRight(base[:48], "-")
	}
	if card.Issue == nil && card.ID != "" {
		id := slugify(card.ID, "")
		if len(id) > 4 {
			id = id[len(id)-4:]
		}
		if id != "" && !strings.HasSuffix(base, "-"+id) {
			base = base + "-" + id
		}
	}
	return base
}

func resolveBaseBranch(repo, preferred string) string {
	candidates := []string{
		strings.TrimSpace(preferred),
		"main",
		"master",
	}
	if current, err := gitOutput(repo, "rev-parse", "--abbrev-ref", "HEAD"); err == nil {
		current = strings.TrimSpace(current)
		if current != "" && current != "HEAD" {
			candidates = append(candidates, current)
		}
	}
	for _, candidate := range candidates {
		if candidate == "" {
			continue
		}
		if _, err := gitOutput(repo, "rev-parse", "--verify", "--quiet", candidate+"^{commit}"); err == nil {
			return candidate
		}
	}
	return strings.TrimSpace(preferred)
}

func ensureCardWorktree(repo string, card *Card, base, root string) (*RunContext, bool, error) {
	if card == nil {
		return nil, false, fmt.Errorf("card is required")
	}
	if strings.TrimSpace(repo) == "" {
		return nil, false, fmt.Errorf("repository path is required")
	}
	if _, err := gitRepoRoot(repo); err != nil {
		return nil, false, fmt.Errorf("not a git repository: %s", repo)
	}
	if card.Context != nil && card.Context.Kind == "worktree" && strings.TrimSpace(card.Context.Path) != "" {
		path := card.Context.Path
		if fi, err := os.Stat(path); err == nil && fi.IsDir() {
			baseBranch := resolveBaseBranch(repo, firstNonEmpty(card.Context.Base, base))
			out := *card.Context
			if out.Base == "" {
				out.Base = baseBranch
			}
			if out.Label == "" {
				out.Label = out.Branch
			}
			return &out, false, nil
		}
	}
	slug := cardWorktreeSlug(*card)
	if slug == "" {
		slug = "card"
	}
	path := filepath.Join(worktreeRootPath(repo, root), slug)
	branch := "pegg/" + slug
	if card.Context != nil && strings.TrimSpace(card.Context.Branch) != "" {
		branch = card.Context.Branch
	}
	baseBranch := resolveBaseBranch(repo, firstNonEmpty(card.ContextBase(), base))
	if baseBranch == "" {
		return nil, false, fmt.Errorf("cannot resolve base branch")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, false, fmt.Errorf("create worktree root: %w", err)
	}
	if fi, err := os.Stat(path); err == nil && fi.IsDir() {
		if _, branchErr := gitOutput(repo, "rev-parse", "--verify", "--quiet", branch+"^{commit}"); branchErr == nil {
			ctx := &RunContext{Kind: "worktree", Path: path, Branch: branch, Base: baseBranch, Label: branch}
			return ctx, false, nil
		}
		return nil, false, fmt.Errorf("worktree path exists and is not a git worktree: %s", path)
	}
	if _, branchErr := gitOutput(repo, "rev-parse", "--verify", "--quiet", branch+"^{commit}"); branchErr == nil {
		if _, err := gitOutput(repo, "worktree", "add", path, branch); err != nil {
			return nil, false, fmt.Errorf("attach worktree: %w", err)
		}
	} else {
		if _, err := gitOutput(repo, "worktree", "add", "-b", branch, path, baseBranch); err != nil {
			return nil, false, fmt.Errorf("create worktree: %w", err)
		}
	}
	ctx := &RunContext{Kind: "worktree", Path: path, Branch: branch, Base: baseBranch, Label: branch}
	return ctx, true, nil
}

func (c *Card) ContextBase() string {
	if c == nil || c.Context == nil {
		return ""
	}
	return c.Context.Base
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func removeCardWorktree(repo string, ctx *RunContext, deleteBranch bool) error {
	if ctx == nil || strings.TrimSpace(ctx.Path) == "" {
		return nil
	}
	var firstErr error
	if _, err := os.Stat(ctx.Path); err == nil {
		if _, err := gitOutput(repo, "worktree", "remove", "--force", ctx.Path); err != nil {
			if rmErr := os.RemoveAll(ctx.Path); rmErr != nil {
				firstErr = fmt.Errorf("remove worktree: %w", err)
			}
		}
	}
	_, _ = gitOutput(repo, "worktree", "prune")
	if deleteBranch && strings.TrimSpace(ctx.Branch) != "" {
		if _, err := gitOutput(repo, "branch", "-D", ctx.Branch); err != nil && firstErr == nil {
			firstErr = fmt.Errorf("delete branch %s: %w", ctx.Branch, err)
		}
	}
	return firstErr
}

func gitDiffStat(repo, base, branch string) *DiffStat {
	base = strings.TrimSpace(base)
	branch = strings.TrimSpace(branch)
	if repo == "" || base == "" || branch == "" {
		return nil
	}
	out, err := gitOutput(repo, "diff", "--numstat", base+"..."+branch)
	if err != nil {
		out, err = gitOutput(repo, "diff", "--numstat", base+".."+branch)
		if err != nil {
			return nil
		}
	}
	stat := &DiffStat{}
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		fields := strings.Split(line, "\t")
		if len(fields) < 2 {
			continue
		}
		stat.Files++
		if additions, err := strconv.Atoi(fields[0]); err == nil {
			stat.Insertions += additions
		}
		if deletions, err := strconv.Atoi(fields[1]); err == nil {
			stat.Deletions += deletions
		}
	}
	if commitsOut, err := gitOutput(repo, "rev-list", "--count", base+".."+branch); err == nil {
		if n, err := strconv.Atoi(strings.TrimSpace(commitsOut)); err == nil {
			stat.Commits = n
		}
	}
	return stat
}

func mergeLocalBranch(repo, base, branch string) (string, error) {
	if strings.TrimSpace(repo) == "" || strings.TrimSpace(base) == "" || strings.TrimSpace(branch) == "" {
		return "", fmt.Errorf("repository, base branch and branch are required")
	}
	if base == branch {
		return "", fmt.Errorf("cannot merge branch %s into itself", branch)
	}
	if _, err := gitOutput(repo, "rev-parse", "--verify", "--quiet", base+"^{commit}"); err != nil {
		return "", fmt.Errorf("base branch %s not found", base)
	}
	if _, err := gitOutput(repo, "rev-parse", "--verify", "--quiet", branch+"^{commit}"); err != nil {
		return "", fmt.Errorf("branch %s not found", branch)
	}
	if status, err := gitOutput(repo, "status", "--porcelain", "--untracked-files=no"); err == nil && strings.TrimSpace(status) != "" {
		return "", fmt.Errorf("repository has uncommitted changes; commit or stash them before merging")
	}
	current, _ := gitOutput(repo, "rev-parse", "--abbrev-ref", "HEAD")
	current = strings.TrimSpace(current)
	if current != base {
		if _, err := gitOutput(repo, "checkout", base); err != nil {
			return "", fmt.Errorf("checkout base branch %s: %w", base, err)
		}
	}
	if _, err := gitOutput(repo, "merge", "--no-ff", "--no-edit", branch); err != nil {
		_, _ = gitOutput(repo, "merge", "--abort")
		return "", fmt.Errorf("merge %s into %s: %w", branch, base, err)
	}
	commit, _ := gitOutput(repo, "rev-parse", "HEAD")
	return strings.TrimSpace(commit), nil
}

func gitOutput(dir string, args ...string) (string, error) {
	return gitRun(dir, args...)
}
