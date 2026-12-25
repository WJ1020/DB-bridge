"""Collect third-party notices for the modules in the three desktop builds."""
from pathlib import Path
from subprocess import check_output
import json
import re


def go(*args):
    return check_output(["go", *args], text=True).strip()


def modules():
    cache = Path(go("env", "GOMODCACHE"))
    dependencies = set()
    for binary in [".build/db-bridge-arm64", "dist/windows-amd64/db-bridge.exe",
                   "dist/linux-arm64/db-bridge"]:
        for line in go("version", "-m", binary).splitlines():
            fields = line.split()
            if fields and fields[0] == "dep":
                dependencies.add(tuple(fields[1:3]))
    yield "Go", go("env", "GOVERSION"), Path(go("env", "GOROOT"))
    for name, version in sorted(dependencies):
        mod = re.sub("[A-Z]", lambda m: "!" + m[0].lower(), name)
        yield name, version, cache / f"{mod}@{version}"
    lock = json.loads(Path("frontend/package-lock.json").read_text())
    for name, data in lock["packages"].items():
        if name and (name.startswith("node_modules/@vue/") or
                     name in ("node_modules/vue", "node_modules/lucide-vue-next")):
            if "compiler" not in name and "server-renderer" not in name:
                yield name.removeprefix("node_modules/"), data["version"], Path("frontend") / name


def collect():
    with Path("THIRD_PARTY_NOTICES.txt").open("w", encoding="utf-8") as out:
        first = True
        for name, version, folder in modules():
            files = sorted(p for p in folder.iterdir()
                           if p.is_file() and p.stem.lower() in
                           {"license", "licence", "copying", "notice", "copyright"})
            if not files:
                raise ValueError(f"License missing for {name}")
            if not first:
                print(file=out)
            first = False
            print(f"=== {name} {version} ===", file=out)
            for i, file in enumerate(files):
                if i:
                    print(file=out)
                lines = file.read_text(encoding="utf-8").strip().splitlines()
                print("\n".join(line.rstrip() for line in lines), file=out)


if __name__ == "__main__":
    collect()
