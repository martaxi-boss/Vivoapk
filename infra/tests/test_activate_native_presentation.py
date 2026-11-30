from pathlib import Path
import sqlite3
import sys
import tempfile
import unittest
from xml.etree import ElementTree as ET
from unittest.mock import patch

sys.path.insert(0, str(Path(__file__).parents[1]))
import activate_native_presentation as adapter


class AdministratorProtectionTests(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory()
        root = Path(self.temp.name)
        (root / 'data/data').mkdir(parents=True)
        self.database = root / 'data/data/jellyfin.db'
        self.root_patch = patch.object(adapter, 'JELLY', root)
        self.root_patch.start()
        with sqlite3.connect(self.database) as db:
            db.executescript('''
                CREATE TABLE Users(Id PRIMARY KEY,Username,Password,LastLoginDate,LastActivityDate,InvalidLoginAttemptCount);
                CREATE TABLE Permissions(UserId,Kind,Value);
                CREATE TABLE Preferences(UserId,Kind,Value);
                INSERT INTO Users VALUES('admin-id','operator-renamed','old-private-hash',0,0,0);
                INSERT INTO Users VALUES('subscriber-id','subscriber','subscriber-hash',0,0,0);
                INSERT INTO Permissions VALUES('admin-id',0,1);
                INSERT INTO Permissions VALUES('subscriber-id',0,0);
                INSERT INTO Preferences VALUES('admin-id',1,'original');
            ''')

    def tearDown(self):
        self.root_patch.stop()
        self.temp.cleanup()

    def change(self, sql):
        with sqlite3.connect(self.database) as db:
            db.execute(sql)

    def test_finds_renamed_administrator_without_returning_record(self):
        result = adapter.admin_fingerprint()
        self.assertRegex(result, r'^[a-f0-9]{64}$')
        self.assertNotIn('operator', result)

    def test_admin_password_and_permissions_changes_are_detected(self):
        original = adapter.admin_fingerprint()
        self.change("UPDATE Users SET Password='changed' WHERE Id='admin-id'")
        self.assertNotEqual(original, adapter.admin_fingerprint())
        second = adapter.admin_fingerprint()
        self.change("INSERT INTO Permissions VALUES('admin-id',7,1)")
        self.assertNotEqual(second, adapter.admin_fingerprint())

    def test_admin_preferences_are_protected(self):
        original = adapter.admin_fingerprint()
        self.change("UPDATE Preferences SET Value='changed' WHERE UserId='admin-id'")
        self.assertNotEqual(original, adapter.admin_fingerprint())

    def test_activity_and_subscriber_policy_updates_are_allowed(self):
        original = adapter.admin_fingerprint()
        self.change("UPDATE Users SET LastLoginDate=42,LastActivityDate=43,InvalidLoginAttemptCount=1")
        self.change("INSERT INTO Preferences VALUES('subscriber-id',5,'slot-policy')")
        self.assertEqual(original, adapter.admin_fingerprint())

    def test_missing_administrator_blocks_preflight(self):
        self.change('DELETE FROM Permissions WHERE Kind=0 AND Value=1')
        with self.assertRaisesRegex(adapter.MigrationBlocked, 'administrator_identity_missing'):
            adapter.admin_fingerprint()

    def test_second_administrator_is_included(self):
        original = adapter.admin_fingerprint()
        self.change("UPDATE Permissions SET Value=1 WHERE UserId='subscriber-id'")
        self.assertNotEqual(original, adapter.admin_fingerprint())


class ScopedHostTests(unittest.TestCase):
    def test_candidate_enables_native_original_transport_preserving_other_configuration(self):
        original = b'<PluginConfiguration><Enabled>true</Enabled><NativePresentation>false</NativePresentation><AccountMapping>opaque</AccountMapping></PluginConfiguration>'
        candidate = adapter.candidate_configuration(original)
        root = ET.fromstring(candidate)
        self.assertEqual(root.findtext('NativePresentation'), 'true')
        self.assertEqual(root.findtext('NativeProgressivePlayback'), 'true')
        self.assertEqual(root.findtext('Enabled'), 'true')
        self.assertEqual(root.findtext('AccountMapping'), 'opaque')
        self.assertNotIn(b'NativeProgressivePlayback', original)

    def test_existing_opt_in_is_not_silently_reconfigured(self):
        for flag in ('NativePresentation', 'NativeProgressivePlayback'):
            with self.subTest(flag=flag), self.assertRaisesRegex(adapter.MigrationBlocked, 'native_already_enabled'):
                adapter.candidate_configuration(('<PluginConfiguration><'+flag+'>true</'+flag+'></PluginConfiguration>').encode())

    def test_activation_gate_blocks_before_state_creation_or_service_changes(self):
        with patch.object(adapter, 'Host'), patch.object(adapter, 'REVIEWED_GATE_DIGEST', None), \
                patch.object(adapter, 'command') as command, patch.object(adapter, 'STATE') as state:
            with self.assertRaisesRegex(adapter.MigrationBlocked, 'complete_independent_gates_not_reviewed'):
                adapter.execute('activate')
            command.assert_not_called()
            state.mkdir.assert_not_called()

    def test_live_encoder_blocks_before_any_service_stop(self):
        with patch.object(adapter, 'no_encoder', side_effect=adapter.MigrationBlocked('active_media_tool')), \
                patch.object(adapter, 'command') as command:
            with self.assertRaisesRegex(adapter.MigrationBlocked, 'active_media_tool'):
                adapter.stop()
            command.assert_not_called()


if __name__ == '__main__':
    unittest.main()
