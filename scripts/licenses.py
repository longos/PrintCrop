"""Install notices for the packages selected by the native and frontend builds."""

import json
from pathlib import Path
import re
import shutil
import subprocess
import sys
import tempfile

ROOT = Path(__file__).resolve().parents[1]
TAGS = "desktop production"
IJG_NOTICE = "This software is based in part on the work of the Independent JPEG Group."
LICENSE_FILES = re.compile(
    r"(license|licence|copying|notice|patents|third[-_ ]?party[-_ ]?notice(?:s|text)?)([._-].*)?", re.IGNORECASE
)


def notices(source, target):
    files = [p for p in source.iterdir() if p.is_file() and LICENSE_FILES.fullmatch(p.name)]
    if not any(p.name.lower().startswith(("license", "licence", "copying")) for p in files):
        raise SystemExit(f"No license found in {source}")
    target.mkdir(parents=True, exist_ok=True)
    # Go module files can be read-only. Stage writable copies and replace
    # previously packaged notices without opening them for writing.
    with tempfile.TemporaryDirectory(dir=target) as stage:
        for path in files:
            copy = Path(stage) / path.name
            shutil.copyfile(path, copy)
            copy.replace(target / path.name)


def collect(destination, jpeg_docs):
    destination.mkdir(parents=True, exist_ok=True)
    shutil.copy2(ROOT / "LICENSE", destination / "PrintCrop-LICENSE.txt")
    shutil.copy2(ROOT / "NOTICE", destination / "PrintCrop-NOTICE.txt")
    shutil.copy2(ROOT / "doc/licencje.md", destination / "Licencje.md")
    jpeg = destination / "libjpeg-turbo"
    jpeg.mkdir(exist_ok=True)
    for name in ("LICENSE.md", "README.ijg"):
        shutil.copy2(jpeg_docs / name, jpeg / name)
    (jpeg / "NOTICE.txt").write_text(IJG_NOTICE + "\n", encoding="utf-8")

    goroot = Path(subprocess.check_output(["go", "env", "GOROOT"], text=True).strip())
    notices(goroot if (goroot / "LICENSE").is_file() else goroot.parent, destination / "go-stdlib")
    goos = subprocess.check_output(["go", "env", "GOOS"], text=True).strip()
    if goos == "linux":
        system = destination / "linux-system-libraries"
        system.mkdir(exist_ok=True)
        for license_name in ("LGPL-2.0.txt", "LGPL-2.1.txt"):
            shutil.copy2(ROOT / "doc" / "licencje" / license_name, system / license_name)
    packages = subprocess.check_output(
        ["go", "list", "-deps", "-tags", TAGS, "-f",
         "{{with .Module}}{{if not .Main}}{{.Path}}\t{{.Version}}\t{{.Dir}}{{end}}{{end}}", "."],
        cwd=ROOT, text=True,
    )
    for entry in sorted(set(packages.splitlines()) - {""}):
        module, version, path = entry.split("\t")
        location = Path(path)
        target = destination / "go" / (module.replace("/", "_") + "@" + version)
        notices(location, target)
        if module == "github.com/wailsapp/wails/v3":
            for vendored in ("internal/go-common-file-dialog", "internal/webview2/webviewloader"):
                notices(location / vendored, target / vendored.rsplit("/", 1)[-1])

    frontend = ROOT / "frontend"
    inventory = json.loads((frontend / "dist/bundled-packages.json").read_text(encoding="utf-8"))
    locked = json.loads((frontend / "package-lock.json").read_text(encoding="utf-8"))["packages"]
    for package in inventory:
        source = frontend / "node_modules" / package
        version = json.loads((source / "package.json").read_text(encoding="utf-8"))["version"]
        if locked[f"node_modules/{package}"]["version"] != version:
            raise SystemExit(f"Incorrect version of {package}")
        notices(source, destination / "npm" / (package.replace("/", "_") + "@" + version))


if __name__ == "__main__":
    collect(Path(sys.argv[1]), Path(sys.argv[2]))
