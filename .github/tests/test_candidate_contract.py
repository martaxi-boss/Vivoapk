"""Positive and negative tests of the exact candidate validation guard."""
import importlib.util
import subprocess
import tempfile
import unittest
from pathlib import Path

spec = importlib.util.spec_from_file_location(
    "candidate_contract", Path(__file__).resolve().parents[1] / "scripts/verify_candidate_contract.py"
)
contract = importlib.util.module_from_spec(spec)
spec.loader.exec_module(contract)


class CandidateContractTests(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory()
        self.addCleanup(self.temp.cleanup)
        self.repo = Path(self.temp.name)
        self.git("init", "-q")
        self.git("config", "user.name", "Fixture")
        self.git("config", "user.email", "fixture@example.invalid")
        self.write(contract.FIXTURE, b"package jellyfin\n" + contract.MARKER + b"\n")
        self.write(".github/workflows/candidate.yml", b"canonical workflow\n")
        self.write(".github/scripts/check.py", b"canonical check\n")
        self.reference = self.commit()
        self.expected = self.git("rev-parse", "HEAD:" + contract.FIXTURE)
        self.write(contract.IMPLEMENTATION, b"package playback\n")
        self.candidate = self.commit()

    def git(self, *args):
        return subprocess.check_output(["git", "-C", str(self.repo), *args], stderr=subprocess.DEVNULL).decode().strip()

    def write(self, name, data):
        path = self.repo / name
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_bytes(data)

    def commit(self):
        self.git("add", "-A")
        self.git("commit", "-qm", "test revision")
        return self.git("rev-parse", "HEAD")

    def verify(self, candidate=None, reference=None):
        return contract.verify(self.repo, reference or self.reference, candidate, expected=self.expected)

    def test_exact_canonical_candidate_passes(self):
        self.assertEqual(self.verify(self.candidate), self.expected)

    def test_installed_reference_can_lack_new_implementation(self):
        self.assertEqual(self.verify(), self.expected)

    def test_old_fixture_rejected(self):
        self.write(contract.FIXTURE, b"package jellyfin\n" + contract.NEGATIVE)
        with self.assertRaises(contract.ContractError):
            self.verify(self.commit())

    def test_old_external_only_contract_rejected_even_with_matching_hash(self):
        self.write(contract.FIXTURE, b"package jellyfin\n" + contract.OLD_MARKER + b"\n")
        rev = self.commit()
        actual = self.git("rev-parse", "HEAD:" + contract.FIXTURE)
        with self.assertRaises(contract.ContractError):
            contract.verify_fixture(self.repo, rev, actual)

    def test_marker_alone_cannot_bypass_exact_hash(self):
        self.write(contract.FIXTURE, contract.MARKER + b"\nweakened test\n")
        with self.assertRaises(contract.ContractError):
            self.verify(self.commit())

    def test_missing_implementation_rejected(self):
        with self.assertRaises(contract.ContractError):
            self.verify(self.reference)

    def test_missing_fixture_rejected(self):
        (self.repo / contract.FIXTURE).unlink()
        with self.assertRaises(contract.ContractError):
            self.verify(self.commit())

    def test_stale_workflow_rejected(self):
        self.write(".github/workflows/candidate.yml", b"old workflow\n")
        with self.assertRaises(contract.ContractError):
            self.verify(self.commit())

    def test_stale_script_rejected(self):
        self.write(".github/scripts/check.py", b"old script\n")
        with self.assertRaises(contract.ContractError):
            self.verify(self.commit())

    def test_stale_extra_test_rejected(self):
        self.write(".github/tests/old_test.go", b"obsolete\n")
        with self.assertRaises(contract.ContractError):
            self.verify(self.commit())

    def test_noncanonical_reference_rejected_even_without_candidate(self):
        self.write(contract.FIXTURE, b"old fixture\n")
        with self.assertRaises(contract.ContractError):
            self.verify(reference=self.commit())

    def test_obsolete_content_rejected_even_if_hash_matches(self):
        self.write(contract.FIXTURE, contract.MARKER + b"\n" + contract.NEGATIVE)
        rev = self.commit()
        actual = self.git("rev-parse", "HEAD:" + contract.FIXTURE)
        with self.assertRaises(contract.ContractError):
            contract.verify_fixture(self.repo, rev, actual)


if __name__ == "__main__":
    unittest.main()
