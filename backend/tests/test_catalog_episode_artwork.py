"""Episode thumbnails require the owner's parent show and exact episode."""
from datetime import UTC, datetime, timedelta
from types import SimpleNamespace

import httpx
import pytest
from fastapi.testclient import TestClient
from pydantic import SecretStr
from test_catalog_artwork import PNG
from test_catalog_privacy import FakeCatalog, FakeMega, FakeXtream

from app.clients.catalog import CatalogUnavailable, XtreamCatalogClient
from app.main import create_app
from app.schemas import CatalogKind
from app.security import issue_session_token


def adapter(resolver, *, parent="401", episode="901", image="https://images.example/episode.jpg", duplicate=False):
    calls = []

    class Client(XtreamCatalogClient):
        def _read_one_action(self, **kwargs):
            return [{"series_id": parent, "category_id": "20", "cover": "https://images.example/show.jpg"}]

        def _detail_request(self, **kwargs):
            calls.append(("detail", kwargs["extra"]["series_id"]))
            item = {"id": episode, "info": {"movie_image": image},
                    "direct_source": "https://private.example/not-an-image"}
            return {"episodes": {"1": [item, item] if duplicate else [item]}}

    def response(request):
        calls.append(("image", str(request.url)))
        return httpx.Response(200, content=PNG)

    return Client(resolver=resolver, transport_factory=lambda _: httpx.MockTransport(response)), calls


def read(client, **kwargs):
    return client.artwork(dns_link="https://source.example", username="fixture", password="private",
                          kind=CatalogKind.SERIES, category_id="20", asset_id="401", **kwargs)


def test_only_matching_episode_image_is_fetched_from_matching_parent(public_resolver):
    client, calls = adapter(public_resolver)
    assert read(client, episode_id="901") == (PNG, "image/png")
    assert calls == [("detail", "401"), ("image", "https://images.example/episode.jpg")]
    calls.clear()
    assert read(client, episode_id="999") is None
    assert calls == [("detail", "401")]
    client, calls = adapter(public_resolver, parent="999")
    assert read(client, episode_id="901") is None
    assert calls == []


@pytest.mark.parametrize("options", [{"duplicate": True}, {"image": None},
                                    {"image": "http://127.0.0.1/private"},
                                    {"image": "http://user:password@images.example/a.jpg"}])
def test_missing_ambiguous_or_unsafe_episode_image_never_falls_back_to_another_asset(public_resolver, options):
    client, calls = adapter(public_resolver, **options)
    try:
        result = read(client, episode_id="901")
    except CatalogUnavailable:
        result = None
    assert result is None
    assert not any(kind == "image" for kind, _ in calls)


def test_endpoint_keeps_current_owner_checks_and_rejects_caller_urls(settings, session_factory, future_mapping):
    class Images(FakeCatalog):
        def artwork(self, **kwargs):
            return (PNG, "image/png") if kwargs.get("episode_id") == "901" else None

    catalogue = Images()
    account = SimpleNamespace(id=future_mapping.mega_subscription_id, username=future_mapping.username,
        password=SecretStr("synthetic-episode-password"), expiring_at=datetime.now(UTC) + timedelta(days=1),
        dns_link="http://source.example", dns_link_for_samsung_lg=None)
    app = create_app(settings)
    app.state.session_factory = session_factory
    app.state.mega_client_factory = lambda: FakeMega({account.id: account})
    app.state.xtream_client_factory = FakeXtream
    app.state.catalog_client_factory = lambda: catalogue
    client = TestClient(app)
    token, _ = issue_session_token(future_mapping.id, settings)
    headers = {"Authorization": "Bearer " + token}
    own = "301" if account.username == "sub-a" else "401"
    other = "401" if own == "301" else "301"
    body = {"kind": "series", "category_id": "20", "asset_id": own, "episode_id": "901"}
    result = client.post("/v1/catalog/artwork", json=body, headers=headers)
    assert result.status_code == 200 and result.content == PNG
    assert result.headers["cache-control"] == "private, no-store"
    assert client.post("/v1/catalog/artwork", json=body).status_code == 401
    assert client.post("/v1/catalog/artwork", json=body | {"asset_id": other}, headers=headers).status_code == 401
    assert client.post("/v1/catalog/artwork", json=body | {"category_id": "99"}, headers=headers).status_code == 401
    assert client.post("/v1/catalog/artwork", json=body | {"episode_id": "999"}, headers=headers).status_code == 404
    for extra in ({"url": "http://127.0.0.1/private"}, {"episode_id": "http://127.0.0.1/"}, {"kind": "vod"}):
        assert client.post("/v1/catalog/artwork", json=body | extra, headers=headers).status_code == 422
    account.expiring_at = datetime.now(UTC) - timedelta(seconds=1)
    assert client.post("/v1/catalog/artwork", json=body, headers=headers).status_code == 401
