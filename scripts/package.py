"""Build and smoke-test portable PrintCrop packages on a native runner."""

import os
from pathlib import Path
import plistlib
import re
import shutil
import struct
import subprocess
import sys
import tarfile
import tempfile

from licenses import collect, TAGS

ROOT = Path(__file__).resolve().parents[1]
CACHE = ROOT / ".cache"
OUTPUT = ROOT / "bin" / "release"
JPEG = CACHE / "jpeg-toolchain"
JPEG_VERSION = "3.2.1"
PLATFORMS = {
    "darwin": ("macos-arm64", "arm64", "zip"),
    "linux": ("linux-amd64", "amd64", "tar.gz"),
    "windows": ("windows-amd64", "amd64", "zip"),
}


def version():
    value = (ROOT / "VERSION").read_text(encoding="utf-8").strip()
    if not re.fullmatch(r"(?:0|[1-9][0-9]*)(?:\.(?:0|[1-9][0-9]*)){2}", value):
        raise SystemExit("VERSION must contain a stable major.minor.patch version")
    return value


def app_plist(output):
    with (ROOT / "scripts/Info.plist").open("rb") as f:
        info = plistlib.load(f)
    release = version()
    major, minor, patch = release.split(".")
    # Apple's build version has a positive first component.
    info.update(CFBundleShortVersionString=release, CFBundleVersion=f"{int(major)+1}.{minor}.{patch}")
    with output.open("wb") as f:
        plistlib.dump(info, f)


def run(*args, **kwargs):
    subprocess.run(args, cwd=ROOT, check=True, **kwargs)


def output(*args):
    return subprocess.check_output(args, cwd=ROOT, text=True, stderr=subprocess.STDOUT).strip()


def package_paths(root, goos):
    if goos == "darwin":
        base = root / "PrintCrop.app" / "Contents"
        return base / "MacOS/PrintCrop", base / "MacOS/jpegtran", base / "Resources/Licenses"
    base = root / "PrintCrop"
    ext = ".exe" if goos == "windows" else ""
    return base / f"PrintCrop{ext}", base / f"jpegtran{ext}", base / "Licenses"


def verify_native(app, jpegtran, goos, arch):
    for binary in (app, jpegtran):
        print(f"Checking {binary.name}", flush=True)
        if goos == "darwin":
            run("lipo", binary, "-verify_arch", arch)
            deps = output("otool", "-L", binary).splitlines()[1:]
            if any(not line.strip().startswith(("/usr/lib/", "/System/Library/")) for line in deps):
                raise SystemExit(f"Non-system dylib dependency in {binary}: {deps}")
        elif goos == "linux":
            header = output("readelf", "-h", binary)
            deps = output("ldd", binary)
            if "Advanced Micro Devices X86-64" not in header or "not found" in deps:
                raise SystemExit(f"Incorrect arch or unresolved dependencies in {binary}: {deps}")
            if binary == app and not all(re.search(name+r" => /", deps) for name in
                                        (r"libgtk-4\.so\.\d+", r"libwebkitgtk-6\.0\.so\.\d+")):
                raise SystemExit(f"Expected system GTK4 and WebKitGTK shared libraries: {deps}")
            if binary == jpegtran and re.search(r"libjpeg|libturbojpeg", deps):
                raise SystemExit("Packaged jpegtran must link libjpeg statically")
        else:
            with binary.open("rb") as f:
                dos = f.read(64)
                f.seek(struct.unpack_from("<I", dos, 60)[0])
                pe = f.read(6)
            if dos[:2] != b"MZ" or pe != b"PE\x00\x00\x64\x86":
                raise SystemExit(f"Expected an AMD64 PE binary: {binary}")
            deps = output("objdump", "-p", binary)
            if "DLL Name:" not in deps or re.search(r"DLL Name:.*(?:jpeg|libgcc|libwinpthread|libstdc\+\+)", deps, re.I):
                raise SystemExit(f"Unexpected redistributable DLL dependency in {binary}")


def smoke(root, goos, arch):
    app, jpegtran, licenses = package_paths(root, goos)
    verify_native(app, jpegtran, goos, arch)
    for name in ("PrintCrop-LICENSE.txt", "PrintCrop-NOTICE.txt", "libjpeg-turbo/LICENSE.md",
                 "libjpeg-turbo/README.ijg", "libjpeg-turbo/NOTICE.txt", "go-stdlib/LICENSE"):
        if not (licenses / name).is_file():
            raise SystemExit(f"Missing packaged notice: {name}")
    for name in ("LICENSE", "NOTICE"):
        if (licenses / f"PrintCrop-{name}.txt").read_bytes() != (ROOT / name).read_bytes():
            raise SystemExit(f"Packaged {name} differs from repository")
    if goos == "linux":
        for name in ("LGPL-2.0.txt", "LGPL-2.1.txt"):
            if not (licenses / "linux-system-libraries" / name).is_file():
                raise SystemExit(f"Missing Linux library license: {name}")
    env = os.environ.copy()
    for key in list(env):
        if key.startswith(("DYLD_", "LD_LIBRARY_PATH", "LD_PRELOAD")):
            env.pop(key)
    if goos == "windows":
        system = Path(env["SystemRoot"])
        env["PATH"] = os.pathsep.join(map(str, (system / "System32", system)))
    else:
        env["PATH"] = "/usr/bin:/bin"
    identity = subprocess.check_output([jpegtran, "-version"], env=env, text=True,
                                       stderr=subprocess.STDOUT, timeout=10)
    if not identity.startswith(f"libjpeg-turbo version {JPEG_VERSION} "):
        raise SystemExit(f"Unexpected jpegtran version: {identity}")
    # Wait for the app to crop a synthetic JPEG, mount Svelte and respond via Wails.
    subprocess.run([app, "--smoke-test"], cwd=root, env=env, timeout=60, check=True)


def archive(root, unpacked, filename, goos, extension):
    if goos == "darwin":
        run("ditto", "-c", "-k", "--norsrc", "--noextattr", "--keepParent", root / "PrintCrop.app", filename)
        run("ditto", "-x", "-k", filename, unpacked)
    elif extension == "tar.gz":
        with tarfile.open(filename, "w:gz") as compressed:
            compressed.add(root / "PrintCrop", arcname="PrintCrop")
        with tarfile.open(filename, "r:gz") as compressed:
            compressed.extractall(unpacked, filter="data")
    else:
        shutil.make_archive(str(filename.with_suffix("")), "zip", root, "PrintCrop")
        shutil.unpack_archive(filename, unpacked)


def install_macos_app(verified_app):
    destination = OUTPUT.parent / verified_app.name
    previous = None
    if destination.exists() or destination.is_symlink():
        previous = Path(tempfile.mkdtemp(prefix="previous-app-", dir=CACHE)) / destination.name
        destination.rename(previous)
    try:
        verified_app.rename(destination)
    except OSError:
        if previous is not None:
            previous.rename(destination)
        raise
    print(f"Built {destination}")
    if previous is not None:
        print(f"Previous app kept at {previous}")


def package_local(install_app=False):
    goos, arch = output("go", "env", "GOOS", "GOARCH").splitlines()
    if install_app and (goos, arch) != ("darwin", "arm64"):
        raise SystemExit("make app requires macOS ARM64. Use package.py local on other platforms.")
    label, expected, extension = PLATFORMS[goos]
    if arch != expected:
        raise SystemExit(f"Expected a native {label} runner")
    os.environ["CGO_ENABLED"] = "0" if goos == "windows" else "1"
    desktop_flags = []
    if goos == "darwin":
        os.environ["MACOSX_DEPLOYMENT_TARGET"] = "13.0"
        os.environ.setdefault("CGO_CFLAGS", "-O2 -g -mmacosx-version-min=13.0")
        desktop_flags = ["-ldflags", "-extldflags=-mmacosx-version-min=13.0"]
    os.environ["PRINTCROP_JPEG"] = str(JPEG)
    os.environ["GOCACHE"] = str(CACHE / "go")
    os.environ["PATH"] = str(JPEG / "bin") + os.pathsep + os.environ["PATH"]
    go_files = [*ROOT.glob("*.go"), *ROOT.glob("cmd/**/*.go"), *ROOT.glob("internal/**/*.go"),
                *ROOT.glob("scripts/*.go")]
    if unformatted := output("gofmt", "-l", *go_files):
        raise SystemExit(f"Run gofmt on these files:\n{unformatted}")
    for command in (
        ("test", "./..."), ("vet", "./..."), ("build", "./..."),
        ("vet", "-tags", "integration", "./..."),
        ("test", "-tags", "integration", "-count=1", "./..."),
        ("vet", "-tags", TAGS, "./..."),
        ("test", "-tags", TAGS, *desktop_flags, "."),
    ):
        run("go", *command)

    OUTPUT.mkdir(parents=True, exist_ok=True)
    file_name = f"PrintCrop-{version()}-{label}.{extension}"
    with tempfile.TemporaryDirectory(dir=CACHE) as tmp:
        stage, unpacked = Path(tmp) / "stage", Path(tmp) / "sprawdzony pakiet"
        unpacked.mkdir()
        app, engine, licenses = package_paths(stage, goos)
        app.parent.mkdir(parents=True)
        ldflags = "-s -w"
        if goos == "darwin":
            ldflags += " -extldflags=-mmacosx-version-min=13.0"
            app_plist(app.parent.parent / "Info.plist")
        elif goos == "windows":
            ldflags += " -H windowsgui"
        run("go", "build", "-trimpath", "-tags", TAGS, "-ldflags", ldflags, "-o", app, ".")
        shutil.copy2(JPEG / "bin" / engine.name, engine)
        collect(licenses, JPEG / "licenses")
        if goos == "darwin":
            shutil.copy2(ROOT / "scripts/PrintCrop.icns", licenses.parent / "PrintCrop.icns")
            run("plutil", "-lint", app.parent.parent / "Info.plist")
        else:
            requirements = (
                "Wymaga systemowego Microsoft Edge WebView2 Evergreen.\n" if goos == "windows" else
                "PrintCrop używa systemowych GTK4 i WebKitGTK 6.0.\n"
                "Biblioteki są ładowane dynamicznie i podlegają własnym licencjom, m.in. LGPL.\n"
                "Teksty LGPL są w folderze Licenses/linux-system-libraries.\n"
            )
            (app.parent / "README.txt").write_text(
                f"PrintCrop {version()}\n\nUruchom {app.name} z rozpakowanego folderu.\n"
                + requirements + "\nAutorstwo i licencje są w folderze Licenses.\n", encoding="utf-8"
            )
        filename = Path(tmp) / file_name
        archive(stage, unpacked, filename, goos, extension)
        smoke(unpacked, goos, arch)
        shutil.copy2(filename, OUTPUT / file_name)
        if install_app:
            install_macos_app(unpacked / "PrintCrop.app")


if __name__ == "__main__":
    if sys.argv[1:] in (["local"], ["ci"]):
        package_local()
    elif sys.argv[1:] == ["app"]:
        package_local(install_app=True)
    elif len(sys.argv) == 3 and sys.argv[1] == "plist":
        app_plist(Path(sys.argv[2]))
    else:
        raise SystemExit("Usage: package.py local | app | plist PATH")
