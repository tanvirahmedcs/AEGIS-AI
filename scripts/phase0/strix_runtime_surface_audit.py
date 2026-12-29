#!/usr/bin/env python3
"""Static inventory of Strix direct environment access, tool decorators and local surfaces."""
from __future__ import annotations
import argparse
import ast
import json
import re
from pathlib import Path

ENV_SUFFIXES = ("_KEY", "_TOKEN", "_PASSWORD", "_SECRET", "_URL", "_BASE",
                "_HOST", "_PORT", "_MODEL", "_API", "_ENDPOINT", "_PATH",
                "_DIR", "_PROXY")


def dotted(node: ast.AST) -> str:
    if isinstance(node, ast.Name):
        return node.id
    if isinstance(node, ast.Attribute):
        return dotted(node.value) + "." + node.attr
    return ""


class Visitor(ast.NodeVisitor):
    def __init__(self, rel: str, central: bool):
        self.rel, self.central = rel, central
        self.env, self.dynamic, self.tools = [], [], []

    def visit_Call(self, node: ast.Call) -> None:
        name = dotted(node.func)
        if name in {"os.getenv", "os.environ.get", "os.environ.pop", "getenv", "environ.get"}:
            key = node.args[0].value if node.args and isinstance(node.args[0], ast.Constant) and isinstance(node.args[0].value, str) else None
            row = {"file": self.rel, "line": node.lineno, "access": name, "name": key}
            (self.env if key else self.dynamic).append(row)
        if name in {"FunctionTool", "function_tool", "MCPTool", "Tool"}:
            self.tools.append({"file": self.rel, "line": node.lineno, "kind": "factory_call", "name": name})
        self.generic_visit(node)

    def visit_Subscript(self, node: ast.Subscript) -> None:
        if dotted(node.value) == "os.environ":
            key = node.slice.value if isinstance(node.slice, ast.Constant) and isinstance(node.slice.value, str) else None
            row = {"file": self.rel, "line": node.lineno, "access": "os.environ[]", "name": key}
            (self.env if key else self.dynamic).append(row)
        self.generic_visit(node)

    def visit_FunctionDef(self, node: ast.FunctionDef) -> None:
        for dec in node.decorator_list:
            name = dotted(dec.func if isinstance(dec, ast.Call) else dec)
            if name in {"function_tool", "tool", "mcp.tool", "server.tool"}:
                self.tools.append({"file": self.rel, "line": node.lineno, "kind": "decorated_function", "name": node.name, "decorator": name})
        self.generic_visit(node)

    visit_AsyncFunctionDef = visit_FunctionDef


def scan_python(path: Path, root: Path, central_path: str) -> tuple[list, list, list]:
    rel = path.relative_to(root).as_posix()
    try:
        tree = ast.parse(path.read_text(encoding="utf-8"), filename=rel)
    except (SyntaxError, UnicodeDecodeError):
        return [], [{"file": rel, "error": "parse_failed"}], []
    visitor = Visitor(rel, rel == central_path)
    visitor.visit(tree)
    return visitor.env, visitor.dynamic, visitor.tools


def main() -> None:
    ap = argparse.ArgumentParser()
    ap.add_argument("--root", type=Path, required=True)
    ap.add_argument("--out", type=Path, required=True)
    args = ap.parse_args()
    root, out = args.root.resolve(), args.out.resolve()
    env, dynamic, tools, parse_errors = [], [], [], []
    py_files = sorted((root / "strix").rglob("*.py"))
    for path in py_files:
        a, b, c = scan_python(path, root, "strix/config/settings.py")
        env.extend(a); dynamic.extend(b); tools.extend(c)
    go_files = sorted((root / "strix").rglob("*.go"))
    go_pattern = re.compile(r"os\.(Getenv|LookupEnv)\(\s*\"([A-Z][A-Z0-9_]*)\"")
    go_env = []
    for path in go_files:
        rel = path.relative_to(root).as_posix()
        for line_no, line in enumerate(path.read_text(encoding="utf-8", errors="replace").splitlines(), 1):
            for m in go_pattern.finditer(line):
                go_env.append({"file": rel, "line": line_no, "access": "os." + m.group(1), "name": m.group(2)})
    controller = root / "strix/interface/tui/backend/controller.py"
    command_handlers = []
    if controller.is_file():
        text = controller.read_text(encoding="utf-8")
        for m in re.finditer(r"\"([a-z][a-z0-9_.]+)\"\s*:\s*self\._([a-z0-9_]+)", text):
            command_handlers.append({"command": m.group(1), "handler": m.group(2)})
    viewer = root / "strix/interface/viewer/server.py"
    viewer_routes = []
    if viewer.is_file():
        text = viewer.read_text(encoding="utf-8")
        for m in re.finditer(r"path\s*==\s*\"(/api/[^\"]+)\"", text):
            viewer_routes.append(m.group(1))
    central = [x for x in env if x["file"] == "strix/config/settings.py"]
    direct = [x for x in env if x["file"] != "strix/config/settings.py"]
    result = {
        "source": "usestrix/strix",
        "source_commit": "1435efc26a73d0fcf7f8f2e572c610980716d71d",
        "python_file_count": len(py_files),
        "go_file_count": len(go_files),
        "central_settings_literal_env_reads": central,
        "direct_literal_env_reads_outside_settings": direct,
        "dynamic_environment_accesses": dynamic,
        "go_environment_reads": go_env,
        "tool_decorator_and_factory_call_candidates": tools,
        "tui_controller_command_handlers": command_handlers,
        "viewer_api_route_literals": sorted(set(viewer_routes)),
        "parse_errors": parse_errors,
        "note": "Static AST/regex inventory only. A candidate tool decorator is not proof of runtime registration; dynamic imports, generated tools, subprocess-inherited variables and indirect config sources require manual review.",
    }
    out.mkdir(parents=True, exist_ok=True)
    (out / "strix-runtime-surface.json").write_text(json.dumps(result, indent=2, sort_keys=True) + "\n", encoding="utf-8")
    lines = [
        "# Strix runtime surface static inventory", "",
        f"- Source commit: {result['source_commit']}",
        f"- Python files scanned: {len(py_files)}",
        f"- Go files scanned: {len(go_files)}",
        f"- Literal env reads in central settings module: {len(central)}",
        f"- Literal env reads outside settings module: {len(direct)}",
        f"- Dynamic env accesses: {len(dynamic)}",
        f"- Go env reads: {len(go_env)}",
        f"- Tool decorator/factory candidates: {len(tools)}",
        f"- TUI controller command handlers: {len(command_handlers)}",
        f"- Viewer API route literals: {len(set(viewer_routes))}", "",
        "## Direct environment reads outside settings.py", "",
        "| File | Line | Access | Name |",
        "|---|---:|---|---|",
    ]
    lines.extend(f"| {x['file']} | {x['line']} | {x['access']} | {x['name']} |" for x in direct)
    lines += ["", "## Go environment reads", "", "| File | Line | Access | Name |", "|---|---:|---|---|"]
    lines.extend(f"| {x['file']} | {x['line']} | {x['access']} | {x['name']} |" for x in go_env)
    lines += ["", "## Tool decorator/factory candidates", "", "| File | Line | Kind | Name |", "|---|---:|---|---|"]
    lines.extend(f"| {x['file']} | {x['line']} | {x['kind']} | {x.get('name')} |" for x in tools)
    lines += ["", "## TUI command handlers", "", "| Command | Handler |", "|---|---|"]
    lines.extend(f"| {x['command']} | {x['handler']} |" for x in command_handlers)
    lines += ["", "## Viewer API routes", ""]
    lines.extend(f"- {x}" for x in sorted(set(viewer_routes)))
    lines += ["", "## Interpretation limits", "", result["note"], ""]
    (out / "strix-runtime-surface.md").write_text("\n".join(lines), encoding="utf-8")


if __name__ == "__main__":
    main()
