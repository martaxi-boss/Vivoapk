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
from app.models import SubscriptionMapping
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



def test_native_reference_avoids_category_replay_and_denies_foreign_or_revoked_account(
    settings, session_factory,
):
    future = datetime.now(UTC) + timedelta(days=1)
    with session_factory() as db:
        for i, name in enumerate(("sub-a", "sub-b"), start=1):
            db.add(SubscriptionMapping(
                mega_subscription_id=900 + i, username=name,
                dns_link="https://source.example", dns_link_samsung_lg=None,
                expiring_at=future, last_synced_at=datetime.now(UTC),
            ))
        db.commit()
        ids = {row.username: row.id for row in db.query(SubscriptionMapping).all()}
    accounts = {
        900 + i: SimpleNamespace(
            id=900 + i, username=name, password=SecretStr("private-" + name),
            expiring_at=future, dns_link="https://source.example", dns_link_for_samsung_lg=None,
        )
        for i, name in enumerate(("sub-a", "sub-b"), start=1)
    }

    class Images(FakeCatalog):
        def __init__(self):
            super().__init__()
            self.image_calls = []

        def list_categories(self, **kwargs):
            self.calls.append("categories")
            return [{"id": "20", "name": "Cinema"}]

        def list_category_items(self, **kwargs):
            self.calls.append("items")
            row = {"id": "101", "title": "Filme", "category_id": "20",
                   "container_extension": "mp4"}
            seal = kwargs.get("artwork_reference")
            if seal:
                row["artwork_ref"] = seal("101", "https://images.example/private-poster.jpg")
            return [row]

        def artwork_from_reference(self, url):
            self.image_calls.append(url)
            return PNG, "image/png"

        def artwork(self, **kwargs):
            raise AssertionError("Native reference must not replay legacy image lookup")

    catalogue, xtream = Images(), FakeXtream()
    app = create_app(settings)
    app.state.session_factory = session_factory
    app.state.mega_client_factory = lambda: FakeMega(accounts)
    app.state.xtream_client_factory = lambda: xtream
    app.state.catalog_client_factory = lambda: catalogue
    client = TestClient(app)
    headers = {
        name: {"Authorization": "Bearer " + issue_session_token(mapping, settings)[0]}
        for name, mapping in ids.items()
    }
    query = {"kind": "vod", "category_id": "20", "platform": "android_tv"}
    response = client.post("/v1/catalog/category-items",
                           json=query | {"include_artwork": True}, headers=headers["sub-a"])
    assert response.status_code == 200
    assert "images.example" not in response.text and "private-poster" not in response.text
    reference = response.json()["items"][0]["artwork_ref"]
    payload = query | {"asset_id": "101", "artwork_ref": reference}

    def image(account="sub-a", **changes):
        return client.post("/v1/catalog/artwork", json=payload | changes,
                           headers=headers[account])

    assert image().content == PNG
    assert image("sub-b").status_code == 401
    assert image(asset_id="102").status_code == 401
    assert image(category_id="21").status_code == 401
    assert image(platform="android").status_code == 401
    assert image(artwork_ref="v1.1.fake").status_code == 401
    accounts[901].password = SecretStr("new-private-password")
    assert image().status_code == 401
    accounts[901].password = SecretStr("private-sub-a")
    xtream.status = "DISABLED"
    assert image().status_code == 401
    xtream.status = "SUCCESS"
    accounts[901].expiring_at = datetime.now(UTC) - timedelta(seconds=1)
    assert image().status_code == 401
    assert catalogue.calls == ["categories", "items"]
    assert catalogue.image_calls == ["https://images.example/private-poster.jpg"]
