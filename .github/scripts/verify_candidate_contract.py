"""Fail closed before spending a runner on incompatible candidate validation."""
import argparse
import subprocess
from pathlib import Path

FIXTURE = ".github/tests/vod_multitrack_test.go"
IMPLEMENTATION = "third_party/polyfin-core/internal/playback/mp4text.go"
APPROVED_BLOB = "879747a6839d0ae93c7e37ac61ea3660b5b2edee"
MARKER = b"// VIVOAPK_TEST_EXPECT_MP4_EMBED_AND_EXTERNAL_FALLBACK=1"
OLD_MARKER = b"// VIVOAPK_TEST_EXPECT_MP4_EXTERNAL=1"
NEGATIVE = b"COMMERCIAL_WEB_MP4_INITIAL_EXTERNAL=UNAVAILABLE_UPSTREAM"


class ContractError(ValueError):
    pass


def git(repo, *args):
    try:
        return subprocess.check_output(["git", "-C", str(repo), *args], stderr=subprocess.DEVNULL)
    except subprocess.CalledProcessError as exc:
        raise ContractError("missing or invalid Git object") from exc


def regular_blob(repo, revision, path):
    entry = git(repo, "ls-tree", revision, "--", path).decode("utf-8").strip()
    fields = entry.split()
    if len(fields) != 4 or fields[:2] != ["100644", "blob"] or fields[3] != path:
        raise ContractError("missing regular file: " + path)
    return fields[2]


def verify_fixture(repo, revision, expected=APPROVED_BLOB):
    actual = regular_blob(repo, revision, FIXTURE)
    if actual != expected:
        raise ContractError("MOV_TEXT fixture differs from the approved positive blob")
    data = git(repo, "cat-file", "blob", actual)
    if data.splitlines().count(MARKER) != 1 or OLD_MARKER in data or NEGATIVE in data:
        raise ContractError("obsolete or ambiguous MOV_TEXT fixture")
    return actual


def verify(repo, reference, candidate=None, *, expected=APPROVED_BLOB):
    ref = git(repo, "rev-parse", "--verify", "--end-of-options", reference + "^{commit}").decode().strip()
    actual = verify_fixture(repo, ref, expected)
    if candidate is None:
        return actual
    src = git(repo, "rev-parse", "--verify", "--end-of-options", candidate + "^{commit}").decode().strip()
    regular_blob(repo, src, IMPLEMENTATION)
    verify_fixture(repo, src, expected)
    if git(repo, "rev-parse", src + ":.github") != git(repo, "rev-parse", ref + ":.github"):
        raise ContractError("candidate validation tree differs from the current canonical .github tree")
    return actual


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--repo", type=Path, default=Path.cwd())
    parser.add_argument("--reference", default="HEAD")
    parser.add_argument("--candidate")
    args = parser.parse_args()
    try:
        actual = verify(args.repo, args.reference, args.candidate)
    except (ContractError, OSError, UnicodeError) as exc:
        parser.exit(1, "CANDIDATE_VALIDATION_CONTRACT=FAIL: " + str(exc) + "\n")
    print("CANDIDATE_VALIDATION_CONTRACT=PASS fixture=" + actual)


if __name__ == "__main__":
    main()
