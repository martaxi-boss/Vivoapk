"""Verify the sole operational contract and retirement of obsolete workflows."""
from pathlib import Path
import unittest

ROOT = Path(__file__).resolve().parents[2]


class BootstrapHygieneTests(unittest.TestCase):
    def test_direct_contract(self):
        doc = (ROOT / "BOOTSTRAP.md").read_text(encoding="utf-8")
        for phrase in ("serveriptv.duckdns.org", "Mega OTT", "Jellyfin original",
                       "Não voltar ao ciclo de testes sintéticos do player",
                       "Não recuperar nem reativar DLL antigas"):
            self.assertIn(phrase, doc)

    def test_retired_entrypoints_absent(self):
        for path in ("reference/pink-android-core", "infra/sync_pink_api_token.py",
                     "infra/deploy.py", "infra/deploy_jellyfin_auth.py",
                     "infra/upgrade_live_preview.py", "infra/upgrade_jellyfin_multimedia.py",
                     ".github/workflows/vivoapk-native-presentation-ci.yml",
                     ".github/workflows/vivoapk-private-loopback-ci.yml",
                     ".github/workflows/vivoapk-stock-playback-check.yml",
                     "jellyfin-auth/Vivoapk.PrivateHls.Harness"):
            self.assertFalse((ROOT / path).exists(), path)

    def test_recovery_helpers_retained(self):
        for path in ("infra/activate_catalogue_plugin.py",
                     "infra/activate_stock_jellyfin.py",
                     "infra/activate_native_presentation.py",
                     "infra/native_metadata_snapshot.py",
                     "infra/native_presentation_transaction.py",
                     "infra/native_release_transaction.py"):
            self.assertTrue((ROOT / path).is_file(), path)


if __name__ == "__main__":
    unittest.main()
