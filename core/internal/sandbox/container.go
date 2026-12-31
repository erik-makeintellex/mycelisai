package sandbox

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// CommandRunner executes container runtime commands (docker/nerdctl).
type CommandRunner func(ctx context.Context, name string, args ...string) (string, error)

// ContainerConfig configures the Tier 2 rootless container / gVisor provider.
type ContainerConfig struct {
	Binary     string        // default: "docker"
	Runtime    string        // optional OCI runtime, e.g. "runsc" (gVisor)
	Image      string        // default: "alpine:latest"
	BaseRoot   string        // host staging dir for per-run ephemeral output
	Runner     CommandRunner // optional test seam
}

// ContainerProvider implements Tier 2 untrusted execution sandboxes with
// CPU/memory/PID caps and LOCAL/LEAVES_ORG egress enforcement.
type ContainerProvider struct {
	cfg ContainerConfig
}

// NewContainerProvider builds a Tier 2 container sandbox provider.
func NewContainerProvider(cfg ContainerConfig) *ContainerProvider {
	if strings.TrimSpace(cfg.Binary) == "" {
		cfg.Binary = "docker"
	}
	if strings.TrimSpace(cfg.Image) == "" {
		cfg.Image = "alpine:latest"
	}
	if strings.TrimSpace(cfg.BaseRoot) == "" {
		cfg.BaseRoot = filepath.Join(os.TempDir(), "mycelis-container-sandboxes")
	}
	if cfg.Runner == nil {
		cfg.Runner = defaultExecRunner
	}
	return &ContainerProvider{cfg: cfg}
}

// Tier returns TierContainer.
func (p *ContainerProvider) Tier() Tier { return TierContainer }

// BuildRunArgs constructs hardened container arguments enforcing resource caps
// and LOCAL vs LEAVES_ORG egress rules.
func (p *ContainerProvider) BuildRunArgs(spec CreateSpec, containerName, stageDir string) ([]string, error) {
	policy := spec.Limits.EgressPolicy
	if policy == "" {
		policy = BoundaryLocal
	}
	networkMode := "none"
	switch policy {
	case BoundaryLocal:
		if spec.Limits.AllowEgress {
			return nil, fmt.Errorf("%w: LOCAL boundary forbids outbound egress", ErrBoundaryViolation)
		}
		networkMode = "none"
	case BoundaryLeavesOrg:
		if !spec.Limits.AllowEgress {
			return nil, fmt.Errorf("%w: LEAVES_ORG egress requires explicit AllowEgress authorization", ErrBoundaryViolation)
		}
		networkMode = "bridge"
	default:
		return nil, fmt.Errorf("%w: unsupported egress policy %q", ErrBoundaryViolation, policy)
	}

	cpus := spec.Limits.CPUQuotaCores
	if cpus <= 0 {
		cpus = 1.0
	}
	memMB := spec.Limits.MemoryLimitMB
	if memMB <= 0 {
		memMB = 512
	}
	pids := spec.Limits.PidsLimit
	if pids <= 0 {
		pids = 128
	}

	args := []string{
		"run", "-d", "--rm",
		"--name", containerName,
		"--network", networkMode,
		"--read-only",
		"--cap-drop=ALL",
		"--security-opt=no-new-privileges:true",
		"--cpus", fmt.Sprintf("%.2f", cpus),
		"--memory", fmt.Sprintf("%dm", memMB),
		"--pids-limit", fmt.Sprintf("%d", pids),
		"-v", fmt.Sprintf("%s:/workspace:rw", stageDir),
		"-w", "/workspace",
	}
	if rt := strings.TrimSpace(p.cfg.Runtime); rt != "" {
		args = append(args, "--runtime", rt)
	}
	args = append(args, p.cfg.Image, "sleep", "infinity")
	return args, nil
}

// Create provisions a rootless container sandbox bound to a dedicated staging directory.
func (p *ContainerProvider) Create(ctx context.Context, rawSpec CreateSpec) (*Handle, error) {
	spec, err := NormalizeCreateSpec(rawSpec)
	if err != nil {
		return nil, err
	}

	stageDir := filepath.Join(p.cfg.BaseRoot, spec.RunID, spec.AgentID)
	if err := os.MkdirAll(stageDir, 0o750); err != nil {
		return nil, fmt.Errorf("container create: mkdir staging dir: %w", err)
	}
	containerName := fmt.Sprintf("mycelis-sbx-%s-%s", spec.RunID, spec.AgentID)
	args, err := p.BuildRunArgs(spec, containerName, stageDir)
	if err != nil {
		return nil, err
	}

	out, err := p.cfg.Runner(ctx, p.cfg.Binary, args...)
	if err != nil {
		return nil, fmt.Errorf("container create: %w", err)
	}
	containerID := strings.TrimSpace(out)
	if containerID == "" {
		containerID = containerName
	}

	return &Handle{
		ID:           containerName,
		RunID:        spec.RunID,
		AgentID:      spec.AgentID,
		Tier:         TierContainer,
		WorkspaceDir: spec.WorkspaceDir,
		RootPath:     stageDir,
		ContainerID:  containerID,
		CreatedAt:    time.Now().UTC(),
	}, nil
}

// Diff lists files produced inside the container's ephemeral staging directory.
func (p *ContainerProvider) Diff(_ context.Context, handle *Handle) (*DiffSummary, error) {
	if handle == nil || strings.TrimSpace(handle.RootPath) == "" {
		return nil, fmt.Errorf("%w: sandbox handle is required", ErrInvalidSandboxSpec)
	}
	files, err := listRelativeFiles(handle.RootPath)
	if err != nil {
		return nil, err
	}
	return &DiffSummary{
		HandleID:     handle.ID,
		RunID:        handle.RunID,
		AgentID:      handle.AgentID,
		FilesChanged: files,
		HasChanges:   len(files) > 0,
	}, nil
}

// Promote copies approved staged files into the target workspace, rejecting
// symlinks or path traversal outside the workspace boundary.
func (p *ContainerProvider) Promote(ctx context.Context, handle *Handle, approvedBy string) (*PromotionManifest, error) {
	if handle == nil || strings.TrimSpace(handle.RootPath) == "" {
		return nil, fmt.Errorf("%w: sandbox handle is required", ErrInvalidSandboxSpec)
	}
	approver := strings.TrimSpace(approvedBy)
	if approver == "" {
		return nil, ErrApprovalRequired
	}
	files, err := listRelativeFiles(handle.RootPath)
	if err != nil {
		return nil, err
	}
	for _, rel := range files {
		src := filepath.Join(handle.RootPath, filepath.FromSlash(rel))
		info, lerr := os.Lstat(src)
		if lerr != nil {
			return nil, lerr
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return nil, fmt.Errorf("%w: symlink promotion blocked (%s)", ErrBoundaryViolation, rel)
		}
		dst := filepath.Join(handle.WorkspaceDir, filepath.FromSlash(rel))
		if !strings.HasPrefix(filepath.Clean(dst), filepath.Clean(handle.WorkspaceDir)+string(os.PathSeparator)) {
			return nil, fmt.Errorf("%w: target path escapes workspace (%s)", ErrBoundaryViolation, rel)
		}
		if err := copyFileAtomic(src, dst, info.Mode()); err != nil {
			return nil, err
		}
	}
	handle.Promoted = true
	return &PromotionManifest{
		HandleID:      handle.ID,
		RunID:         handle.RunID,
		AgentID:       handle.AgentID,
		ApprovedBy:    approver,
		TargetDir:     handle.WorkspaceDir,
		PromotedFiles: files,
		PromotedAt:    time.Now().UTC(),
	}, nil
}

// Destroy stops/removes the container and cleans its ephemeral staging dir.
func (p *ContainerProvider) Destroy(ctx context.Context, handle *Handle) error {
	if handle == nil {
		return nil
	}
	if handle.ContainerID != "" {
		_, _ = p.cfg.Runner(ctx, p.cfg.Binary, "rm", "-f", handle.ContainerID)
	}
	if handle.RootPath != "" {
		_ = os.RemoveAll(handle.RootPath)
	}
	return nil
}

func defaultExecRunner(ctx context.Context, name string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("%s %s: %w (%s)", name, strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return stdout.String(), nil
}

func listRelativeFiles(root string) ([]string, error) {
	var files []string
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		files = append(files, filepath.ToSlash(rel))
		return nil
	})
	sort.Strings(files)
	return files, err
}

func copyFileAtomic(src, dst string, mode os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o750); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode.Perm())
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		return err
	}
	return out.Close()
}
