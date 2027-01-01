import hashlib
from pathlib import Path
import tempfile
import unittest
import zipfile

import verify_release as release


class ReleaseTests(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.root = Path(tmp.name)

    def test_missing_or_extra_target_prevents_publication(self):
        for target in release.TARGETS[:-1]:
            (self.root / f"scopeweaver-0.1.0-{target}.zip").write_bytes(b"zip")
        with self.assertRaisesRegex(ValueError, "exactly five"):
            release.manifest(self.root, "0.1.0")
        self.assertFalse((self.root / "SHA256SUMS").exists())
        (self.root / "scopeweaver-0.1.0-windows-amd64.zip").write_bytes(b"windows")
        release.manifest(self.root, "0.1.0")
        lines = (self.root / "SHA256SUMS").read_text().splitlines()
        self.assertEqual(len(lines), 5)
        for line in lines:
            digest, name = line.split("  ")
            self.assertEqual(digest, hashlib.sha256((self.root / name).read_bytes()).hexdigest())
        (self.root / "stale.zip").touch()
        with self.assertRaisesRegex(ValueError, "exactly five"):
            release.manifest(self.root, "0.1.0")

    def test_another_platform_cannot_supply_unverified_bytes(self):
        for target in ("linux-amd64", "windows-amd64"):
            (self.root / f"scopeweaver-0.1.0-{target}.zip").touch()
        with self.assertRaisesRegex(ValueError, "Expected only"):
            release.verify(self.root, "0.1.0", "linux-amd64", "HEAD", self.root)

    def test_incomplete_archive_and_unexpected_path(self):
        root = "scopeweaver-0.1.0-linux-amd64"
        path = self.root / f"{root}.zip"
        with zipfile.ZipFile(path, "w") as archive:
            archive.writestr(root + "/scopeweaver", b"binary")
            archive.writestr(root + "/start.sh", Path("start.sh").read_bytes())
            archive.writestr(root + "/LICENSE", Path("LICENSE").read_bytes())
        with self.assertRaisesRegex(KeyError, "THIRD_PARTY_NOTICES"):
            release.read_package(path, root, "linux-amd64", "HEAD")
        with zipfile.ZipFile(path, "a") as archive:
            archive.writestr(root + "/../bad", b"outside")
        with self.assertRaisesRegex(ValueError, "Invalid path"):
            release.read_package(path, root, "linux-amd64", "HEAD")

    def test_missing_embedded_chunk(self):
        (self.root / "_next/static").mkdir(parents=True)
        (self.root / "index.html").write_bytes(b"index")
        (self.root / "_next/static/chunk.js").write_bytes(b"script")
        with self.assertRaisesRegex(ValueError, "Missing embedded"):
            release.check_web(b"index only", self.root)
        self.assertEqual(release.check_web(b"index and script", self.root), 2)

    def test_wrong_platform_or_build(self):
        metadata = "\n".join(" build " + value for value in (
            "GOOS=linux", "GOARCH=amd64", "vcs.revision=expected", "vcs.modified=false",
        ))
        release.check_metadata(metadata, "linux-amd64", "expected")
        for name, value in (("GOOS", "darwin"), ("GOARCH", "arm64"),
                            ("vcs.revision", "other"), ("vcs.modified", "true")):
            lines = [line if name + "=" not in line else " build " + name + "=" + value
                     for line in metadata.splitlines()]
            with self.assertRaisesRegex(ValueError, name):
                release.check_metadata("\n".join(lines), "linux-amd64", "expected")
