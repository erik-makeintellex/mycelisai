from __future__ import annotations

import os
from pathlib import Path

from ops.cache import _delete_path


def test_delete_path_removes_readonly_go_mod_style_directories(tmp_path: Path):
    mod_dir = tmp_path / "go-mod" / "github.com" / "example@v1.0.0"
    nested = mod_dir / "pkg"
    nested.mkdir(parents=True)
    ro_file = nested / "client.go"
    ro_file.write_text("package pkg\n", encoding="utf-8")

    # Simulate Go module cache 0444 files inside 0555 directories
    os.chmod(ro_file, 0o444)
    os.chmod(nested, 0o555)
    os.chmod(mod_dir, 0o555)

    reclaimed = _delete_path(tmp_path / "go-mod")
    assert reclaimed > 0
    assert not (tmp_path / "go-mod").exists()
