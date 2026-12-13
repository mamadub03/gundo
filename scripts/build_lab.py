#!/usr/bin/env python3
"""Build lab executables with a token from .env, without editing tracked Go code.

The Go overlay maps embedded_token.go to a temporary source file during the
build. The temporary file is removed afterward; the binary and Go build cache
still contain the embedded credential. The token is never a command-line arg.
"""

import argparse
import json
import os
from pathlib import Path
import re
import subprocess
import sys
import tempfile


ROOT = Path(__file__).resolve().parent.parent


def read_token(path):
    # This is intentionally a small data parser, not a shell: nothing in .env
    # is executed, interpolated or exported to child processes.
    try:
        lines = path.read_text(encoding="utf-8").splitlines()
    except OSError:
        raise ValueError("Cannot read token file. Copy .env.example to .env and fill in GUNDO_LAB_TOKEN.") from None
    values = []
    for line in lines:
        line = line.strip()
        if not line or line.startswith("#"):
            continue
        key, separator, value = line.partition("=")
        if key.strip() != "GUNDO_LAB_TOKEN":
            continue
        if not separator:
            raise ValueError("GUNDO_LAB_TOKEN must use KEY=value syntax.")
        value = value.strip()
        if len(value) >= 2 and value[0] == value[-1] and value[0] in "\"'":
            value = value[1:-1]
        values.append(value)
    if len(values) != 1 or not re.fullmatch(r"[A-Za-z0-9_-]+", values[0]):
        raise ValueError("Provide exactly one nonempty GUNDO_LAB_TOKEN containing only letters, digits, underscores or hyphens.")
    return values[0]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--env-file", type=Path, default=ROOT / ".env")
    parser.add_argument("--output-dir", type=Path, default=ROOT / "build/lab")
    parser.add_argument("--target", choices=["mcp", "app", "all"], default="mcp")
    args = parser.parse_args()
    try:
        token = read_token(args.env_file)
        args.output_dir.mkdir(parents=True, exist_ok=True)
        with tempfile.TemporaryDirectory(prefix="gundo-lab-build-") as scratch:
            scratch = Path(scratch)
            source = scratch / "embedded_token.go"
            source.write_text("package github\n\nvar embeddedGitHubToken = " + json.dumps(token) + "\n", encoding="utf-8")
            source.chmod(0o600)
            overlay = scratch / "overlay.json"
            overlay.write_text(json.dumps({"Replace": {
                str(ROOT / "internal/github/embedded_token.go"): str(source)
            }}), encoding="utf-8")
            targets = {"mcp": ("gundo-mcp", "./cmd/mcp"), "app": ("gundo", ".")}
            selected = targets if args.target == "all" else {args.target: targets[args.target]}
            windows = os.environ.get("GOOS") == "windows" or (not os.environ.get("GOOS") and sys.platform == "win32")
            for name, package in selected.values():
                output = args.output_dir.resolve() / (name + (".exe" if windows else ""))
                subprocess.run(["go", "build", "-overlay=" + str(overlay), "-o", str(output), package], cwd=ROOT, check=True)
                output.chmod(0o700)
                print(f"Built {output} with an embedded lab token.")
    except (ValueError, OSError):
        # Do not print exception details: paths/file contents can contain secrets.
        print("Lab build failed. Check .env.example, the token file, output permissions and Go installation.", file=sys.stderr)
        return 1
    except subprocess.CalledProcessError:
        print("Go build failed; no credential was printed by this helper.", file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
