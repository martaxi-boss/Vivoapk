"""Authorized, bounded movie/show information; synthetic supplier data only."""
from datetime import UTC, datetime, timedelta
from types import SimpleNamespace

from fastapi.testclient import TestClient
from pydantic import SecretStr
import pytest

from app.clients.catalog import XtreamCatalogClient
from app.main import create_app
from app.schemas import CatalogKind
from app.security import issue_session_token
from test_catalog_privacy import FakeCatalog, FakeMega, FakeXtream


def test_details_authorize_current_account_category_item_and_reject_url(settings, session_factory, future_mapping):
    class Details(FakeCatalog):
        detail_calls = 0

        def details(self, **kwargs):
            self.detail_calls += 1
            return {"overview": "Sinopse autorizada", "production_year": 2024, "runtime_ticks": 120000000}

    catalogue = Details()
    account = SimpleNamespace(id=future_mapping.mega_subscription_id,
        username=future_mapping.username, password=SecretStr("synthetic-details-password"),
        expiring_at=datetime.now(UTC) + timedelta(days=1),
        dns_link="http://source.example", dns_link_for_samsung_lg=None)
    app = create_app(settings)
    app.state.session_factory = session_factory
    app.state.mega_client_factory = lambda: FakeMega({account.id: account})
    app.state.xtream_client_factory = FakeXtream
    app.state.catalog_client_factory = lambda: catalogue
    client = TestClient(app)
    token, _ = issue_session_token(future_mapping.id, settings)
    headers = {"Authorization": "Bearer " + token}
    body = {"kind": "vod", "category_id": "20", "asset_id": "101", "platform": "android"}
    result = client.post("/v1/catalog/details", json=body, headers=headers)
    assert result.status_code == 200
    assert result.json() == {"overview": "Sinopse autorizada", "production_year": 2024, "runtime_ticks": 120000000}
    assert result.headers["cache-control"] == "private, no-store"
    for invalid in (body | {"category_id": "10"}, body | {"asset_id": "999"}, body | {"kind": "live"}):
        assert client.post("/v1/catalog/details", json=invalid, headers=headers).status_code == 401
    assert client.post("/v1/catalog/details", json=body).status_code == 401
    assert client.post("/v1/catalog/details", json=body | {"url": "http://127.0.0.1/"}, headers=headers).status_code == 422
    account.expiring_at = datetime.now(UTC) - timedelta(seconds=1)
    assert client.post("/v1/catalog/details", json=body, headers=headers).status_code == 401
    assert catalogue.detail_calls == 1


@pytest.mark.parametrize("kind,action,identity", [(CatalogKind.VOD, "get_vod_info", "vod_id"),
                                                (CatalogKind.SERIES, "get_series_info", "series_id")])
def test_information_allowlist_strips_markup_and_excludes_source_urls(kind, action, identity):
    calls = []
    class Client(XtreamCatalogClient):
        def _detail_request(self, **kwargs):
            calls.append(kwargs)
            return {"info": {"plot": "<b>Uma história</b>\x00 com &amp; informação.",
                "releasedate": "2024-12-01", "duration_secs": "12", "stream_url": "https://secret.example/private"},
                "movie_data": {"direct_source": "private-password"}}
    data = Client().details(dns_link="https://source.example", username="synthetic", password="private-password", kind=kind, asset_id="501")
    assert data == {"overview": "Uma história com & informação.", "production_year": 2024, "runtime_ticks": 120000000}
    assert calls[0]["action"] == action and calls[0]["extra"] == {identity: "501"}
    assert "private-password" not in str(data) and "https://" not in str(data)


@pytest.mark.parametrize("info", [{}, {"plot": [], "year": "3000", "duration_secs": "999999"},
                                  {"plot": "x" * 16001, "releasedate": "NaN", "duration_secs": "nan"}])
def test_absent_or_invalid_provider_information_is_not_invented(info):
    class Client(XtreamCatalogClient):
        def _detail_request(self, **kwargs):
            return {"info": info}
    assert Client().details(dns_link="https://source.example", username="synthetic", password="synthetic", kind=CatalogKind.VOD, asset_id="501") == {
        "overview": None, "production_year": None, "runtime_ticks": None}
