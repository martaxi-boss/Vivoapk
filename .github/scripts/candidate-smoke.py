#!/usr/bin/env python3
"""Verify approved artifact and startup in a disposable, isolated CI runner."""
import base64, hashlib, json, os, pwd, re, secrets, signal, stat, subprocess, sys, time
from pathlib import Path
import urllib.error, urllib.request, zipfile

SOURCE = os.environ["CANDIDATE_SOURCE"]
PREVIOUS_SOURCE = os.environ["PREVIOUS_SOURCE"]
PREVIOUS_PACKAGE = os.environ["PREVIOUS_PACKAGE"]
PREVIOUS_BINARY = os.environ["PREVIOUS_BINARY"]
UPSTREAM = "0d5f5adbf1f13b9355c74187268a9356531df80e"
PACKAGE = os.environ["CANDIDATE_PACKAGE"]
WEB = os.environ["OFFICIAL_WEB_SHA256"]
BASE = "http://127.0.0.1:18097"
def require(ok, label):
    if not ok:
        raise RuntimeError(label)
def digest(path):
    with path.open("rb") as f:
        return hashlib.file_digest(f, "sha256").hexdigest()
def unzip(path, out, expected, limit):
    require(digest(path) == expected, "ZIP digest mismatch")
    out.mkdir(mode=0o755)
    with zipfile.ZipFile(path) as z:
        names, total = set(), 0
        for member in z.infolist():
            p = Path(member.filename)
            kind = stat.S_IFMT(member.external_attr >> 16)
            require(not p.is_absolute() and ".." not in p.parts and "\\" not in member.filename
                    and member.filename not in names and kind in (0, stat.S_IFREG, stat.S_IFDIR),
                    "unsafe ZIP entry")
            names.add(member.filename)
            total += member.file_size
            require(total <= limit, "unpacked size exceeds budget")
        z.extractall(out)
def run(args, **kw):
    return subprocess.run(args, check=True, text=True, **kw)
def sql(q):
    return run(["runuser", "-u", "postgres", "--", "/usr/bin/psql", "-X", "-w", "-qAt",
                "-v", "ON_ERROR_STOP=1", "-d", "vivoapk_smoke", "-c", q],
               capture_output=True, timeout=30).stdout.strip()
def request(path):
    try:
        with urllib.request.urlopen(BASE + path, timeout=3) as r:
            return r.status, r.read(4 * 1024 * 1024)
    except urllib.error.HTTPError as e:
        return e.code, e.read(4096)
def check_info():
    status, data = request("/System/Info/Public")
    require(status == 200, "public discovery did not answer 200")
    info = json.loads(data)
    require(info.get("ServerName") == "VivoAPK"
            and info.get("LocalAddress") == "https://serveriptv.duckdns.org"
            and info.get("StartupWizardCompleted") is True
            and re.fullmatch(r"[a-f0-9]{32}", info.get("Id", "")), "invalid public discovery")
    return info["Id"]
def stop(proc):
    if proc.poll() is None:
        os.killpg(proc.pid, signal.SIGTERM)
        try:
            proc.wait(timeout=35)
        except subprocess.TimeoutExpired:
            os.killpg(proc.pid, signal.SIGKILL)
            proc.wait(timeout=10)
            raise RuntimeError("forced termination required")
    require(proc.returncode == 0, "native process did not stop cleanly")
def verify_package(work, archive, directory, source, package_sha, expected_binary=None, expected_size=None):
    unzip(work / archive, work / directory, package_sha, 160_000_000)
    package = work / directory
    require({p.name for p in package.iterdir()} ==
            {"vivoapk", "SOURCE_COMMIT", "UPSTREAM_COMMIT", "LICENSE", "ACCEPTANCE", "SHA256SUMS"},
            "unexpected candidate manifest")
    require((package / "SOURCE_COMMIT").read_text().strip() == source
            and (package / "UPSTREAM_COMMIT").read_text().strip() == UPSTREAM, "incorrect provenance")
    expected = {"vivoapk", "SOURCE_COMMIT", "UPSTREAM_COMMIT", "LICENSE", "ACCEPTANCE"}
    manifest = {}
    for line in (package / "SHA256SUMS").read_text().splitlines():
        h, name = line.split("  ", 1)
        require(name in expected and name not in manifest and re.fullmatch(r"[a-f0-9]{64}", h)
                and digest(package / name) == h, "candidate checksum mismatch")
        manifest[name] = h
    require(set(manifest) == expected, "incomplete manifest")
    binary = package / "vivoapk"
    if expected_binary is not None:
        require(manifest["vivoapk"] == expected_binary and binary.stat().st_size == expected_size,
                "incorrect previous executable")
    with binary.open("rb") as f:
        elf = f.read(20)
    require(elf[:6] == b"\x7fELF\x02\x01" and int.from_bytes(elf[18:20], "little") == 62, "not ELF linux amd64")
    binary.chmod(0o755)
    print("SOURCE_COMMIT=" + source, "PACKAGE_SHA256_VERIFIED=" + package_sha, flush=True)
    print("BINARY_SHA256=" + manifest["vivoapk"], "BINARY_BYTES=" + str(binary.stat().st_size), flush=True)
    return binary
def smoke(work):
    require(os.geteuid() == 0 and os.environ.get("GITHUB_ACTIONS") == "true"
            and os.environ.get("RUNNER_ENVIRONMENT") == "github-hosted", "not a hosted runner")
    require(work.is_dir() and not work.is_symlink() and work.resolve() == work
            and work.name == "vivoapk-exact-candidate-smoke", "unexpected workspace")
    binary = verify_package(work, "candidate.zip", "package", SOURCE, PACKAGE)
    previous = verify_package(work, "previous.zip", "previous", PREVIOUS_SOURCE, PREVIOUS_PACKAGE,
                              PREVIOUS_BINARY, int(os.environ["PREVIOUS_BINARY_BYTES"]))
    unzip(work / "web.zip", work / "official", WEB, 500_000_000)
    web = work / "official" / "web"
    require((web / "index.html").is_file(), "official Web missing")
    sums = work / "official" / "compliance" / "WEB_SHA256SUMS"
    require(sums.is_file(), "official Web manifest missing")
    run(["sha256sum", "--quiet", "-c", str(sums)], cwd=web, timeout=120)
    print("OFFICIAL_WEB_SHA256_VERIFIED=" + WEB, flush=True)
    user = pwd.getpwnam("vivoapk_smoke")
    data = work / "data"
    data.mkdir(mode=0o700)
    os.chown(data, user.pw_uid, user.pw_gid)
    tmp = data / "tmp"
    tmp.mkdir(mode=0o700)
    os.chown(tmp, user.pw_uid, user.pw_gid)
    ff = work / "ffmpeg"
    env = {"PATH": "/usr/bin:/bin", "HOME": str(data), "TMPDIR": str(tmp),
           "LANG": "C.UTF-8", "GOMEMLIMIT": "1GiB", "GOMAXPROCS": "2",
           "POLYFIN_DATABASE_URL": "postgresql://vivoapk_smoke:fixture-only@127.0.0.1:5432/vivoapk_smoke?sslmode=disable&search_path=vivoapk_native",
           "POLYFIN_SECRET_KEY": base64.b64encode(secrets.token_bytes(32)).decode(),
           "POLYFIN_LISTEN": "127.0.0.1:18097", "POLYFIN_DATA_DIR": str(data),
           "POLYFIN_FFMPEG": str(ff / "bin/ffmpeg"), "POLYFIN_FFPROBE": str(ff / "bin/ffprobe"),
           "POLYFIN_WEB_DIR": str(web), "LD_LIBRARY_PATH": str(ff / "lib"),
           "MEGA_OTT_API_BASE": "https://megaott.net/api", "MEGA_OTT_API_TOKEN": "fixture-only",
           "VIVOAPK_ALLOW_HTTP_ORIGIN": "0"}
    for cmd in (["iptables", "-C", "OUTPUT", "-m", "owner", "--uid-owner", str(user.pw_uid), "-j", "VIVOAPK_SMOKE"],
                ["ip6tables", "-C", "OUTPUT", "-m", "owner", "--uid-owner", str(user.pw_uid), "-j", "VIVOAPK_SMOKE"]):
        run(cmd, timeout=10)
    print("FIXTURE_EGRESS=LOOPBACK_DATABASE_AND_ESTABLISHED_ONLY", flush=True)
    for executable, source in ((previous, PREVIOUS_SOURCE), (binary, SOURCE)):
        version = run([str(executable), "version"], env=env, user=user.pw_uid, group=user.pw_gid,
                      extra_groups=[], capture_output=True, timeout=10).stdout.strip()
        require(version == "0.101.1-vivoapk." + source[:8], "wrong executable version")
    ids, ledgers = [], []
    for attempt, (phase, executable) in enumerate((
        ("BASELINE", previous), ("UPGRADE", binary), ("RESTART", binary), ("ROLLBACK", previous)
    ), 1):
        log = work / ("startup-" + str(attempt) + ".log")
        with log.open("wb") as stream:
            proc = subprocess.Popen([str(executable), "serve"], env=env, cwd=data, stdout=stream, stderr=subprocess.STDOUT,
                                    user=user.pw_uid, group=user.pw_gid, extra_groups=[], start_new_session=True)
            try:
                deadline = time.monotonic() + 150
                while time.monotonic() < deadline:
                    require(proc.poll() is None, "native process exited before readiness")
                    try:
                        if request("/healthz")[0] == 200:
                            break
                    except (OSError, urllib.error.URLError):
                        pass
                    time.sleep(0.5)
                else:
                    raise RuntimeError("native readiness timeout")
                ids.append(check_info())
                require(request("/System/Info")[0] == 401, "anonymous private route not refused")
                require(request("/admin")[0] == 404, "admin surface exposed")
                status, content = request("/web/index.html")
                require(status == 200 and b"<html" in content.lower(), "official Web not served")
                if phase in ("UPGRADE", "RESTART"):
                    require(content.count(b'id="vivoapkChannelsOnly"') == 1, "customer channel presentation missing or duplicated")
                    require(b'polyfin.js?v=' in content, "original Polyfin Web extension missing")
                    print("VIVOAPK_EXACT_WEB_CHANNELS_ONLY_" + phase + "=PASS", flush=True)
                require(sql("SELECT count(*) FROM vivoapk_native.vivoapk_schema_migrations") == "8", "commercial ledger incomplete")
                require(sql("SELECT count(*) FROM vivoapk_native.vivoapk_schema_migrations WHERE version BETWEEN 1 AND 8 AND length(checksum)=64 AND translate(checksum, '0123456789abcdef', '')=''") == "8", "commercial ledger version/checksum format mismatch")
                require(sql("SELECT id FROM public.smoke_guard") == "42"
                        and sql("SELECT id FROM vivoapk_catalog.smoke_guard") == "43", "legacy sentinels changed")
                require(sql("SELECT count(*) FROM information_schema.views WHERE table_schema='vivoapk_native' AND table_name IN ('vivoapk_iptv_titles','vivoapk_iptv_entries','vivoapk_live_guide_channels','vivoapk_live_guide_programmes','vivoapk_personal_aliases','vivoapk_user_data')") == "6", "native storage views missing")
                require(sql("SELECT count(*) FROM vivoapk_native.vivoapk_aux_sets") == "0", "unexpected auxiliary state")
                require(sql("SELECT count(*) FROM vivoapk_native.vivoapk_title_sets") == "0", "unexpected title state")
                require(sql("SELECT count(*) FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace WHERE n.nspname='vivoapk_native' AND c.relname IN ('vivoapk_guide_channel_rows','vivoapk_guide_programme_rows') AND c.reloptions @> ARRAY['autovacuum_vacuum_scale_factor=0.05','autovacuum_vacuum_threshold=1000','autovacuum_analyze_scale_factor=0.05','autovacuum_analyze_threshold=1000']") == "2", "commercial EPG maintenance options missing")
                require(sql("SELECT count(*) FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace WHERE n.nspname='vivoapk_native' AND c.relname IN ('vivoapk_title_rows','vivoapk_live_rows','vivoapk_live_routes') AND c.reloptions @> ARRAY['autovacuum_vacuum_scale_factor=0.05','autovacuum_analyze_scale_factor=0.05']") == "3", "commercial VOD/live maintenance options missing")
                require(sql("SELECT count(*) FROM pg_roles WHERE rolname='vivoapk_smoke' AND NOT rolsuper AND NOT rolcreatedb AND NOT rolcreaterole AND NOT rolreplication AND NOT rolbypassrls") == "1", "fixture role is not restricted")
                # Prove the same least-privilege role can use native temporary
                # staging; the tables vanish at the end of the transaction.
                sql("BEGIN; SET LOCAL ROLE vivoapk_smoke; SET LOCAL search_path TO vivoapk_native; CREATE TEMP TABLE vivoapk_epg_stage_channels (LIKE live_guide_channels INCLUDING DEFAULTS INCLUDING CONSTRAINTS) ON COMMIT DROP; CREATE TEMP TABLE vivoapk_epg_stage_programmes (LIKE live_guide_programmes INCLUDING DEFAULTS INCLUDING CONSTRAINTS) ON COMMIT DROP; COMMIT")
                require(sql("SELECT count(*) FROM pg_class WHERE relpersistence='t' AND relname IN ('vivoapk_epg_stage_channels','vivoapk_epg_stage_programmes')") == "0", "temporary guide staging survived commit")
                print("RESTRICTED_ROLE_TEMP_AND_EPG_MAINTENANCE_" + str(attempt) + "=PASS", flush=True)
                ledgers.append(sql("SELECT string_agg(version::text || ':' || checksum, ',' ORDER BY version) FROM vivoapk_native.vivoapk_schema_migrations"))
                print("START_" + str(attempt) + "_" + phase + "=PASS", flush=True)
            finally:
                stop(proc)
    require(len(ids) == 4 and len(set(ids)) == 1, "server identity changed during upgrade or rollback")
    require(len(ledgers) == 4 and len(set(ledgers)) == 1, "schema migration ledger changed during upgrade or rollback")
    print("NATIVE_UPGRADE_RESTART_ROLLBACK_FIXTURE=PASS", flush=True)
    print("EXACT_MIGRATION_LEDGER_PRESERVED=PASS", flush=True)
    require(sql("SELECT replace(id::text,'-','') FROM vivoapk_native.server_identity") == ids[0],
            "database identity mismatch")
    print("NATIVE_RESTART_IDENTITY_PERSISTENT=PASS", flush=True)
    print("NATIVE_STARTUP_AND_SHUTDOWN=PASS", flush=True)
    print("LEGACY_SCHEMA_SENTINELS=PASS", flush=True)
    print("REAL_CLIENT_ACCEPTANCE=NOT_RUN", flush=True)
    print("DEPLOYMENT=NOT_AUTHORIZED", flush=True)
if __name__ == "__main__":
    work = Path(sys.argv[1])
    try:
        smoke(work)
    except Exception as e:
        print("SMOKE_FAILED:", type(e).__name__, str(e), flush=True)
        for log in sorted(work.glob("startup-*.log")):
            print("---", log.name, "---", flush=True)
            print(log.read_text(errors="replace")[-14000:], flush=True)
        raise
