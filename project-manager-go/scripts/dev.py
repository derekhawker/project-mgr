#!/usr/bin/env python3
"""Rebuild on source changes and manage one development preview process."""

import fcntl
import os
from pathlib import Path
import signal
import subprocess
import sys
import tempfile
import time

ROOT = Path(__file__).resolve().parent.parent
WATCH_SUFFIXES = {".go", ".mod", ".sum", ".json", ".toml", ".svg", ".png", ".ttf", ".otf"}
IGNORED_DIRS = {".git", "build", "dist", "node_modules", "target"}


def snapshot():
    files = {}
    for directory, dirs, names in os.walk(ROOT):
        dirs[:] = [name for name in dirs if name not in IGNORED_DIRS and not name.startswith(".")]
        for name in names:
            path = Path(directory) / name
            if name.endswith("_test.go") or path.suffix not in WATCH_SUFFIXES:
                continue
            try:
                stat = path.stat()
                files[str(path.relative_to(ROOT))] = (stat.st_mtime_ns, stat.st_size)
            except FileNotFoundError:
                pass
    return files


def stop(child):
    if child is None or child.poll() is not None:
        return
    child.terminate()
    try:
        child.wait(timeout=3)
    except subprocess.TimeoutExpired:
        child.kill()
        child.wait()


def main():
    os.chdir(ROOT)
    # Keep the lock file in place: unlinking it can let another runner lock a
    # different inode while this one still holds the original lock.
    with open(ROOT / ".dev-preview.lock", "a", encoding="utf-8") as lock:
        try:
            fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
        except BlockingIOError:
            print("A development preview is already running for this checkout.", file=sys.stderr)
            return 1

        def quit_on_signal(_signum, _frame):
            raise SystemExit(0)

        signal.signal(signal.SIGTERM, quit_on_signal)
        child = None
        temp_root = "/tmp/opencode" if os.path.isdir("/tmp/opencode") else None
        try:
            with tempfile.TemporaryDirectory(prefix="project-manager-dev-", dir=temp_root) as temp:
                binary = str(Path(temp) / "project-manager-go")
                observed = None
                while True:
                    if child is not None and child.poll() is not None:
                        return child.returncode
                    current = snapshot()
                    if observed != current:
                        # Debounce editor write/rename bursts. Check again after
                        # building so edits during the build are not missed.
                        time.sleep(0.25)
                        observed = snapshot()
                        print("Building preview…", flush=True)
                        result = subprocess.run(["go", "build", "-o", binary, "."], check=False)
                        if result.returncode == 0:
                            if child is not None and child.poll() is not None:
                                return child.returncode
                            stop(child)
                            child = subprocess.Popen([binary, *sys.argv[1:]])
                            print("Preview running. Save Go files to rebuild; Ctrl-C to stop.", flush=True)
                        else:
                            print("Build failed; keeping the previous preview if available.", file=sys.stderr, flush=True)
                    time.sleep(0.4)
        except KeyboardInterrupt:
            return 0
        finally:
            stop(child)


if __name__ == "__main__":
    raise SystemExit(main())
