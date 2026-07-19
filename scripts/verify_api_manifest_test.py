import gzip
import hashlib
import json
import tempfile
import unittest
from pathlib import Path

import verify_api_manifest


HTML = b"""\
<html><body>
<h4><a class="anchor" name="july-14-2026" href="#july-14-2026"><i class="anchor-icon"></i></a>July 14, 2026</h4>
<p><strong>Bot API 10.2</strong></p>
</body></html>
"""


class VerifyAPIManifestTest(unittest.TestCase):
    def setUp(self):
        self.temporary_directory = tempfile.TemporaryDirectory()
        self.root = Path(self.temporary_directory.name)
        self.snapshot_path = self.root / "snapshot.html.gz"
        compressed = gzip.compress(HTML, mtime=0)
        self.snapshot_path.write_bytes(compressed)
        self.manifest = {
            "format_version": 1,
            "telegram_bot_api": {
                "version": "10.2",
                "release_date": "2026-07-14",
                "source_url": verify_api_manifest.OFFICIAL_BOT_API_URL,
            },
            "snapshot": {
                "path": "snapshot.html.gz",
                "fetched_date": "2026-07-19",
                "compressed_sha256": hashlib.sha256(compressed).hexdigest(),
                "content_sha256": hashlib.sha256(HTML).hexdigest(),
            },
        }
        self.manifest_path = self.root / "manifest.json"
        self.write_manifest()

    def tearDown(self):
        self.temporary_directory.cleanup()

    def write_manifest(self):
        self.manifest_path.write_text(json.dumps(self.manifest), encoding="utf-8")

    def test_valid_manifest(self):
        identity = verify_api_manifest.validate_manifest(self.manifest_path, self.root)
        self.assertEqual(identity[:2], ("10.2", "2026-07-14"))

    def test_rejects_snapshot_version_mismatch(self):
        self.manifest["telegram_bot_api"]["version"] = "10.1"
        self.write_manifest()

        with self.assertRaisesRegex(verify_api_manifest.ManifestError, "version does not match"):
            verify_api_manifest.validate_manifest(self.manifest_path, self.root)

    def test_rejects_snapshot_digest_mismatch(self):
        self.manifest["snapshot"]["content_sha256"] = "0" * 64
        self.write_manifest()

        with self.assertRaisesRegex(verify_api_manifest.ManifestError, "content_sha256 does not match"):
            verify_api_manifest.validate_manifest(self.manifest_path, self.root)

    def test_rejects_snapshot_fetched_before_release(self):
        self.manifest["snapshot"]["fetched_date"] = "2026-07-13"
        self.write_manifest()

        with self.assertRaisesRegex(verify_api_manifest.ManifestError, "cannot be earlier"):
            verify_api_manifest.validate_manifest(self.manifest_path, self.root)


if __name__ == "__main__":
    unittest.main()
