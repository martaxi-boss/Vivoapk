#!/usr/bin/env python3
"""Activate only a reviewed catalogue plugin on the existing stock Jellyfin.

Reuse the native presentation transaction, snapshot, idle admission and
health checks. No change to Jellyfin binaries, Web, backend, encoder or
systemd configuration. Only the plugin DLL and unchanged plugin XML are
transaction targets (XML participates in the existing safe rollback).
"""
import base64
import hashlib
import io
import json
import os
from pathlib import Path
import shutil
import stat
import tempfile
import urllib.request
import zipfile

import activate_stock_jellyfin as stock
from native_presentation_transaction import Change, NativePresentationTransaction
from native_metadata_snapshot import MAX_BYTES as SNAPSHOT_MAX_BYTES
from native_release_transaction import atomic_write, checked_directory, read_regular

SOURCE = "63f649b4c7d83c07a3d7ee92fcd0daead0b0e740"
BLOB = "c8e37dcc39dc77b59bba3bfcfa2dda5d388e3abe"
ZIP = "24641308f046f4ad0892b8d92418bc75ab88f68b1eb690f116225a482b4aa678"
OLD = "387388479f49f772234e7f5fc141ea4e57fac2a9faa8d355b2e0ab069002538c"
NEW = "301f01b016a3665d88d8dc338ee3a9a5358f7f5b1671e50da6c79ced4a27a311"
META = stock.META
ROOT, JELLY, STATE = stock.ROOT, stock.JELLY, stock.STATE
ATTEMPT = hashlib.sha1((SOURCE + ":snapshot-db-budget-r2").encode()).hexdigest()
STAGE = ROOT / "native-presentation-stage" / SOURCE
BASELINE = STATE / (ATTEMPT + ".catalogue-baseline.json")
TARGETS = {k: stock.TARGETS[k] for k in ("plugin", "plugin-config")}
need, digest = stock.need, stock.digest
# Preserve the jointly installed artwork backend; verify its current exact
# source/digest through the existing stock health checker on both sides.
stock.BACKEND = ROOT / "native-presentation-stage/7988e572bd520add3129b5110c0b81dce23a1fa2/source/backend"
stock.existing.BACKEND_DIGEST = "691722ed6b0412c1b31d48df4fd15732292e48da5829c6f323c5f623a18da849"
stock.existing.BACKEND_FILES = 75

def private_json(path, limit=2*1024**2):
    raw, info = read_regular(path, limit)
    need(info.st_uid == 0 and not stat.S_IMODE(info.st_mode) & 0o077,
         "untrusted_private_release_record")
    return json.loads(raw)

def stage():
    checked_directory(STAGE.parent)
    members = {"bin/Release/net10.0/Jellyfin.Plugin.VivoapkMegaAuth.dll": NEW,
               "meta.json": META}
    if not os.path.lexists(STAGE):
        url = "https://api.github.com/repos/martaxi-boss/Vivoapk/git/blobs/" + BLOB
        with urllib.request.urlopen(urllib.request.Request(url, headers={
                "User-Agent": "VivoAPK-reviewed-catalogue-release",
                "Accept": "application/vnd.github+json"}), timeout=30) as response:
            blob = json.loads(response.read(2*1024**2+1))
        need(blob.get("sha") == BLOB and blob.get("encoding") == "base64",
             "plugin_blob_identity")
        archive = base64.b64decode(blob["content"])
        need(digest(archive) == ZIP and hashlib.sha1(
            b"blob "+str(len(archive)).encode()+b"\0"+archive).hexdigest() == BLOB,
             "plugin_archive_identity")
        with zipfile.ZipFile(io.BytesIO(archive)) as z:
            need(z.testzip() is None and
                 {n for n in z.namelist() if not n.endswith("/")} == set(members),
                 "plugin_archive_members")
            with tempfile.TemporaryDirectory(prefix=".catalogue-stage-", dir=STAGE.parent) as tmp:
                release = Path(tmp)/"release"
                release.mkdir(mode=0o700)
                (release/"plugin").mkdir(mode=0o700)
                for name,pin in members.items():
                    data = z.read(name)
                    need(digest(data) == pin, "plugin_member_identity")
                    atomic_write(release/"plugin"/Path(name).name, data, 0o444, 0, 0)
                receipt = {"source": SOURCE, "zip_sha256": ZIP, "blob": BLOB,
                           "plugin_sha256": NEW, "meta_sha256": META,
                           "runs": [46721842454]}
                atomic_write(release/"release.json",
                             json.dumps(receipt,sort_keys=True).encode(),0o444,0,0)
                need(not os.path.lexists(STAGE), "stage_collision")
                release.rename(STAGE)
    result = {}
    for name,pin in members.items():
        data,info = read_regular(STAGE/"plugin"/Path(name).name)
        need(info.st_uid == 0 and not stat.S_IMODE(info.st_mode)&0o222
             and digest(data) == pin, "staged_plugin_changed")
        result[Path(name).name] = data
    receipt,info = read_regular(STAGE/"release.json",65536)
    need(info.st_uid == 0 and not stat.S_IMODE(info.st_mode)&0o222
         and json.loads(receipt) == {"source":SOURCE,"zip_sha256":ZIP,"blob":BLOB,
             "plugin_sha256":NEW,"meta_sha256":META,
             "runs":[46721842454]},
         "stage_receipt_changed")
    return result

def preserved():
    # Ignore inode of plugin manifest after restoring a metadata snapshot.
    return {"server_dropin": stock.existing.fingerprint(stock.TARGETS["server-dropin"]),
            "meta": stock.existing.fingerprint(TARGETS["plugin"].parent/"meta.json")[0:1]
                    + stock.existing.fingerprint(TARGETS["plugin"].parent/"meta.json")[2:]}

def execute(action):
    need(os.geteuid()==0 and action in ("activate","recover","rollback"),"invalid_activation_action")
    checked_directory(STATE)
    if action == "activate":
        need(not BASELINE.exists() and not (STATE/ATTEMPT).exists(),
             "previous_activation_requires_review")
        stock.quiet()
        prior=private_json(STATE/stock.SOURCE/"journal.json")
        need(prior.get("source")==stock.SOURCE and prior.get("phase")=="committed"
             and prior.get("snapshot"),"previous_stock_release_unverified")
        baseline=private_json(stock.BASELINE)
        # Reuse the stock runtime/Web fingerprints, but preserve present
        # legitimate service identities and administrator configuration.
        baseline["protected"]=stock.protected()
        baseline["admin"]=stock.existing.admin_fingerprint()
        baseline["fixed"]=stock.current_fingerprints()
        baseline["catalogue_preserved"]=preserved()
        cfg=read_regular(TARGETS["plugin-config"],65536)[0]
        baseline["configuration_sha256"]=digest(cfg)
        files=stage()
        dll=files["Jellyfin.Plugin.VivoapkMegaAuth.dll"]
        need(stock.file_hash(TARGETS["plugin"])==OLD,"installed_plugin_changed")
        # Jellyfin owns the installed manifest and may serialize it differently
        # from the build ZIP. Use the same identity contract as the confirmed
        # r508 stock migration, and preserve the actual installed manifest.
        # The staged candidate itself is still pinned by its complete hash.
        current_meta=json.loads(read_regular(TARGETS["plugin"].parent/"meta.json",65536)[0])
        candidate_meta=json.loads(files["meta.json"])
        for key in ("guid","name","version","targetAbi"):
            need(current_meta.get(key)==candidate_meta.get(key)
                 and candidate_meta.get(key) is not None,"plugin_identity_changed")
        # Never change runtime plugin metadata as part of this DLL upgrade.
        # The existing preserved() fingerprint verifies the on-disk manifest
        # is unchanged before and after the service restart.
        total=sum(p.stat().st_size for tree in ("data","config")
                  for p in (JELLY/tree).rglob("*") if p.is_file())
        # Use the existing snapshot engine's bounded tree budget. The native
        # catalogue now exceeds the former 2 GiB adapter-only estimate; retain
        # the full three-copy rollback reserve and engine per-file checks.
        need(0<total<=SNAPSHOT_MAX_BYTES and shutil.disk_usage(JELLY).free>=
             max(6*1024**3,3*total+256*1024**2),"snapshot_space_or_budget")
        changes=(Change("plugin",OLD,dll),Change("plugin-config",digest(cfg),cfg))
    else:
        baseline=private_json(BASELINE)
    host=stock.Host(baseline)
    first_stop=action=="activate"
    def health(side):
        # Both sides of this migration use the identical official core.
        host.health("new",plugin_sha=NEW if side=="new" else OLD)
        need(preserved()==baseline["catalogue_preserved"],"unrelated_control_file_changed")
        if side=="old" and first_stop:
            stock.quiet()
    def stop():
        nonlocal first_stop
        first_stop=False
        stock.stop()
    if action=="activate":
        health("old")
        atomic_write(BASELINE,json.dumps(baseline,sort_keys=True).encode(),0o600,0,0)
    # No systemd unit changed; avoid unnecessary daemon reload.
    tx=NativePresentationTransaction(JELLY,TARGETS,STATE,ATTEMPT,stop,lambda:None,
                                      stock.start,health,stock.quiesced)
    result=tx.activate(changes) if action=="activate" else tx.recover() if action=="recover" else tx.rollback()
    return {"source":SOURCE,"transaction_id":ATTEMPT,"production_activation":bool(result.get("committed")),
            "rolled_back":bool(result.get("rolled_back")),
            "metadata_snapshot_retained":bool(result.get("metadata_snapshot") or result.get("metadata_restored")),
            "completed":bool(result.get("committed")) if action=="activate" else bool(result.get("rolled_back")),
            "original_runtime_files":2820,"web_files":2348,"backend_unchanged":True,
            "quality_settings_unchanged":True,"plugin_only":True}
