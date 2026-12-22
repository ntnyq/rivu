import importlib
import json
import os
import tempfile
import unittest
from pathlib import Path
from unittest.mock import call, patch

upload = importlib.import_module("upload-release")


class UploadReleaseTest(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.directory = Path(tmp.name)
        self.notes = self.directory / "RELEASE_NOTES.md"
        self.notes.write_text("Notes")
        self.tag = "v0.0.7"
        self.draft = dict(id=7, tag_name=self.tag, name=self.tag, body="Notes",
                          draft=True, prerelease=False)
        self.asset = dict(name=self.notes.name, state="uploaded", digest=upload.digest(self.notes))
        self.enterContext(patch.dict(os.environ, GH_REPO="ntnyq/rivu"))
        self.sleep = self.enterContext(patch("time.sleep"))
        self.gh = self.enterContext(patch.object(upload, "gh", side_effect=self.respond))

    def respond(self, *args):
        if args[0] == "api":
            return json.dumps([next(self.responses)])
        return ""

    def run_upload(self, *responses):
        self.responses = iter(responses)
        upload.main(self.tag, self.directory)

    def writes(self):
        return [c.args[:2] for c in self.gh.call_args_list if c.args[0] == "release"]

    def test_delayed_draft(self):
        self.run_upload([], [], [self.draft], [], [self.asset])
        self.assertEqual(self.writes(), [("release", "create"), ("release", "upload")])
        self.sleep.assert_called_once_with(1)

    def test_missing_draft_times_out_without_recreating(self):
        with self.assertRaisesRegex(SystemExit, "not visible"):
            self.run_upload(*([[]] * 10))
        self.assertEqual(self.writes(), [("release", "create")])
        self.assertEqual(self.sleep.call_args_list, [call(n) for n in (1, 2, 4, 8, 16)])

    def test_existing_complete_draft(self):
        self.run_upload([self.draft], [self.asset], [self.asset])
        self.assertEqual(self.writes(), [])
        self.sleep.assert_not_called()

    def test_conflicts_fail_without_retry(self):
        for matches in ([self.draft, self.draft], [dict(self.draft, draft=False)],
                        [dict(self.draft, prerelease=True)], [dict(self.draft, body="Other")]):
            with self.subTest(matches=matches), self.assertRaises(SystemExit):
                self.run_upload([], matches)
            self.sleep.assert_not_called()
            self.gh.reset_mock()

    def test_delayed_asset_list(self):
        self.run_upload([self.draft], [], [], [self.asset])
        self.assertEqual(self.writes(), [("release", "upload")])
        self.sleep.assert_called_once_with(1)

    def test_digest_mismatch_after_upload(self):
        with self.assertRaisesRegex(SystemExit, "differs"):
            self.run_upload([self.draft], [], [dict(self.asset, digest="wrong")])
        self.sleep.assert_not_called()


if __name__ == "__main__":
    unittest.main()
