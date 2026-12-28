from __future__ import annotations

import os
from contextlib import suppress
from pathlib import Path


def _make_tree_writable(path: Path) -> None:
    with suppress(OSError):
        os.chmod(path, 0o700 if path.is_dir() else 0o600)
    if path.is_dir():
        for root, dirs, files in os.walk(path):
            with suppress(OSError):
                os.chmod(root, 0o700)
            for name in dirs:
                with suppress(OSError):
                    os.chmod(os.path.join(root, name), 0o700)
            for name in files:
                with suppress(OSError):
                    os.chmod(os.path.join(root, name), 0o600)


def _handle_remove_error(function, target, excinfo):
    error = excinfo[1] if isinstance(excinfo, tuple) else excinfo
    if isinstance(error, FileNotFoundError):
        return
    if isinstance(error, PermissionError):
        with suppress(OSError):
            parent = os.path.dirname(str(target))
            if parent:
                os.chmod(parent, 0o700)
            os.chmod(target, 0o700 if os.path.isdir(target) else 0o600)
        function(target)
        return
    raise error


def _delete_path(path: Path) -> int:
    import ops.cache as _m

    if not path.exists():
        return 0
    try:
        reclaimed = _m._path_size_bytes(path)
    except PermissionError:
        _make_tree_writable(path)
        reclaimed = _m._path_size_bytes(path)
    if path.is_file():
        try:
            path.unlink()
        except PermissionError:
            _make_tree_writable(path)
            path.unlink()
        return reclaimed
    for attempt in range(3):
        try:
            _m.shutil.rmtree(path, ignore_errors=False, onexc=_handle_remove_error)
            break
        except OSError as error:
            if attempt < 2 and (getattr(error, "winerror", None) == 145 or error.errno in {13, 39}):
                _make_tree_writable(path)
                _m.time.sleep(0.1)
                continue
            raise
    return reclaimed


def _set_windows_user_env(name: str, value: str):
    import winreg

    with winreg.OpenKey(winreg.HKEY_CURRENT_USER, r"Environment", 0, winreg.KEY_SET_VALUE) as key:
        winreg.SetValueEx(key, name, 0, winreg.REG_EXPAND_SZ, value)


def _broadcast_windows_env_change():
    import ctypes

    HWND_BROADCAST = 0xFFFF
    WM_SETTINGCHANGE = 0x001A
    SMTO_ABORTIFHUNG = 0x0002
    ctypes.windll.user32.SendMessageTimeoutW(
        HWND_BROADCAST,
        WM_SETTINGCHANGE,
        0,
        "Environment",
        SMTO_ABORTIFHUNG,
        5000,
        None,
    )
