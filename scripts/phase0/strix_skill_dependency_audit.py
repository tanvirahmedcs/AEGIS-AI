#!/usr/bin/env python3
"""Static per-skill dependency/operation inventory for a pinned Strix checkout."""
from __future__ import annotations
import argparse
import json
import re
from pathlib import Path

ENV_RE = re.compile(r"\b[A-Z][A-Z0-9]*(?:_[A-Z0-9]+)+\b")
INSTALL_RE = re.compile(r"(?im)^\s*(?:\$\s*)?(?:pipx|pip|uv|npm|npx|go|apt(?:-get)?|brew|cargo|docker|podman)\s+(?:install|add|run|pull|build|exec|sync)\b.*$")
KNOWN_BINARIES = {
    "nmap","nuclei","httpx","subfinder","naabu","katana","ffuf","gospider",
    "interactsh-client","govulncheck","sqlmap","adb","frida","frida-tools",
    "jadx","apktool","ghidra","gitleaks","trivy","opengrep","semgrep",
    "checkov","tfsec","kubectl","helm","aws","az","gcloud","docker",
    "chromium","playwright","burpsuite","mitmproxy","curl","wget","git",
    "node","npm","python","python3","go","jq","yq","terraform","tofu",
    "hashcat","john","hydra","ffuf","feroxbuster","dirsearch","wpscan",
    "whatweb","amass","bbot","dalfox","wpscan","testssl.sh","openssl",
}

def main() -> int:
    ap=argparse.ArgumentParser()
    ap.add_argument("--source",required=True)
    ap.add_argument("--commit",required=True)
    ap.add_argument("--out",required=True)
    args=ap.parse_args()
    root=Path(args.source).resolve()
    docs=[]
    builtins=sorted(p for p in (root/"strix"/"skills").rglob("*.md") if p.name.lower() != "readme.md")
    for p in builtins:
        docs.append(("builtin",p))
    packs_root=root/"skills"
    packs=sorted(p for p in packs_root.glob("*/SKILL.md") if p.is_file())
    for p in packs:
        docs.append(("top_level_pack",p))
    results=[]
    for kind,p in docs:
        text=p.read_text(errors="replace")
        rel=p.relative_to(root).as_posix()
        fm={}
        if text.startswith("---"):
            parts=text.split("---",2)
            if len(parts)>=3:
                for line in parts[1].splitlines():
                    if ":" in line and not line.lstrip().startswith("#"):
                        k,v=line.split(":",1);fm[k.strip()]=v.strip().strip('"').strip("'")
        env=sorted(set(ENV_RE.findall(text)))
        installs=sorted(set(INSTALL_RE.findall(text)))
        binary_refs=sorted({b for b in KNOWN_BINARIES if re.search(rf"(?<![A-Za-z0-9_.-]){re.escape(b)}(?![A-Za-z0-9_.-])",text,re.I)})
        headings=[line.strip("# ").strip() for line in text.splitlines() if line.startswith("#")]
        dep_lines=[]
        active=False
        for line in text.splitlines():
            if re.match(r"^#{1,4}\s+",line):
                heading=line.lstrip("#").strip().lower()
                active=any(k in heading for k in ("requirement","prerequisite","dependenc","install","setup","tool","environment"))
            elif active and line.strip() and not line.strip().startswith("<!--"):
                dep_lines.append(line.strip())
        code_blocks=[]
        fence=False;lang=""
        for line in text.splitlines():
            if line.startswith("```"):
                if not fence:
                    fence=True;lang=line[3:].strip()
                else:
                    fence=False;lang=""
                continue
            if fence and line.strip():
                code_blocks.append({"language":lang,"line":line.rstrip()})
        results.append({
            "category":kind,"path":rel,"name":fm.get("name",p.stem),
            "frontmatter":fm,"headings":headings,
            "environment_variable_refs":env,"mentioned_binaries":binary_refs,
            "install_commands":installs,"dependency_section_lines":dep_lines[:120],
            "code_lines":code_blocks[:250],"mentions_mcp":bool(re.search(r"\bMCP\b",text,re.I)),
        })
    output={
        "repository":"usestrix/strix","commit":args.commit,
        "built_in_skill_markdown_count":len(builtins),
        "top_level_skill_pack_count":len(packs),
        "documents":len(results),"skills":results,
    }
    out=Path(args.out);out.parent.mkdir(parents=True,exist_ok=True)
    out.write_text(json.dumps(output,indent=2,sort_keys=True)+"\n")
    print(f"built-in skill docs={len(builtins)} top-level packs={len(packs)} total docs={len(results)}")
    print(f"docs with env variable refs={sum(bool(x[\"environment_variable_refs\"]) for x in results)}")
    print(f"docs mentioning known binaries={sum(bool(x[\"mentioned_binaries\"]) for x in results)}")
    print(f"docs with install commands={sum(bool(x['install_commands']) for x in results)}")
    return 0

if __name__=="__main__":
    raise SystemExit(main())
