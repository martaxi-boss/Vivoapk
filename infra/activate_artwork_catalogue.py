#!/usr/bin/env python3
"""Joint artwork-only release through the existing native snapshot transaction.

The stock server/Web, media settings, credentials and other services are immutable.
No provider login, playback test, or global package installation is performed.
"""
import base64
import hashlib
import io
import json
import os
from pathlib import Path
import shutil
import shlex
import stat
import subprocess
import tempfile
import urllib.request
import zipfile

import activate_stock_jellyfin as stock
from native_presentation_transaction import Change, NativePresentationTransaction
from native_release_transaction import atomic_write, checked_directory, read_regular

SOURCE = "7988e572bd520add3129b5110c0b81dce23a1fa2"
OLD_SOURCE = "ef3ec44bb375c2f2e8eaf15cebcbb7bc21a01e34"
BLOB = "03e6def7a7181d2fb6f26eaa3c37bb0e7c3543d2"
ZIP = "bfc767bb529e6048c1ccf1de469f33c52882e4fe7c6caa67512cf2f331bfb545"
OLD_PLUGIN = "8be9da78a2f08d2b27a7ca423c0022562310e4218f9b7c895da05c374207df81"
NEW_PLUGIN = "7a71a0a432638993d6f7f31df14c81cf52073c052d08e724a487260fc5a56e01"
BACKEND = "691722ed6b0412c1b31d48df4fd15732292e48da5829c6f323c5f623a18da849"
RECEIPT = "87645dd37f16ae1f6a0b964a27fb5f991da371b4dbd5d34769706b9c31854f90"
ROOT, JELLY, STATE = stock.ROOT, stock.JELLY, stock.STATE
STAGE = ROOT / "native-presentation-stage" / SOURCE
CANDIDATE = STAGE / "source/backend"
PYTHON = STAGE / "backend-venv/bin/python"
# A distinct journal identity preserves the first rolled-back attempt and its snapshot.
ATTEMPT = hashlib.sha1((SOURCE + ":secure-socket-hook-r2").encode()).hexdigest()
BASELINE = STATE / (ATTEMPT + ".artwork-baseline.json")
HOOK_REL = Path("infra/secure_runtime_socket.py")
HOOK_BLOB = "2e5a59ce8ffa15032ca30928aab6c3528093467e"
HOOK = STAGE / "source" / HOOK_REL
TARGETS = {
    "plugin": stock.TARGETS["plugin"],
    "plugin-config": stock.TARGETS["plugin-config"],
    "backend-dropin": stock.fixed_files()["backend-dropin"],
}
old = stock.existing
need, digest, prop = stock.need, stock.digest, stock.prop
BACKEND_UNIT = "vivoapk-backend.service"


def private_json(path, limit=2*1024**2):
    raw, info = read_regular(path, limit)
    need(info.st_uid == 0 and not stat.S_IMODE(info.st_mode) & 0o077,
         "untrusted_private_record")
    return json.loads(raw)


def immutable(path, maximum=64*1024**2):
    raw, info = read_regular(path, maximum)
    need(info.st_uid == 0 and not stat.S_IMODE(info.st_mode) & 0o222,
         "candidate_file_not_immutable")
    return raw


def hook_pin(raw):
    return hashlib.sha1(b"blob " + str(len(raw)).encode() + b"\x00" + raw).hexdigest()


def validate_hook_line(raw, source, interpreter):
    lines = [line for line in raw.splitlines() if line.startswith(b"ExecStartPost=")
             and line != b"ExecStartPost="]
    need(len(lines) == 1, "socket_hook_not_unique")
    args = shlex.split(lines[0].decode().partition("=")[2])
    expected = str(Path(source) / HOOK_REL)
    allowed = {str(Path(interpreter).parent / n) for n in ("python", "python3")}
    need(len(args) == 2 and args[0] in allowed and args[1] == expected,
         "socket_hook_contract_changed")
    return args[0]


def verify_socket_hook():
    checked_directory(HOOK.parent)
    info = HOOK.parent.stat()
    need(info.st_uid == 0 and not stat.S_IMODE(info.st_mode) & 0o222,
         "socket_hook_directory_writable")
    data, info = read_regular(HOOK, 65536)
    need(info.st_uid == 0 and not stat.S_IMODE(info.st_mode) & 0o222,
         "candidate_socket_hook_not_immutable")
    need(hook_pin(data) == HOOK_BLOB, "socket_hook_pin_changed")


def stage_socket_hook(raw, interpreter):
    # Evidence from the completed rollback, not a blind retry.
    previous = STATE / SOURCE
    journal = private_json(previous / "journal.json")
    need(journal.get("source") == SOURCE and journal.get("phase") == "rolled_back"
         and journal.get("snapshot"), "previous_artwork_rollback_not_confirmed")
    old_dropin = read_regular(previous / "backend-dropin.old", 65536)[0]
    new_dropin = read_regular(previous / "backend-dropin.new", 65536)[0]
    need(raw == old_dropin and digest(old_dropin) == journal["files"]["backend-dropin"]["old"]
         and digest(new_dropin) == journal["files"]["backend-dropin"]["new"],
         "rollback_dropin_changed")
    validate_hook_line(raw, stock.BACKEND.parent, interpreter)
    validate_hook_line(new_dropin, CANDIDATE.parent, interpreter)
    # Confirm the exact missing file from the original failure journal.
    begin = int((previous / "plugin.old").stat().st_mtime) - 2
    end = int((previous / "journal.json").stat().st_mtime) + 2
    need(0 < end - begin < 1000, "rollback_event_window")
    logs = subprocess.check_output(["journalctl", "--no-pager", "-o", "cat",
        "-u", BACKEND_UNIT, "--since", "@" + str(begin), "--until", "@" + str(end),
        "-n", "2500"], timeout=25, text=True)
    need(any(str(HOOK) in line and "No such file or directory" in line
             for line in logs.splitlines()), "missing_socket_hook_not_proven")
    # The currently installed helper is only a comparison, never a deployment
    # source. Older releases use normal file permissions. Check exact bytes
    # and keep the candidate's root-owned, non-writable contract unchanged.
    previous_hook = read_regular(stock.BACKEND.parent / HOOK_REL, 65536)[0]
    need(hook_pin(previous_hook) == HOOK_BLOB, "installed_socket_hook_changed")
    if not os.path.lexists(HOOK.parent):
        url = ("https://raw.githubusercontent.com/martaxi-boss/Vivoapk/" + SOURCE
               + "/" + HOOK_REL.as_posix())
        with urllib.request.urlopen(urllib.request.Request(url, headers={
                "User-Agent": "VivoAPK-verified-artwork-release"}), timeout=15) as response:
            data = response.read(65536 + 1)
        need(0 < len(data) <= 65536 and hook_pin(data) == HOOK_BLOB
             and data == previous_hook, "socket_hook_source_pin_changed")
        compile(data, HOOK_REL.as_posix(), "exec")
        with tempfile.TemporaryDirectory(prefix=".socket-hook-", dir=CANDIDATE.parent) as tmp:
            directory = Path(tmp) / "infra"
            directory.mkdir(mode=0o755)
            atomic_write(directory / HOOK.name, data, 0o444, 0, 0)
            directory.chmod(0o555)
            need(not os.path.lexists(HOOK.parent), "socket_hook_stage_collision")
            directory.rename(HOOK.parent)
    verify_socket_hook()


def verify_backend():
    checked_directory(STAGE)
    verify_socket_hook()
    receipt = immutable(STAGE / "artwork-backend-stage.json", 65536)
    need(digest(receipt) == RECEIPT, "backend_receipt_changed")
    data = json.loads(receipt)
    need(data["source"] == SOURCE and data["backend_sha256"] == BACKEND
         and data["production_activation"] is False
         and data["backend_ci_run"] == 46535727942
         and data["plugin_ci_run"] == 46535727360, "backend_receipt_contract")
    actual = {}
    for p in CANDIDATE.rglob("*"):
        info = p.lstat()
        need(info.st_uid == 0 and not stat.S_IMODE(info.st_mode) & 0o222,
             "candidate_source_writable")
        if not p.is_dir():
            actual[str(p.relative_to(CANDIDATE))] = digest(immutable(p))
    need(len(actual) == 75 and actual == data["backend_files"]
         and digest(json.dumps(actual, sort_keys=True, separators=(",", ":")).encode()) == BACKEND,
         "candidate_backend_changed")
    env = STAGE / "backend-venv"
    count = 0
    for p in (env, *env.rglob("*")):
        info = p.lstat()
        count += 1
        need(count <= 25000 and info.st_uid == 0, "candidate_environment_identity")
        if p.is_symlink():
            need(p.resolve().is_relative_to(env), "candidate_environment_link")
        else:
            need(not stat.S_IMODE(info.st_mode) & 0o222
                 and (p.is_dir() or stat.S_ISREG(info.st_mode)), "candidate_environment_writable")
    launcher = PYTHON.parent / "uvicorn"
    need(PYTHON.is_file() and os.access(PYTHON, os.X_OK)
         and os.access(launcher, os.X_OK)
         and immutable(launcher,65536).splitlines()[0] == b"#!"+str(PYTHON).encode(),
         "candidate_python_or_uvicorn_unavailable")


def stage_plugin():
    names = {
        "bin/Release/net10.0/Jellyfin.Plugin.VivoapkMegaAuth.dll": NEW_PLUGIN,
        "meta.json": stock.META,
    }
    destination = STAGE / "plugin"
    if not os.path.lexists(destination):
        url = "https://api.github.com/repos/martaxi-boss/Vivoapk/git/blobs/" + BLOB
        with urllib.request.urlopen(urllib.request.Request(url, headers={
                "User-Agent": "VivoAPK-verified-artwork-release",
                "Accept": "application/vnd.github+json"}), timeout=30) as response:
            blob = json.loads(response.read(2*1024**2+1))
        need(blob.get("sha") == BLOB and blob.get("encoding") == "base64", "plugin_blob_identity")
        archive = base64.b64decode(blob["content"])
        need(digest(archive) == ZIP and hashlib.sha1(
            b"blob "+str(len(archive)).encode()+b"\x00"+archive).hexdigest() == BLOB, "plugin_archive_identity")
        with zipfile.ZipFile(io.BytesIO(archive)) as z:
            members = [n for n in z.namelist() if not n.endswith("/")]
            need(len(members) == len(names) and set(members) == set(names)
                 and z.testzip() is None, "plugin_archive_members")
            with tempfile.TemporaryDirectory(prefix=".artwork-plugin-", dir=STAGE) as tmp:
                folder = Path(tmp)/"plugin"; folder.mkdir(mode=0o755)
                for name, pin in names.items():
                    data = z.read(name)
                    need(digest(data) == pin, "plugin_member_identity")
                    atomic_write(folder/Path(name).name, data, 0o444, 0, 0)
                folder.chmod(0o555)
                need(not os.path.lexists(destination), "plugin_stage_collision")
                folder.rename(destination)
    result = {}
    checked_directory(destination)
    for name,pin in names.items():
        data = immutable(destination/Path(name).name)
        need(digest(data) == pin, "staged_plugin_changed")
        result[Path(name).name] = data
    return result


def rewrite_dropin(raw, source_before, source_after, python_before, python_after):
    """Replace exactly the known active source paths and interpreter, reversibly."""
    old_source, new_source = map(lambda p: str(p).encode(), (source_before, source_after))
    old_python, new_python = map(lambda p: str(p).encode(), (python_before, python_after))
    need(old_source != new_source and old_python != new_python
         and all(p.startswith(b"/srv/projects/") and b"\n" not in p and b" " not in p
                 for p in (old_source,new_source,old_python,new_python)), "backend_path_contract")
    need(raw.count(old_source) == 3 and new_source not in raw and new_python not in raw,
         "backend_dropin_source_contract")
    exec_lines = [line for line in raw.splitlines() if line.startswith(b"ExecStart=") and line != b"ExecStart="]
    need(len(exec_lines) == 1 and b"app.main:app" in exec_lines[0] and b" --uds " in exec_lines[0],
         "backend_exec_contract")
    # r515's running process is .venv/bin/python3, but the reviewed systemd
    # entry point is .venv/bin/uvicorn. Preserve that exact launcher form.
    direct_old = str(Path(python_before).parent/"uvicorn").encode()
    direct_new = str(Path(python_after).parent/"uvicorn").encode()
    if exec_lines[0].startswith(b"ExecStart="+direct_old+b" "):
        before,after = direct_old,direct_new
    else:
        need(exec_lines[0].startswith(b"ExecStart="+old_python+b" ")
             and b" -m uvicorn " in exec_lines[0],"backend_exec_contract")
        before,after = old_python,new_python
    need(raw.count(before)==1 and after not in raw,"backend_launcher_not_unique")
    candidate = raw.replace(before,after).replace(old_source,new_source)
    need(candidate.replace(new_source,old_source).replace(after,before) == raw,
         "backend_dropin_nonminimal_change")
    return candidate


def backend_process():
    pid = prop(BACKEND_UNIT, "MainPID")
    need(pid.isdecimal() and int(pid)>0, "backend_pid_unavailable")
    args = Path("/proc", pid, "cmdline").read_bytes().split(b"\x00")
    need(bool(args[0]), "backend_python_unavailable")
    return Path(args[0].decode()), Path("/proc",pid,"cwd").resolve()


def fixed():
    values = stock.current_fingerprints()
    values.pop("backend-dropin")
    values["server-dropin"] = old.fingerprint(stock.TARGETS["server-dropin"])
    meta = old.fingerprint(TARGETS["plugin"].parent/"meta.json")
    values["plugin-meta"] = meta[:1]+meta[2:]
    return values


def protected():
    return {u:[prop(u,"MainPID"),prop(u,"ActiveState")] for u in ("nginx.service","postgresql.service")}


def health(side, baseline):
    need(protected() == baseline["protected"] and fixed() == baseline["fixed"],
         "unrelated_service_or_file_changed")
    need(old.admin_fingerprint() == baseline["admin"], "administrator_changed")
    need((JELLY/"current").resolve() == stock.RUNTIME
         and stock.manifest(stock.RUNTIME) == baseline["runtime"]
         and stock.manifest(stock.webdir()) == baseline["web"], "official_runtime_changed")
    need(stock.file_hash(TARGETS["plugin"]) == (NEW_PLUGIN if side=="new" else OLD_PLUGIN),
         "plugin_pin_changed")
    interpreter, cwd = backend_process()
    need(cwd == (CANDIDATE if side=="new" else stock.BACKEND)
         and interpreter == (PYTHON if side=="new" else Path(baseline["old_python"])),
         "backend_runtime_identity")
    if side=="new":
        verify_backend()
    else:
        need(old.verify_backend(stock.BACKEND) == old.BACKEND_DIGEST,"old_backend_changed")
    need(prop(stock.UNIT,"PrivateNetwork")=="yes"
         and prop(stock.UNIT,"ProtectSystem")=="strict"
         and prop(stock.UNIT,"NoNewPrivileges")=="yes"
         and prop(stock.UNIT,"MemoryMax")=="1677721600","server_isolation_changed")
    need(old.ready(stock.UNIT,JELLY/"run/jellyfin.sock","/System/Info/Public")
         and old.ready(BACKEND_UNIT,ROOT/"run/backend.sock","/openapi.json"),"service_not_ready")
    pid = prop(stock.UNIT,"MainPID")
    maps = [line.split(maxsplit=5) for line in Path("/proc",pid,"maps").read_text().splitlines()]
    for path in (TARGETS["plugin"],*(stock.RUNTIME/v[0] for v in stock.CORES.values())):
        need(any(len(row)==6 and row[5]==str(path) and row[4]==str(path.stat().st_ino) for row in maps),
             "loaded_assembly_missing")
    _,schema = old.request(ROOT/"run/backend.sock","GET","/openapi.json")
    schema = json.loads(schema)
    need(not any(p.startswith("/_internal/media/") for p in schema["paths"]),"private_schema_exposed")
    if side=="new":
        for name, field in (("CatalogItem","artwork_ref"),("CatalogCategoryItemsRequest","include_artwork"),
                            ("CatalogArtworkRequest","artwork_ref")):
            need(field in schema["components"]["schemas"][name]["properties"],"artwork_schema_missing")
        status,_ = old.request(ROOT/"run/backend.sock","POST","/v1/catalog/artwork",
            {"kind":"vod","platform":"android","category_id":"1","asset_id":"1"})
        need(status == 401,"anonymous_artwork_backend_allowed")
        if baseline.get("image_sample"):
            status,_ = old.request(JELLY/"run/jellyfin.sock","GET",
                "/Items/"+baseline["image_sample"]+"/Images/Primary?maxWidth=64")
            need(status in (401,403,404),"anonymous_native_artwork_allowed")


def find_image_sample():
    # Use an existing local poster from the current approved catalogue.
    # No account identifiers, image bytes, URLs or provider login are emitted.
    import re
    from itertools import islice
    root = JELLY/"data/vivoapk-native-artwork"
    for path in islice(root.glob("*/*"),12):
        if path.is_file() and re.fullmatch("[a-f0-9]{32}",path.stem):
            status,_=old.request(JELLY/"run/jellyfin.sock","GET",
                "/Items/"+path.stem+"/Images/Primary?maxWidth=64")
            if status==200:return path.stem
    return None


def prepare():
    stock.quiet()
    prior = private_json(STATE/OLD_SOURCE/"journal.json")
    need(prior.get("source")==OLD_SOURCE and prior.get("phase")=="committed"
         and prior.get("snapshot"),"previous_catalogue_not_committed")
    original = private_json(stock.BASELINE)
    interpreter,cwd = backend_process()
    need(cwd==stock.BACKEND,"old_backend_changed")
    raw = read_regular(TARGETS["backend-dropin"],65536)[0]
    stage_socket_hook(raw, interpreter)
    verify_backend()
    files = stage_plugin()
    need(stock.file_hash(TARGETS["plugin"])==OLD_PLUGIN,"installed_plugin_changed")
    installed = json.loads(read_regular(TARGETS["plugin"].parent/"meta.json",65536)[0])
    candidate = json.loads(files["meta.json"])
    need(all(installed.get(k)==candidate.get(k) and candidate.get(k) is not None
             for k in ("guid","name","version","targetAbi")),"plugin_identity_changed")
    updated = rewrite_dropin(raw,stock.BACKEND.parent,CANDIDATE.parent,interpreter,PYTHON)
    # Preserve the reviewed socket helper arguments; bind its interpreter to
    # the candidate private environment as well, with an exact one-line change.
    old_hook_python = validate_hook_line(updated, CANDIDATE.parent, interpreter)
    post = next(line for line in updated.splitlines()
                if line.startswith(b"ExecStartPost=") and line != b"ExecStartPost=")
    fixed_post = post.replace(old_hook_python.encode(), str(PYTHON).encode(), 1)
    need(post != fixed_post and updated.count(post) == 1, "socket_hook_launcher_change")
    updated = updated.replace(post, fixed_post, 1)
    validate_hook_line(updated, CANDIDATE.parent, PYTHON)
    verify_socket_hook()
    config = read_regular(TARGETS["plugin-config"],65536)[0]
    total = sum(p.stat().st_size for tree in ("data","config")
                for p in (JELLY/tree).rglob("*") if p.is_file())
    need(0<total<=2*1024**3 and shutil.disk_usage(JELLY).free>=
         max(6*1024**3,3*total+256*1024**2),"snapshot_space_or_budget")
    baseline={"runtime":stock.core_manifest(original["runtime"]),"web":original["web"],
              "fixed":fixed(),"protected":protected(),"admin":old.admin_fingerprint(),
              "old_python":str(interpreter),"image_sample":find_image_sample()}
    need(len(baseline["runtime"])==2820 and len(baseline["web"])==2348
         and all(x[1]=="active" for x in baseline["protected"].values()),"stock_baseline_contract")
    health("old",baseline)
    stock.quiet()
    changes=(Change("plugin",OLD_PLUGIN,files["Jellyfin.Plugin.VivoapkMegaAuth.dll"]),
             Change("plugin-config",digest(config),config),
             Change("backend-dropin",digest(raw),updated))
    return baseline,changes


def execute(action):
    need(os.geteuid()==0 and action in ("preflight","activate","recover","rollback"),"invalid_action")
    checked_directory(STATE)
    if action in ("preflight","activate"):
        need(not BASELINE.exists() and not (STATE/ATTEMPT).exists(),"previous_activation_requires_review")
        baseline,changes=prepare()
        if action=="preflight":
            return {"completed":True,"production_activation":False,"source":SOURCE,
                    "payloads_verified":len(changes),"stock_core":True,
                    "socket_hook_verified":True,"transaction_id":ATTEMPT,
                    "anonymous_image_sample_available":baseline["image_sample"] is not None}
        atomic_write(BASELINE,json.dumps(baseline,sort_keys=True).encode(),0o600,0,0)
    else:
        baseline=private_json(BASELINE,2*1024**2)
    first_stop=action=="activate"
    def verified(side):
        health(side,baseline)
        if side=="old" and first_stop:stock.quiet()
    def stop():
        nonlocal first_stop
        first_stop=False
        old.stop()
    # Retain exact failure phase/code if this attempt must roll back, without
    # logging exceptions that could include credentials or request payloads.
    failure = {}
    def guarded_start(side):
        try:
            old.start(side)
        except Exception as error:
            failure["failure_phase"] = "start_" + side
            failure["failure_type"] = type(error).__name__
            if isinstance(error, subprocess.CalledProcessError):
                failure["exit_status"] = error.returncode
            raise
    def guarded_health(side):
        try:
            verified(side)
        except Exception as error:
            failure["failure_phase"] = "health_" + side
            failure["failure_type"] = type(error).__name__
            reason = str(error)
            if len(reason) < 100 and reason.replace("_","").isalnum():
                failure["reason"] = reason
            raise
    tx=NativePresentationTransaction(JELLY,TARGETS,STATE,ATTEMPT,stop,old.reload,guarded_start,guarded_health,old.quiesced)
    result=tx.activate(changes) if action=="activate" else tx.recover() if action=="recover" else tx.rollback()
    return {"source":SOURCE,"transaction_id":ATTEMPT,**failure,"production_activation":bool(result.get("committed")),
            "rolled_back":bool(result.get("rolled_back")),
            "metadata_snapshot_retained":bool(result.get("metadata_snapshot") or result.get("metadata_restored")),
            "anonymous_native_artwork_denied":bool(result.get("committed") and baseline["image_sample"]),
            "completed":bool(result.get("committed")) if action=="activate" else bool(result.get("rolled_back")),
            "original_core_preserved":True,"player_tests":0}
