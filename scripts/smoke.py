"""Exercise an actual release executable through MCP stdio with an empty home."""
import argparse
import json
import os
from pathlib import Path
import subprocess
import tempfile


def check(executable, arch):
    args = [str(executable.resolve(strict=True)), "--mcp"]
    if arch:
        args = ["/usr/bin/arch", "-" + arch] + args
    messages = [
        {"id": 1, "method": "initialize", "params": {
            "protocolVersion": "2025-11-25", "capabilities": {},
            "clientInfo": {"name": "release-smoke", "version": "1.0"},
        }},
        {"method": "notifications/initialized"},
        {"id": 2, "method": "tools/list"},
        {"id": 3, "method": "tools/call", "params": {
            "name": "list_connections", "arguments": {},
        }},
        {"id": 4, "method": "tools/call", "params": {
            "name": "execute_query",
            "arguments": {"connection": "missing", "sql": "SELECT 1"},
        }},
    ]
    with tempfile.TemporaryDirectory() as home:
        env = dict(os.environ, HOME=home, USERPROFILE=home, APPDATA=home,
                   XDG_CONFIG_HOME=home, CODEX_HOME=home)
        with subprocess.Popen(args, stdin=subprocess.PIPE, stdout=subprocess.PIPE,
                              text=True, encoding="utf-8", env=env) as proc:
            replies = []
            for msg in messages:
                proc.stdin.write(json.dumps(dict(msg, jsonrpc="2.0")) + "\n")
                proc.stdin.flush()
                if "id" in msg:
                    obj = json.loads(proc.stdout.readline())
                    assert obj.get("id") == msg["id"] and "result" in obj
                    replies.append(obj["result"])
            proc.stdin.close()
            assert proc.wait(timeout=10) == 0
    assert replies[0]["serverInfo"]["name"] == "db-bridge"
    assert {x["name"] for x in replies[1]["tools"]} == {
        "list_connections", "list_databases", "list_tables", "describe_table",
        "execute_query", "explain_query",
    }
    assert replies[2]["structuredContent"]["connections"] == []
    assert replies[3]["isError"]
    print(f"{arch or 'native'}: MCP handshake, six tools, empty catalog, denied query OK")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("executable", type=Path)
    parser.add_argument("--mac-arch", choices=["arm64", "x86_64"])
    options = parser.parse_args()
    check(options.executable, options.mac_arch)
