#!/usr/bin/env python3
"""Reconcile the exact security release with the existing VivoAPK adaptations.
No credentials, deployments, external mutable branch references or conflict
fallbacks. Runs only in the dedicated GitHub-hosted preparation checkout.
"""
import os
import pathlib
import re
import subprocess
import tempfile

PREFIX = "third_party/polyfin-core/"
ORIGINAL = "aeb05829b88c1d067d85ad327d40d17e5b7af4ad"
UPSTREAM = "0d5f5adbf1f13b9355c74187268a9356531df80e"
UPSTREAM_TREE = "cddbce60ace4de8d3d0ea007f64939bfa7e21ce5"
TAG = "v0.101.1"
BRANCH = "vivoapk/native-preflight-20261203"

def git(*args):
    return subprocess.check_output(["git", *args])

def run(*args):
    subprocess.run(args, check=True)

def show(ref, path):
    return git("show", ref + ":" + path)

def replace_once(data, before, after, path):
    if data.count(before) != 1:
        raise RuntimeError("expected unique reviewed anchor: " + path)
    return data.replace(before, after, 1)

def edits(base, updated, directory):
    a, b = directory / "base", directory / "updated"
    a.write_bytes(base)
    b.write_bytes(updated)
    r = subprocess.run(["git", "diff", "--no-index", "--no-ext-diff",
                        "--no-color", "--unified=0", "--text", "--", str(a), str(b)],
                       stdout=subprocess.PIPE, stderr=subprocess.PIPE)
    if r.returncode not in (0, 1):
        raise RuntimeError("cannot produce local merge diff")
    result = []
    pos = 0
    current = None
    def flush():
        nonlocal current
        if current is not None:
            result.append(current)
            current = None
    for line in r.stdout.decode("utf-8").splitlines():
        if line.startswith("@@"):
            flush()
            m = re.match(r"^@@ -(\d+)(?:,(\d+))? ", line)
            if not m:
                raise RuntimeError("invalid diff hunk")
            pos = int(m.group(1)) - (0 if m.group(2) == "0" else 1)
        elif line.startswith(("--- ", "+++ ")) and current is None and not result:
            continue
        elif line.startswith((" ", "-", "+")):
            if line.startswith(" "):
                flush()
                pos += 1
                continue
            if current is None:
                current = [pos, pos, [], []]
            if line.startswith("-"):
                current[2].append(line[1:])
                pos += 1
                current[1] = pos
            else:
                current[3].append(line[1:])
        elif not line.startswith("\\ No newline"):
            flush()
    flush()
    return result

def apply(base, changes, path):
    lines = base.decode("utf-8").splitlines()
    result = []
    pos = 0
    for start, end, old, new in sorted(changes, key=lambda x: (x[0], x[1])):
        if start < pos or lines[start:end] != old:
            raise RuntimeError("unreviewed overlapping edit: " + path)
        result += lines[pos:start] + new
        pos = end
    return ("\n".join(result + lines[pos:]) + "\n").encode("utf-8")

def merge(path, base, ours, theirs, directory):
    if base == theirs:
        return ours
    if base == ours:
        return theirs
    own, upstream = edits(base, ours, directory), edits(base, theirs, directory)
    if apply(base, own, path).rstrip(b"\n") != ours.rstrip(b"\n"):
        raise RuntimeError("local diff incomplete: " + path)
    if apply(base, upstream, path).rstrip(b"\n") != theirs.rstrip(b"\n"):
        raise RuntimeError("upstream diff incomplete: " + path)
    # These two overlapping changes were inspected in the audit. Retain the
    # upstream verified-email and media-grant fixes, then reapply the smaller
    # commercial boundary at their new locations.
    if path == "internal/accounts/provider.go":
        selected = [e for e in own if any("for _, name := range []string{identity.Name, identity.Email}" in line for line in e[2])]
        if len(selected) != 1:
            raise RuntimeError("provider reconciliation changed")
        own = [e for e in own if e not in selected]
    if path == "internal/jellyfin/playback.go":
        selected = [e for e in own if any("h.bindSubscriptionMedia" in line for line in e[3])]
        if len(selected) != 1:
            raise RuntimeError("playback reconciliation changed")
        own = [e for e in own if e not in selected]
    data = apply(base, own + upstream, path)
    if path == "internal/accounts/provider.go":
        data = replace_once(data, b'if email := strings.TrimSpace(identity.Email); email != "" {',
                            b'if email := strings.TrimSpace(identity.Email); !identity.ExactSubjectOnly && email != "" {', path)
    if path == "internal/jellyfin/playback.go":
        data = replace_once(data,
            b'case err == nil && !h.outsideHours(user) && !remoteRefused(r, user):',
            b'case err == nil && !h.outsideHours(user) && !remoteRefused(r, user) && h.bindSubscriptionMedia(r,user,device.ID):', path)
        data = replace_once(data,
            b'case errors.Is(err, accounts.ErrNotFound):\n\t\tif user, key, ok := h.keyedUser(r, token); ok {',
            b'case h.SubscriptionUser==nil && errors.Is(err, accounts.ErrNotFound):\n\t\tif user, key, ok := h.keyedUser(r, token); ok {', path)
    if path == "internal/jellyfin/grants.go":
        data = replace_once(data,
            b'if h.SubscriptionUser!=nil && !h.bindSubscriptionMedia(r,user,grant.Device){',
            b'if h.SubscriptionUser!=nil && (grant.Key!=(accounts.ID{}) || !h.bindSubscriptionMedia(r,user,grant.Device)){', path)
    return data

if os.environ.get("GITHUB_ACTIONS") != "true" or os.environ.get("RUNNER_ENVIRONMENT") != "github-hosted":
    raise RuntimeError("GitHub-hosted preparation only")
if os.environ.get("GITHUB_REPOSITORY") != "martaxi-boss/Vivoapk" or os.environ.get("GITHUB_REF") != "refs/heads/" + BRANCH:
    raise RuntimeError("wrong repository or preparation branch")
head = os.environ["GITHUB_SHA"]
if git("rev-parse", "HEAD").decode().strip() != head or git("status", "--porcelain"):
    raise RuntimeError("checkout changed")
run("git", "fetch", "--no-tags", "https://github.com/moodiness/polyfin.git", "refs/tags/" + TAG)
if git("rev-parse", "FETCH_HEAD^{commit}").decode().strip() != UPSTREAM:
    raise RuntimeError("upstream tag commit mismatch")
if git("rev-parse", UPSTREAM + "^{tree}").decode().strip() != UPSTREAM_TREE:
    raise RuntimeError("upstream tree mismatch")
if git("rev-parse", ORIGINAL + ":" + PREFIX.rstrip("/")).decode().strip() != "608ae8773c39591ee49df00aaccaeb5b5fc80071":
    raise RuntimeError("original snapshot mismatch")
with tempfile.TemporaryDirectory() as tmp:
    directory = pathlib.Path(tmp)
    patches = []
    names = git("diff", "--no-renames", "--name-status", ORIGINAL, head, "--", PREFIX).decode().splitlines()
    for entry in names:
        status, full = entry.split("\t")
        if not full.startswith(PREFIX):
            raise RuntimeError("path escaped native core")
        path = full[len(PREFIX):]
        if status == "A":
            # Never overwrite a file the newer upstream has added.
            if subprocess.run(["git","cat-file","-e",UPSTREAM+":"+path],stderr=subprocess.DEVNULL).returncode == 0:
                raise RuntimeError("new local file conflicts with upstream: " + path)
            data = show(head, full)
        elif status == "M":
            data = merge(path,show(ORIGINAL,full),show(head,full),show(UPSTREAM,path),directory)
        else:
            raise RuntimeError("unexpected local change: " + entry)
        patches.append((path,data))
    if not any(path=="internal/database/vivoapk_migrations.go" for path,_ in patches):
        raise RuntimeError("commercial migration ledger missing")
    run("git","rm","-qr",PREFIX)
    run("git","read-tree","--prefix="+PREFIX,"-u",UPSTREAM_TREE)
    root = git("write-tree").decode().strip()
    if git("rev-parse",root+":"+PREFIX.rstrip("/")).decode().strip()!=UPSTREAM_TREE:
        raise RuntimeError("imported tree differs from upstream")
    for path,data in patches:
        target=pathlib.Path(PREFIX+path)
        target.parent.mkdir(parents=True,exist_ok=True)
        target.write_bytes(data)
        run("git","add","--",str(target))
    print("Verified original tree and reapplied local adaptations:",len(patches))
    for forbidden in ("0299_vivoapk_device_source.sql","0300_vivoapk_subscription_epoch.sql"):
        if pathlib.Path(PREFIX+"internal/database/migrations/"+forbidden).exists():
            raise RuntimeError("obsolete numbered migration retained")
    for official in ("0299_title_name_index.sql","0300_music_borrowed_artwork.sql","0301_provider_link_email.sql","0302_provider_allow_http.sql","0303_api_key_makers.sql"):
        if not pathlib.Path(PREFIX+"internal/database/migrations/"+official).is_file():
            raise RuntimeError("missing official migration: "+official)
    # Enable future push-triggered CI on the consolidated branch, only
    # after the exact tree reconciliation. The bootstrap run calls it with
    # the exact generated commit; GITHUB_TOKEN pushes do not trigger CI.
    ci=pathlib.Path(".github/workflows/polyfin-native-ci.yml")
    ci.write_bytes(replace_once(ci.read_bytes(),
        b"branches: ['vivoapk/polyfin-core-20261203']",
        b"branches: ['vivoapk/polyfin-core-20261203', 'vivoapk/native-preflight-20261203']",str(ci)))
    run("git","add","--",str(ci))
    # No preparation script or one-shot workflow remains on the final tree.
    run("git","rm","--","ops/native-upgrade/reconcile.py",".github/workflows/polyfin-native-upgrade.yml")
    run("git","diff","--cached","--check")
    run("git","-c","user.name=VivoAPK CI","-c","user.email=41898282+github-actions[bot]@users.noreply.github.com",
        "commit","-m","Integrate exact Polyfin v0.101.1 and audited VivoAPK corrections")
    generated=git("rev-parse","HEAD").decode().strip()
    if git("rev-parse",generated+"^").decode().strip()!=head:
        raise RuntimeError("unexpected parent")
    run("git","push","origin","HEAD:refs/heads/"+BRANCH)
    with open(os.environ["GITHUB_OUTPUT"],"a") as out:
        out.write("revision="+generated+"\n")
    print("CANDIDATE_COMMIT="+generated)
    print("DEPLOYMENT=NOT_AUTHORIZED")
