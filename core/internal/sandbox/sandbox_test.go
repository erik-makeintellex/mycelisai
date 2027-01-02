package sandbox

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func initTempGitRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	ctx := context.Background()
	if _, err := runGit(ctx, dir, "init", "-b", "main"); err != nil {
		// Fallback for older git without -b
		if _, err2 := runGit(ctx, dir, "init"); err2 != nil {
			t.Fatalf("git init: %v / %v", err, err2)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("# Workspace\n"), 0o644); err != nil {
		t.Fatalf("write seed file: %v", err)
	}
	if _, err := runGit(ctx, dir, "add", "README.md"); err != nil {
		t.Fatalf("git add: %v", err)
	}
	if _, err := runGit(ctx, dir, "-c", "user.name=Test", "-c", "user.email=test@mycelis.local", "commit", "-m", "init"); err != nil {
		t.Fatalf("git commit: %v", err)
	}
	return dir
}

func TestWorktreeProvider_ConcurrentIsolationDiffPromoteAndDestroy(t *testing.T) {
	ctx := context.Background()
	repoDir := initTempGitRepo(t)
	provider := NewWorktreeProvider(t.TempDir())

	sbxA, err := provider.Create(ctx, CreateSpec{RunID: "run-100", AgentID: "coder-a", WorkspaceDir: repoDir})
	if err != nil {
		t.Fatalf("create sandbox A: %v", err)
	}
	sbxB, err := provider.Create(ctx, CreateSpec{RunID: "run-100", AgentID: "coder-b", WorkspaceDir: repoDir})
	if err != nil {
		t.Fatalf("create sandbox B: %v", err)
	}
	t.Cleanup(func() {
		_ = provider.Destroy(ctx, sbxA)
		_ = provider.Destroy(ctx, sbxB)
	})

	if err := os.WriteFile(filepath.Join(sbxA.RootPath, "alpha.txt"), []byte("from agent A\n"), 0o644); err != nil {
		t.Fatalf("write alpha.txt: %v", err)
	}
	if err := os.WriteFile(filepath.Join(sbxB.RootPath, "beta.txt"), []byte("from agent B\n"), 0o644); err != nil {
		t.Fatalf("write beta.txt: %v", err)
	}

	// Main workspace must stay isolated prior to promotion.
	if _, err := os.Stat(filepath.Join(repoDir, "alpha.txt")); !os.IsNotExist(err) {
		t.Fatalf("expected alpha.txt not to leak into main workspace before promotion")
	}

	// Unapproved promotion must fail closed.
	if _, err := provider.Promote(ctx, sbxA, ""); !errors.Is(err, ErrApprovalRequired) {
		t.Fatalf("expected ErrApprovalRequired without approver, got %v", err)
	}

	diffA, err := provider.Diff(ctx, sbxA)
	if err != nil || !diffA.HasChanges || len(diffA.FilesChanged) != 1 || diffA.FilesChanged[0] != "alpha.txt" {
		t.Fatalf("unexpected diffA: %+v err=%v", diffA, err)
	}

	manifestA, err := provider.Promote(ctx, sbxA, "operator-erik")
	if err != nil {
		t.Fatalf("promote sandbox A: %v", err)
	}
	if manifestA.ApprovedBy != "operator-erik" || len(manifestA.PromotedFiles) != 1 {
		t.Fatalf("unexpected manifestA: %+v", manifestA)
	}
	if _, err := os.Stat(filepath.Join(repoDir, "alpha.txt")); err != nil {
		t.Fatalf("expected alpha.txt promoted to main workspace: %v", err)
	}

	// Destroy cleans up worktree directory and branch.
	if err := provider.Destroy(ctx, sbxA); err != nil {
		t.Fatalf("destroy sandbox A: %v", err)
	}
	if _, err := os.Stat(sbxA.RootPath); !os.IsNotExist(err) {
		t.Fatalf("expected worktree root removed after destroy")
	}
}

func TestContainerProvider_EnforcesEgressResourceCapsAndApproval(t *testing.T) {
	ctx := context.Background()
	wsDir := t.TempDir()
	stageRoot := t.TempDir()

	var capturedArgs []string
	provider := NewContainerProvider(ContainerConfig{
		Binary:   "docker",
		Runtime:  "runsc",
		Image:    "alpine:latest",
		BaseRoot: stageRoot,
		Runner: func(_ context.Context, _ string, args ...string) (string, error) {
			capturedArgs = append([]string(nil), args...)
			return "cid-12345", nil
		},
	})

	// LOCAL boundary with AllowEgress=true must fail closed.
	if _, err := provider.Create(ctx, CreateSpec{
		RunID:        "run-200",
		AgentID:      "runner",
		WorkspaceDir: wsDir,
		Limits:       ResourceLimits{EgressPolicy: BoundaryLocal, AllowEgress: true},
	}); !errors.Is(err, ErrBoundaryViolation) {
		t.Fatalf("expected ErrBoundaryViolation on LOCAL egress attempt, got %v", err)
	}

	// LEAVES_ORG without explicit AllowEgress must fail closed.
	if _, err := provider.Create(ctx, CreateSpec{
		RunID:        "run-200",
		AgentID:      "runner",
		WorkspaceDir: wsDir,
		Limits:       ResourceLimits{EgressPolicy: BoundaryLeavesOrg, AllowEgress: false},
	}); !errors.Is(err, ErrBoundaryViolation) {
		t.Fatalf("expected ErrBoundaryViolation on unauthorized LEAVES_ORG, got %v", err)
	}

	handle, err := provider.Create(ctx, CreateSpec{
		RunID:        "run-200",
		AgentID:      "runner",
		WorkspaceDir: wsDir,
		Limits: ResourceLimits{
			CPUQuotaCores: 0.5,
			MemoryLimitMB: 256,
			EgressPolicy:  BoundaryLocal,
		},
	})
	if err != nil {
		t.Fatalf("create container sandbox: %v", err)
	}
	joined := strings.Join(capturedArgs, " ")
	for _, flag := range []string{"--network none", "--read-only", "--cap-drop=ALL", "--cpus 0.50", "--memory 256m", "--runtime runsc"} {
		if !strings.Contains(joined, flag) {
			t.Fatalf("expected hardened flag %q in container args: %s", flag, joined)
		}
	}

	// Stage output and enforce approval + promotion.
	if err := os.WriteFile(filepath.Join(handle.RootPath, "report.md"), []byte("sandbox output"), 0o644); err != nil {
		t.Fatalf("write staged output: %v", err)
	}
	if _, err := provider.Promote(ctx, handle, ""); !errors.Is(err, ErrApprovalRequired) {
		t.Fatalf("expected ErrApprovalRequired without approval, got %v", err)
	}
	manifest, err := provider.Promote(ctx, handle, "admin")
	if err != nil || len(manifest.PromotedFiles) != 1 {
		t.Fatalf("promote container sandbox: manifest=%+v err=%v", manifest, err)
	}
	if _, err := os.Stat(filepath.Join(wsDir, "report.md")); err != nil {
		t.Fatalf("expected report.md promoted into workspace: %v", err)
	}
}

func TestValidateScopeID_RejectsTraversal(t *testing.T) {
	if _, err := ValidateScopeID("run_id", "../escape"); !errors.Is(err, ErrInvalidSandboxSpec) {
		t.Fatalf("expected traversal rejection, got %v", err)
	}
	if _, err := ValidateScopeID("agent_id", "bad/slash"); !errors.Is(err, ErrInvalidSandboxSpec) {
		t.Fatalf("expected slash rejection, got %v", err)
	}
}
