#!/usr/bin/env python3
"""Emit the exact declarative Strix cloud CLI/API contract from a pinned checkout."""
from __future__ import annotations
import argparse
import dataclasses
import json
import sys
import importlib.util
from pathlib import Path

def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--source", required=True, help="Pinned Strix checkout root")
    ap.add_argument("--commit", required=True)
    ap.add_argument("--out", required=True)
    args = ap.parse_args()
    spec_path = Path(args.source).resolve() / "strix" / "interface" / "cloud" / "spec.py"
    module_spec = importlib.util.spec_from_file_location("pinned_strix_cloud_spec", spec_path)
    if module_spec is None or module_spec.loader is None:
        raise RuntimeError(f"cannot load command spec: {spec_path}")
    module = importlib.util.module_from_spec(module_spec)
    sys.modules[module_spec.name] = module
    module_spec.loader.exec_module(module)
    Cmd, SPEC = module.Cmd, module.SPEC

    commands = []
    def walk(prefix: tuple[str, ...], node: dict) -> None:
        for name, value in node.items():
            if isinstance(value, Cmd):
                item = dataclasses.asdict(value)
                item["group"] = list(prefix)
                item["command"] = name
                commands.append(item)
            elif isinstance(value, dict):
                walk(prefix + (name,), value)
            else:
                raise TypeError(f"unsupported spec entry {prefix + (name,)}: {type(value)}")

    walk((), SPEC)
    commands.sort(key=lambda x: (x["group"], x["command"]))
    output = {
        "repository": "usestrix/strix",
        "commit": args.commit,
        "spec_source": "strix/interface/cloud/spec.py",
        "command_group_count": len(SPEC),
        "command_count": len(commands),
        "commands": commands,
    }
    Path(args.out).parent.mkdir(parents=True, exist_ok=True)
    Path(args.out).write_text(json.dumps(output, indent=2, sort_keys=True) + "\n")
    print(f"wrote {len(commands)} commands across {len(SPEC)} top-level groups")
    return 0

if __name__ == "__main__":
    raise SystemExit(main())
