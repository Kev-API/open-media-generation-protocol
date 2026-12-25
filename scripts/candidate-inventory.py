"""Build a CycloneDX 1.5 inventory from the actual gateway, SDK packages and optional Alpine image."""
import argparse
import hashlib
import json
from pathlib import Path
import re
import subprocess
import tarfile
import zipfile

root = Path(__file__).resolve().parents[1]
parser = argparse.ArgumentParser()
parser.add_argument("gateway", type=Path)
parser.add_argument("wheel", type=Path)
parser.add_argument("npm", type=Path)
parser.add_argument("--image-id")
parser.add_argument("--apk-db", type=Path)
args = parser.parse_args()
if bool(args.image_id) != bool(args.apk_db):
    parser.error("supply the image ID and installed APK database together")
if args.image_id and not re.fullmatch("sha256:[a-f0-9]{64}", args.image_id):
    parser.error("expected an immutable Docker image ID")

components = []
refs = set()


def add(kind, name, version, *, source=None, license_name=None, digest=None):
    ref = f"{kind}:{name}@{version}"
    if not name or not version or ref in refs:
        raise ValueError("empty or duplicate component")
    refs.add(ref)
    item = {"type": kind, "bom-ref": ref, "name": name, "version": version}
    if source:
        digest = hashlib.sha256(source.read_bytes()).hexdigest()
    if digest:
        item["hashes"] = [{"alg": "SHA-256", "content": digest}]
    if license_name:
        item["licenses"] = [{"license": {"name": license_name}}]
    components.append(item)
    return ref


with zipfile.ZipFile(args.wheel) as archive:
    info, = [n for n in archive.namelist() if n.endswith(".dist-info/METADATA")]
    meta = archive.read(info).decode()
    if not any(n.endswith("/LICENSE") for n in archive.namelist()) or "Requires-Dist:" in meta:
        raise ValueError("check Python license or new runtime dependencies")
    package = re.search(r"(?m)^Name: (.+)$", meta)[1]
    version = re.search(r"(?m)^Version: (.+)$", meta)[1]
    if package != "omgp-client" or version != "0.1.0.dev0":
        raise ValueError("unexpected Python package")
    add("library", package, version, source=args.wheel, license_name="Apache-2.0")

with tarfile.open(args.npm, "r:gz") as archive:
    info = json.load(archive.extractfile("package/package.json"))
    archive.getmember("package/LICENSE")
    if (info["name"] != "@omgp/client" or info["version"] != "0.1.0-draft.0"
            or info.get("dependencies") or info["license"] != "Apache-2.0"):
        raise ValueError("check TypeScript name, version, license or new runtime dependencies")
    add("library", info["name"], info["version"], source=args.npm, license_name=info["license"])

lines = subprocess.check_output(["go", "version", "-m", str(args.gateway)], text=True).splitlines()
prefix = "github.com/Kev-API/open-media-generation-protocol/"
if not any(line.split() == ["path", prefix + "gateway"] for line in lines):
    raise ValueError("expected a standalone Go gateway")
gateway = add("application", "omgp-gateway", "0.1.0-draft", source=args.gateway, license_name="Apache-2.0")
compiled = [add("library", "Go standard library", lines[0].split()[-1], license_name="BSD-3-Clause")]
notices = (root / "gateway/THIRD-PARTY-NOTICES.txt").read_text()
for line in lines[1:]:
    fields = line.split()
    if fields[:1] != ["dep"]:
        continue
    module, version = fields[1:3]
    own = module.startswith(prefix)
    if not own and f"{module} {version}\n" not in notices:
        raise ValueError(f"missing dependency notice for {module}")
    compiled.append(add("library", module, "0.1.0-draft" if own else version,
                        license_name="Apache-2.0" if own else None))
if len(compiled) < 2:
    raise ValueError("missing compiled modules")
dependencies = [{"ref": gateway, "dependsOn": sorted(compiled)}]
if args.apk_db:
    image = add("container", "omgp-gateway", args.image_id, digest=args.image_id[7:])
    packages = []
    for record in args.apk_db.read_text().strip().split("\n\n"):
        fields = dict(line.split(":", 1) for line in record.splitlines() if line.startswith(("P:", "V:", "L:")))
        if "P" in fields:
            packages.append(add("library", "alpine/" + fields["P"], fields["V"], license_name=fields.get("L")))
    if not packages:
        raise ValueError("empty APK database")
    dependencies.append({"ref": image, "dependsOn": sorted([gateway, *packages])})
print(json.dumps({"bomFormat": "CycloneDX", "specVersion": "1.5", "version": 1,
                  "components": sorted(components, key=lambda v: v["bom-ref"]),
                  "dependencies": dependencies}, indent=2))
