package sandbox

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// WorktreeProvider implements Tier 1 zero-ops per-(run_id, agent_id) isolation
// using cross-platform Git worktrees branched from workspace HEAD.
type WorktreeProvider struct {
	baseRoot string
	mu       sync.Mutex
}

// NewWorktreeProvider creates a Tier 1 Git worktree sandbox provider.
// If baseRoot is empty, sandboxes are created under os.TempDir()/mycelis-sandboxes.
func NewWorktreeProvider(baseRoot string) *WorktreeProvider {
	root := strings.TrimSpace(baseRoot)
	if root == "" {
		root = filepath.Join(os.TempDir(), "mycelis-sandboxes")
	}
	return &WorktreeProvider{baseRoot: filepath.Clean(root)}
}

// Tier returns TierWorktree.
func (p *WorktreeProvider) Tier() Tier { return TierWorktree }

// Create provisions an isolated Git worktree and branch for (run_id, agent_id).
func (p *WorktreeProvider) Create(ctx context.Context, rawSpec CreateSpec) (*Handle, error) {
	spec, err := NormalizeCreateSpec(rawSpec)
	if err != nil {
		return nil, err
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	if _, err := runGit(ctx, spec.WorkspaceDir, "rev-parse", "--is-inside-work-tree"); err != nil {
		return nil, fmt.Errorf("worktree create: workspace %q is not a git repository: %w", spec.WorkspaceDir, err)
	}

	handleID := fmt.Sprintf("wt-%s-%s", spec.RunID, spec.AgentID)
	branchName := fmt.Sprintf("mycelis-sandbox/%s/%s", spec.RunID, spec.AgentID)
	rootPath := filepath.Join(p.baseRoot, spec.RunID, spec.AgentID)

	if err := os.MkdirAll(filepath.Dir(rootPath), 0o750); err != nil {
		return nil, fmt.Errorf("worktree create: mkdir parent: %w", err)
	}
	// Clean any stale leftover directory for the same (run_id, agent_id) before recreating.
	_, _ = runGit(ctx, spec.WorkspaceDir, "worktree", "remove", "--force", rootPath)
	_, _ = runGit(ctx, spec.WorkspaceDir, "branch", "-D", branchName)
	_ = os.RemoveAll(rootPath)

	if _, err := runGit(ctx, spec.WorkspaceDir, "worktree", "add", "-b", branchName, rootPath, spec.BaseRef); err != nil {
		return nil, fmt.Errorf("worktree create: git worktree add failed: %w", err)
	}

	return &Handle{
		ID:           handleID,
		RunID:        spec.RunID,
		AgentID:      spec.AgentID,
		Tier:         TierWorktree,
		WorkspaceDir: spec.WorkspaceDir,
		RootPath:     rootPath,
		BranchName:   branchName,
		CreatedAt:    time.Now().UTC(),
	}, nil
}

// Diff inspects modified, added, and deleted files inside the ephemeral worktree
// without mutating the primary workspace.
func (p *WorktreeProvider) Diff(ctx context.Context, handle *Handle) (*DiffSummary, error) {
	if handle == nil || strings.TrimSpace(handle.RootPath) == "" {
		return nil, fmt.Errorf("%w: sandbox handle is required", ErrInvalidSandboxSpec)
	}

	statusOut, err := runGit(ctx, handle.RootPath, "status", "--porcelain")
	if err != nil {
		return nil, fmt.Errorf("worktree diff: git status failed: %w", err)
	}
	files := parsePorcelainFiles(statusOut)

	diffOut, err := runGit(ctx, handle.RootPath, "diff", "HEAD")
	if err != nil {
		return nil, fmt.Errorf("worktree diff: git diff failed: %w", err)
	}

	return &DiffSummary{
		HandleID:     handle.ID,
		RunID:        handle.RunID,
		AgentID:      handle.AgentID,
		FilesChanged: files,
		UnifiedDiff:  strings.TrimSpace(diffOut),
		HasChanges:   len(files) > 0,
	}, nil
}

// Promote commits approved worktree changes and merges them atomically into the
// main workspace. Fails closed unless approvedBy is provided.
func (p *WorktreeProvider) Promote(ctx context.Context, handle *Handle, approvedBy string) (*PromotionManifest, error) {
	if handle == nil || strings.TrimSpace(handle.RootPath) == "" {
		return nil, fmt.Errorf("%w: sandbox handle is required", ErrInvalidSandboxSpec)
	}
	approver := strings.TrimSpace(approvedBy)
	if approver == "" {
		return nil, ErrApprovalRequired
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	diff, err := p.Diff(ctx, handle)
	if err != nil {
		return nil, err
	}
	manifest := &PromotionManifest{
		HandleID:      handle.ID,
		RunID:         handle.RunID,
		AgentID:       handle.AgentID,
		ApprovedBy:    approver,
		TargetDir:     handle.WorkspaceDir,
		PromotedFiles: diff.FilesChanged,
		PromotedAt:    time.Now().UTC(),
	}
	if !diff.HasChanges {
		handle.Promoted = true
		return manifest, nil
	}

	if _, err := runGit(ctx, handle.RootPath, "add", "-A"); err != nil {
		return nil, fmt.Errorf("worktree promote: git add failed: %w", err)
	}
	commitMsg := fmt.Sprintf("sandbox(%s/%s): promote approved artifacts (approved_by=%s)", handle.RunID, handle.AgentID, approver)
	if _, err := runGit(ctx, handle.RootPath,
		"-c", "user.name=Mycelis Sandbox",
		"-c", "user.email=sandbox@mycelis.local",
		"commit", "-m", commitMsg,
	); err != nil {
		return nil, fmt.Errorf("worktree promote: git commit failed: %w", err)
	}
	if _, err := runGit(ctx, handle.WorkspaceDir,
		"-c", "user.name=Mycelis Sandbox",
		"-c", "user.email=sandbox@mycelis.local",
		"merge", "--no-ff", "-m", commitMsg, handle.BranchName,
	); err != nil {
		_, _ = runGit(ctx, handle.WorkspaceDir, "merge", "--abort")
		return nil, fmt.Errorf("worktree promote: atomic merge failed (aborted): %w", err)
	}

	handle.Promoted = true
	return manifest, nil
}

// Destroy removes the ephemeral Git worktree, prunes worktree metadata, and
// deletes the temporary sandbox branch.
func (p *WorktreeProvider) Destroy(ctx context.Context, handle *Handle) error {
	if handle == nil {
		return nil
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	if handle.WorkspaceDir != "" && handle.RootPath != "" {
		_, _ = runGit(ctx, handle.WorkspaceDir, "worktree", "remove", "--force", handle.RootPath)
		_, _ = runGit(ctx, handle.WorkspaceDir, "worktree", "prune")
	}
	if handle.WorkspaceDir != "" && handle.BranchName != "" {
		_, _ = runGit(ctx, handle.WorkspaceDir, "branch", "-D", handle.BranchName)
	}
	if handle.RootPath != "" {
		_ = os.RemoveAll(handle.RootPath)
	}
	return nil
}

func runGit(ctx context.Context, dir string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = dir
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("git %s: %w (%s)", strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return stdout.String(), nil
}

func parsePorcelainFiles(porcelain string) []string {
	lines := strings.Split(strings.TrimRight(porcelain, "\r\n"), "\n")
	seen := make(map[string]struct{})
	files := make([]string, 0, len(lines))
	for _, line := range lines {
		if len(line) < 4 {
			continue
		}
		pathPart := strings.TrimSpace(line[3:])
		if idx := strings.LastIndex(pathPart, " -> "); idx >= 0 {
			pathPart = strings.TrimSpace(pathPart[idx+4:])
		}
		if pathPart != "" {
			if _, ok := seen[pathPart]; !ok {
				seen[pathPart] = struct{}{}
				files = append(files, filepath.ToSlash(pathPart))
			}
		}
	}
	sort.Strings(files)
	return files
}
