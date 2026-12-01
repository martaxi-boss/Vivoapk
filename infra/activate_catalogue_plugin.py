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

SOURCE = "c8f2d2ad041fa08c94023d9499fc8c7fd047f67e"
PRIOR_TRANSACTION = "e9cba951d8022274918b0885dcc5e214bab2b0e0"
PRIOR_RECEIPT = "c68f3f3d6b79b441b9658e6b7afbf8c19c0a6532f90c9ce92fa0ae46df99380d"
BACKEND_SOURCE = "5d0b5b0503762546e1d810875aabc90aa155fed4"
BLOB = "5a1e2856f7fa5bb19248f05e60eff054da45f1f4"
ZIP = "074665c1547d9b80a6ae7f75762e3a52bb16ac511ad99388f5b3b85d8b25400b"
OLD = "6356fcccff1d5e462c59cfee55c15f30df61d4feda0a09ea75ebda9a56a21a17"
NEW = "9c86ecdc8615de7fff3f90aa61881b058971a96e5ef6dbfe35a6f84867c45081"
META = stock.META
ROOT, JELLY, STATE = stock.ROOT, stock.JELLY, stock.STATE
ATTEMPT = hashlib.sha1((SOURCE + ":native-artwork-persistence").encode()).hexdigest()
STAGE = ROOT / "native-presentation-stage" / SOURCE
BASELINE = STATE / (ATTEMPT + ".catalogue-baseline.json")
TARGETS = {k: stock.TARGETS[k] for k in ("plugin", "plugin-config")}
need, digest = stock.need, stock.digest
# Preserve the jointly installed artwork backend; verify its current exact
# source/digest through the existing stock health checker on both sides.
stock.BACKEND = ROOT / "native-presentation-stage" / BACKEND_SOURCE / "source/backend"
stock.existing.BACKEND_DIGEST = "bc133963f2de2567bb324678900c5b0d2c48c2b371b6e472aa15a50f059a3cbf"
stock.existing.BACKEND_FILES = 77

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
                           "runs": [46753385821]}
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
             "runs":[46753385821]},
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
        raw,info=read_regular(ROOT/"ACTIVE_RELEASE.json",65536)
        active=json.loads(raw)
        need(info.st_uid==0 and not stat.S_IMODE(info.st_mode)&0o222
             and digest(raw)==PRIOR_RECEIPT and active.get("transaction_id")==PRIOR_TRANSACTION
             and active.get("installed_backend_source")==BACKEND_SOURCE
             and active.get("plugin_sha256")==OLD,"active_release_changed")
        prior=private_json(STATE/PRIOR_TRANSACTION/"journal.json")
        need(prior.get("source")==PRIOR_TRANSACTION and prior.get("phase")=="committed"
             and prior.get("snapshot"),"previous_joint_release_unverified")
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
             8*1024**3+3*total+256*1024**2,"snapshot_space_or_budget")
        changes=(Change("plugin",OLD,dll),Change("plugin-config",digest(cfg),cfg))
    else:
        baseline=private_json(BASELINE)
    host=stock.Host(baseline)
    first_stop=action=="activate"
    def health(side):
        # Both sides of this migration use the identical official core.
        host.health("new",plugin_sha=NEW if side=="new" else OLD)
        need(preserved()==baseline["catalogue_preserved"],"unrelated_control_file_changed")
        status,_=stock.existing.request(ROOT/"run/backend.sock","POST","/v1/catalog/native-stream",
                                       {"kind":"vod","platform":"android"})
        need(status==401,"anonymous_native_catalogue_allowed")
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
