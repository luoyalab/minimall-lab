#!/usr/bin/env python3
import re
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
OPENAPI = ROOT / "docs" / "openapi.yaml"
GATEWAY_DIR = ROOT / "internal" / "gateway"


def parse_openapi_methods(path: Path):
    lines = path.read_text(encoding="utf-8").splitlines()
    in_paths = False
    current_path = None
    out = set()
    for raw in lines:
        line = raw.rstrip("\n")
        if line.startswith("paths:"):
            in_paths = True
            continue
        if not in_paths:
            continue
        if re.match(r"^[^\s]", line):
            # another top-level section
            break
        m_path = re.match(r"^\s{2}(/[^:]*):\s*$", line)
        if m_path:
            current_path = m_path.group(1)
            continue
        m_method = re.match(r"^\s{4}(get|post|put|patch|delete):\s*$", line)
        if m_method and current_path:
            out.add((m_method.group(1).upper(), current_path))
    return out


def normalize_router_path(router_path: str) -> str:
    # gin style :id -> {id}
    return re.sub(r":([A-Za-z0-9_]+)", r"{\1}", router_path)


def parse_router_methods(directory: Path):
    out = set()
    pattern = re.compile(r"\b([A-Za-z_][A-Za-z0-9_]*)\.(GET|POST|PUT|PATCH|DELETE)\(\s*\"([^\"]+)\"")
    for path in directory.glob("*.go"):
        text = path.read_text(encoding="utf-8")
        for scope, method, route in pattern.findall(text):
            if scope == "admin" and not route.startswith("/admin"):
                route = "/admin" + route
            out.add((method.upper(), normalize_router_path(route)))
    return out


def main():
    spec_methods = parse_openapi_methods(OPENAPI)
    router_methods = parse_router_methods(GATEWAY_DIR)

    missing = sorted([m for m in spec_methods if m not in router_methods])

    if missing:
        print("Contract check failed: documented endpoints missing in router")
        for method, route in missing:
            print(f"  - {method} {route}")
        raise SystemExit(1)

    print(f"Contract check passed: {len(spec_methods)} documented endpoints are implemented in router")


if __name__ == "__main__":
    main()
