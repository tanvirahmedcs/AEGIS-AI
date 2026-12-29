#!/usr/bin/env python3
"""Static inventory of Strix Markdown skills and operational packs.

The script extracts documented references only. It never executes commands,
loads skills, or proves that a documented tool is available at runtime.
"""
from __future__ import annotations
import argparse
import hashlib
import json
import re
from pathlib import Path

URL_RE = re.compile(r"https?://[^\s)\]}>\"']+", re.I)
ENV_RE = re.compile(r"\b[A-Z][A-Z0-9_]{2,}\b")
COMMAND_RE = re.compile(
    r"(?<![\w./-])(?:sudo|docker|podman|kubectl|helm|terraform|curl|wget|"
    r"python|python3|node|npm|npx|uv|go|git|nmap|nuclei|httpx|ffuf|"
    r"sqlmap|subfinder|naabu|katana|gospider|interactsh-client|gitleaks|"
    r"trivy|semgrep|opengrep|playwright|chromium|adb|ncat|ssh|openssl|"
    r"jq|yq|make|pytest|ruff|mypy)\b", re.I
)
PATH_RE = re.compile(r"(?<![\w])(?:\.{0,2}/|/)[A-Za-z0-9_.@+-]+(?:/[A-Za-z0-9_.@+-]+)+")
RISK = {
    "network": r"\b(curl|wget|httpx?|requests?|socket|dns|proxy|browser|websocket)\b|https?://",
    "filesystem": r"\b(file|files|directory|directories|path|workspace|read|write|delete|remove|mkdir|copy|move)\b",
    "process_execution": r"\b(shell|command|execute|execution|subprocess|terminal|process|script)\b",
    "credentials": r"\b(api[ _-]?key|token|password|secret|credential|authentication|authorization|cookie)\b",
    "mcp_or_remote_tools": r"\bMCP\b|mcp[_ -]?(server|tool|client)",
    "state_change_or_destructive": r"\b(delete|remove|drop|overwrite|modify|patch|exploit|install|uninstall|restart|kill)\b",
}
ENV_SUFFIXES = ("_KEY", "_TOKEN", "_PASSWORD", "_SECRET", "_URL", "_BASE",
                "_HOST", "_PORT", "_MODEL", "_API", "_ENDPOINT", "_PATH",
                "_DIR", "_PROXY")


def frontmatter(text: str) -> dict:
    if not text.startswith("---"):
        return {}
    parts = text.split("---", 2)
    if len(parts) < 3:
        return {}
    data, current = {}, None
    for line in parts[1].splitlines():
        m = re.match(r"^([A-Za-z0-9_-]+):\s*(.*)$", line.rstrip())
        if m:
            key, value = m.group(1), m.group(2).strip()
            current = key if value in ("", "[]") else None
            data[key] = [] if current else value.strip("\"'")
        else:
            m = re.match(r"^\s+-\s*(.*)$", line)
            if m and current:
                data[current].append(m.group(1).strip("\"'"))
    return data


def inspect(path: Path, root: Path, kind: str) -> dict:
    raw = path.read_bytes()
    text = raw.decode("utf-8", errors="replace")
    fence = chr(96) * 3
    blocks = re.findall(re.escape(fence) + r"([^\n]*)\n(.*?)" + re.escape(fence), text, re.S)
    code = "\n".join(body for _, body in blocks)
    envs = sorted({x for x in ENV_RE.findall(text) if x.endswith(ENV_SUFFIXES)})
    return {
        "kind": kind,
        "path": path.relative_to(root).as_posix(),
        "sha256": hashlib.sha256(raw).hexdigest(),
        "bytes": len(raw),
        "lines": len(text.splitlines()),
        "frontmatter": frontmatter(text),
        "headings": [x.lstrip("#").strip() for x in text.splitlines() if x.startswith("#")][:10],
        "code_fences": len(blocks),
        "code_languages": sorted({lang.strip() for lang, _ in blocks if lang.strip()}),
        "documented_command_tokens": sorted({x.lower() for x in COMMAND_RE.findall(code)}),
        "urls": sorted(set(URL_RE.findall(text))),
        "environment_variable_candidates": envs,
        "path_references": sorted(set(PATH_RE.findall(text))),
        "risk_indicators": [k for k, pattern in RISK.items() if re.search(pattern, text, re.I)],
    }


def main() -> None:
    ap = argparse.ArgumentParser()
    ap.add_argument("--root", type=Path, required=True)
    ap.add_argument("--out", type=Path, required=True)
    args = ap.parse_args()
    root, out = args.root.resolve(), args.out.resolve()
    builtin_root, packs_root = root / "strix" / "skills", root / "skills"
    builtin = [p for p in builtin_root.rglob("*.md") if p.name.lower() != "readme.md"] if builtin_root.exists() else []
    pack_files = list(packs_root.rglob("*.md")) if packs_root.exists() else []
    pack_dirs = sorted(p for p in packs_root.iterdir() if p.is_dir() and any(p.rglob("*.md"))) if packs_root.exists() else []
    records = [inspect(p, root, "builtin_skill") for p in sorted(builtin)]
    records += [inspect(p, root, "operational_pack") for p in sorted(pack_files)]
    risk_counts = {}
    for record in records:
        for risk in record["risk_indicators"]:
            risk_counts[risk] = risk_counts.get(risk, 0) + 1
    result = {
        "source": "usestrix/strix",
        "source_commit": "1435efc26a73d0fcf7f8f2e572c610980716d71d",
        "note": "Static Markdown reference extraction only. Commands and tools are not executed; references do not prove runtime dependency or availability.",
        "builtin_markdown_skill_count": len(builtin),
        "operational_pack_directory_count": len(pack_dirs),
        "operational_pack_markdown_file_count": len(pack_files),
        "operational_pack_directories": [p.name for p in pack_dirs],
        "total_markdown_records": len(records),
        "risk_indicator_file_counts": risk_counts,
        "records": records,
    }
    out.mkdir(parents=True, exist_ok=True)
    (out / "strix-skill-inventory.json").write_text(json.dumps(result, indent=2, sort_keys=True) + "\n", encoding="utf-8")
    lines = [
        "# Strix skill and operational-pack static inventory", "",
        f"- Source commit: {result['source_commit']}",
        f"- Built-in Markdown skill documents: {len(builtin)}",
        f"- Operational pack directories: {len(pack_dirs)}",
        f"- Operational-pack Markdown documents: {len(pack_files)}",
        f"- Total Markdown records: {len(records)}", "",
        "## Risk indicator counts", "",
        "| Indicator | Documents containing indicator |",
        "|---|---:|",
    ]
    lines.extend(f"| {k} | {v} |" for k, v in sorted(risk_counts.items()))
    lines += ["", "## Per-document index", "",
              "| Kind | Path | Lines | Code fences | Command tokens | URLs | Env candidates | Risk indicators |",
              "|---|---|---:|---:|---:|---:|---:|---|"]
    for r in records:
        lines.append(f"| {r['kind']} | {r['path']} | {r['lines']} | {r['code_fences']} | {len(r['documented_command_tokens'])} | {len(r['urls'])} | {len(r['environment_variable_candidates'])} | {', '.join(r['risk_indicators'])} |")
    lines += ["", "## Interpretation limits", "",
              "This inventory records Markdown references only. A command token in a skill is not proof that the command is installed, invoked, or supported by the runtime. URL and environment-variable candidates may be examples or explanatory text. Risk indicators are lexical review flags, not behavior classifications. Runtime tool registration, sandbox capabilities, filesystem mounts, network egress, credentials and actual side effects must be audited in Python source and tested independently.", ""]
    (out / "strix-skill-inventory.md").write_text("\n".join(lines), encoding="utf-8")


if __name__ == "__main__":
    main()
