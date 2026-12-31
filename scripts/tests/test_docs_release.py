"""Regression checks for complete, verifiable standalone docs deployments."""

from contextlib import contextmanager, redirect_stdout
from functools import partial
from http.server import SimpleHTTPRequestHandler, ThreadingHTTPServer
import importlib.util
import io
import json
from pathlib import Path
import subprocess
import sys
import tempfile
import threading
import unittest
from unittest.mock import patch

SCRIPT = Path(__file__).resolve().parents[1] / "docs-release.py"
spec = importlib.util.spec_from_file_location("docs_release", SCRIPT)
docs = importlib.util.module_from_spec(spec)
spec.loader.exec_module(docs)


class QuietHandler(SimpleHTTPRequestHandler):
    def log_message(self, *args):
        pass


@contextmanager
def site(directory):
    server = ThreadingHTTPServer(("127.0.0.1", 0), partial(QuietHandler, directory=str(directory)))
    worker = threading.Thread(target=server.serve_forever, kwargs={"poll_interval": 0.02}, daemon=True)
    worker.start()
    try:
        yield f"http://127.0.0.1:{server.server_port}/"
    finally:
        server.shutdown()
        server.server_close()
        worker.join()


class DocsReleaseTests(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory()
        self.addCleanup(self.temp.cleanup)
        self.root = Path(self.temp.name) / "repo"
        self.root.mkdir()
        for name in set(docs.SOURCE_REQUIRED) | set(docs.LEGACY):
            path = self.root / "docs" / name
            path.parent.mkdir(parents=True, exist_ok=True)
            path.write_text("test docs\n", encoding="utf-8")
        self.run_git("init", "-q")
        self.run_git("add", "docs")
        self.run_git("-c", "user.name=Docs Tests", "-c", "user.email=docs-tests@example.invalid", "commit", "-qm", "docs fixture")
        self.root_patch = patch.object(docs, "ROOT", self.root)
        self.root_patch.start()
        self.addCleanup(self.root_patch.stop)
        self.build_patch = patch.object(docs, "build_docs", self.fake_build)
        self.build_patch.start()
        self.addCleanup(self.build_patch.stop)

    def fake_build(self):
        dist = self.root / "docs/.vitepress/dist"
        for name in docs.REQUIRED:
            if name in docs.LEGACY:
                continue
            path = dist / name
            path.parent.mkdir(parents=True, exist_ok=True)
            fetch = '<script>fetch("content.md");fetch("image/content.md")</script>' if name == "index.html" else ""
            path.write_text(
                '<link href="/docs/docs-category.css"><a href="/docs/guide/auth">Auth</a>' + fetch,
                encoding="utf-8",
            )
        return dist

    def run_git(self, *args):
        subprocess.run(["git", "-C", str(self.root), *args], check=True, capture_output=True)

    def stage(self):
        with redirect_stdout(io.StringIO()):
            return docs.stage(Path(self.temp.name) / "stage")

    def test_missing_video_page_blocks_release(self):
        (self.root / "docs/video/index.md").unlink()
        with self.assertRaisesRegex(ValueError, "Not a regular"):
            docs.check_source()

    def test_source_check_counts_sidebar_pages(self):
        self.assertEqual(docs.check_source()["pages"], 29)

    def bundle_dir(self):
        bundle = self.stage() / "docs"
        return bundle, [f["path"] for f in docs.load_manifest(bundle.parent)["files"]]

    def test_reference_to_untracked_asset_is_rejected_even_if_present(self):
        bundle, names = self.bundle_dir()
        (bundle / "untracked.png").write_bytes(b"local-only")
        (bundle / "content.md").write_text("![image](untracked.png)", encoding="utf-8")
        with self.assertRaisesRegex(ValueError, "untracked reference"):
            docs.check(bundle, names)

    def test_encoded_reference_cannot_escape_document_root(self):
        bundle, names = self.bundle_dir()
        (bundle / "content.md").write_text("[file](%2e%2e/outside.md)", encoding="utf-8")
        with self.assertRaisesRegex(ValueError, "escapes docs"):
            docs.check(bundle, names)

    def test_fetched_markdown_is_checked(self):
        bundle, names = self.bundle_dir()
        (bundle / "image/content.md").write_text("![missing](../iamge/missing.png)", encoding="utf-8")
        with self.assertRaisesRegex(ValueError, "untracked reference"):
            docs.check(bundle, names)

    def test_stage_excludes_untracked_local_files(self):
        (self.root / "docs/.env").write_text("local-only-placeholder", encoding="utf-8")
        bundle = self.stage()
        self.assertFalse((bundle / "docs/.env").exists())
        manifest = docs.load_manifest(bundle)
        self.assertEqual(len(manifest["files"]), len(set(docs.REQUIRED) | set(docs.LEGACY)))
        self.assertTrue(manifest["docs_tree"])

    def test_uncommitted_docs_block_staging(self):
        (self.root / "docs/content.md").write_text("uncommitted", encoding="utf-8")
        with self.assertRaisesRegex(ValueError, "Commit docs"):
            self.stage()

    def test_http_verification_checks_files_and_directory_entries(self):
        bundle = self.stage()
        with site(bundle / "docs") as base, redirect_stdout(io.StringIO()):
            result = docs.verify(bundle, base)
        self.assertEqual(result["files_verified"], len(set(docs.REQUIRED) | set(docs.LEGACY)))
        self.assertTrue((bundle / "verification-preview.json").is_file())

    def test_http_200_with_old_content_is_not_success(self):
        bundle = self.stage()
        (bundle / "docs/image/content.md").write_text("old production content", encoding="utf-8")
        with site(bundle / "docs") as base, redirect_stdout(io.StringIO()):
            with self.assertRaisesRegex(ValueError, "HTTP content differs"):
                docs.verify(bundle, base)
        self.assertFalse((bundle / "verification-preview.json").exists())

    def test_local_verification_preserves_public_receipt(self):
        bundle = self.stage()
        public = bundle / "verification.json"
        public.write_text("previous public receipt", encoding="utf-8")
        with site(bundle / "docs") as base, redirect_stdout(io.StringIO()):
            docs.verify(bundle, base)
        self.assertEqual(public.read_text(encoding="utf-8"), "previous public receipt")
        self.assertTrue((bundle / "verification-preview.json").is_file())

    def test_remote_shell_receives_lf_bytes_on_every_platform(self):
        received = Path(self.temp.name) / "ssh-stdin"
        shim = [sys.executable, "-c", "import pathlib,sys; pathlib.Path(sys.argv[1]).write_bytes(sys.stdin.buffer.read())", str(received)]
        with patch.object(docs, "SSH", shim):
            docs.run_remote(docs.ACTIVATE, "test-release")
        payload = received.read_bytes()
        self.assertTrue(payload.startswith(b"set -euo pipefail\n"))
        self.assertNotIn(b"\r", payload)

    def test_manifest_cannot_request_a_path_outside_docs(self):
        bundle = self.stage()
        path = bundle / "deployment.json"
        manifest = json.loads(path.read_text(encoding="utf-8"))
        manifest["files"][0]["path"] = "../outside.md"
        path.write_text(json.dumps(manifest), encoding="utf-8")
        with self.assertRaisesRegex(ValueError, "Invalid documentation manifest"):
            docs.load_manifest(bundle)


if __name__ == "__main__":
    unittest.main()
