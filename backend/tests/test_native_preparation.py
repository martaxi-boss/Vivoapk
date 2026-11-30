from contextlib import contextmanager
from types import SimpleNamespace
from unittest.mock import Mock

import pytest
from fastapi import BackgroundTasks

from app.schemas import ClientPlatform
from app.services import native_preparation as module
from app.services.catalog import CatalogDenied


def test_preparation_is_bounded_coalesced_and_retries_failures():
    now = [10.0]
    state = module.NativePreparation(clock=lambda: now[0])
    assert state.admit((1, 'general'))
    assert not state.admit((1, 'general'))
    assert state.admit((1, 'tv'))
    assert not state.admit((2, 'general'))
    operation = Mock(side_effect=CatalogDenied('not logged'))
    state.run((1, 'general'), operation)
    assert state.admit((1, 'general'))
    state.run((1, 'general'), lambda: None)
    assert not state.admit((1, 'general'))
    now[0] += 301
    assert state.admit((1, 'general'))


def test_shutdown_refuses_new_or_queued_work():
    state = module.NativePreparation()
    assert state.admit((1, 'general'))
    state.close()
    operation = Mock()
    state.run((1, 'general'), operation)
    operation.assert_not_called()
    assert not state.admit((2, 'general'))


def test_completed_owner_tracking_has_a_fixed_bound():
    state = module.NativePreparation(clock=lambda: 1)
    for owner in range(200):
        assert state.admit((owner, 'general'))
        state.run((owner, 'general'), lambda: None)
    assert len(state._ready) == 128


@pytest.mark.anyio
@pytest.mark.parametrize("requested,expected", [
    (ClientPlatform.ANDROID, [ClientPlatform.ANDROID, ClientPlatform.TIZEN]),
    (ClientPlatform.WEBOS, [ClientPlatform.TIZEN, ClientPlatform.ANDROID]),
])
async def test_guide_schedules_fresh_authorization_for_both_families_without_media(monkeypatch, requested, expected):
    calls = []

    @contextmanager
    def db_scope():
        calls.append('open_db')
        try:
            yield object()
        finally:
            calls.append('close_db')

    class Catalogue:
        def __init__(self, db, settings, **factories):
            assert factories['provider_locator_cache'] is cache

        def authorize_media_origin(self, **kwargs):
            calls.append(kwargs)

    cache = object()
    app = SimpleNamespace(state=SimpleNamespace(
        settings=SimpleNamespace(private_hls_enabled=True, private_live_use_provider_playlist=True),
        native_preparation=module.NativePreparation(), session_factory=db_scope,
        xtream_client_factory=object(), catalog_client_factory=object(),
        private_provider_live_locator_cache=cache))
    monkeypatch.setattr(module, 'mapping_id_for_token', lambda token, settings: 7)
    monkeypatch.setattr(module, 'CatalogService', Catalogue)
    background = BackgroundTasks()
    module.schedule_native_live(app, background, 'private-test-token', '10', '101', requested)
    assert not calls  # Scheduling cannot perform network, DB, or media work.
    assert len(background.tasks) == 2
    await background()
    authorized = [value for value in calls if isinstance(value, dict)]
    assert [value['platform'] for value in authorized] == expected
    assert all(value['asset'].asset_id == '101' and value['asset'].category_id == '10'
               and value['live_format'] == 'ts' for value in authorized)
    assert calls.count('open_db') == calls.count('close_db') == 2
    # The optional preparation never obtains or publishes a media grant.
    assert not hasattr(app.state, 'private_hls_registry')


def test_disabled_or_unverified_requests_cannot_schedule_work(monkeypatch):
    disabled = SimpleNamespace(state=SimpleNamespace(settings=SimpleNamespace(
        private_hls_enabled=False, private_live_use_provider_playlist=True)))
    background = BackgroundTasks()
    module.schedule_native_live(disabled, background, 'irrelevant', '10', '101')
    assert not background.tasks
    disabled.state.settings.private_hls_enabled = True
    monkeypatch.setattr(module, 'mapping_id_for_token', Mock(side_effect=CatalogDenied()))
    with pytest.raises(CatalogDenied):
        module.schedule_native_live(disabled, background, 'invalid', '10', '101')
    assert not background.tasks
