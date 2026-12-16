import json
import os
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch

import release


class ReleaseTests(unittest.TestCase):
    def test_artifacts_require_three_platforms_and_sum_each_archive(self):
        with tempfile.TemporaryDirectory() as tmp:
            directory = Path(tmp)
            for label, _, suffix in release.PLATFORMS.values():
                (directory / f"PrintCrop-1.2.3-{label}.{suffix}").write_text(label)
            assets = release.assets_for(directory, "1.2.3")
            expected = "".join(f"{release.digest(p)}  {p.name}\n" for p in assets[:-1])
            self.assertEqual(assets[-1].read_text(), expected)
            assets[0].unlink()
            with self.assertRaises(SystemExit):
                release.assets_for(directory, "1.2.3")

    def test_release_plan_requires_an_increase_on_master(self):
        with tempfile.TemporaryDirectory() as tmp:
            directory = Path(tmp)
            event, outputs = directory / "event", directory / "outputs"
            event.write_text('{"before":"old"}')
            for event_name, ref, previous, expected in (
                ("pull_request", "refs/pull/42/merge", "1.2.2", "false"),
                ("push", "refs/heads/master", "1.2.3", "false"),
                ("push", "refs/heads/master", "1.2.2", "true"),
                ("push", "refs/heads/master", None, "false"),
            ):
                with self.subTest(event=event_name, previous=previous):
                    outputs.write_text("")
                    with (
                        patch.dict(os.environ, GITHUB_EVENT_NAME=event_name, GITHUB_REF=ref,
                                   GITHUB_EVENT_PATH=str(event), GITHUB_OUTPUT=str(outputs)),
                        patch.object(release, "version", return_value="1.2.3"),
                        patch.object(release, "previous_version", return_value=previous),
                        patch.object(release, "notes_for"),
                    ):
                        release.plan()
                    self.assertEqual(outputs.read_text(), f"version=1.2.3\nrelease={expected}\n")

    def test_macos_only_release_publishes_one_archive_and_checksum(self):
        with tempfile.TemporaryDirectory() as tmp:
            directory = Path(tmp)
            archive = directory / "PrintCrop-1.2.3-macos-arm64.zip"
            archive.write_bytes(b"macOS package")
            assets = release.assets_for(directory, "1.2.3", ["macos-arm64"])
            self.assertEqual(assets, [archive, directory / "SHA256SUMS"])
            extra = directory / "PrintCrop-1.2.3-windows-amd64.zip"
            extra.touch()
            with self.assertRaisesRegex(SystemExit, "Expected exactly"):
                release.assets_for(directory, "1.2.3", ["macos-arm64"])
            extra.unlink()

            event = directory / "event"
            event.write_text('{"before":"old"}')
            digests = json.dumps([
                {"name": file.name, "state": "uploaded", "digest": "sha256:" + release.digest(file)}
                for file in assets
            ])
            draft = {"id": 42, "tag_name": "v1.2.3", "draft": True, "target_commitish": "tested"}
            for existing in (None, draft, {**draft, "target_commitish": "other"}):
                with self.subTest(existing=existing):
                    pages = [[]] if existing is None else [[], [existing]]
                    responses = [json.dumps(pages), "[]"]
                    if existing is None:
                        responses.append(json.dumps(draft))
                    responses.extend(["", digests, "[]", ""])
                    with (
                        patch.dict(os.environ, GITHUB_EVENT_NAME="push", GITHUB_REF="refs/heads/master",
                                   GITHUB_EVENT_PATH=str(event), GITHUB_REPOSITORY="user/example", GITHUB_SHA="tested"),
                        patch.object(release, "version", return_value="1.2.3"),
                        patch.object(release, "ROOT", directory),
                        patch.object(release, "previous_version", return_value="1.2.2"),
                        patch.object(release, "notes_for", return_value="release details"),
                        patch.object(release, "gh", side_effect=responses) as gh,
                        patch.object(release.subprocess, "check_output", return_value="tested"),
                    ):
                        if existing is not None and existing["target_commitish"] != "tested":
                            with self.assertRaisesRegex(SystemExit, "targets other, expected tested"):
                                release.publish(directory, ["macos-arm64"])
                            self.assertEqual(gh.call_count, 1)
                            continue
                        release.publish(directory, ["macos-arm64"])
                        commands = [c.args for c in gh.call_args_list]
                        self.assertEqual(sum("--paginate" in c for c in commands), 1)
                        creates = [c for c in commands if c[:3] == ("api", "--method", "POST")]
                        self.assertEqual(len(creates), 1 if existing is None else 0)
                        if creates:
                            self.assertIn("draft=true", creates[0])
                            self.assertIn("target_commitish=tested", creates[0])
                        uploads = [c for c in commands if c[:2] == ("release", "upload")]
                        self.assertEqual(len(uploads), 1)
                        self.assertEqual(uploads[0][3:5], tuple(assets))
                        self.assertEqual(gh.call_args.args[:4], ("api", "--method", "PATCH", "repos/user/example/releases/42"))
                        self.assertIn("draft=false", gh.call_args.args)

    def test_repeated_push_cannot_overwrite_a_published_release(self):
        with tempfile.TemporaryDirectory() as tmp:
            directory = Path(tmp)
            event = directory / "event"
            event.write_text('{"before":"old"}')
            (directory / "NOTICE").write_bytes((release.ROOT / "NOTICE").read_bytes())
            with (
                patch.dict(os.environ, GITHUB_EVENT_NAME="push", GITHUB_REF="refs/heads/master",
                           GITHUB_EVENT_PATH=str(event), GITHUB_REPOSITORY="user/example", GITHUB_SHA="tested"),
                patch.object(release, "version", return_value="1.2.3"),
                patch.object(release, "ROOT", directory),
                patch.object(release, "previous_version", return_value="1.2.2"),
                patch.object(release, "gh", side_effect=[
                    json.dumps([[{"id": 42, "tag_name": "v1.2.3", "draft": False}]]),
                    json.dumps([{"ref": "refs/tags/v1.2.3", "object": {"type": "commit", "sha": "tested"}}]),
                ]) as gh,
                patch.object(release.subprocess, "check_output", return_value="tested"),
            ):
                release.publish(directory)
                self.assertEqual([call.args[0] for call in gh.call_args_list], ["api", "api"])

    def test_digest_mismatch_keeps_release_as_draft(self):
        with tempfile.TemporaryDirectory() as tmp:
            directory = Path(tmp)
            event = directory / "event"
            event.write_text('{"before":"old"}')
            (directory / "NOTICE").write_bytes((release.ROOT / "NOTICE").read_bytes())
            for label, _, suffix in release.PLATFORMS.values():
                (directory / f"PrintCrop-1.2.3-{label}.{suffix}").write_text(label)
            with (
                patch.dict(os.environ, GITHUB_EVENT_NAME="push", GITHUB_REF="refs/heads/master",
                           GITHUB_EVENT_PATH=str(event), GITHUB_REPOSITORY="user/example", GITHUB_SHA="tested"),
                patch.object(release, "version", return_value="1.2.3"),
                patch.object(release, "ROOT", directory),
                patch.object(release, "previous_version", return_value="1.2.2"),
                patch.object(release, "notes_for", return_value="release details"),
                patch.object(release, "gh", side_effect=[
                    json.dumps([[{"id": 42, "tag_name": "v1.2.3", "draft": True, "target_commitish": "tested"}]]),
                    "[]", "", "[]",
                ]) as gh,
                patch.object(release.subprocess, "check_output", return_value="tested"),
            ):
                with self.assertRaisesRegex(SystemExit, "asset digests"):
                    release.publish(directory)
                self.assertIn(("release", "upload"), [c.args[:2] for c in gh.call_args_list])
                self.assertNotIn(("api", "--method", "PATCH"), [c.args[:3] for c in gh.call_args_list])

    def test_linux_notice_gate_stops_before_github_calls(self):
        notice_text = (release.ROOT / "NOTICE").read_text(encoding="utf-8")
        for text, expected in (
            (None, "Linux shared-library permission"),
            ("Linux shared-library exception", "Linux shared-library permission"),
            (release.LINUX_NOTICE_PREFIX, "Linux shared-library permission"),
            (notice_text, "increased VERSION"),
        ):
            with self.subTest(expected=expected), tempfile.TemporaryDirectory() as tmp:
                root = Path(tmp)
                if text is not None:
                    (root / "NOTICE").write_text(text, encoding="utf-8")
                event = root / "event"
                event.write_text('{"before":"old"}')
                with (
                    patch.dict(os.environ, GITHUB_EVENT_NAME="push", GITHUB_REF="refs/heads/master",
                               GITHUB_EVENT_PATH=str(event)),
                    patch.object(release, "ROOT", root),
                    patch.object(release, "version", return_value="1.2.3"),
                    patch.object(release, "previous_version", return_value="1.2.3"),
                    patch.object(release, "gh") as gh,
                ):
                    with self.assertRaisesRegex(SystemExit, expected):
                        release.publish(root)
                    gh.assert_not_called()
