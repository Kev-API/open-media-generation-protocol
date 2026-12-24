"""Inventory production modules compiled into the standalone Go binary."""
import io
import os
import pathlib
import subprocess

root = pathlib.Path(__file__).resolve().parents[1]
go_env = dict(os.environ, GOWORK="off", CGO_ENABLED="0", GOOS="linux")


def go(*args):
    return subprocess.check_output(["go", *args], cwd=root / "gateway", text=True, env=go_env).strip()


mods = go("list", "-mod=readonly", "-deps", "-f", "{{if .Module}}{{.Module.Path}}\t{{.Module.Version}}\t{{.Module.Dir}}{{end}}", ".")
goroot = pathlib.Path(go("env", "GOROOT"))
licenses = {"Go standard library": (goroot if (goroot / "LICENSE").is_file() else goroot.parent) / "LICENSE"}
for line in mods.splitlines():
    if not line:
        continue
    name, version, module_dir = line.split("\t", 2)
    directory = pathlib.Path(module_dir).resolve()
    if directory.is_relative_to(root):
        if not name.startswith("github.com/Kev-API/open-media-generation-protocol/"):
            raise RuntimeError("unexpected local dependency")
        continue
    licenses[name + " " + version] = directory / "LICENSE"

with io.StringIO() as out:
    for name, file in sorted(licenses.items()):
        print(name, file=out)
        print("~" * len(name), file=out)
        print("\n".join(s.rstrip() for s in file.read_text(encoding="utf-8").strip().splitlines()), file=out)
        print("---", file=out)
    (root / "gateway" / "THIRD-PARTY-NOTICES.txt").write_text(out.getvalue(), encoding="utf-8")
