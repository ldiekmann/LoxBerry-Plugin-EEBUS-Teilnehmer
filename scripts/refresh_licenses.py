#!/usr/bin/env python3
"""Collect original license texts for the exact Go module graph and binary."""
import argparse
import hashlib
import json
import os
import re
import shutil
import subprocess
import tempfile
from pathlib import Path
from urllib.parse import quote

ROOT = Path(__file__).resolve().parents[1]
ENV = dict(os.environ, GOTOOLCHAIN="local")
NOTICE = "THIRD-PARTY-NOTICES.md"
MANIFEST = "manifest.json"
LICENSE_NAME = re.compile(
    r"^(?:licen[cs]e|copying|copyright|notice|patents?|authors?|contributors?|"
    r"unlicense|epl-v20|edl-v10)(?:$|[._-])", re.I
)


def go(*args):
    return subprocess.check_output(
        ["go", *args], cwd=ROOT, env=ENV, text=True
    )


def objects(text):
    decoder = json.JSONDecoder()
    while text.strip():
        text = text.lstrip()
        item, end = decoder.raw_decode(text)
        yield item
        text = text[end:]


def sha256(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def license_files(source):
    """Keep the original relative paths, including nested license notices."""
    result = []
    for path in sorted(source.rglob("*")):
        if not path.is_file() or path.is_symlink():
            continue
        rel = path.relative_to(source)
        if ".git" in rel.parts or path.suffix.lower() in {
            ".go", ".c", ".h", ".py", ".js", ".ts", ".rs", ".class", ".exe"
        }:
            continue
        if LICENSE_NAME.match(path.name) or any(
            x.lower() in {"licenses", "licences", "license", "licence"}
            for x in rel.parts[:-1]
        ):
            result.append(rel)
    if not any(re.match(r"^(?:licen[cs]e|copying|unlicense|epl-v20|edl-v10)(?:$|[._-])", rel.name, re.I)
               or any(x.lower() in {"licenses", "licences"} for x in rel.parts[:-1]) for rel in result):
        raise ValueError(f"No original license texts found in {source}")
    return result


def copy_licenses(source, destination):
    files = license_files(source)
    for rel in files:
        target = destination / rel
        target.parent.mkdir(parents=True, exist_ok=True)
        shutil.copyfile(source / rel, target)
    return files


def binary_metadata(binary):
    lines = go("version", "-m", str(binary)).splitlines()
    toolchain = lines[0].rsplit(": ", 1)[-1].strip()
    if not re.fullmatch(r"go\d+\.\d+\.\d+", toolchain):
        raise ValueError("Unexpected binary toolchain: " + toolchain)
    deps, build = {}, {}
    main = None
    for line in lines[1:]:
        fields = line.strip().split("\t")
        if fields[0] == "=>":
            raise ValueError("Dependency replacements require manual license review")
        if fields[0] == "dep" and len(fields) >= 3:
            deps[fields[1]] = fields[2]
        if fields[0] == "path" and len(fields) >= 2:
            main = fields[1]
        if fields[0] == "build" and len(fields) >= 2 and "=" in fields[1]:
            key, value = fields[1].split("=", 1)
            build[key] = value.strip('"')
    if main != "loxberry-eebus-bridge":
        raise ValueError("Unexpected executable: " + str(main))
    if (build.get("GOOS"), build.get("GOARCH"), build.get("CGO_ENABLED")) != ("linux", "arm64", "0"):
        raise ValueError("Expected Linux ARM64 executable built with CGO_ENABLED=0")
    if toolchain != go("env", "GOVERSION").strip():
        raise ValueError("Go distribution does not match the binary toolchain")
    return toolchain, deps


def links(files):
    return ", ".join(f"[{Path(name).name}]({quote(name, safe='/@')})" for name in files)


def module_row(module):
    path, version = module["path"], module["version"]
    return f"| [{path}](https://pkg.go.dev/{path}@{version}) | `{version}` | {links(module['files'])} |"


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("binary", type=Path)
    args = parser.parse_args()
    binary = args.binary.resolve(strict=True)
    data = binary.read_bytes()
    if data[:6] != b"\x7fELF\x02\x01" or data[18:20] != b"\xb7\x00":
        parser.error("Expected Linux ARM64 ELF executable")
    release = re.search(r'^const version = "([0-9.]+-beta)"$', (ROOT / "config.go").read_text(), re.M)
    if not release:
        parser.error("Version missing from config.go")
    release = release.group(1)
    if f"\nVERSION={release.removesuffix('-beta')}\n" not in (ROOT / "plugin/plugin.cfg").read_text():
        parser.error("Plugin version mismatch")

    # The Go tool validates module checksums and the cache before copying.
    print(go("mod", "verify").strip())
    toolchain, deps = binary_metadata(binary)
    graph = list(objects(go("list", "-mod=readonly", "-m", "-json", "all")))
    modules = {}
    for item in graph:
        if item.get("Main"):
            continue
        if item.get("Replace") or not item.get("Version") or not item.get("Dir"):
            parser.error(f"Unresolved/replaced module: {item['Path']}; run go mod download all first")
        modules[item["Path"]] = item
    if any(path not in modules or modules[path]["Version"] != version
           for path, version in deps.items()):
        parser.error("The binary dependencies do not match the selected module graph")

    # Stage everything first. If a source file is missing, the old bundle is
    # untouched. Never download license texts independently from the modules.
    with tempfile.TemporaryDirectory(prefix=".eebus-licenses-", dir=ROOT) as temp:
        staging = Path(temp)
        bundle = staging / "licenses"
        bundle.mkdir()
        entries = []
        for path, item in sorted(modules.items()):
            version = item["Version"]
            directory = path.replace("/", "_") + "@" + version
            rels = copy_licenses(Path(item["Dir"]), bundle / directory)
            entries.append({
                "path": path, "version": version, "binary": path in deps,
                "files": [f"licenses/{directory}/{rel.as_posix()}" for rel in rels]
            })

        goroot = Path(go("env", "GOROOT").strip())
        go_dir = "Go-" + toolchain.removeprefix("go")
        godest = bundle / go_dir
        godest.mkdir()
        gofiles = []
        for name in ("LICENSE", "PATENTS", "AUTHORS", "CONTRIBUTORS"):
            src = goroot / name
            if not src.is_file() and goroot.name == "libexec":
                src = goroot.parent / name
            if name in {"LICENSE", "PATENTS"} or src.is_file():
                shutil.copyfile(src, godest / name)
                gofiles.append(f"licenses/{go_dir}/{name}")

        vendor = goroot / "src/vendor"
        vendor_manifest = vendor / "modules.txt"
        vendor_dest = godest / "vendor"
        vendor_dest.mkdir()
        shutil.copyfile(vendor_manifest, vendor_dest / "modules.txt")
        vendor_entries = []
        for line in vendor_manifest.read_text().splitlines():
            match = re.match(r"^# (\S+) (v\S+)$", line)
            if not match:
                continue
            path, version = match.groups()
            rels = copy_licenses(vendor / path, vendor_dest / path)
            vendor_entries.append({
                "path": path, "version": version,
                "files": [f"licenses/{go_dir}/vendor/{path}/{rel.as_posix()}" for rel in rels]
            })
        if not vendor_entries:
            parser.error("Go vendor module metadata missing")

        paho = next((entry for entry in entries if entry["path"] == "github.com/eclipse/paho.mqtt.golang"), None)
        if paho is None or not {"edl-v10", "epl-v20"} <= {Path(name).name for name in paho["files"]}:
            parser.error("Paho alternative license texts missing; review manually")

        rows = [
            f"# Third-Party Notices · {release}",
            "",
            "Die [MIT-Lizenz](LICENSE) gilt für den eigenen Plugin-Code. Die unten verlinkten unveränderten Lizenztexte stammen aus den per Go-Modulchecksumme geprüften Originalmodulen bzw. der beim Build verwendeten Go-Distribution.",
            "Im Installationsarchiv liegen die Beilagen unter `data/licenses/`.",
            "",
            "## Go-Laufzeit und Standardbibliothek",
            "",
            f"Die statische Linux-ARM64-Datei wurde mit [{toolchain}](https://go.dev/dl/) gebaut. Originaltexte: {links(gofiles)}.",
            f"Die Go-internen Vendor-Beilagen stammen aus derselben Distribution; [Modulverzeichnis](licenses/{go_dir}/vendor/modules.txt). Die Tabelle enthält alle Vendor-Module dieser Distribution, nicht nur tatsächlich gelinkte Packages.",
            "",
            "| Modul | Version | Originaltexte |",
            "| --- | --- | --- |",
        ]
        rows.extend(module_row(entry) for entry in vendor_entries)
        rows.extend([
            "", "## Go-Abhängigkeitsgraph", "",
            "Die erste Tabelle enthält die im ARM64-Binary ausgewiesenen Module. Die zweite enthält die weiteren aufgelösten Module (z. B. Test- und Werkzeugabhängigkeiten). Die Originaltexte sind maßgeblich; die Sammlung ist keine eigenständige juristische Lizenzklassifikation.",
            "Paho MQTT wird wie bisher unter der Eclipse Distribution License 1.0 weitergegeben; der alternative EPL-2.0-Text und das Upstream-Notice bleiben beigefügt.",
        ])
        for heading, linked in (("Eingebundene Go-Module", True), ("Weitere aufgelöste Go-Module", False)):
            rows.extend(["", f"## {heading}", "", "| Modul und Versionsquelle | Version | Originaltexte |", "| --- | --- | --- |"])
            rows.extend(module_row(entry) for entry in entries if entry["binary"] == linked)
        rows.extend([
            "", "## Plattform und Projektmaterial", "",
            "`LoxBerry::Web`, Perl, Apache/CGI und systemd stammen vom Zielsystem. Das Paket enthält dazu das eigene CGI und die eigenen Installationsskripte. Das [LoxBerry-Beispielplugin](https://github.com/mschlenstedt/LoxBerry-Plugin-SamplePlugin-V4/tree/8d665d3d902cfc56b9bf377624dd434e187c0045) diente beim Herkunftsabgleich als Vergleichsquelle.",
            "Die Bilddateien stammen aus dem bereitgestellten 0.1.11-Paket. Die Lizenzangabe für den Plugin-Code enthält keine Aussage zur Markenfreigabe.",
        ])
        notices = staging / NOTICE
        notices.write_text("\n".join(rows) + "\n", encoding="utf-8")
        files = {
            path.relative_to(staging).as_posix(): sha256(path)
            for path in sorted(bundle.rglob("*")) if path.is_file()
        }
        manifest = {
            "schema": 1, "release": release, "toolchain": toolchain,
            "binary_sha256": sha256(binary), "notices_sha256": sha256(notices),
            "modules": entries, "go_vendor": vendor_entries, "files": files
        }
        (bundle / MANIFEST).write_text(json.dumps(manifest, indent=2, sort_keys=True) + "\n", encoding="utf-8")

        # Backup/rollback for the two tracked outputs only.
        old_bundle = ROOT / "licenses"
        old_notice = ROOT / NOTICE
        backup_bundle = staging / "previous-licenses"
        backup_notice = staging / "previous-notices"
        old_bundle.rename(backup_bundle)
        try:
            old_notice.rename(backup_notice)
            bundle.rename(old_bundle)
            notices.rename(old_notice)
        except Exception:
            if old_bundle.exists():
                old_bundle.rename(staging / "failed-licenses")
            backup_bundle.rename(old_bundle)
            if backup_notice.exists():
                if old_notice.exists():
                    old_notice.unlink()
                backup_notice.rename(old_notice)
            raise
        print(f"{release}: {len(entries)} module packages, {len(deps)} linked modules, "
              f"{len(vendor_entries)} Go vendor modules, {len(files)} original files collected.")
        print("License manifest bound to SHA256 " + manifest["binary_sha256"])


if __name__ == "__main__":
    main()
