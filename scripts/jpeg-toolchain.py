"""Build the pinned libjpeg-turbo tools from the official release archive."""

import hashlib
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tarfile
import tempfile
import urllib.request

VERSION = "3.2.1"
DIGEST = "c27ad72a68da151177929aa969ae773a2da5ac2af9ce946079314fdac8cece7f"
ROOT = Path(__file__).resolve().parents[1]
CACHE = ROOT / ".cache"
EXE = ".exe" if os.name == "nt" else ""


def main():
    name = f"libjpeg-turbo-{VERSION}"
    CACHE.mkdir(exist_ok=True)
    archive = CACHE / f"{name}.tar.gz"
    destination = CACHE / "jpeg-toolchain"
    if not archive.exists():
        url = f"https://github.com/libjpeg-turbo/libjpeg-turbo/releases/download/{VERSION}/{archive.name}"
        with urllib.request.urlopen(url, timeout=60) as response:
            data = response.read(8 * 1024 * 1024)
        if hashlib.sha256(data).hexdigest() != DIGEST:
            raise SystemExit("Incorrect libjpeg-turbo source SHA-256")
        archive.write_bytes(data)
    if hashlib.sha256(archive.read_bytes()).hexdigest() != DIGEST:
        raise SystemExit(f"Incorrect source SHA-256 for {archive}")
    with tempfile.TemporaryDirectory(dir=CACHE) as temp:
        work = Path(temp)
        with tarfile.open(archive, "r:gz") as source_archive:
            source_archive.extractall(work, filter="data")
        source = work / name
        build = work / "build"
        command = [
            "cmake", "-S", str(source), "-B", str(build), "-G", "Ninja", "-DCMAKE_BUILD_TYPE=Release",
            "-DENABLE_SHARED=OFF", "-DENABLE_STATIC=ON", "-DWITH_TURBOJPEG=OFF",
            "-DWITH_TOOLS=ON", "-DWITH_TESTS=OFF", "-DWITH_SYSTEM_SPNG=OFF",
            "-DWITH_SYSTEM_ZLIB=OFF",
        ]
        if os.name == "nt":
            command += ["-DCMAKE_C_COMPILER=gcc", "-DCMAKE_EXE_LINKER_FLAGS=-static-libgcc"]
        if sys.platform == "darwin":
            command += ["-DCMAKE_OSX_DEPLOYMENT_TARGET=13.0"]
        subprocess.run(command, check=True)
        subprocess.run(["cmake", "--build", str(build), "--parallel", "2",
                        "--target", "jpegtran-static", "cjpeg-static"], check=True)
        for folder in ("bin", "include", "lib", "licenses"):
            (destination / folder).mkdir(parents=True, exist_ok=True)
        for tool in ("jpegtran", "cjpeg"):
            shutil.copy2(build / f"{tool}-static{EXE}", destination / "bin" / f"{tool}{EXE}")
        for header in ("jpeglib.h", "jmorecfg.h", "jerror.h"):
            shutil.copy2(source / "src" / header, destination / "include" / header)
        shutil.copy2(build / "jconfig.h", destination / "include" / "jconfig.h")
        shutil.copy2(build / "libjpeg.a", destination / "lib" / "libjpeg.a")
        for license_name in ("LICENSE.md", "README.ijg"):
            shutil.copy2(source / license_name, destination / "licenses" / license_name)


if __name__ == "__main__":
    main()
