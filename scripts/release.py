"""Plan a release, then assemble and publish it only on a verified master push."""

import hashlib
import json
import os
from pathlib import Path
import re
import subprocess
import sys

from package import PLATFORMS, ROOT, version

LINUX_NOTICE_PREFIX = "Required Notice: Linux shared-library exception."


def notes_for(number):
    changelog = (ROOT / "CHANGELOG.md").read_text(encoding="utf-8")
    headings = list(re.finditer(r"^## (.+)$", changelog, re.MULTILINE))
    matches = [
        (i, heading) for i, heading in enumerate(headings)
        if re.fullmatch(re.escape(number) + r"(?:\s+—\s+.+)?", heading[1])
    ]
    if len(matches) != 1:
        raise SystemExit(f"CHANGELOG.md needs exactly one heading for {number}")
    i, heading = matches[0]
    end = headings[i + 1].start() if i + 1 < len(headings) else len(changelog)
    notes = changelog[heading.end():end].strip()
    if not notes:
        raise SystemExit(f"No release notes for {number}")
    return notes + "\n"


def previous_version(before):
    if not re.fullmatch(r"[a-f0-9]{40}", before) or int(before, 16) == 0:
        return None
    subprocess.run(["git", "cat-file", "-e", before + "^{commit}"], cwd=ROOT, check=True)
    for name in ("VERSION", "README.md"):
        contents = subprocess.run(["git", "show", f"{before}:{name}"], cwd=ROOT, text=True,
                                  capture_output=True)
        if contents.returncode != 0:
            continue
        match = re.fullmatch(r"([0-9]+\.[0-9]+\.[0-9]+)", contents.stdout.strip())
        if name == "README.md":
            match = re.search(r"^# PrintCrop ([0-9]+\.[0-9]+\.[0-9]+)\s*$",
                              contents.stdout, re.MULTILINE)
        if match:
            return match[1]
    return None


def version_tuple(text):
    return tuple(map(int, text.split(".")))


def plan():
    number = version()
    notes_for(number)
    release = False
    if os.environ["GITHUB_EVENT_NAME"] == "push" and os.environ["GITHUB_REF"] == "refs/heads/master":
        with open(os.environ["GITHUB_EVENT_PATH"], encoding="utf-8") as event:
            previous = previous_version(json.load(event)["before"])
        if previous is not None and version_tuple(previous) > version_tuple(number):
            raise SystemExit(f"VERSION must not decrease from {previous} to {number}")
        release = previous is not None and version_tuple(previous) < version_tuple(number)
    with open(os.environ["GITHUB_OUTPUT"], "a", encoding="utf-8") as output:
        output.write(f"version={number}\nrelease={str(release).lower()}\n")


def digest(path):
    with path.open("rb") as file:
        return hashlib.file_digest(file, "sha256").hexdigest()


def assets_for(directory, number, platforms=None):
    formats = {label: suffix for label, _, suffix in PLATFORMS.values()}
    selected = set(formats if platforms is None else platforms)
    if not selected or not selected <= formats.keys():
        raise SystemExit("Expected supported release platforms")
    expected = {f"PrintCrop-{number}-{label}.{formats[label]}" for label in selected}
    archives = [directory / name for name in sorted(expected)]
    if {p.name for p in directory.iterdir() if p.suffix in {".zip", ".gz"}} != expected:
        raise SystemExit(f"Expected exactly these release archives: {', '.join(sorted(expected))}")
    if any(not archive.is_file() or archive.stat().st_size == 0 for archive in archives):
        raise SystemExit("Release package is missing or empty")
    sums = directory / "SHA256SUMS"
    sums.write_text("".join(f"{digest(archive)}  {archive.name}\n" for archive in archives),
                    encoding="utf-8", newline="\n")
    return [*archives, sums]


def gh(*args):
    return subprocess.check_output(["gh", *map(str, args)], cwd=ROOT, text=True).strip()


def verify_tag(repo, tag, sha, *, required=False):
    ref = f"refs/tags/{tag}"
    matches = [it["object"] for it in json.loads(gh("api", f"repos/{repo}/git/matching-refs/tags/{tag}"))
               if it["ref"] == ref]
    if not matches:
        if required:
            raise SystemExit(f"Published release {tag} has no matching tag")
        return
    target = matches[0]
    for _ in range(8):
        if target["type"] == "commit" and target["sha"] == sha:
            return
        if target["type"] != "tag":
            break
        target = json.loads(gh("api", f"repos/{repo}/git/tags/{target['sha']}"))["object"]
    raise SystemExit(f"{tag} does not point to the tested commit")


def publish(directory, platforms=None):
    if os.environ.get("GITHUB_EVENT_NAME") != "push" or os.environ.get("GITHUB_REF") != "refs/heads/master":
        raise SystemExit("Releases require a push to master")
    if platforms is None or "linux-amd64" in platforms:
        notice = ROOT / "NOTICE"
        if not notice.is_file() or not any(
            line.startswith(LINUX_NOTICE_PREFIX) and line[len(LINUX_NOTICE_PREFIX):].strip()
            for line in notice.read_text(encoding="utf-8").splitlines()
        ):
            raise SystemExit("The Linux shared-library permission must be approved and recorded in NOTICE before release")
    number = version()
    with open(os.environ["GITHUB_EVENT_PATH"], encoding="utf-8") as event:
        previous = previous_version(json.load(event)["before"])
    if previous is None or version_tuple(previous) >= version_tuple(number):
        raise SystemExit("Release requires an increased VERSION")
    repo, sha = os.environ["GITHUB_REPOSITORY"], os.environ["GITHUB_SHA"]
    local = subprocess.check_output(["git", "rev-parse", "HEAD"], cwd=ROOT, text=True).strip()
    if local != sha:
        raise SystemExit("Release checkout must match the tested commit")
    tag = f"v{number}"
    releases = f"repos/{repo}/releases"
    pages = json.loads(gh("api", "--paginate", "--slurp", f"{releases}?per_page=100"))
    matches = [item for page in pages for item in page if item["tag_name"] == tag]
    if len(matches) > 1:
        raise SystemExit(f"GitHub returned multiple releases for {tag}")
    release = matches[0] if matches else None
    if release is not None and release["draft"] is False:
        verify_tag(repo, tag, sha, required=True)
        print(f"{tag} is already published")
        return
    if release is not None and release["target_commitish"] != sha:
        raise SystemExit(f"{tag} draft targets {release['target_commitish']}, expected {sha}")
    verify_tag(repo, tag, sha)
    assets = assets_for(directory, number, platforms)
    notes = directory / "release-notes.md"
    notes.write_text(notes_for(number), encoding="utf-8")
    if release is None:
        # The creation response identifies the draft before it appears in the list.
        release = json.loads(gh(
            "api", "--method", "POST", releases, "-f", f"tag_name={tag}",
            "-f", f"target_commitish={sha}", "-F", "draft=true", "-f", f"name=PrintCrop {number}",
            "-F", f"body=@{notes}",
        ))
    if (release.get("tag_name") != tag or release.get("draft") is not True
            or release.get("target_commitish") != sha or type(release.get("id")) is not int):
        raise SystemExit(f"GitHub did not return a valid {tag} draft for {sha}")
    draft = f"{releases}/{release['id']}"
    gh("release", "upload", tag, *assets, "--repo", repo, "--clobber")
    remote = json.loads(gh("api", f"{draft}/assets?per_page=100"))
    expected = {p.name: "sha256:" + digest(p) for p in assets}
    if {asset["name"]: asset.get("digest") for asset in remote if asset["state"] == "uploaded"} != expected:
        raise SystemExit("Uploaded asset digests do not match the tested artifacts")
    verify_tag(repo, tag, sha)
    gh("api", "--method", "PATCH", draft, "-F", "draft=false", "-F", f"body=@{notes}")


if __name__ == "__main__":
    if sys.argv[1:] == ["plan"]:
        plan()
    elif len(sys.argv) >= 3 and sys.argv[1] == "publish":
        publish(Path(sys.argv[2]).resolve(), sys.argv[3:] or None)
    else:
        raise SystemExit("Usage: release.py plan | publish DIRECTORY [PLATFORM ...]")
