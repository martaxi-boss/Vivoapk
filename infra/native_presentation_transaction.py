"""Trusted-host native presentation migration; no CLI or service commands.

The caller pins reviewed payloads and supplies scoped stop/reload/start/health
callbacks. A complete offline data/config snapshot joins the binary and systemd
control-file backups, so a failed migration restores native entities and user
policies as well as the plugin. Nothing here grants production authorization.
"""
from __future__ import annotations

from contextlib import contextmanager
from dataclasses import dataclass
import fcntl
import hashlib
import json
import os
from pathlib import Path
import re
import stat
from typing import Callable
from xml.etree import ElementTree as ET

from native_metadata_snapshot import NativeMetadataSnapshot
from native_release_transaction import atomic_write, checked_directory, read_regular

NAMES = ("plugin", "plugin-config", "backend-dropin")


class MigrationBlocked(Exception):
    """Fixed diagnostic only; private file contents must not be logged."""


@dataclass(frozen=True)
class Change:
    name: str
    before_sha256: str
    data: bytes


def digest(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()


def xml_identity(data: bytes):
    if len(data) > 65536:
        raise MigrationBlocked("plugin_configuration_size")
    root = ET.fromstring(data)
    children = list(root)
    if len({child.tag for child in children}) != len(children):
        raise MigrationBlocked("duplicate_plugin_configuration_field")

    def canonical(node):
        return (node.tag, tuple(sorted(node.attrib.items())), (node.text or "").strip(),
                tuple(canonical(child) for child in node))

    slots_node = root.find("ChannelSlotOwners")
    slots = [] if slots_node is None else [(node.text or "").strip() for node in slots_node]
    nonempty = [slot.casefold() for slot in slots if slot]
    if len(slots) not in (0, 64) or len(set(nonempty)) != len(nonempty) or any(
            not re.fullmatch("[a-f0-9]{32}", slot) for slot in nonempty):
        raise MigrationBlocked("native_slot_reservations_invalid")
    fields = tuple(sorted(canonical(child) for child in children if child.tag != "ChannelSlotOwners"))
    return fields, slots


def validate_runtime_configuration(expected: bytes, actual: bytes):
    fields, reserved = xml_identity(expected)
    observed, slots = xml_identity(actual)
    if fields != observed or len(slots) < len(reserved):
        raise MigrationBlocked("plugin_configuration_changed")
    if any(old and old.casefold() != new.casefold() for old, new in zip(reserved, slots)):
        raise MigrationBlocked("permanent_subscriber_reservation_changed")


class NativePresentationTransaction:
    def __init__(self, jelly: Path, targets: dict[str, Path], state: Path, source: str,
                 stop: Callable[[], None], reload: Callable[[], None],
                 start: Callable[[str], None], health: Callable[[str], None],
                 quiesced: Callable[[], bool]):
        if tuple(targets) not in (("plugin", "plugin-config"), NAMES, NAMES + ("controller",),
                                  ("plugin", "plugin-config", "api", "livetv", "controller", "server-dropin")) \
                or not re.fullmatch("[a-f0-9]{40}", source):
            raise MigrationBlocked("unverified_native_release")
        for path in (jelly, state):
            checked_directory(path)
        info = state.stat()
        if info.st_uid != os.geteuid() or stat.S_IMODE(info.st_mode) & 0o077:
            raise MigrationBlocked("migration_state_not_private")
        if jelly == state or jelly.is_relative_to(state) or state.is_relative_to(jelly):
            raise MigrationBlocked("migration_roots_overlap")
        self.names = tuple(targets)
        self.jelly, self.targets, self.state, self.source = jelly, targets, state, source
        self.save = state / source
        self.stop, self.reload, self.start, self.health, self.quiesced = stop, reload, start, health, quiesced

    @contextmanager
    def lock(self):
        fd = os.open(self.state / "native-presentation.lock", os.O_CREAT | os.O_RDWR | os.O_NOFOLLOW, 0o600)
        try:
            info = os.fstat(fd)
            if not stat.S_ISREG(info.st_mode) or info.st_nlink != 1:
                raise MigrationBlocked("unsafe_migration_lock")
            try:
                fcntl.flock(fd, fcntl.LOCK_EX | fcntl.LOCK_NB)
            except BlockingIOError:
                raise MigrationBlocked("another_native_migration_running") from None
            yield
        finally:
            os.close(fd)

    def journal(self, phase: str, records: dict, snapshot=None):
        data = json.dumps({"schema": 1, "source": self.source, "phase": phase,
                           "files": records, "snapshot": snapshot}, sort_keys=True).encode()
        atomic_write(self.save / "journal.json", data, 0o600, os.geteuid(), os.getegid())

    def check(self, records: dict, side: str, after_start=False):
        for name in self.names:
            raw, info = read_regular(self.targets[name])
            entry = records[name]
            if (stat.S_IMODE(info.st_mode), info.st_uid, info.st_gid) != (entry["mode"], entry["uid"], entry["gid"]):
                raise MigrationBlocked("migration_file_permissions_changed")
            if name == "plugin-config" and after_start:
                expected, _ = read_regular(self.save / (name + "." + side))
                validate_runtime_configuration(expected, raw)
            elif digest(raw) != entry[side]:
                raise MigrationBlocked("migration_file_digest_changed")

    def restore(self, records: dict, snapshot, *, during_activation=False):
        # A retired historical snapshot is evidence only, not a rollback
        # target. Refuse before stopping the currently running Jellyfin.
        if snapshot is not None:
            name = snapshot.get("snapshot", "")
            if not isinstance(name, str) or not re.fullmatch(r"[a-f0-9]{40}-[a-f0-9]{16}", name):
                raise MigrationBlocked("unsafe_snapshot_identity")
            saved = self.save / "snapshots" / name
            manifest = saved / "manifest.json"
            if (os.path.lexists(saved / "snapshot-retired.json")
                    or not saved.is_dir() or saved.resolve() != saved
                    or any(not (saved / tree).is_dir() or (saved / tree).is_symlink()
                           for tree in ("data", "config"))
                    or not manifest.is_file() or manifest.is_symlink()):
                raise MigrationBlocked("retired_or_missing_snapshot")
        # An interrupted migration must never overwrite an unrelated later
        # release or an administrator's intervening configuration change.
        for name in self.names:
            current, _ = read_regular(self.targets[name])
            if digest(current) in (records[name]["old"], records[name]["new"]):
                continue
            if name != "plugin-config":
                raise MigrationBlocked("unrelated_release_change_requires_review")
            matched = False
            for side in ("old", "new"):
                expected, _ = read_regular(self.save / (name + "." + side))
                try:
                    validate_runtime_configuration(expected, current)
                    matched = True
                    break
                except MigrationBlocked:
                    if during_activation:
                        # Repair slot damage detected during this locked
                        # migration, while still refusing unrelated field edits.
                        import copy
                        expected_root = ET.fromstring(expected)
                        repaired = ET.fromstring(current)
                        slots = repaired.find("ChannelSlotOwners")
                        if slots is not None:
                            repaired.remove(slots)
                        original_slots = expected_root.find("ChannelSlotOwners")
                        if original_slots is not None:
                            repaired.append(copy.deepcopy(original_slots))
                        try:
                            validate_runtime_configuration(expected, ET.tostring(repaired))
                            matched = True
                            break
                        except MigrationBlocked:
                            pass
            if not matched:
                raise MigrationBlocked("unrelated_configuration_change_requires_review")
        self.stop()
        if not self.quiesced():
            raise MigrationBlocked("migration_rollback_not_quiesced")
        # A legitimate login may reserve a previously empty slot between the
        # snapshot and rollback. Keep those reservations permanently, including
        # when the database itself returns to the pre-migration snapshot.
        # Re-read after quiescence so an in-flight login cannot be missed.
        current_config, _ = read_regular(self.targets["plugin-config"])
        current_fields, current_slots = xml_identity(current_config)
        known_fields = [xml_identity(read_regular(self.save / ("plugin-config." + side))[0])[0]
                        for side in ("old", "new")]
        if current_fields not in known_fields:
            raise MigrationBlocked("unrelated_configuration_change_requires_review")
        if not during_activation:
            # The first check occurs before stopping services. Validate again
            # against the final quiesced state, including existing slot owners.
            matches = False
            for side in ("old", "new"):
                expected, _ = read_regular(self.save / ("plugin-config." + side))
                try:
                    validate_runtime_configuration(expected, current_config)
                    matches = True
                    break
                except MigrationBlocked:
                    pass
            if not matches:
                raise MigrationBlocked("unrelated_configuration_change_requires_review")
        for name in self.names:
            if name == "plugin-config":
                continue
            current, _ = read_regular(self.targets[name])
            if digest(current) not in (records[name]["old"], records[name]["new"]):
                raise MigrationBlocked("unrelated_release_change_requires_review")
        # Verify every control backup before changing any destination.
        old = {}
        for name in self.names:
            raw, _ = read_regular(self.save / (name + ".old"))
            if digest(raw) != records[name]["old"]:
                raise MigrationBlocked("migration_backup_changed")
            old[name] = raw
        _, original_slots = xml_identity(old["plugin-config"])
        if current_slots:
            merged = list(original_slots or [""] * 64)
            reserved = {value.casefold() for value in merged if value}
            for index, owner in enumerate(current_slots):
                if not merged[index] and owner and owner.casefold() not in reserved:
                    merged[index] = owner
                    reserved.add(owner.casefold())
            if merged != original_slots:
                restored = ET.fromstring(old["plugin-config"])
                slots_node = restored.find("ChannelSlotOwners")
                if slots_node is None:
                    slots_node = ET.SubElement(restored, "ChannelSlotOwners")
                for child in list(slots_node):
                    slots_node.remove(child)
                for owner in merged:
                    ET.SubElement(slots_node, "string").text = owner
                restored_bytes = ET.tostring(restored, encoding="utf-8", xml_declaration=True)
                validate_runtime_configuration(old["plugin-config"], restored_bytes)
                old["plugin-config"] = restored_bytes
        self.journal("restoring", records, snapshot)
        if snapshot is not None:
            NativeMetadataSnapshot(self.jelly, self.save / "snapshots", self.quiesced).restore(
                snapshot["snapshot"], snapshot["manifest_sha256"])
        for name in self.names:
            entry = records[name]
            atomic_write(self.targets[name], old[name], entry["mode"], entry["uid"], entry["gid"])
        self.reload()
        self.check(records, "old", after_start=True)
        self.start("old")
        self.health("old")
        self.check(records, "old", after_start=True)
        self.journal("rolled_back", records, snapshot)

    def activate(self, changes: tuple[Change, ...]) -> dict:
        if tuple(change.name for change in changes) != self.names:
            raise MigrationBlocked("native_payload_set_changed")
        with self.lock():
            if os.path.lexists(self.save):
                raise MigrationBlocked("existing_native_migration_requires_recovery")
            before = {}
            records = {}
            for change in changes:
                raw, info = read_regular(self.targets[change.name])
                if digest(raw) != change.before_sha256 or not change.data or len(change.data) > 64 * 1024**2:
                    raise MigrationBlocked("native_preflight_digest_mismatch")
                if change.name == "plugin-config":
                    xml_identity(raw)
                    xml_identity(change.data)
                    if ET.fromstring(change.data).findtext("NativePresentation") != "true":
                        raise MigrationBlocked("native_feature_not_explicitly_enabled")
                before[change.name] = raw
                records[change.name] = dict(old=digest(raw), new=digest(change.data),
                    mode=stat.S_IMODE(info.st_mode), uid=info.st_uid, gid=info.st_gid)
            self.health("old")
            self.save.mkdir(mode=0o700)
            (self.save / "snapshots").mkdir(mode=0o700)
            for change in changes:
                for side, raw in (("old", before[change.name]), ("new", change.data)):
                    atomic_write(self.save / (change.name + "." + side), raw, 0o600, os.geteuid(), os.getegid())
            self.journal("prepared", records)
            snapshot = None
            try:
                self.stop()
                if not self.quiesced():
                    raise MigrationBlocked("native_migration_not_quiesced")
                self.check(records, "old")
                snapshot = NativeMetadataSnapshot(self.jelly, self.save / "snapshots", self.quiesced).capture(self.source)
                self.journal("installing", records, snapshot)
                for change in changes:
                    entry = records[change.name]
                    atomic_write(self.targets[change.name], change.data, entry["mode"], entry["uid"], entry["gid"])
                self.check(records, "new")
                self.reload()
                self.start("new")
                self.health("new")
                self.check(records, "new", after_start=True)
                self.journal("committed", records, snapshot)
                return {"committed": True, "metadata_snapshot": snapshot, "source": self.source}
            except (Exception, KeyboardInterrupt):
                try:
                    self.restore(records, snapshot, during_activation=True)
                except Exception:
                    self.journal("rollback_failed", records, snapshot)
                    raise MigrationBlocked("native_activation_and_rollback_need_review") from None
                return {"committed": False, "rolled_back": True, "source": self.source}

    def recover(self) -> dict:
        with self.lock():
            data, _ = read_regular(self.save / "journal.json", 65536)
            journal = json.loads(data)
            if journal.get("source") != self.source or journal.get("schema") != 1 or journal.get("phase") not in (
                    "prepared", "installing", "restoring", "rollback_failed"):
                raise MigrationBlocked("native_journal_not_recoverable")
            records = journal.get("files", {})
            if set(records) != set(self.names):
                raise MigrationBlocked("native_journal_payload_set_changed")
            self.restore(records, journal.get("snapshot"))
            return {"rolled_back": True, "source": self.source}

    def rollback(self) -> dict:
        """Explicit trusted-host rollback of a committed reviewed migration."""
        with self.lock():
            data, _ = read_regular(self.save / "journal.json", 65536)
            journal = json.loads(data)
            if (journal.get("schema") != 1 or journal.get("source") != self.source
                    or journal.get("phase") != "committed" or not journal.get("snapshot")
                    or set(journal.get("files", {})) != set(self.names)):
                raise MigrationBlocked("native_release_not_rollbackable")
            self.restore(journal["files"], journal["snapshot"])
            return {"rolled_back": True, "metadata_restored": True, "source": self.source}
