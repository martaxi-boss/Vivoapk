#!/usr/bin/env python3
"""Exact-release Ferrari host adapter. Defaults to read-only preflight.

The transaction owns the offline data/config snapshot and four control files.
Source credentials, provider URLs and database records are never diagnostics.
An independent reviewed gate digest must be pinned before activation is enabled.
"""
from __future__ import annotations

import argparse
import contextlib
import hashlib
import http.client
import json
import os
from pathlib import Path
import pwd
import re
import shutil
import socket
import sqlite3
import stat
import subprocess
import time
from xml.etree import ElementTree as ET

from native_presentation_transaction import Change, MigrationBlocked, NativePresentationTransaction, digest, xml_identity
from native_release_transaction import atomic_write, checked_directory, read_regular

SOURCE = '68f6496116c3ebcc24b222ea716b14bfdd1efd0a'
OLD_BACKEND = '38e8cd6df8e05da34cae05b9bbcc67f91a368b04'
OLD_PLUGIN = 'b058f358cdf727b39c0e5d7e35bed6dbc13df5a37b6db58ceae0541f0639240e'
NEW_PLUGIN = '63e315e53edb1dce960a80387a13918cee4228159edcf041f0c612dec930fdc1'
OLD_CONTROLLER = '9a91fcb5e0a34a819760f0ec8809f3f24209e6ac77acfbb3cb29ed6ef67a98be'
NEW_CONTROLLER = '485fcc9f41dc30072dbd2f7a023e652fd70afb97a715b56b5339fc6594411944'
STOP_MANIFEST = 'd74a9ae211cd6e78341391698d698384c325141d6135988e962a82fb06f2e012'
BACKEND_DIGEST = '0ef24d225ce66dbc3afbce796b4b03ec9235c2fefbbb1eab86c2aaaf31bb7506'
BACKEND_FILES = 73
# Set by a subsequent host review of actual complete source/media/rollback gates.
REVIEWED_GATE_DIGEST = '77dd68df74677388aeaa9624a04b30d908a08134a67e87a5c0bc795ddacb0647'
REQUIRED_GATE_RUNS = {
    'ordinary_build': 46471719043,
    'native_views': 46471718961,
    'integrated': 46471719442,
    'pinned_lifecycle': 46472393735,
    'deployment_quality': 46474793581,
    'real_media': 46473359941,
    'host_preflight': 46474932152,
}
REVIEWED_HOST_PROOFS = {
    'real_media_archive_sha256': 'db60b6125839aaa88efffc4caf6dd706cc885a83e0dc454e7405401a6c98ac81',
    'preflight_archive_sha256': '2af4120a34faa32ee80c86ba783e5ae61cf9dcf7e48dd3d32afb9f05766f578e',
}
ROOT = Path('/srv/projects/Vivoapk')
JELLY = Path('/srv/projects/jellyfin-server')
STAGE = ROOT / 'native-presentation-stage' / SOURCE
STATE = ROOT / 'backups/native-presentation'
OLD_SOURCE = ROOT / 'native-release-stage' / OLD_BACKEND / 'backend/source'
TARGETS = {
    'plugin': JELLY / 'data/plugins/VivoAPK Mega OTT Auth_0.1.0.0/Jellyfin.Plugin.VivoapkMegaAuth.dll',
    'plugin-config': JELLY / 'data/plugins/configurations/Jellyfin.Plugin.VivoapkMegaAuth.xml',
    'backend-dropin': Path('/etc/systemd/system/vivoapk-backend.service.d/90-vivoapk-native-release.conf'),
    'controller': JELLY / 'releases/12.4/jellyfin/MediaBrowser.Controller.dll',
}
UNITS = ('jellyfin-pink.service', 'vivoapk-backend.service')
PROTECTED = ('nginx.service', 'postgresql.service')
FF = ROOT / 'native-release-stage/0994990c024b159eebd44528041746f557596d27/ffmpeg/runtime/ffmpeg'
CORE = {
    'Jellyfin.Api.dll': '1d6e8bd140b2e52a479299da859f4c6e3e1cf73320f1880f00c6291b21fdf620',
    'Jellyfin.LiveTv.dll': '29ec1b3ccbe5b87a390218a56520de80999571e2ce11c1c3546bcf0df499d3d7',
}
ENV = {'PATH': '/usr/sbin:/usr/bin:/sbin:/bin', 'LANG': 'C.UTF-8',
       'HOME': '/root', 'PYTHONDONTWRITEBYTECODE': '1'}


def need(value, reason):
    if not value:
        raise MigrationBlocked(reason)


def candidate_configuration(original):
    before_fields, before_slots = xml_identity(original)
    config = ET.fromstring(original)
    flags = ('NativePresentation', 'NativeProgressivePlayback')
    for name in flags:
        node = config.find(name)
        need(node is None or node.text == 'false', 'native_already_enabled')
        if node is None:
            node = ET.SubElement(config, name)
        node.text = 'true'
    candidate = ET.tostring(config, encoding='utf-8', xml_declaration=True)
    after_fields, after_slots = xml_identity(candidate)
    preserved = lambda fields: tuple(row for row in fields if row[0] not in flags)
    need(preserved(before_fields) == preserved(after_fields) and before_slots == after_slots,
         'configuration_identity_changed')
    return candidate


def verify_reviewed_gate():
    """Only an independently reviewed, exact, root-owned evidence record can unlock activation."""
    need(isinstance(REVIEWED_GATE_DIGEST, str)
         and re.fullmatch('[a-f0-9]{64}', REVIEWED_GATE_DIGEST) is not None,
         'complete_independent_gates_not_reviewed')
    raw, info = read_regular(STAGE / 'reviewed-gates.json', 65536)
    need(info.st_uid == 0 and not stat.S_IMODE(info.st_mode) & 0o022,
         'reviewed_gate_not_root_controlled')
    need(digest(raw) == REVIEWED_GATE_DIGEST, 'reviewed_gate_digest_changed')
    report = json.loads(raw)
    expected = {
        'schema': 1, 'source': SOURCE, 'ordinary_plugin_sha256': NEW_PLUGIN,
        'controller_sha256': NEW_CONTROLLER, 'backend_sha256': BACKEND_DIGEST,
        'stop_manifest_sha256': STOP_MANIFEST,
        'runs': {name: {'id': run, 'conclusion': 'success'}
                 for name, run in REQUIRED_GATE_RUNS.items()},
        'host_proofs': REVIEWED_HOST_PROOFS,
        'production_activation': False,
    }
    need(isinstance(report, dict) and set(report) == set(expected) | {'integrated_archive_sha256'}
         and all(report.get(name) == value for name, value in expected.items()),
         'reviewed_gate_release_contract')
    artifact = report['integrated_archive_sha256']
    need(isinstance(artifact, str) and re.fullmatch('[a-f0-9]{64}', artifact) is not None,
         'reviewed_integrated_artifact_missing')
    return REVIEWED_GATE_DIGEST


def verify_backend(root):
    """Match the exact staged normal backend used in the real playback gate."""
    checked_directory(root)
    records = {}
    for current, dirs, names in os.walk(root, followlinks=False):
        directory = Path(current)
        dirs[:] = [name for name in dirs if name != '__pycache__']
        for name in dirs:
            checked_directory(directory / name)
        for name in names:
            path = directory / name
            data, _ = read_regular(path)
            records[str(path.relative_to(root))] = digest(data)
            need(len(records) <= BACKEND_FILES, 'candidate_backend_file_count')
    need(len(records) == BACKEND_FILES, 'candidate_backend_file_count')
    actual = digest(json.dumps(records, sort_keys=True, separators=(',', ':')).encode())
    need(actual == BACKEND_DIGEST, 'candidate_backend_digest_changed')
    return actual


def verify_candidate(stage):
    """Return only exact independently tested release payloads."""
    plugin = read_regular(stage / 'plugin/Jellyfin.Plugin.VivoapkMegaAuth.dll')[0]
    controller = read_regular(stage / 'core/MediaBrowser.Controller.dll')[0]
    raw = read_regular(stage / 'stop-core-manifest.json', 65536)[0]
    need(digest(plugin) == NEW_PLUGIN, 'candidate_plugin_changed')
    need(digest(controller) == NEW_CONTROLLER, 'candidate_controller_changed')
    need(digest(raw) == STOP_MANIFEST, 'candidate_stop_manifest_changed')
    manifest = json.loads(raw)
    need(manifest.get('source') == SOURCE and manifest.get('ordinary_plugin_sha256') == NEW_PLUGIN
         and manifest.get('sha256') == NEW_CONTROLLER and manifest.get('baseline_closed_pipe_failures') == 2
         and manifest.get('corrected_controller_tests_passed') is True
         and manifest.get('production_activation') is False, 'candidate_stop_manifest_contract')
    verify_backend(stage / 'source/backend')
    return plugin, controller


def command(argv, timeout=20):
    result = subprocess.run(argv, capture_output=True, text=True, timeout=timeout, env=ENV)
    need(result.returncode == 0, 'scoped_service_command_failed')
    return result.stdout.strip()


def prop(unit, name):
    return command(['systemctl', 'show', unit, '-p', name, '--value'])


def fingerprint(path, limit=64 * 1024**2):
    raw, info = read_regular(path, limit)
    return [digest(raw), info.st_ino, stat.S_IMODE(info.st_mode), info.st_uid, info.st_gid]


def admin_fingerprint():
    """Discover administrators by permission, without assuming account names."""
    with sqlite3.connect('file:' + str(JELLY / 'data/data/jellyfin.db') + '?mode=ro', uri=True, timeout=8) as db:
        db.execute('PRAGMA query_only=ON')
        identifiers = [row[0] for row in db.execute(
            'SELECT UserId FROM Permissions WHERE Kind=0 AND Value=1 ORDER BY UserId')]
        need(bool(identifiers), 'administrator_identity_missing')
        records = []
        for identity in identifiers:
            columns = [row[1] for row in db.execute('PRAGMA table_info(Users)')]
            stable = [name for name in columns if name not in (
                'LastActivityDate', 'LastLoginDate', 'InvalidLoginAttemptCount')]
            need('Id' in stable and all(name.replace('_', '').isalnum() for name in stable),
                 'administrator_schema_unrecognized')
            projection = ','.join('"' + name + '"' for name in stable)
            rows = db.execute('SELECT ' + projection + ' FROM Users WHERE Id=?', (identity,)).fetchall()
            need(len(rows) == 1, 'administrator_identity_ambiguous')
            permissions = sorted(db.execute('SELECT Kind,Value FROM Permissions WHERE UserId=?', (identity,)).fetchall())
            preferences = sorted(db.execute('SELECT Kind,Value FROM Preferences WHERE UserId=?', (identity,)).fetchall())
            records.append((stable, rows, permissions, preferences))
        return hashlib.sha256(repr(records).encode()).hexdigest()


class Connection(http.client.HTTPConnection):
    def __init__(self, path):
        super().__init__('localhost', timeout=5)
        self.path = path

    def connect(self):
        self.sock = socket.socket(socket.AF_UNIX, socket.SOCK_STREAM)
        self.sock.settimeout(5)
        self.sock.connect(str(self.path))


def request(path, method, route, body=None, headers=None):
    connection = Connection(path)
    try:
        connection.request(method, route, json.dumps(body) if body is not None else None,
                           {'Content-Type': 'application/json', **(headers or {})})
        response = connection.getresponse()
        raw = response.read(4 * 1024**2 + 1)
        need(len(raw) <= 4 * 1024**2, 'health_response_budget')
        return response.status, raw
    finally:
        connection.close()


def ready(unit, path, route):
    if prop(unit, 'ActiveState') != 'active':
        return False
    status, raw = request(path, 'GET', route)
    if status != 200:
        return False
    data = json.loads(raw)
    return data.get('Version') == '12.4.0' if route == '/System/Info/Public' else 'openapi' in data


def wait_ready(unit, path, route):
    deadline = time.monotonic() + 75
    while time.monotonic() < deadline:
        with contextlib.suppress(OSError, ValueError, http.client.HTTPException):
            if ready(unit, path, route):
                return
        time.sleep(.5)
    raise MigrationBlocked('service_not_ready')


def no_encoder():
    expected = (FF, FF.parent / 'ffprobe')
    for process in Path('/proc').iterdir():
        if process.name.isdecimal():
            with contextlib.suppress(FileNotFoundError, PermissionError):
                need((process / 'exe').resolve() not in expected, 'active_media_tool')


def quiesced():
    return all(prop(unit, 'MainPID') == '0' and prop(unit, 'ActiveState') in ('inactive', 'failed')
               for unit in UNITS)


def stop():
    no_encoder()
    for unit in UNITS:
        command(['systemctl', 'stop', unit], 50)
    need(quiesced(), 'native_services_not_quiesced')


def reload():
    command(['systemctl', 'daemon-reload'])


def start(side):
    command(['systemctl', 'start', UNITS[1]], 50)
    wait_ready(UNITS[1], ROOT / 'run/backend.sock', '/openapi.json')
    command(['systemctl', 'start', UNITS[0]], 50)
    wait_ready(UNITS[0], JELLY / 'run/jellyfin.sock', '/System/Info/Public')


class Host:
    def __init__(self, baseline=None):
        need(os.geteuid() == 0, 'root_required')
        self.fixed_paths = {
            **{name: JELLY / 'releases/12.4/jellyfin' / name for name in CORE},
            'media-key': ROOT / 'run/private-media.key',
            'runtime-env': Path('/root/project-secrets/VIVOAPK/backend-runtime.env'),
            'media-env': Path('/root/project-secrets/VIVOAPK/native-media.env'),
            'server-dropin': Path('/etc/systemd/system/jellyfin-pink.service.d/90-vivoapk-native-release.conf'),
            'ffmpeg': FF, 'ffprobe': FF.parent / 'ffprobe',
        }
        if baseline is not None:
            self.admin, self.protected, self.fixed = baseline['admin'], baseline['protected'], baseline['fixed']
            need(set(self.fixed) == set(self.fixed_paths) and set(self.protected) == set(PROTECTED), 'recovery_baseline_contract')
            return
        self.protected = {unit: prop(unit, 'MainPID') for unit in PROTECTED}
        self.admin = admin_fingerprint()
        self.fixed = {name: fingerprint(path, 512 * 1024**2) for name, path in self.fixed_paths.items()}
        for name, expected in CORE.items():
            need(self.fixed[name][0] == expected, 'core_pin_changed')
        need(digest(read_regular(TARGETS['controller'])[0]) == OLD_CONTROLLER, 'installed_controller_changed')
        need(self.fixed['ffmpeg'][0] == 'c03a86655431dd0bc2412f0c98c9712445b63c17daee3a9a6e4008c962a56ad1', 'encoder_pin_changed')
        need(self.fixed['ffprobe'][0] == '72733c695f2445f61f79a7b6b68a02a05523c032f28f63649cdfdb2df8cb0622', 'probe_pin_changed')

    def health(self, side):
        need({unit: prop(unit, 'MainPID') for unit in PROTECTED} == self.protected, 'protected_services_changed')
        need(admin_fingerprint() == self.admin, 'administrator_changed')
        for name, path in self.fixed_paths.items():
            need(fingerprint(path, 512 * 1024**2) == self.fixed[name], 'protected_runtime_changed')
        controller = TARGETS['controller']
        need(digest(read_regular(controller)[0]) == (NEW_CONTROLLER if side == 'new' else OLD_CONTROLLER), 'loaded_controller_pin_changed')
        if side == 'new':
            verify_backend(STAGE / 'source/backend')
        expected_root = STAGE / 'source' if side == 'new' else OLD_SOURCE
        need(Path('/proc/' + prop(UNITS[1], 'MainPID') + '/cwd').resolve() == expected_root / 'backend', 'backend_cwd_changed')
        need(str(expected_root) in prop(UNITS[1], 'ExecStart'), 'backend_exec_changed')
        for unit in UNITS:
            need(prop(unit, 'ActiveState') == 'active' and prop(unit, 'ProtectSystem') == 'strict'
                 and prop(unit, 'NoNewPrivileges') == 'yes', 'service_protection_changed')
        need(prop(UNITS[0], 'PrivateNetwork') == 'yes' and prop(UNITS[0], 'MemoryMax') == '1677721600', 'jellyfin_isolation_changed')
        need(ready(UNITS[0], JELLY / 'run/jellyfin.sock', '/System/Info/Public')
             and ready(UNITS[1], ROOT / 'run/backend.sock', '/openapi.json'), 'runtime_api_unavailable')
        maps = Path('/proc/' + prop(UNITS[0], 'MainPID') + '/maps').read_text()
        for path in [*(self.fixed_paths[name] for name in CORE), TARGETS['plugin'], controller]:
            inode = path.stat().st_ino
            mapped = [line.split(maxsplit=5) for line in maps.splitlines()]
            need(any(len(row) == 6 and row[5] == str(path) and row[4] == str(inode) for row in mapped),
                 'loaded_native_assembly_missing')
        need(digest(read_regular(TARGETS['plugin'])[0]) == (NEW_PLUGIN if side == 'new' else OLD_PLUGIN), 'loaded_plugin_pin_changed')
        configuration = ET.fromstring(read_regular(TARGETS['plugin-config'])[0])
        need((configuration.findtext('NativePresentation') == 'true') == (side == 'new'), 'native_flag_mismatch')
        need((configuration.findtext('NativeProgressivePlayback') == 'true') == (side == 'new'), 'progressive_flag_mismatch')
        for name in ('Enabled', 'PilotLiveChannels', 'CategoryNavigation', 'NativePrivatePlayback'):
            need(configuration.findtext(name) == 'true', 'private_transport_flag_changed')
        key, key_info = read_regular(self.fixed_paths['media-key'], 1024)
        need(key_info.st_uid == pwd.getpwnam('jellyfinpink').pw_uid and stat.S_IMODE(key_info.st_mode) == 0o400, 'private_key_mode_changed')
        for user, allowed in (('jellyfinpink', True), ('www-data', False)):
            result = subprocess.run(['/usr/sbin/runuser', '-u', user, '-g', 'www-data', '--', '/usr/bin/test', '-r', str(self.fixed_paths['media-key'])], capture_output=True, timeout=8)
            need((result.returncode == 0) == allowed, 'private_key_access_changed')
        for name in ('runtime-env', 'media-env'):
            info = self.fixed_paths[name].stat()
            need(info.st_uid == 0 and stat.S_IMODE(info.st_mode) == 0o600, 'private_env_mode_changed')
        encoding = ET.fromstring((JELLY / 'config/encoding.xml').read_bytes())
        need(encoding.findtext('EnableSegmentDeletion') == 'true' and encoding.findtext('SegmentKeepSeconds') == '20', 'cache_configuration_changed')
        _, schema = request(ROOT / 'run/backend.sock', 'GET', '/openapi.json')
        need(not any(route.startswith('/_internal/media/') for route in json.loads(schema)['paths']), 'private_schema_exposed')
        body = {'category_id': '1', 'asset_id': '1', 'platform': 'android'}
        need(request(ROOT / 'run/backend.sock', 'POST', '/_internal/media/hls/open', body)[0] == 403, 'private_key_not_enforced')
        need(request(ROOT / 'run/backend.sock', 'POST', '/_internal/media/hls/open', body,
                     {'X-Vivoapk-Media-Key': key.decode()})[0] == 401, 'private_session_not_enforced')
        need(request(JELLY / 'run/jellyfin.sock', 'POST', '/Items/00000000000000000000000000000001/PlaybackInfo', {})[0] in (401,403,404), 'anonymous_playback_allowed')
        need(str(ROOT / 'run/backend.sock') not in command(['nginx', '-T']), 'private_backend_publicly_routed')

    def changes(self):
        need(shutil.disk_usage(ROOT).free >= 6 * 1024**3, 'snapshot_free_space')
        no_encoder()
        old = {name: read_regular(path)[0] for name, path in TARGETS.items()}
        need(digest(old['plugin']) == OLD_PLUGIN, 'installed_plugin_changed')
        need(digest(old['controller']) == OLD_CONTROLLER, 'installed_controller_changed')
        candidate, controller = verify_candidate(STAGE)
        new_xml = candidate_configuration(old['plugin-config'])
        source_before, source_after = str(OLD_SOURCE).encode(), str(STAGE / 'source').encode()
        need(old['backend-dropin'].count(source_before) == 3, 'backend_source_reference_contract')
        dropin = old['backend-dropin'].replace(source_before, source_after)
        need(dropin.replace(source_after, source_before) == old['backend-dropin'], 'backend_dropin_identity_changed')
        new = {'plugin': candidate, 'plugin-config': new_xml, 'backend-dropin': dropin, 'controller': controller}
        self.health('old')
        return tuple(Change(name, digest(old[name]), new[name]) for name in TARGETS)


def execute(action):
    if action == 'activate':
        verify_reviewed_gate()
    baseline = None
    if action in ('recover', 'rollback'):
        raw, _ = read_regular(STATE / (SOURCE + '.baseline.json'), 65536)
        baseline = json.loads(raw)
    host = Host(baseline)
    if action == 'preflight':
        changes = host.changes()
        return {'preflight_pass': True, 'production_activation': False, 'source': SOURCE,
                'exact_payload_count': len(changes), 'administrator_and_private_transport_preserved': True}
    if not STATE.exists():
        STATE.mkdir(mode=0o700)
    checked_directory(STATE)
    transaction = NativePresentationTransaction(JELLY, TARGETS, STATE, SOURCE,
        stop, reload, start, host.health, quiesced)
    if action == 'activate':
        changes = host.changes()
        baseline = STATE / (SOURCE + '.baseline.json')
        need(not baseline.exists(), 'existing_migration_baseline_requires_review')
        atomic_write(baseline, json.dumps({'admin':host.admin,'protected':host.protected,'fixed':host.fixed}).encode(), 0o600, os.geteuid(), os.getegid())
        result = transaction.activate(changes)
    else:
        result = transaction.recover() if action == 'recover' else transaction.rollback()
    return {'production_activation': bool(result.get('committed')), 'rolled_back': bool(result.get('rolled_back')),
            'source': SOURCE, 'metadata_snapshot_retained': bool(result.get('metadata_snapshot') or result.get('metadata_restored'))}


def action_succeeded(action, report):
    if action == 'preflight':
        return report.get('preflight_pass') is True
    if action == 'activate':
        return report.get('production_activation') is True and report.get('rolled_back') is False
    return report.get('rolled_back') is True and report.get('production_activation') is False


if __name__ == '__main__':
    parser = argparse.ArgumentParser()
    parser.add_argument('action', nargs='?', default='preflight', choices=('preflight','activate','recover','rollback'))
    args = parser.parse_args()
    try:
        report = execute(args.action)
    except Exception as error:
        # A fixed class only: arbitrary exception strings can contain secrets.
        report = {'production_activation': False, 'completed': False,
                  'failure_type': type(error).__name__, 'details_suppressed': True}
        if isinstance(error, MigrationBlocked):
            report['reason'] = str(error)
    print(json.dumps(report, separators=(',', ':')))
    # A transport success must not be mistaken for an installation success.
    raise SystemExit(0 if action_succeeded(args.action, report) else 1)
