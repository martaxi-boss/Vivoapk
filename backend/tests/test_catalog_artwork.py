"""Artwork remains scoped to an authenticated catalogue item, never a caller URL."""
from datetime import UTC, datetime, timedelta
from types import SimpleNamespace

import httpx
import pytest
from fastapi.testclient import TestClient
from pydantic import SecretStr
from test_catalog_privacy import FakeCatalog, FakeMega, FakeXtream

from app.clients.catalog import CatalogUnavailable, XtreamCatalogClient
from app.main import create_app
from app.schemas import CatalogKind
from app.security import issue_session_token

PNG = b"\x89PNG\r\n\x1a\n" + b"synthetic-artwork"


def test_artwork_requires_current_subscription_category_and_item(settings, session_factory, future_mapping):
    class Images(FakeCatalog):
        image_calls = 0

        def artwork(self, **kwargs):
            self.image_calls += 1
            return PNG, "image/png"

    catalogue = Images()
    account = SimpleNamespace(
        id=future_mapping.mega_subscription_id, username=future_mapping.username,
        password=SecretStr("synthetic-artwork-password"),
        expiring_at=datetime.now(UTC) + timedelta(days=1),
        dns_link="http://source.example", dns_link_for_samsung_lg=None,
    )
    app = create_app(settings)
    app.state.session_factory = session_factory
    app.state.mega_client_factory = lambda: FakeMega({account.id: account})
    app.state.xtream_client_factory = FakeXtream
    app.state.catalog_client_factory = lambda: catalogue
    client = TestClient(app)
    token, _ = issue_session_token(future_mapping.id, settings)
    headers = {"Authorization": "Bearer " + token}
    payload = {"kind": "live", "category_id": "20", "asset_id": "101", "platform": "android"}
    result = client.post("/v1/catalog/artwork", json=payload, headers=headers)
    assert result.status_code == 200 and result.content == PNG
    assert result.headers["content-type"] == "image/png"
    assert result.headers["cache-control"] == "private, no-store"
    for body in (payload | {"category_id": "10"}, payload | {"asset_id": "999"}):
        assert client.post("/v1/catalog/artwork", json=body, headers=headers).status_code == 401
    assert client.post("/v1/catalog/artwork", json=payload).status_code == 401
    assert client.post("/v1/catalog/artwork", json=payload | {"url": "http://127.0.0.1/"}, headers=headers).status_code == 422
    account.expiring_at = datetime.now(UTC) - timedelta(seconds=1)
    assert client.post("/v1/catalog/artwork", json=payload, headers=headers).status_code == 401
    assert catalogue.image_calls == 1


@pytest.mark.parametrize("url,expected_calls", [
    ("http://127.0.0.1/private.png", 0),
    ("http://user:password@images.example/a.png", 0),
    ("file:///etc/passwd", 0),
    ("https://images.example/cover.png", 1),
])
def test_artwork_pins_public_destination_and_does_not_follow_redirects(public_resolver, url, expected_calls):
    calls = []

    class Client(XtreamCatalogClient):
        def _read_one_action(self, **kwargs):
            return [{"stream_id": 42, "category_id": "10", "stream_icon": url}]

    def handle(request):
        calls.append(request)
        return httpx.Response(302, headers={"Location": "http://127.0.0.1/private.png"})

    client = Client(resolver=public_resolver, transport_factory=lambda _: httpx.MockTransport(handle))
    try:
        result = client.artwork(dns_link="https://origin.example", username="synthetic", password="synthetic",
                                kind=CatalogKind.LIVE, category_id="10", asset_id="42")
    except CatalogUnavailable:
        result = None
    assert result is None and len(calls) == expected_calls


@pytest.mark.parametrize("body,valid", [(PNG, True), (b"<html>not artwork</html>", False), (PNG + b"x" * (2 * 1024 * 1024), False)])
def test_artwork_checks_payload_and_size(public_resolver, body, valid):
    class Client(XtreamCatalogClient):
        def _read_one_action(self, **kwargs):
            return [{"stream_id": 42, "category_id": "10", "stream_icon": "https://images.example/cover.png"}]

    client = Client(resolver=public_resolver, transport_factory=lambda _: httpx.MockTransport(
        lambda request: httpx.Response(200, content=body)))
    result = client.artwork(dns_link="https://origin.example", username="synthetic", password="synthetic",
                            kind=CatalogKind.LIVE, category_id="10", asset_id="42")
    assert bool(result) is valid
