"""Bounded authorized Live TV metadata preparation, never media admission.

The native guide may request background preparation of both DNS families.
Each job uses its own DB scope and revalidates current owner, asset, format and
credentials through the ordinary catalogue service. No stream is opened and
the existing signed route descriptors remain the only persistent output.
"""
import time
from threading import Lock

from app.schemas import CatalogKind, ClientPlatform
from app.services.catalog import CatalogService, mapping_id_for_token
from app.services.media_origin import MediaAsset
from app.services.private_subscription_cache import private_mega_client


class NativePreparation:
    def __init__(self, clock=time.monotonic):
        self._clock = clock
        self._lock = Lock()
        self._pending = set()
        self._ready = {}
        self._closed = False

    def admit(self, key):
        with self._lock:
            now = self._clock()
            self._ready = {k: until for k, until in self._ready.items() if until > now}
            if self._closed or key in self._pending or key in self._ready or len(self._pending) >= 2:
                return False
            self._pending.add(key)
            return True

    def run(self, key, operation):
        succeeded = False
        try:
            with self._lock:
                if self._closed:
                    return
            operation()
            succeeded = True
        except Exception:
            # Optional metadata preparation never fails the guide or logs a
            # provider exception, URL, account credential or response body.
            pass
        finally:
            with self._lock:
                self._pending.discard(key)
                if succeeded and not self._closed:
                    if len(self._ready) >= 128:
                        del self._ready[min(self._ready, key=self._ready.get)]
                    self._ready[key] = self._clock() + 300

    def close(self):
        with self._lock:
            self._closed = True
            self._ready.clear()


def schedule_native_live(app, background, token, category, stream, platform=ClientPlatform.ANDROID):
    settings = app.state.settings
    if not (settings.private_hls_enabled and settings.private_live_use_provider_playlist):
        return
    owner = mapping_id_for_token(token, settings)
    preparation = app.state.native_preparation
    first = ClientPlatform.TIZEN if platform in (ClientPlatform.TIZEN, ClientPlatform.WEBOS) else ClientPlatform.ANDROID
    second = ClientPlatform.ANDROID if first is ClientPlatform.TIZEN else ClientPlatform.TIZEN
    for family in (first, second):
        key = (owner, family)
        if not preparation.admit(key):
            continue

        def prepare(platform=family):
            with app.state.session_factory() as db:
                CatalogService(db, settings,
                    mega_client_factory=lambda: private_mega_client(app),
                    xtream_client_factory=app.state.xtream_client_factory,
                    catalog_client_factory=app.state.catalog_client_factory,
                    provider_locator_cache=app.state.private_provider_live_locator_cache,
                ).authorize_media_origin(token=token,
                    asset=MediaAsset(CatalogKind.LIVE, category, stream),
                    platform=platform, live_format="ts")

        background.add_task(preparation.run, key, prepare)
