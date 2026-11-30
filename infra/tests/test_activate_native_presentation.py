from pathlib import Path
import sqlite3
import json
from contextlib import ExitStack
import sys
import tempfile
import unittest
from xml.etree import ElementTree as ET
from unittest.mock import patch, Mock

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


class ExactCandidateTests(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory()
        self.addCleanup(self.temp.cleanup)
        self.stage = Path(self.temp.name)
        self.plugin = b'ordinary fixture plugin'
        self.controller = b'corrected fixture controller'
        self.source = self.stage / 'source/backend'
        self.source.mkdir(parents=True)
        self.backend_file = self.source / 'fixture.py'
        self.backend_file.write_bytes(b'print(1)')
        records = {'fixture.py': adapter.digest(b'print(1)')}
        self.backend_digest = adapter.digest(json.dumps(records, sort_keys=True, separators=(',', ':')).encode())
        (self.stage / 'plugin').mkdir()
        (self.stage / 'core').mkdir()
        (self.stage / 'plugin/Jellyfin.Plugin.VivoapkMegaAuth.dll').write_bytes(self.plugin)
        self.controller_file = self.stage / 'core/MediaBrowser.Controller.dll'
        self.controller_file.write_bytes(self.controller)
        manifest = {'source': adapter.SOURCE, 'ordinary_plugin_sha256': adapter.digest(self.plugin),
                    'sha256': adapter.digest(self.controller), 'baseline_closed_pipe_failures': 2,
                    'corrected_controller_tests_passed': True, 'production_activation': False}
        self.manifest_file = self.stage / 'stop-core-manifest.json'
        self.manifest_file.write_text(json.dumps(manifest))
        self.stack = ExitStack()
        self.addCleanup(self.stack.close)
        for name, value in {'NEW_PLUGIN': adapter.digest(self.plugin), 'NEW_CONTROLLER': adapter.digest(self.controller),
                            'STOP_MANIFEST': adapter.digest(self.manifest_file.read_bytes()),
                            'BACKEND_FILES': 1, 'BACKEND_DIGEST': self.backend_digest}.items():
            self.stack.enter_context(patch.object(adapter, name, value))

    def test_exact_four_target_release_and_candidate_payloads(self):
        self.assertEqual(tuple(adapter.TARGETS), ('plugin', 'plugin-config', 'backend-dropin', 'controller'))
        self.assertEqual(adapter.verify_candidate(self.stage), (self.plugin, self.controller))

    def test_controller_mutation_blocks_preflight(self):
        self.controller_file.write_bytes(b'unreviewed core')
        with self.assertRaisesRegex(adapter.MigrationBlocked, 'candidate_controller_changed'):
            adapter.verify_candidate(self.stage)

    def test_manifest_mutation_blocks_preflight(self):
        self.manifest_file.write_bytes(b'{}')
        with self.assertRaisesRegex(adapter.MigrationBlocked, 'candidate_stop_manifest_changed'):
            adapter.verify_candidate(self.stage)

    def test_backend_mutation_blocks_preflight(self):
        self.backend_file.write_bytes(b'print(2)')
        with self.assertRaisesRegex(adapter.MigrationBlocked, 'candidate_backend_digest_changed'):
            adapter.verify_candidate(self.stage)

    def test_extra_backend_file_blocks_preflight(self):
        (self.source / 'unexpected.py').write_bytes(b'x')
        with self.assertRaisesRegex(adapter.MigrationBlocked, 'candidate_backend_file_count'):
            adapter.verify_candidate(self.stage)

    def test_generated_bytecode_directory_not_part_of_release(self):
        (self.source / '__pycache__').mkdir()
        (self.source / '__pycache__/fixture.pyc').write_bytes(b'generated')
        self.assertEqual(adapter.verify_candidate(self.stage), (self.plugin, self.controller))


class ReviewedGateTests(unittest.TestCase):
    def setUp(self):
        self.report = {
            'schema': 1, 'source': adapter.SOURCE,
            'ordinary_plugin_sha256': adapter.NEW_PLUGIN,
            'controller_sha256': adapter.NEW_CONTROLLER,
            'backend_sha256': adapter.BACKEND_DIGEST,
            'stop_manifest_sha256': adapter.STOP_MANIFEST,
            'runs': {name: {'id': run, 'conclusion': 'success'}
                     for name, run in adapter.REQUIRED_GATE_RUNS.items()},
            'host_proofs': dict(adapter.REVIEWED_HOST_PROOFS),
            'production_activation': False,
            'integrated_archive_sha256': 'a' * 64,
        }

    def check(self, reason=None, pin=None, owner=0, mode=0o600):
        raw = json.dumps(self.report, sort_keys=True).encode()
        info = Mock(st_uid=owner, st_mode=mode)
        expected = adapter.digest(raw) if pin is None else pin
        with patch.object(adapter, 'REVIEWED_GATE_DIGEST', expected), \
                patch.object(adapter, 'read_regular', return_value=(raw, info)):
            if reason:
                with self.assertRaisesRegex(adapter.MigrationBlocked, reason):
                    adapter.verify_reviewed_gate()
            else:
                self.assertEqual(adapter.verify_reviewed_gate(), expected)

    def test_exact_reviewed_gate(self):
        self.check()

    def test_invalid_nonempty_pin(self):
        self.check('complete_independent_gates_not_reviewed', pin='not-a-digest')

    def test_changed_reviewed_gate_digest(self):
        self.check('reviewed_gate_digest_changed', pin='f' * 64)

    def test_unfinished_integrated_gate(self):
        self.report['runs']['integrated']['conclusion'] = 'in_progress'
        self.check('reviewed_gate_release_contract')

    def test_incorrect_integrated_run(self):
        self.report['runs']['integrated']['id'] = 1
        self.check('reviewed_gate_release_contract')

    def test_wrong_source(self):
        self.report['source'] = 'f' * 40
        self.check('reviewed_gate_release_contract')

    def test_wrong_plugin(self):
        self.report['ordinary_plugin_sha256'] = 'f' * 64
        self.check('reviewed_gate_release_contract')

    def test_missing_integrated_archive_digest(self):
        self.report['integrated_archive_sha256'] = None
        self.check('reviewed_integrated_artifact_missing')

    def test_gate_requires_root_owner(self):
        self.check('reviewed_gate_not_root_controlled', owner=1000)

    def test_gate_rejects_group_writable(self):
        self.check('reviewed_gate_not_root_controlled', mode=0o660)

    def test_rollback_during_activation_returns_failure(self):
        self.assertFalse(adapter.action_succeeded('activate', {'production_activation': False, 'rolled_back': True}))

    def test_action_success_requires_exact_positive_result(self):
        self.assertTrue(adapter.action_succeeded('activate', {'production_activation': True, 'rolled_back': False}))
        self.assertTrue(adapter.action_succeeded('preflight', {'preflight_pass': True}))
        self.assertTrue(adapter.action_succeeded('rollback', {'production_activation': False, 'rolled_back': True}))
        self.assertFalse(adapter.action_succeeded('preflight', {'completed': False}))
        self.assertFalse(adapter.action_succeeded('recover', {}))


if __name__ == '__main__':
    unittest.main()
