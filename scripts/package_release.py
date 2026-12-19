#!/usr/bin/env python3
"""Package the verified Linux ARM64 executable and release sources."""
import argparse
import gzip
import hashlib
import io
import re
import stat
import tarfile
import zipfile
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
PLUGIN = ROOT / "plugin"
ZIP_DATE = (2026, 12, 7, 0, 0, 0)


def zip_entry(archive, name, data, mode=0o644):
    entry = zipfile.ZipInfo(name, ZIP_DATE)
    entry.create_system = 3
    entry.external_attr = (stat.S_IFREG | mode) << 16
    archive.writestr(entry, data, compress_type=zipfile.ZIP_DEFLATED)


def file_mode(path):
    return 0o755 if path.suffix in {".sh", ".cgi"} else 0o644


def verified_plugin_files():
    files = [
        PLUGIN / name
        for name in (
            "plugin.cfg", "preroot.sh", "preupgrade.sh", "postupgrade.sh",
            "postroot.sh", "uninstall/uninstall.sh",
            "webfrontend/htmlauth/index.cgi", "webfrontend/htmlauth/panel.cgi",
            "webfrontend/htmlauth/bridge-icon.png", "webfrontend/htmlauth/shell.css",
            "webfrontend/htmlauth/shell.js", "webfrontend/htmlauth/status.js",
        )
    ]
    files.extend(PLUGIN / f"icons/icon_{size}.png" for size in (64, 128, 256, 512))
    return files


def source_tarball(files):
    stream = io.BytesIO()
    with gzip.GzipFile(fileobj=stream, mode="wb", mtime=0) as compressed:
        with tarfile.open(fileobj=compressed, mode="w") as archive:
            for path in files:
                data = path.read_bytes()
                entry = tarfile.TarInfo(path.relative_to(ROOT).as_posix())
                entry.mode = file_mode(path)
                entry.size = len(data)
                archive.addfile(entry, io.BytesIO(data))
    return stream.getvalue()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("binary", type=Path)
    parser.add_argument("destination", type=Path)
    args = parser.parse_args()
    binary = args.binary.read_bytes()
    if binary[:6] != b"\x7fELF\x02\x01" or binary[18:20] != b"\xb7\x00":
        parser.error("the installer requires a Linux ARM64 ELF executable")

    version_source = (ROOT / "config.go").read_text()
    version = re.search(r'^const version = "([0-9.]+)-beta"$', version_source, re.M)
    if version is None:
        parser.error("expected a beta version in config.go")
    number = version.group(1)
    if f"\nVERSION={number}\n" not in (PLUGIN / "plugin.cfg").read_text():
        parser.error("config.go and plugin.cfg disagree on the version")
    release = f"{number}-beta"

    docs = [
        ROOT / name
        for name in (
            ".gitignore", "LICENSE", "README.md", "CHANGELOG.md", "SECURITY.md",
            "THIRD-PARTY-NOTICES.md", "Installation-Beta.md",
            "Beta-veroeffentlichen.md", "LoxWiki-Beta.txt", "go.mod", "go.sum",
            "scripts/package_release.py",
        )
    ]
    # The migration changes the distributed upstream components. Do not
    # produce an installer using only the previous Enbility license bundle.
    for module in (
        "github.com_evcc-io_eebus-go@v1.0.1",
        "github.com_evcc-io_ship-go@v1.0.0",
        "github.com_evcc-io_spine-go@v1.0.1",
        "github.com_evcc-io_zeroconf_v3@v3.1.0",
    ):
        if not (ROOT / "licenses" / module / "LICENSE").is_file():
            parser.error("release license review pending: " + module)
    licenses = sorted(p for p in (ROOT / "licenses").rglob("*") if p.is_file())
    if not licenses:
        parser.error("license files are missing")
    plugin_files = verified_plugin_files()
    sources = sorted(docs + licenses + plugin_files + list(ROOT.glob("*.go")) + [ROOT / "admin.html"])

    destination = args.destination
    destination.mkdir(parents=True, exist_ok=True)
    source = destination / f"EEBUS-Teilnehmer-{release}-Quellcode.zip"
    installer = destination / f"EEBUS-Teilnehmer-LoxBerry4-{release}-arm64.zip"
    with zipfile.ZipFile(source, "w") as archive:
        for path in sources:
            zip_entry(archive, path.relative_to(ROOT).as_posix(), path.read_bytes(), file_mode(path))

    with zipfile.ZipFile(installer, "w") as archive:
        zip_entry(archive, "bin/eebus-bridge", binary, 0o755)
        for path in plugin_files:
            zip_entry(archive, path.relative_to(PLUGIN).as_posix(), path.read_bytes(), file_mode(path))
        zip_entry(archive, "source.tar.gz", source_tarball(sources))
        for path in [ROOT / "LICENSE", ROOT / "THIRD-PARTY-NOTICES.md", *licenses]:
            zip_entry(archive, "data/" + path.relative_to(ROOT).as_posix(), path.read_bytes())

    checksum_lines = []
    for path in sorted([source, installer]):
        digest = hashlib.sha256(path.read_bytes()).hexdigest()
        checksum_lines.append(f"{digest}  {path.name}\n")
    (destination / "SHA256SUMS").write_text("".join(checksum_lines), encoding="ascii")


if __name__ == "__main__":
    main()
