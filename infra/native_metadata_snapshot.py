"""Offline native-presentation rollback: complete Jellyfin data/config trees.

No CLI, service controls, credential loading, or production activation. A trusted
adapter must hold the release lock, stop Jellyfin, verify quiescence, and retain
our returned manifest digest outside the snapshot. This covers native entities,
users/policies, slot reservations, favorites, artwork and plugin configuration.
Caches/media directories outside data/config are deliberately out of scope.
"""
from __future__ import annotations

import hashlib
import json
import os
from pathlib import Path
import secrets
import shutil
import stat
from typing import Callable

TREES = ("data", "config")
MAX_BYTES = 8 * 1024**3
# The native catalogue database is now 2.96 GB. Keep a separate bounded
# per-file allowance within the unchanged complete-tree budget.
MAX_FILE_BYTES = 4 * 1024**3
MAX_FILES = 100_000


class SnapshotBlocked(Exception):
    """Constant diagnostic; never include private file contents."""


def directory(path: Path) -> None:
    if not path.is_absolute() or ".." in path.parts:
        raise SnapshotBlocked("unsafe_directory")
    for part in (*reversed(path.parents), path):
        if not stat.S_ISDIR(part.lstat().st_mode):
            raise SnapshotBlocked("linked_or_missing_directory")


def inventory(root: Path) -> dict:
    directory(root)
    records = {}
    total = 0
    for path in (root, *sorted(root.rglob("*"))):
        info = path.lstat()
        kind = "directory" if stat.S_ISDIR(info.st_mode) else "file"
        if kind == "file" and (not stat.S_ISREG(info.st_mode) or info.st_nlink != 1):
            raise SnapshotBlocked("special_or_linked_snapshot_entry")
        if kind == "file":
            total += info.st_size
            if total > MAX_BYTES or info.st_size > MAX_FILE_BYTES:
                raise SnapshotBlocked("snapshot_size_budget")
            # O_NOFOLLOW also protects against a link substituted after lstat.
            with os.fdopen(os.open(path, os.O_RDONLY | os.O_NOFOLLOW), "rb") as stream:
                digest = hashlib.file_digest(stream, "sha256").hexdigest()
        else:
            digest = None
        records[str(path.relative_to(root))] = {"kind": kind,
            "mode": stat.S_IMODE(info.st_mode), "uid": info.st_uid, "gid": info.st_gid,
            "size": info.st_size if kind == "file" else 0, "sha256": digest}
        if len(records) > MAX_FILES:
            raise SnapshotBlocked("snapshot_entry_budget")
    return records


def copy_tree(source: Path, target: Path, expected: dict) -> None:
    if os.path.lexists(target):
        raise SnapshotBlocked("snapshot_destination_exists")
    shutil.copytree(source, target, symlinks=True)
    # copytree preserves modes but not ownership. Restore both before verify.
    for relative, record in sorted(expected.items(), key=lambda pair: len(Path(pair[0]).parts), reverse=True):
        path = target / relative
        if record["kind"] == "file" and path.is_symlink():
            raise SnapshotBlocked("snapshot_link_changed")
        os.chown(path, record["uid"], record["gid"], follow_symlinks=False)
        os.chmod(path, record["mode"], follow_symlinks=False)
    if inventory(target) != expected:
        raise SnapshotBlocked("snapshot_copy_changed")


class NativeMetadataSnapshot:
    def __init__(self, live: Path, state: Path, quiesced: Callable[[], bool]):
        directory(live)
        directory(state)
        if live == state or live.is_relative_to(state) or state.is_relative_to(live):
            raise SnapshotBlocked("snapshot_roots_overlap")
        info = state.stat()
        if info.st_uid != os.geteuid() or stat.S_IMODE(info.st_mode) & 0o077:
            raise SnapshotBlocked("snapshot_store_not_private")
        self.live, self.state, self.quiesced = live, state, quiesced

    def stopped(self):
        if not self.quiesced():
            raise SnapshotBlocked("jellyfin_not_quiesced")

    def capture(self, source: str) -> dict:
        if len(source) != 40 or any(c not in "0123456789abcdef" for c in source):
            raise SnapshotBlocked("unverified_source_revision")
        self.stopped()
        name = source + "-" + secrets.token_hex(8)
        saved = self.state / name
        saved.mkdir(mode=0o700)
        manifest = {"schema": 1, "source": source, "trees": {}}
        for tree in TREES:
            expected = inventory(self.live / tree)
            copy_tree(self.live / tree, saved / tree, expected)
            manifest["trees"][tree] = expected
        self.stopped()
        data = (json.dumps(manifest, sort_keys=True, separators=(",", ":")) + "\n").encode()
        with (saved / "manifest.json").open("xb") as stream:
            os.chmod(stream.fileno(), 0o600)
            stream.write(data)
            stream.flush()
            os.fsync(stream.fileno())
        return {"snapshot": name, "manifest_sha256": hashlib.sha256(data).hexdigest(),
                "source": source, "trees": list(TREES)}

    def restore(self, name: str, expected_digest: str) -> dict:
        self.stopped()
        if Path(name).name != name or name in ("", ".", ".."):
            raise SnapshotBlocked("unsafe_snapshot_identity")
        saved = self.state / name
        directory(saved)
        path = saved / "manifest.json"
        if not stat.S_ISREG(path.lstat().st_mode) or path.stat().st_nlink != 1:
            raise SnapshotBlocked("unsafe_snapshot_manifest")
        data = path.read_bytes()
        if hashlib.sha256(data).hexdigest() != expected_digest:
            raise SnapshotBlocked("snapshot_manifest_digest_changed")
        manifest = json.loads(data)
        if manifest.get("schema") != 1 or set(manifest.get("trees", {})) != set(TREES):
            raise SnapshotBlocked("snapshot_tree_set_changed")
        token = secrets.token_hex(8)
        staged = self.live / (".vivoapk-restored-" + token)
        staged.mkdir(mode=0o700)
        before = self.live / (".vivoapk-prerestore-" + token)
        before.mkdir(mode=0o700)
        swapped = []
        try:
            for tree in TREES:
                directory(self.live / tree)
                expected = manifest["trees"][tree]
                if inventory(saved / tree) != expected:
                    raise SnapshotBlocked("snapshot_bytes_or_permissions_changed")
                copy_tree(saved / tree, staged / tree, expected)
            self.stopped()
            for tree in TREES:
                os.rename(self.live / tree, before / tree)
                try:
                    os.rename(staged / tree, self.live / tree)
                except BaseException:
                    os.rename(before / tree, self.live / tree)
                    raise
                swapped.append(tree)
            self.stopped()
        except BaseException:
            for tree in reversed(swapped):
                os.rename(self.live / tree, staged / tree)
                os.rename(before / tree, self.live / tree)
            raise
        finally:
            # Preserve both the approved snapshot and pre-restore trees. No
            # automated removal of production history or unrelated backups.
            if not any(staged.iterdir()):
                staged.rmdir()
        return {"restored": True, "trees": list(TREES), "prerestore": before.name,
                "manifest_sha256": expected_digest}
