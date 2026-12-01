import json
import os
from pathlib import Path
import sqlite3
import sys
import tempfile
import unittest
from xml.etree import ElementTree as ET

sys.path.insert(0, str(Path(__file__).parents[1]))
from native_presentation_transaction import Change, MigrationBlocked, NativePresentationTransaction, digest


class NativeMigrationTests(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory()
        root = Path(self.temp.name)
        self.jelly, self.state = root / 'jellyfin', root / 'private-state'
        for path in (self.jelly, self.jelly / 'data', self.jelly / 'config'):
            path.mkdir()
        self.state.mkdir(mode=0o700)
        self.targets = {'plugin': self.jelly / 'data/plugin.dll', 'plugin-config': self.jelly / 'data/plugin.xml',
                        'backend-dropin': root / 'backend.conf'}
        self.targets['plugin'].write_bytes(b'old reviewed plugin')
        self.targets['backend-dropin'].write_bytes(b'old backend source')
        xml = ET.Element('PluginConfiguration')
        ET.SubElement(xml, 'NativePrivatePlayback').text = 'true'
        slots = ET.SubElement(xml, 'ChannelSlotOwners')
        for index in range(64):
            ET.SubElement(slots, 'string').text = 'a' * 32 if index == 0 else ''
        self.old_config = ET.tostring(xml)
        self.targets['plugin-config'].write_bytes(self.old_config)
        ET.SubElement(xml, 'NativePresentation').text = 'true'
        self.new_config = ET.tostring(xml)
        self.new_data = {'plugin': b'new reviewed plugin', 'plugin-config': self.new_config, 'backend-dropin': b'new reviewed backend source'}
        self.db = self.jelly / 'data/jellyfin.db'
        with sqlite3.connect(self.db) as db:
            db.execute('create table subscriber(owner,blocked,favorite)')
            db.execute("insert into subscriber values ('a','slot-b','channel-a')")
        self.running = True
        self.started = []
        self.break_new = False
        self.modify_slot = False
        self.lose_reservation = False
        self.tx = NativePresentationTransaction(self.jelly, self.targets, self.state, 'b' * 40,
            self.stop, lambda: None, self.start, self.health, lambda: not self.running)
        self.changes = tuple(Change(name, digest(path.read_bytes()), self.new_data[name]) for name, path in self.targets.items())

    def tearDown(self):
        self.temp.cleanup()

    def stop(self):
        self.running = False

    def start(self, side):
        self.started.append(side)
        self.running = True
        if side == 'new':
            with sqlite3.connect(self.db) as db:
                db.execute("update subscriber set blocked='new-slot-policy',favorite='new-favorite'")
            if self.modify_slot or self.lose_reservation:
                root = ET.fromstring(self.targets['plugin-config'].read_bytes())
                slots = root.find('ChannelSlotOwners')
                if self.modify_slot:
                    slots[1].text = 'c' * 32
                if self.lose_reservation:
                    slots[0].text = ''
                self.targets['plugin-config'].write_bytes(ET.tostring(root))

    def health(self, side):
        self.assertTrue(self.running)
        if side == 'new' and self.break_new:
            raise RuntimeError('injected new-runtime failure')

    def test_commit_retains_verified_metadata_and_control_backups(self):
        result = self.tx.activate(self.changes)
        self.assertTrue(result['committed'])
        self.assertEqual(self.targets['plugin'].read_bytes(), self.new_data['plugin'])
        self.assertIsNotNone(result['metadata_snapshot'])
        journal = json.loads((self.tx.save / 'journal.json').read_text())
        self.assertEqual(journal['phase'], 'committed')
        self.assertEqual((self.tx.save / 'plugin.old').read_bytes(), b'old reviewed plugin')

    def test_postflight_failure_restores_actual_database_permissions_and_favorites(self):
        self.break_new = True
        result = self.tx.activate(self.changes)
        self.assertTrue(result['rolled_back'])
        self.assertEqual(self.started, ['new', 'old'])
        for change in self.changes:
            self.assertEqual(digest(self.targets[change.name].read_bytes()), change.before_sha256)
        with sqlite3.connect(self.db) as db:
            self.assertEqual(db.execute('select * from subscriber').fetchall(), [('a', 'slot-b', 'channel-a')])

    def test_legitimate_new_slot_reservation_is_allowed_without_reassigning_old_slots(self):
        self.modify_slot = True
        self.assertTrue(self.tx.activate(self.changes)['committed'])

    def test_lost_permanent_reservation_triggers_complete_rollback(self):
        self.lose_reservation = True
        self.assertTrue(self.tx.activate(self.changes)['rolled_back'])
        self.assertEqual(self.targets['plugin-config'].read_bytes(), self.old_config)

    def assert_added_reservation_survives_rollback(self):
        config = ET.fromstring(self.targets['plugin-config'].read_bytes())
        slots = config.find('ChannelSlotOwners')
        self.assertEqual(len(slots), 64)
        self.assertEqual(slots[0].text, 'a' * 32)
        self.assertEqual(slots[1].text, 'c' * 32)
        self.assertIsNone(config.find('NativePresentation'))
        self.assertEqual(config.findtext('NativePrivatePlayback'), 'true')
        self.assertEqual((self.tx.save / 'plugin-config.old').read_bytes(), self.old_config)
        with sqlite3.connect(self.db) as db:
            self.assertEqual(db.execute('select * from subscriber').fetchall(), [('a', 'slot-b', 'channel-a')])

    def test_committed_rollback_keeps_new_permanent_reservations(self):
        self.modify_slot = True
        self.assertTrue(self.tx.activate(self.changes)['committed'])
        self.assertTrue(self.tx.rollback()['metadata_restored'])
        self.assert_added_reservation_survives_rollback()

    def test_failed_postflight_keeps_new_permanent_reservations(self):
        self.modify_slot = self.break_new = True
        self.assertTrue(self.tx.activate(self.changes)['rolled_back'])
        self.assert_added_reservation_survives_rollback()

    def test_lost_old_reservation_is_repaired_without_losing_valid_new_slot(self):
        self.modify_slot = self.lose_reservation = True
        self.assertTrue(self.tx.activate(self.changes)['rolled_back'])
        self.assert_added_reservation_survives_rollback()

    def test_interruption_recovery_keeps_new_permanent_reservations(self):
        original_restore = self.tx.restore
        self.tx.restore = lambda *a, **kw: (_ for _ in ()).throw(RuntimeError('interrupted restore'))
        self.modify_slot = self.break_new = True
        with self.assertRaisesRegex(MigrationBlocked, 'need_review'):
            self.tx.activate(self.changes)
        self.tx.restore = original_restore
        self.assertTrue(self.tx.recover()['rolled_back'])
        self.assert_added_reservation_survives_rollback()

    def test_slot_reassignment_during_stop_is_refused_before_metadata_restore(self):
        self.assertTrue(self.tx.activate(self.changes)['committed'])
        original_stop = self.tx.stop
        def changed_during_stop():
            original_stop()
            root = ET.fromstring(self.targets['plugin-config'].read_bytes())
            root.find('ChannelSlotOwners')[0].text = 'd' * 32
            self.targets['plugin-config'].write_bytes(ET.tostring(root))
        self.tx.stop = changed_during_stop
        with self.assertRaisesRegex(MigrationBlocked, 'unrelated_configuration'):
            self.tx.rollback()
        self.assertEqual(ET.fromstring(self.targets['plugin-config'].read_bytes())
                         .find('ChannelSlotOwners')[0].text, 'd' * 32)
        with sqlite3.connect(self.db) as db:
            self.assertEqual(db.execute('select blocked,favorite from subscriber').fetchall(),
                             [('new-slot-policy', 'new-favorite')])

    def test_wrong_existing_payload_refused_before_stop_or_backup(self):
        self.targets['plugin'].write_bytes(b'unrelated newer plugin')
        with self.assertRaisesRegex(MigrationBlocked, 'preflight_digest'):
            self.tx.activate(self.changes)
        self.assertTrue(self.running)
        self.assertFalse(self.tx.save.exists())

    def test_symlink_refused_before_stopping_services(self):
        self.targets['plugin'].unlink()
        self.targets['plugin'].symlink_to(self.targets['backend-dropin'])
        with self.assertRaises(OSError):
            self.tx.activate(self.changes)
        self.assertTrue(self.running)

    def test_interruption_recovery_restores_control_files_and_native_database(self):
        original_restore = self.tx.restore
        self.tx.restore = lambda *a: (_ for _ in ()).throw(RuntimeError('interrupted restore'))
        self.break_new = True
        with self.assertRaisesRegex(MigrationBlocked, 'need_review'):
            self.tx.activate(self.changes)
        self.tx.restore = original_restore
        self.assertTrue(self.tx.recover()['rolled_back'])
        with sqlite3.connect(self.db) as db:
            self.assertEqual(db.execute('select blocked,favorite from subscriber').fetchall(), [('slot-b', 'channel-a')])

    def test_explicit_committed_rollback_restores_metadata_and_payloads(self):
        self.assertTrue(self.tx.activate(self.changes)['committed'])
        self.assertTrue(self.tx.rollback()['metadata_restored'])
        self.assertEqual(self.targets['plugin-config'].read_bytes(), self.old_config)
        with sqlite3.connect(self.db) as db:
            self.assertEqual(db.execute('select blocked,favorite from subscriber').fetchall(), [('slot-b', 'channel-a')])

    def test_retired_snapshot_refused_before_stopping(self):
        result = self.tx.activate(self.changes)
        saved = self.tx.save / "snapshots" / result["metadata_snapshot"]["snapshot"]
        (saved / "snapshot-retired.json").write_text("{}")
        with self.assertRaisesRegex(MigrationBlocked, "retired_or_missing_snapshot"):
            self.tx.rollback()
        self.assertTrue(self.running)
        self.assertEqual(self.targets["plugin"].read_bytes(), self.new_data["plugin"])

    def test_missing_snapshot_refused_before_stopping(self):
        result = self.tx.activate(self.changes)
        saved = self.tx.save / "snapshots" / result["metadata_snapshot"]["snapshot"]
        (saved / "manifest.json").unlink()
        with self.assertRaisesRegex(MigrationBlocked, "retired_or_missing_snapshot"):
            self.tx.rollback()
        self.assertTrue(self.running)

    def test_later_unrelated_release_blocks_rollback_without_stopping(self):
        self.assertTrue(self.tx.activate(self.changes)['committed'])
        self.targets['backend-dropin'].write_bytes(b'unrelated administrator update')
        with self.assertRaisesRegex(MigrationBlocked, 'unrelated_release'):
            self.tx.rollback()
        self.assertTrue(self.running)
        self.assertEqual(self.targets['backend-dropin'].read_bytes(), b'unrelated administrator update')


class ControllerMigrationTests(NativeMigrationTests):
    """Run the same recovery/reservation suite with the additional native fix."""

    def setUp(self):
        super().setUp()
        controller = self.jelly / 'releases/12.4/jellyfin/MediaBrowser.Controller.dll'
        controller.parent.mkdir(parents=True)
        controller.write_bytes(b'old reviewed native controller')
        self.targets['controller'] = controller
        self.new_data['controller'] = b'new reviewed closed-pipe native controller'
        self.tx = NativePresentationTransaction(self.jelly, self.targets, self.state, 'b' * 40,
            self.stop, lambda: None, self.start, self.health, lambda: not self.running)
        self.changes = tuple(Change(name, digest(path.read_bytes()), self.new_data[name])
                             for name, path in self.targets.items())

    def health(self, side):
        super().health(side)
        self.assertEqual(self.targets['controller'].read_bytes(),
            self.new_data['controller'] if side == 'new' else b'old reviewed native controller')

    def test_later_native_controller_update_blocks_rollback_before_stopping(self):
        self.assertTrue(self.tx.activate(self.changes)['committed'])
        self.targets['controller'].write_bytes(b'unrelated administrator core update')
        with self.assertRaisesRegex(MigrationBlocked, 'unrelated_release'):
            self.tx.rollback()
        self.assertTrue(self.running)
        self.assertEqual(self.targets['controller'].read_bytes(), b'unrelated administrator core update')

    def test_wrong_existing_controller_refused_before_stopping(self):
        self.targets['controller'].write_bytes(b'unrelated administrator core update')
        with self.assertRaisesRegex(MigrationBlocked, 'preflight_digest'):
            self.tx.activate(self.changes)
        self.assertTrue(self.running)
        self.assertFalse(self.tx.save.exists())


if __name__ == '__main__':
    unittest.main()
