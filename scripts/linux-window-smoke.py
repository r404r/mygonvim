#!/usr/bin/env python3
"""Check a native X11 window, its rendered grid, and a real Neovim save/exit."""

import argparse
import ctypes
import json
import os
from pathlib import Path
import signal
import shutil
import subprocess
import tempfile
import time

from PIL import ImageGrab


INITIAL = ["MYGONVIM WINDOW SMOKE 0123456789"] * 6
SAVED = "saved through the embedded Neovim"
INIT = """
vim.opt.swapfile = false
vim.opt.shadafile = 'NONE'
vim.opt.termguicolors = true
vim.opt.laststatus = 0
vim.opt.ruler = false
vim.opt.showmode = false
vim.cmd('syntax off')
vim.api.nvim_set_hl(0, 'Normal', { fg = '#fedcba', bg = '#123456' })
vim.api.nvim_set_hl(0, 'EndOfBuffer', { fg = '#123456', bg = '#123456' })
vim.fn.serverstart(vim.env.SMOKE_SOCKET)
"""


def run(*args, env=None, retry_timeout=False):
    try:
        return subprocess.run(args, env=env, text=True, capture_output=True, timeout=3)
    except subprocess.TimeoutExpired:
        if retry_timeout:
            # Let the polling loop's existing deadline decide when to stop.
            return subprocess.CompletedProcess(args, 1, stdout="", stderr="command timed out")
        raise


def check_window(binary, output, nvim, root):
    data = root / "data"
    config = data / "config" / "nvim"
    config.mkdir(parents=True)
    (config / "init.lua").write_text(INIT)
    source = root / "smoke.txt"
    source.write_text("\n".join(INITIAL) + "\n")
    app = root / "mygonvim"
    shutil.copy2(binary, app)
    # Portable mode isolates both the application and the embedded Neovim.
    env = {k: v for k, v in os.environ.items()
           if not k.startswith(("MYGO", "NVIM"))
           and k not in ("VIM", "VIMRUNTIME", "VIMINIT", "EXINIT")}
    for kind, subdir in (("CONFIG", "config"), ("DATA", "share"),
                         ("STATE", "state"), ("CACHE", "cache")):
        env[f"XDG_{kind}_HOME"] = str(data / subdir)
    runtime = root / "runtime"
    runtime.mkdir(mode=0o700)
    env.update(XDG_RUNTIME_DIR=str(runtime), NVIM_APPNAME="nvim",
               NVIM_LOG_FILE=str(root / "nvim.log"), MYGONVIM_LOGIN_ENV="0",
               SMOKE_SOCKET=str(root / "nvim.sock"))

    def remote(option, expression):
        return run(nvim, "--server", env["SMOKE_SOCKET"], option, expression, env=env,
                   retry_timeout=option == "--remote-expr")

    def state():
        result = remote("--remote-expr", "json_encode({'uis': nvim_list_uis(), "
                        "'file': expand('%:p'), 'lines': getline(1, '$')})")
        if result.returncode:
            return None
        return json.loads(result.stdout)

    with (output / "app.log").open("w") as log:
        process = subprocess.Popen([str(app), "-nvim", nvim, "-font", "DejaVu Sans Mono",
                                    "-width", "1000", "-height", "650", str(source)],
                                   cwd=root, env=env, stdout=log, stderr=log,
                                   start_new_session=True)
        try:
            deadline = time.monotonic() + 45
            evidence = None
            while time.monotonic() < deadline:
                if process.poll() is not None:
                    raise RuntimeError(f"application exited before rendering: {process.returncode}")
                snapshot = state() if Path(env["SMOKE_SOCKET"]).exists() else None
                if snapshot and len(snapshot["uis"]) == 1:
                    ui = snapshot["uis"][0]
                    if (ui["width"] >= 40 and ui["height"] >= 10 and ui["rgb"]
                            and ui["ext_linegrid"] and snapshot["file"] == str(source)
                            and snapshot["lines"] == INITIAL):
                        windows = run("xdotool", "search", "--onlyvisible", "--pid", str(process.pid),
                                      retry_timeout=True)
                        for window in windows.stdout.split():
                            geometry = run("xdotool", "getwindowgeometry", "--shell", window,
                                           retry_timeout=True)
                            if geometry.returncode:
                                continue
                            dims = dict(line.split("=", 1) for line in geometry.stdout.splitlines())
                            x, y, width, height = (int(dims[k]) for k in ("X", "Y", "WIDTH", "HEIGHT"))
                            if width < 320 or height < 200:
                                continue
                            shot = ImageGrab.grab(bbox=(x, y, x + width, y + height), xdisplay=env["DISPLAY"])
                            shot.save(output / "window.png")
                            colors = shot.convert("RGB").getcolors(width * height)
                            background = sum(n for n, rgb in colors
                                             if max(abs(a - b) for a, b in zip(rgb, (18, 52, 86))) <= 3)
                            foreground = sum(n for n, rgb in colors
                                             if max(abs(a - b) for a, b in zip(rgb, (254, 220, 186))) <= 8)
                            if background > width * height // 4 and foreground > 200:
                                evidence = dict(ui=ui, window=window, width=width, height=height,
                                                background_pixels=background, foreground_pixels=foreground)
                                break
                if evidence:
                    break
                time.sleep(0.1)
            if not evidence:
                raise RuntimeError("no mapped window with a painted Neovim grid within 45 seconds")
            print("Rendered grid:", json.dumps(evidence), flush=True)
            (output / "frame.json").write_text(json.dumps(evidence, indent=2) + "\n")

            try:
                result = remote("--remote-send", f"Go{SAVED}<Esc>")
            except subprocess.TimeoutExpired as err:
                raise RuntimeError("input timed out after 3 seconds") from err
            if result.returncode:
                raise RuntimeError(f"input failed: {result.stderr}")
            deadline = time.monotonic() + 5
            while time.monotonic() < deadline:
                snapshot = state()
                if snapshot and snapshot["lines"] == INITIAL + [SAVED]:
                    break
                time.sleep(0.1)
            else:
                raise RuntimeError("Neovim did not apply the edit")
            try:
                result = remote("--remote-send", ":wqa<CR>")
            except subprocess.TimeoutExpired as err:
                raise RuntimeError("save/quit timed out after 3 seconds") from err
            if result.returncode:
                raise RuntimeError(f"save/quit failed: {result.stderr}")
            if process.wait(timeout=10) != 0:
                raise RuntimeError(f"application exit status: {process.returncode}")
            if source.read_text() != "\n".join(INITIAL + [SAVED]) + "\n":
                raise RuntimeError("saved file contents differ")
            logs = data / "mygonvim" / "logs"
            if "nvim exited cleanly" not in (logs / "mygonvim.log").read_text():
                raise RuntimeError("missing clean Neovim exit record")
            # Startup creates an empty crash.log; only crash output is a failure.
            for crash in root.rglob("crash.log"):
                if crash.stat().st_size:
                    raise RuntimeError(f"nonempty crash log: {crash}")
            shutil.copy2(source, output / "saved.txt")
            print("PASS: rendered grid, saved contents, exit status 0, no crash output", flush=True)
        finally:
            # The process group includes Neovim, even if the application died first.
            try:
                os.killpg(process.pid, signal.SIGTERM)
            except ProcessLookupError:
                pass
            try:
                process.wait(timeout=3)
            except subprocess.TimeoutExpired:
                os.killpg(process.pid, signal.SIGKILL)
                process.wait()
            shutil.copytree(data, output / "data", dirs_exist_ok=True)
            if (root / "nvim.log").exists():
                shutil.copy2(root / "nvim.log", output / "nvim.log")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("binary", type=Path)
    parser.add_argument("output", type=Path, help="new directory for screenshot and logs")
    args = parser.parse_args()
    binary, output = args.binary.resolve(), args.output.resolve()
    output.mkdir(parents=True, exist_ok=False)

    def timed_out(signum, frame):
        raise TimeoutError("native window smoke exceeded its time limit")

    signal.signal(signal.SIGTERM, timed_out)
    gtk = ctypes.CDLL("libgtk-4.so.1")
    version = tuple(getattr(gtk, f"gtk_get_{part}_version")() for part in ("major", "minor", "micro"))
    environment = "GTK: " + ".".join(map(str, version)) + "\n"
    environment += "Vulkan ICD: " + os.environ.get("VK_DRIVER_FILES", "default") + "\n"
    print(environment, end="", flush=True)
    (output / "environment.txt").write_text(environment)
    if version < (4, 14, 0):
        raise RuntimeError("GTK 4.14 or newer is required")
    nvim = shutil.which(os.environ.get("NVIM_BIN", "nvim"))
    if not nvim:
        raise RuntimeError("Neovim not found; set NVIM_BIN or PATH")
    # A short path also keeps the Unix socket below the platform length limit.
    with tempfile.TemporaryDirectory(prefix="mgv-smoke-") as temp:
        check_window(binary, output, nvim, Path(temp))


if __name__ == "__main__":
    main()
