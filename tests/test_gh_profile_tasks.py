from __future__ import annotations

from dataclasses import dataclass
from pathlib import Path

import pytest
from invoke import Context

from ops import gh_profile


@dataclass
class FakeRunResult:
    exited: int = 0
    stdout: str = ""
    stderr: str = ""


class FakeContext(Context):
    def __init__(self, branch: str = "feat/demo"):
        super().__init__()
        self.branch = branch
        self.commands: list[str] = []

    def run(self, command: str, **_kwargs) -> FakeRunResult:
        self.commands.append(command)
        if "rev-parse --abbrev-ref HEAD" in command:
            return FakeRunResult(stdout=f"{self.branch}\n")
        return FakeRunResult()


def test_resolve_profile_name_precedence_and_validation(monkeypatch):
    monkeypatch.delenv("MYCELIS_GH_PROFILE", raising=False)
    monkeypatch.delenv("GH_PROFILE", raising=False)
    assert gh_profile.resolve_profile_name() == "mycelis"

    monkeypatch.setenv("GH_PROFILE", "vectra")
    assert gh_profile.resolve_profile_name() == "vectra"

    monkeypatch.setenv("MYCELIS_GH_PROFILE", "mycelis-prod")
    assert gh_profile.resolve_profile_name() == "mycelis-prod"
    assert gh_profile.resolve_profile_name("custom.team_1") == "custom.team_1"

    for bad in ("../escape", "bad/name", "has space", "-leading-dash"):
        with pytest.raises(SystemExit):
            gh_profile.resolve_profile_name(bad)


def test_build_gh_env_isolates_config_dir_without_mutating_process_env(monkeypatch, tmp_path):
    monkeypatch.setenv("MYCELIS_GH_PROFILES_DIR", str(tmp_path))
    monkeypatch.delenv("GH_CONFIG_DIR", raising=False)

    name, config_dir, env = gh_profile.build_gh_env("other-project")

    assert name == "other-project"
    assert config_dir == (tmp_path / "other-project").resolve()
    assert env["GH_CONFIG_DIR"] == str(config_dir)
    assert "GH_CONFIG_DIR" not in __import__("os").environ


def test_login_and_run_forward_isolated_gh_config_dir(monkeypatch, tmp_path):
    monkeypatch.setenv("MYCELIS_GH_PROFILES_DIR", str(tmp_path))
    monkeypatch.setattr(gh_profile.shutil, "which", lambda name: "/usr/bin/gh" if name == "gh" else None)
    calls: list[tuple[list[str], dict[str, str]]] = []

    def fake_run(cmd, env=None, check=False):
        calls.append((cmd, dict(env or {})))
        return type("Res", (), {"returncode": 0})()

    monkeypatch.setattr(gh_profile.subprocess, "run", fake_run)

    gh_profile.login.body(FakeContext(), profile="mycelis", hostname="github.com", git_protocol="ssh")
    gh_profile.run_gh.body(FakeContext(), args="pr list --state open", profile="other-agent")

    assert calls[0][0] == ["/usr/bin/gh", "auth", "login", "--hostname", "github.com", "--git-protocol", "ssh"]
    assert calls[0][1]["GH_CONFIG_DIR"] == str((tmp_path / "mycelis").resolve())
    assert (tmp_path / "mycelis").is_dir()

    assert calls[1][0] == ["/usr/bin/gh", "pr", "list", "--state", "open"]
    assert calls[1][1]["GH_CONFIG_DIR"] == str((tmp_path / "other-agent").resolve())


def test_login_rejects_invalid_protocol():
    with pytest.raises(SystemExit):
        gh_profile.login.body(FakeContext(), profile="mycelis", git_protocol="ftp")


def test_status_reports_actionable_hint_when_unauthenticated(monkeypatch, tmp_path, capsys):
    monkeypatch.setenv("MYCELIS_GH_PROFILES_DIR", str(tmp_path))
    monkeypatch.setattr(gh_profile.shutil, "which", lambda _name: "/usr/bin/gh")
    monkeypatch.setattr(
        gh_profile.subprocess,
        "run",
        lambda cmd, env=None, check=False: type("Res", (), {"returncode": 1})(),
    )

    with pytest.raises(SystemExit) as excinfo:
        gh_profile.status.body(FakeContext(), profile="mycelis")

    assert excinfo.value.code == 1
    out = capsys.readouterr().out
    assert "uv run inv gh.login --profile=mycelis" in out


def test_list_profiles_reports_configured_and_empty_dirs(monkeypatch, tmp_path, capsys):
    monkeypatch.setenv("MYCELIS_GH_PROFILES_DIR", str(tmp_path))
    monkeypatch.delenv("MYCELIS_GH_PROFILE", raising=False)
    monkeypatch.delenv("GH_PROFILE", raising=False)
    (tmp_path / "mycelis").mkdir()
    (tmp_path / "mycelis" / "hosts.yml").write_text("github.com:\n", encoding="utf-8")
    (tmp_path / "vectra").mkdir()

    gh_profile.list_profiles.body(FakeContext())

    out = capsys.readouterr().out
    assert "mycelis: configured (default)" in out
    assert "vectra: empty" in out


def test_pr_create_dry_run_and_validation(monkeypatch, tmp_path, capsys):
    monkeypatch.setenv("MYCELIS_GH_PROFILES_DIR", str(tmp_path))

    gh_profile.pr_create.body(
        FakeContext(branch="feat/test-branch"),
        title="Add gh profile wrapper",
        body="Isolated GH_CONFIG_DIR support",
        base="dev",
        draft=True,
        profile="mycelis",
        dry_run=True,
    )

    out = capsys.readouterr().out
    assert "[DRY-RUN]" in out
    assert f"GH_CONFIG_DIR={(tmp_path / 'mycelis').resolve()}" in out
    assert "gh pr create --base dev --head feat/test-branch --title 'Add gh profile wrapper'" in out
    assert "--draft" in out

    with pytest.raises(SystemExit):
        gh_profile.pr_create.body(FakeContext(branch="dev"), title="Same branch", base="dev", dry_run=True)

    with pytest.raises(SystemExit):
        gh_profile.pr_create.body(FakeContext(branch="feat/x"), title="", base="dev", dry_run=True)


def test_install_wrapper_writes_executable_script_and_guards_overwrite(tmp_path):
    target = tmp_path / "bin" / "gh-profile"

    gh_profile.install_wrapper.body(FakeContext(), target=str(target))

    assert target.exists()
    content = target.read_text(encoding="utf-8")
    assert 'GH_CONFIG_DIR="${config_dir}" gh "$@"' in content
    assert target.stat().st_mode & 0o111

    target.write_text("#!/bin/sh\necho custom\n", encoding="utf-8")
    with pytest.raises(SystemExit):
        gh_profile.install_wrapper.body(FakeContext(), target=str(target), force=False)

    gh_profile.install_wrapper.body(FakeContext(), target=str(target), force=True)
    assert Path(target).read_text(encoding="utf-8") == gh_profile.WRAPPER_SCRIPT
