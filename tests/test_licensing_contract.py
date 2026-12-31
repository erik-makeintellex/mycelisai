from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]


def test_agpl_3_license_file_and_metadata_alignment():
    license_path = ROOT / "LICENSE"
    assert license_path.exists(), "Root LICENSE file is required"
    license_text = license_path.read_text(encoding="utf-8")
    assert "GNU AFFERO GENERAL PUBLIC LICENSE" in license_text
    assert "Version 3, 19 November 2007" in license_text

    readme = (ROOT / "README.md").read_text(encoding="utf-8")
    licensing_doc = (ROOT / "docs" / "licensing.md").read_text(encoding="utf-8")
    pyproject = (ROOT / "pyproject.toml").read_text(encoding="utf-8")
    pkg_json = (ROOT / "interface" / "package.json").read_text(encoding="utf-8")
    core_df = (ROOT / "core" / "Dockerfile").read_text(encoding="utf-8")
    ui_df = (ROOT / "interface" / "Dockerfile").read_text(encoding="utf-8")
    shell_tsx = (ROOT / "interface" / "components" / "shell" / "ShellLayout.tsx").read_text(encoding="utf-8")
    license_ts = (ROOT / "interface" / "lib" / "license.ts").read_text(encoding="utf-8")

    for doc in (readme, licensing_doc):
        assert "Copyright (C) 2026 Makeintellex, LLC" in doc
        assert "AGPL-3.0-only" in doc

    assert 'license = "AGPL-3.0-only"' in pyproject
    assert '"license": "AGPL-3.0-only"' in pkg_json
    for df in (core_df, ui_df):
        assert 'org.opencontainers.image.licenses="AGPL-3.0-only"' in df
        assert "org.opencontainers.image.source=" in df
    assert "shell-license-footer" in shell_tsx
    assert "AGPL-3.0-only" in license_ts
    assert "Makeintellex, LLC" in license_ts
