import importlib.util
from pathlib import Path
import sqlite3
import tempfile
import unittest
from unittest import mock

spec = importlib.util.spec_from_file_location("metadata_snapshot", Path(__file__).parents[1] / "native_metadata_snapshot.py")
m = importlib.util.module_from_spec(spec)
spec.loader.exec_module(m)


class NativeMetadataRollbackTests(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory()
        root = Path(self.temp.name)
        self.live, self.state = root / "jellyfin", root / "private-snapshots"
        self.live.mkdir()
        self.state.mkdir(mode=0o700)
        for tree in m.TREES:
            (self.live / tree).mkdir()
        self.db = self.live / "data/jellyfin.db"
        with sqlite3.connect(self.db) as db:
            db.execute("create table policies(owner, blocked, favorite)")
            db.execute("insert into policies values ('a','slot-b','channel-a')")
        self.config = self.live / "config/plugin.xml"
        self.config.write_text("<NativePresentation>false</NativePresentation>")
        self.config.chmod(0o640)
        self.stopped = True
        self.snapshot = m.NativeMetadataSnapshot(self.live, self.state, lambda: self.stopped)

    def tearDown(self):
        self.temp.cleanup()

    def test_restores_database_policies_favorites_configuration_and_file_modes(self):
        saved = self.snapshot.capture("a" * 40)
        with sqlite3.connect(self.db) as db:
            db.execute("update policies set blocked='wrong',favorite='foreign'")
        self.config.write_text("<NativePresentation>true</NativePresentation>")
        self.config.chmod(0o600)
        (self.live / "data/new-native-item").write_bytes(b"new metadata")
        result = self.snapshot.restore(saved["snapshot"], saved["manifest_sha256"])
        with sqlite3.connect(self.db) as db:
            self.assertEqual(db.execute("select * from policies").fetchall(), [("a", "slot-b", "channel-a")])
        self.assertIn("false", self.config.read_text())
        self.assertEqual(self.config.stat().st_mode & 0o777, 0o640)
        self.assertFalse((self.live / "data/new-native-item").exists())
        self.assertTrue((self.live / result["prerestore"] / "data/new-native-item").exists())

    def test_never_snapshots_a_running_jellyfin(self):
        self.stopped = False
        with self.assertRaisesRegex(m.SnapshotBlocked, "not_quiesced"):
            self.snapshot.capture("a" * 40)

    def test_tampering_refuses_restore_without_touching_live_data(self):
        saved = self.snapshot.capture("a" * 40)
        (self.state / saved["snapshot"] / "config/plugin.xml").write_text("tampered")
        with self.assertRaisesRegex(m.SnapshotBlocked, "changed"):
            self.snapshot.restore(saved["snapshot"], saved["manifest_sha256"])
        self.assertIn("false", self.config.read_text())

    def test_symlink_refused(self):
        (self.live / "data/link").symlink_to(self.config)
        with self.assertRaisesRegex(m.SnapshotBlocked, "linked"):
            self.snapshot.capture("a" * 40)

    def test_wrong_manifest_digest_refused(self):
        saved = self.snapshot.capture("a" * 40)
        with self.assertRaisesRegex(m.SnapshotBlocked, "digest_changed"):
            self.snapshot.restore(saved["snapshot"], "0" * 64)

    def test_catalogue_database_above_two_gib_within_bounded_file_budget(self):
        root = self.live / "large-metadata"
        root.mkdir()
        path = root / "jellyfin.db"
        with path.open("wb") as stream:
            stream.truncate(3 * 1024**3)
        # Sparse file checks the real stat boundary without allocating or
        # reading gigabytes; hashing/copy integrity is covered separately.
        with mock.patch.object(m.hashlib, "file_digest") as digest:
            digest.return_value.hexdigest.return_value = "a" * 64
            records = m.inventory(root)
            self.assertEqual(records["jellyfin.db"]["size"], 3 * 1024**3)
            digest.assert_called_once()
        with path.open("wb") as stream:
            stream.truncate(m.MAX_FILE_BYTES + 1)
        with self.assertRaisesRegex(m.SnapshotBlocked, "snapshot_size_budget"):
            m.inventory(root)

    def test_aggregate_tree_budget_remains_enforced(self):
        root = self.live / "bounded-metadata"
        root.mkdir()
        (root / "a").write_bytes(b"abc")
        (root / "b").write_bytes(b"def")
        with mock.patch.object(m, "MAX_BYTES", 5):
            with self.assertRaisesRegex(m.SnapshotBlocked, "snapshot_size_budget"):
                m.inventory(root)

    def test_service_reappearing_restores_preoperation_trees(self):
        saved = self.snapshot.capture("a" * 40)
        self.config.write_text("current")
        calls = iter([True, True, False])
        self.snapshot.quiesced = lambda: next(calls)
        with self.assertRaisesRegex(m.SnapshotBlocked, "not_quiesced"):
            self.snapshot.restore(saved["snapshot"], saved["manifest_sha256"])
        self.assertEqual(self.config.read_text(), "current")


if __name__ == "__main__":
    unittest.main()
