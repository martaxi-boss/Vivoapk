#!/usr/bin/env bash
set -euo pipefail
: "${VIVOAPK_REPO:?absolute path to the Vivoapk checkout}"
: "${VIVOAPK_STAGE_FIXTURES:?absolute path to the media directory for generated fixtures}"
: "${VIVOAPK_STAGE_WEB:?absolute path to the pinned public Jellyfin Web assets directory}"
: "${POLYFIN_TEST_FFMPEG:?absolute path to the pinned FFmpeg executable (ffprobe beside it)}"
: "${PG_BIN:?absolute path to a PostgreSQL 16 executable directory}"
GO_BIN=${GO_BIN:-go}
runner=$(cd -- "$(dirname -- "$0")" && pwd)
repo=$(cd -- "$VIVOAPK_REPO" && pwd)
if [[ ! -f "$VIVOAPK_STAGE_WEB/index.html" || ! -x "$POLYFIN_TEST_FFMPEG" || ! -x "$(dirname "$POLYFIN_TEST_FFMPEG")/ffprobe" ]]; then
    printf '%s\n' 'Need local pinned Web index and executables ffmpeg + ffprobe.' >&2
    exit 1
fi
"$PG_BIN/postgres" --version | grep -Eq '^postgres \(PostgreSQL\) 16\.'
"$GO_BIN" version | grep -Eq '^go version go1\.27\.5 '
work=$(mktemp -d "${TMPDIR:-/tmp}/vivoapk-stage.XXXXXXXX")
postgres_running=no
cleanup() {
    if [[ $postgres_running == yes ]]; then
        "$PG_BIN/pg_ctl" -D "$work/db" -m fast -w stop >/dev/null
    fi
    case $(basename -- "$work") in vivoapk-stage.*) rm -rf -- "$work";; esac
}
trap cleanup EXIT
port=$(python3 - <<'PY'
import socket
with socket.socket() as s:
    s.bind(('127.0.0.1', 0))
    print(s.getsockname()[1])
PY
)
# The caller cannot supply a DSN. This is a private fresh database on an
# ephemeral IPv4 loopback port, shut down and removed when the test ends.
"$PG_BIN/initdb" -A trust -D "$work/db" -U postgres --locale=C --encoding=UTF8 >/dev/null
"$PG_BIN/pg_ctl" -D "$work/db" -l "$work/postgres.log" -o "-p $port -h 127.0.0.1 -k ''" -w start >/dev/null
postgres_running=yes
"$PG_BIN/createuser" -h 127.0.0.1 -p "$port" -U postgres --createdb --no-superuser polyfin
"$PG_BIN/createdb" -h 127.0.0.1 -p "$port" -U postgres -O polyfin polyfin
export POLYFIN_TEST_DATABASE_URL="postgresql://polyfin@127.0.0.1:$port/polyfin?sslmode=disable"
export VIVOAPK_STAGE_FIXTURES VIVOAPK_STAGE_WEB POLYFIN_TEST_FFMPEG
cd "$repo/third_party/polyfin-core"
python3 - "$work/overlay.json" "$runner/stage_test.go" "$runner/../apple/export_test.go" <<'PY'
import json, os, sys
with open(sys.argv[1], 'w', encoding='utf-8') as f:
    json.dump({'Replace': {os.path.join(os.getcwd(), 'internal/jellyfin/vivoapk_external_stage_test.go'): sys.argv[2], os.path.join(os.getcwd(), 'internal/jellyfin/av_export_test.go'): os.path.abspath(sys.argv[3])}}, f)
PY
"$GO_BIN" test -mod=readonly -overlay="$work/overlay.json" -v -count=1 -timeout=9m ./internal/jellyfin -run '^(TestVivoAPKLocalSyntheticStage|TestAndroidCoveredMP4PlaybackInfo)$'
