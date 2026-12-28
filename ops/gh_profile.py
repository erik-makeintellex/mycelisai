from __future__ import annotations

import os
import re
import shlex
import shutil
import stat
import subprocess
from pathlib import Path

from invoke import Collection, task

DEFAULT_PROFILE = "mycelis"
PROFILE_NAME_RE = re.compile(r"^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$")
WRAPPER_SCRIPT = """#!/usr/bin/env bash
set -euo pipefail

if [ "$#" -lt 2 ]; then
  echo "Usage: gh-profile <profile-name> <gh-args...>" >&2
  exit 2
fi

profile="$1"
shift

if [[ ! "$profile" =~ ^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$ ]]; then
  echo "Invalid gh profile name: $profile" >&2
  exit 2
fi

profiles_root="${MYCELIS_GH_PROFILES_DIR:-${GH_PROFILES_DIR:-${HOME}/.config/gh-profiles}}"
config_dir="${profiles_root}/${profile}"
mkdir -p -m 700 "${config_dir}"
exec env GH_CONFIG_DIR="${config_dir}" gh "$@"
"""


def resolve_profile_name(profile: str = "") -> str:
    """Resolve and validate a named GitHub CLI profile."""
    raw = (
        (profile or "").strip()
        or os.environ.get("MYCELIS_GH_PROFILE", "").strip()
        or os.environ.get("GH_PROFILE", "").strip()
        or DEFAULT_PROFILE
    )
    if not PROFILE_NAME_RE.match(raw):
        raise SystemExit(
            f"Invalid GitHub profile name {raw!r}. "
            "Use 1-64 characters matching [A-Za-z0-9._-] starting with a letter or digit."
        )
    return raw


def profiles_root() -> Path:
    """Return the base directory holding isolated GH_CONFIG_DIR profiles."""
    configured = (
        os.environ.get("MYCELIS_GH_PROFILES_DIR", "").strip()
        or os.environ.get("GH_PROFILES_DIR", "").strip()
    )
    if configured:
        return Path(configured).expanduser().resolve()
    return (Path.home() / ".config" / "gh-profiles").resolve()


def profile_config_dir(profile: str = "") -> tuple[str, Path]:
    """Return the validated profile name and its isolated GH_CONFIG_DIR path."""
    name = resolve_profile_name(profile)
    return name, profiles_root() / name


def build_gh_env(profile: str = "") -> tuple[str, Path, dict[str, str]]:
    """Return a clean subprocess environment scoped strictly to the named gh profile."""
    name, config_dir = profile_config_dir(profile)
    env = dict(os.environ)
    env["GH_CONFIG_DIR"] = str(config_dir)
    return name, config_dir, env


def _ensure_profile_dir(config_dir: Path) -> None:
    config_dir.mkdir(parents=True, exist_ok=True)
    if os.name == "posix":
        config_dir.chmod(0o700)


def _run_gh(
    args: list[str],
    profile: str = "",
    ensure_dir: bool = False,
    check: bool = True,
) -> subprocess.CompletedProcess:
    gh_bin = shutil.which("gh")
    if not gh_bin:
        raise SystemExit("GitHub CLI ('gh') is not installed or not on PATH.")

    _name, config_dir, env = build_gh_env(profile)
    if ensure_dir:
        _ensure_profile_dir(config_dir)

    result = subprocess.run([gh_bin, *args], env=env, check=False)
    if check and result.returncode != 0:
        raise SystemExit(result.returncode)
    return result


@task(
    help={
        "profile": "Named gh profile (default: MYCELIS_GH_PROFILE, GH_PROFILE, or 'mycelis').",
    }
)
def status(c, profile=""):
    """Inspect authentication status for an isolated GitHub CLI profile."""
    name, config_dir = profile_config_dir(profile)
    print(f"GitHub CLI profile: {name}")
    print(f"GH_CONFIG_DIR: {config_dir}")
    result = _run_gh(["auth", "status"], profile=name, ensure_dir=False, check=False)
    if result.returncode != 0:
        print(f"Profile '{name}' is not authenticated yet.")
        print(f"Run: uv run inv gh.login --profile={name}")
        raise SystemExit(result.returncode)


@task(
    help={
        "profile": "Named gh profile to authenticate (default: 'mycelis').",
        "hostname": "GitHub hostname (default: 'github.com').",
        "git_protocol": "Git protocol for this profile: ssh or https (default: 'ssh').",
    }
)
def login(c, profile="", hostname="github.com", git_protocol="ssh"):
    """Authenticate an isolated named GitHub CLI profile without touching global ~/.config/gh."""
    protocol = (git_protocol or "ssh").strip().lower()
    if protocol not in {"ssh", "https"}:
        raise SystemExit("Invalid --git-protocol. Use 'ssh' or 'https'.")
    name, config_dir = profile_config_dir(profile)
    print(f"Authenticating isolated gh profile '{name}' in {config_dir}")
    _run_gh(
        ["auth", "login", "--hostname", hostname.strip() or "github.com", "--git-protocol", protocol],
        profile=name,
        ensure_dir=True,
        check=True,
    )


@task
def list_profiles(c):
    """List configured isolated GitHub CLI profiles."""
    root = profiles_root()
    active_default = resolve_profile_name("")
    print(f"Profiles root: {root}")
    print(f"Default profile: {active_default}")
    if not root.exists():
        print("Configured profiles (0): none")
        return
    entries = sorted(p for p in root.iterdir() if p.is_dir())
    if not entries:
        print("Configured profiles (0): none")
        return
    print(f"Configured profiles ({len(entries)}):")
    for entry in entries:
        state = "configured" if (entry / "hosts.yml").exists() else "empty"
        marker = " (default)" if entry.name == active_default else ""
        print(f"  - {entry.name}: {state}{marker}")


@task(
    help={
        "args": "Arguments to forward to gh (e.g. --args='pr list --state open').",
        "profile": "Named gh profile (default: 'mycelis').",
    }
)
def run_gh(c, args="", profile=""):
    """Run any gh CLI subcommand under an isolated named profile."""
    parsed = shlex.split(args or "")
    if not parsed:
        raise SystemExit("Provide gh arguments via --args, e.g. uv run inv gh.run --args='pr list'.")
    _run_gh(parsed, profile=profile, ensure_dir=False, check=True)


@task(
    help={
        "title": "Pull request title (required unless --fill is set).",
        "body": "Pull request description body.",
        "base": "Base branch to merge into (default: 'dev').",
        "head": "Head branch for the PR (default: current checked-out git branch).",
        "draft": "Create the pull request as a draft (default: False).",
        "fill": "Auto-populate title and body from commit history via gh --fill (default: False).",
        "profile": "Named gh profile (default: 'mycelis').",
        "dry_run": "Print the planned gh command without creating the PR (default: False).",
    }
)
def pr_create(c, title="", body="", base="dev", head="", draft=False, fill=False, profile="", dry_run=False):
    """Create a GitHub pull request using an isolated named gh profile."""
    name, config_dir = profile_config_dir(profile)
    base_branch = (base or "dev").strip()
    head_branch = (head or "").strip()
    if not head_branch:
        branch_res = c.run("git rev-parse --abbrev-ref HEAD", hide=True)
        head_branch = branch_res.stdout.strip()
    if not head_branch or head_branch == "HEAD":
        raise SystemExit("Unable to determine head branch; pass --head=<branch> explicitly.")
    if head_branch == base_branch:
        raise SystemExit(f"Head branch ({head_branch}) must differ from base branch ({base_branch}).")
    if not fill and not (title or "").strip():
        raise SystemExit("Provide --title='...' or pass --fill.")

    cmd_args = ["pr", "create", "--base", base_branch, "--head", head_branch]
    if fill:
        cmd_args.append("--fill")
    else:
        cmd_args.extend(["--title", title.strip(), "--body", body or ""])
    if draft:
        cmd_args.append("--draft")

    if dry_run:
        rendered = " ".join(shlex.quote(part) for part in ["gh", *cmd_args])
        print(f"[DRY-RUN] GH_CONFIG_DIR={config_dir} {rendered}")
        return

    _run_gh(cmd_args, profile=name, ensure_dir=False, check=True)


@task(
    help={
        "target": "Destination path for the standalone wrapper (default: ~/.local/bin/gh-profile).",
        "force": "Overwrite an existing wrapper file if present (default: False).",
    }
)
def install_wrapper(c, target="", force=False):
    """Install a standalone 'gh-profile <name> <gh-args...>' wrapper usable across all projects."""
    dest = Path(target).expanduser().resolve() if (target or "").strip() else (Path.home() / ".local" / "bin" / "gh-profile")
    if dest.exists() and not force:
        existing = dest.read_text(encoding="utf-8", errors="ignore")
        if existing != WRAPPER_SCRIPT:
            raise SystemExit(f"Target {dest} already exists with different content. Pass --force to overwrite.")
    dest.parent.mkdir(parents=True, exist_ok=True)
    dest.write_text(WRAPPER_SCRIPT, encoding="utf-8", newline="\n")
    if os.name == "posix":
        dest.chmod(dest.stat().st_mode | stat.S_IXUSR | stat.S_IXGRP | stat.S_IXOTH)
    print(f"Installed standalone wrapper: {dest}")
    path_entries = [Path(p).expanduser().resolve() for p in os.environ.get("PATH", "").split(os.pathsep) if p]
    if dest.parent.resolve() not in path_entries:
        print(f"Note: add {dest.parent} to your PATH to run `gh-profile` directly from any repo.")


ns = Collection("gh")
ns.add_task(status, name="status")
ns.add_task(login, name="login")
ns.add_task(list_profiles, name="list")
ns.add_task(run_gh, name="run")
ns.add_task(pr_create, name="pr-create")
ns.add_task(install_wrapper, name="install-wrapper")
