#!/usr/bin/env python3
"""Restore the verified original Jellyfin distribution and approved connector.

One existing production service, one existing transaction/rollback mechanism.
Never build or patch Jellyfin; never change the provider, backend or encoder.
"""
import contextlib
import hashlib
import json
import os
from pathlib import Path
import shutil
import stat
import subprocess
import time
from xml.etree import ElementTree as ET

import activate_native_presentation as existing
from native_presentation_transaction import Change, MigrationBlocked, NativePresentationTransaction, digest, validate_runtime_configuration
from native_release_transaction import atomic_write, checked_directory, read_regular

SOURCE = "1526f9c4e0f7c359b2c4f1e31caa05fc86518fd4"
ROOT, JELLY, STATE = existing.ROOT, existing.JELLY, existing.STATE
STAGE = ROOT / "native-presentation-stage" / SOURCE
RECEIPT = "6a958811b6b47680264d848db6e9a9c1315196f71fcd31a09dca730acc6db824"
RUNTIME = JELLY / "releases/12.4/jellyfin"
UNIT = "jellyfin-pink.service"
PROTECTED = ("vivoapk-backend.service", "nginx.service", "postgresql.service")
BACKEND = ROOT / "native-presentation-stage/68f6496116c3ebcc24b222ea716b14bfdd1efd0a/source/backend"
OLD_PLUGIN = "63e315e53edb1dce960a80387a13918cee4228159edcf041f0c612dec930fdc1"
NEW_PLUGIN = "18eb541225688f4a910507d638c44ebae983300b70d4d9ae27186f9693ee0f24"
META = "253dd2f2e9b2516a4b754874d03ae86d7d27d84e008f93f3a3bd3bfaf8ad4873"
CORES = {
    "api": ("Jellyfin.Api.dll", "1d6e8bd140b2e52a479299da859f4c6e3e1cf73320f1880f00c6291b21fdf620", "6a960ae661b4cd9a902395889892217fecb18a9eca1ed724a7deeb2067964fe5"),
    "livetv": ("Jellyfin.LiveTv.dll", "29ec1b3ccbe5b87a390218a56520de80999571e2ce11c1c3546bcf0df499d3d7", "23a22e68fbcb00b71ad3cc7434ba8efee2f8a8239595f0ccd0a575b3049a311d"),
    "controller": ("MediaBrowser.Controller.dll", "485fcc9f41dc30072dbd2f7a023e652fd70afb97a715b56b5339fc6594411944", "ee148a49831f97c5dea8d3e96a6920c2cc7bc11ca9508fb9f437cd02ad978985"),
}
TARGETS = {
    "plugin": existing.TARGETS["plugin"],
    "plugin-config": existing.TARGETS["plugin-config"],
    **{key: RUNTIME / row[0] for key, row in CORES.items()},
    "server-dropin": Path("/etc/systemd/system/jellyfin-pink.service.d/90-vivoapk-native-release.conf"),
}
need, command, prop = existing.need, existing.command, existing.prop
BASELINE = STATE / (SOURCE + ".stock-baseline.json")

def file_hash(path):
    with path.open("rb") as stream:
        return hashlib.file_digest(stream, "sha256").hexdigest()

def manifest(path):
    return {str(p.relative_to(path)): file_hash(p)
            for p in path.rglob("*") if p.is_file()}

def webdir():
    pid = prop(UNIT, "MainPID")
    need(pid.isdecimal() and int(pid)>0, "jellyfin_pid_unavailable")
    args = Path("/proc", pid, "cmdline").read_bytes().split(b"\0")
    paths = [args[i+1].decode() for i, a in enumerate(args[:-1]) if a == b"--webdir"]
    paths += [a.split(b"=", 1)[1].decode() for a in args if a.startswith(b"--webdir=")]
    need(len(paths)==1, "webdir_not_unique")
    path = Path(paths[0]).resolve()
    need(path.is_dir() and path.is_relative_to(JELLY), "webdir_invalid")
    return path

def protected():
    return {unit: [prop(unit,"MainPID"),prop(unit,"ActiveState")] for unit in PROTECTED}

def quiet():
    # No playback process, and no active private loopback HTTP transport.
    # This is a conservative maintenance gate, not a proof of all client
    # activity between requests. Never enumerate provider credentials.
    existing.no_encoder()
    pid=prop(UNIT,"MainPID")
    if pid != "0":
        need(pid.isdecimal() and int(pid)>0,"jellyfin_pid_unavailable")
        result=command(["nsenter","--target",pid,"--net","--","ss","-Htn","state","established"])
        need(not result.strip(),"active_private_media_connection")

def quiesced():
    return prop(UNIT,"MainPID")=="0" and prop(UNIT,"ActiveState") in ("inactive","failed")

def stop():
    if not quiesced():
        # The existing unit may take its full 90-second stop deadline.
        # Do not time out the client while systemd is still shutting down.
        command(["systemctl","stop",UNIT],120)
    need(quiesced(),"jellyfin_not_quiesced")

def start(side):
    command(["systemctl","start",UNIT],50)
    existing.wait_ready(UNIT,JELLY/"run/jellyfin.sock","/System/Info/Public")

def staged():
    raw,info=read_regular(STAGE/"release.json",65536)
    need(info.st_uid==0 and not stat.S_IMODE(info.st_mode)&0o222 and digest(raw)==RECEIPT,"reviewed_stage_receipt_changed")
    receipt=json.loads(raw)
    need(receipt.get("source")==SOURCE and receipt.get("production_activation") is False
         and receipt.get("runtime_difference_count")==3 and receipt.get("web_stock_match") is True
         and receipt.get("plugin_sha256")==NEW_PLUGIN and receipt.get("meta_sha256")==META
         and receipt.get("official_core")=={v[0]:v[2] for v in CORES.values()},
         "reviewed_stage_contract")
    payloads={}
    for name,pin,path in [("plugin",NEW_PLUGIN,STAGE/"plugin/Jellyfin.Plugin.VivoapkMegaAuth.dll"),
                          ("meta",META,STAGE/"plugin/meta.json"),
                          *[(key,v[2],STAGE/"core"/v[0]) for key,v in CORES.items()]]:
        data,info=read_regular(path)
        need(info.st_uid==0 and not stat.S_IMODE(info.st_mode)&0o222 and digest(data)==pin,"staged_payload_changed")
        payloads[name]=data
    return payloads

def fixed_files():
    return {
        "backend-dropin": Path("/etc/systemd/system/vivoapk-backend.service.d/90-vivoapk-native-release.conf"),
        "media-key": ROOT/"run/private-media.key",
        "backend-env": Path("/root/project-secrets/VIVOAPK/backend-runtime.env"),
        "media-env": Path("/root/project-secrets/VIVOAPK/native-media.env"),
        "ffmpeg": existing.FF,
        "ffprobe": existing.FF.parent/"ffprobe",
        "encoding": JELLY/"config/encoding.xml",
    }

def current_fingerprints():
    result={k:existing.fingerprint(p,512*1024**2) for k,p in fixed_files().items()}
    # A restored metadata snapshot has new inodes. Encoding content and
    # permissions must remain identical, not the inode of the copied XML.
    result["encoding"]=result["encoding"][:1]+result["encoding"][2:]
    return result

def core_manifest(old):
    new=dict(old)
    for _,(name,_,pin) in CORES.items():
        new[name]=pin
    return new

class Host:
    def __init__(self,baseline=None):
        self.pre_activation=baseline is None
        if baseline is None:
            need(os.geteuid()==0,"root_required")
            need((JELLY/"current").resolve()==RUNTIME,"runtime_path_changed")
            quiet()
            before=manifest(RUNTIME)
            need(len(before)==2820 and all(before.get(v[0])==v[1] for v in CORES.values()),"installed_core_changed")
            web=manifest(webdir())
            need(len(web)==2348,"web_inventory_changed")
            configuration=read_regular(TARGETS["plugin-config"],65536)[0]
            self.baseline={"runtime":before,"web":web,"protected":protected(),
                           "admin":existing.admin_fingerprint(),"fixed":current_fingerprints(),
                           "configuration_sha256":digest(configuration)}
            need(all(v[1]=="active" for v in self.baseline["protected"].values()),"protected_service_inactive")
        else:
            self.baseline=baseline

    def health(self,side,plugin_sha=None):
        b=self.baseline
        need(protected()==b["protected"],"protected_services_changed")
        need(existing.admin_fingerprint()==b["admin"],"administrator_changed")
        need(current_fingerprints()==b["fixed"],"protected_file_changed")
        need(existing.verify_backend(BACKEND)==existing.BACKEND_DIGEST,"backend_changed")
        need(Path("/proc",prop("vivoapk-backend.service","MainPID"),"cwd").resolve()==BACKEND,"backend_cwd_changed")
        need((JELLY/"current").resolve()==RUNTIME,"runtime_path_changed")
        expected=core_manifest(b["runtime"]) if side=="new" else b["runtime"]
        need(manifest(RUNTIME)==expected,"runtime_inventory_changed")
        need(manifest(webdir())==b["web"],"web_inventory_changed")
        need(prop(UNIT,"ActiveState")=="active"
             and prop(UNIT,"PrivateNetwork")=="yes"
             and prop(UNIT,"ProtectSystem")=="strict"
             and prop(UNIT,"NoNewPrivileges")=="yes"
             and prop(UNIT,"MemoryMax")=="1677721600","server_isolation_changed")
        need(existing.ready(UNIT,JELLY/"run/jellyfin.sock","/System/Info/Public")
             and existing.ready("vivoapk-backend.service",ROOT/"run/backend.sock","/openapi.json"),"runtime_api_unavailable")
        pid=prop(UNIT,"MainPID")
        env=Path("/proc",pid,"environ").read_bytes().split(b"\0")
        need(b"VIVOAPK_NATIVE_PRIVATE_PLAYBACK=1" in env,"private_media_disabled")
        if side=="new":
            need(b"VIVOAPK_STOCK_LIVE_WINDOW=1" in env,"existing_live_cache_policy_disabled")
        maps=[line.split(maxsplit=5) for line in Path("/proc",pid,"maps").read_text().splitlines()]
        for p in (TARGETS["plugin"],*(RUNTIME/v[0] for v in CORES.values())):
            need(any(len(row)==6 and row[5]==str(p) and row[4]==str(p.stat().st_ino) for row in maps),"loaded_assembly_missing")
        need(file_hash(TARGETS["plugin"])==(plugin_sha or (NEW_PLUGIN if side=="new" else OLD_PLUGIN)),"loaded_plugin_changed")
        cfg=ET.fromstring(read_regular(TARGETS["plugin-config"],65536)[0])
        for name in ("Enabled","PilotLiveChannels","CategoryNavigation","NativePresentation","NativePrivatePlayback","NativeProgressivePlayback"):
            need(cfg.findtext(name)=="true","existing_plugin_feature_disabled")
        need(existing.request(JELLY/"run/jellyfin.sock","POST","/Items/00000000000000000000000000000001/PlaybackInfo",{})[0] in (401,403,404),"anonymous_media_allowed")
        _,schema=existing.request(ROOT/"run/backend.sock","GET","/openapi.json")
        need(not any(p.startswith("/_internal/media/") for p in json.loads(schema)["paths"]),"private_schema_exposed")
        # This check is outside the transaction's stop/restore block.
        # A busy preflight must not trigger rollback's service shutdown.
        if side=="old" and self.pre_activation:
            quiet()

    def changes(self):
        payloads=staged()
        old={name:read_regular(path)[0] for name,path in TARGETS.items()}
        need(digest(old["plugin"])==OLD_PLUGIN,"installed_plugin_changed")
        for key,(_,old_pin,_) in CORES.items():
            need(digest(old[key])==old_pin,"installed_core_changed")
        need(digest(old["plugin-config"])==self.baseline["configuration_sha256"],"configuration_changed")
        current_meta=json.loads(read_regular(TARGETS["plugin"].parent/"meta.json",65536)[0])
        candidate_meta=json.loads(payloads["meta"])
        for key in ("guid","name","version","targetAbi"):
            need(current_meta.get(key)==candidate_meta.get(key) and candidate_meta.get(key) is not None,"plugin_identity_changed")
        # Retain exact existing XML, encoder settings, permissions and user
        # slot reservations. Enable the already-reviewed live rolling window
        # only for HLS fallback with the original manager, not DirectPlay.
        dropin=old["server-dropin"]
        need(b"[Service]" in dropin and b"VIVOAPK_STOCK_LIVE_WINDOW" not in dropin,"unexpected_live_window_configuration")
        updated=dropin.rstrip(b"\n")+b'\nEnvironment="VIVOAPK_STOCK_LIVE_WINDOW=1"\n'
        cfg=old["plugin-config"]
        new={"plugin":payloads["plugin"],"plugin-config":cfg,
             **{key:payloads[key] for key in CORES},"server-dropin":updated}
        # Existing snapshot and rollback mechanism, no second service.
        # Reserve enough free space for snapshot plus full rollback copy.
        total=sum(p.stat().st_size for tree in ("data","config") for p in (JELLY/tree).rglob("*") if p.is_file())
        need(total>0 and total<=2*1024**3 and shutil.disk_usage(JELLY).free>=max(6*1024**3,3*total+256*1024**2),"snapshot_space_or_budget")
        self.health("old")
        quiet()
        return tuple(Change(name,digest(old[name]),new[name]) for name in TARGETS)

def execute(action):
    need(action in ("activate","recover","rollback"),"invalid_activation_action")
    checked_directory(STATE)
    if action=="activate":
        need(not BASELINE.exists() and not (STATE/SOURCE).exists(),"previous_activation_requires_review")
        host=Host()
        changes=host.changes()
        atomic_write(BASELINE,json.dumps(host.baseline,sort_keys=True,separators=(",",":")).encode(),0o600,0,0)
    else:
        raw,info=read_regular(BASELINE,2*1024**2)
        need(info.st_uid==0 and not stat.S_IMODE(info.st_mode)&0o077,"baseline_not_private")
        host=Host(json.loads(raw))
    # The existing transaction rechecks old health under its own lock
    # before preparing backups. Only actual activation/recovery stops JF.
    def scoped_stop():
        host.pre_activation=False
        stop()
    tx=NativePresentationTransaction(JELLY,TARGETS,STATE,SOURCE,scoped_stop,existing.reload,start,host.health,quiesced)
    result=tx.activate(changes) if action=="activate" else tx.recover() if action=="recover" else tx.rollback()
    return {"source":SOURCE,"production_activation":bool(result.get("committed")),
            "rolled_back":bool(result.get("rolled_back")),
            "metadata_snapshot_retained":bool(result.get("metadata_snapshot") or result.get("metadata_restored")),
            "completed":bool(result.get("committed")) if action=="activate" else bool(result.get("rolled_back")),
            "original_runtime_files":2820,"web_files":2348,"backend_unchanged":True,
            "quality_settings_unchanged":True,"rolling_cache_fallback_preserved":True}
