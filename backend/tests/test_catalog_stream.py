"""Protocol fixtures only: no upstream credentials, media, or player."""
import json
from datetime import UTC, datetime, timedelta
from types import SimpleNamespace

import httpx
import pytest
from fastapi.testclient import TestClient
from pydantic import SecretStr
from test_catalog_privacy import FakeCatalog, FakeMega, FakeXtream

from app.clients.catalog import CatalogUnavailable, XtreamCatalogClient
from app.clients.catalog_stream import MAX_RECORD_CHARS, iter_json_array
from app.main import create_app
from app.schemas import CatalogKind
from app.security import issue_session_token


def test_large_array_is_consumed_progressively():
    def chunks():
        yield b"["
        for index in range(25001):
            if index:
                yield b","
            yield json.dumps({"id": index, "name": "x" * 400}).encode()
        yield b"]"
    rows = iter_json_array(chunks())
    assert next(rows)["id"] == 0
    assert sum(1 for _ in rows) == 25000


def test_split_utf8_and_delimiters():
    data = '[ {"name":"Séries"}, {"id":2} ] \n'.encode()
    assert list(iter_json_array(bytes([n]) for n in data)) == [
        {"name": "Séries"}, {"id": 2}
    ]


@pytest.mark.parametrize("data", [b"", b"{}", b"[{}", b"[{},]", b"[{}]x", b"[1]", bytes([91, 255, 93])])
def test_incomplete_or_invalid_array_is_not_authoritative(data):
    with pytest.raises((ValueError, UnicodeError)):
        list(iter_json_array([data]))


def test_oversized_record_rejected_not_the_whole_valid_list():
    with pytest.raises(ValueError):
        list(iter_json_array([b'[{"a":"', b"x" * (MAX_RECORD_CHARS + 1), b'"}]']))


def test_global_list_uses_one_request_and_sanitizes_metadata(public_resolver):
    calls = []

    def handler(request):
        calls.append(request)
        return httpx.Response(200, json=[
            {"stream_id": 42, "name": "Filme", "category_id": "20",
             "container_extension": "mp4", "plot": "<b>Sinopse</b>", "year": 2024,
             "stream_icon": "https://images.example/private",
             "direct_source": "https://source.example/private"},
            {"stream_id": 99, "name": "Other", "category_id": "77"},
        ])

    adapter = XtreamCatalogClient(
        resolver=public_resolver, transport_factory=lambda _: httpx.MockTransport(handler),
    )
    rows = list(adapter.stream_items(
        dns_link="http://public.example.com", username="fixture",
        password="fixture-secret", kind=CatalogKind.VOD, categories={"20": "Cinema"},
        artwork_reference=lambda category, asset, image: "sealed-image",
    ))
    assert len(calls) == 1
    assert calls[0].url.params["action"] == "get_vod_streams"
    assert "category_id" not in calls[0].url.params
    assert rows[0]["category_name"] == "Cinema"
    assert rows[0]["artwork_ref"] == "sealed-image"
    assert rows[0]["overview"] == "Sinopse" and rows[0]["production_year"] == 2024
    assert "https://" not in str(rows) and "fixture-secret" not in str(rows)
    assert rows[1] is None


def test_native_stream_authorizes_and_never_completes_truncated_response(
    settings, session_factory, future_mapping
):
    class StreamCatalogue(FakeCatalog):
        fail = False

        def stream_items(self, **kwargs):
            yield {"id": "42", "title": "Authorized", "category_id": "20",
                   "category_name": kwargs["categories"]["20"]}
            if self.fail:
                raise CatalogUnavailable("fixture failure")
            yield None

    catalogue = StreamCatalogue()
    account = SimpleNamespace(
        id=future_mapping.mega_subscription_id, username=future_mapping.username,
        password=SecretStr("fixture-stream-password"),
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
    path = "/v1/catalog/native-stream"
    body = {"kind": "vod", "platform": "android"}
    headers = {"Authorization": "Bearer " + token}
    assert client.post(path, json=body).status_code == 401
    assert client.post(path, json=body | {"username": "foreign"}, headers=headers).status_code == 422
    response = client.post(path, json=body, headers=headers)
    assert response.status_code == 200 and response.headers["cache-control"] == "no-store"
    assert response.json()[0]["kind"] == "vod"
    assert response.json()[-1] == {"complete": True, "count": 1, "rejected": 1}
    catalogue.fail = True
    partial = client.post(path, json=body, headers=headers)
    assert partial.status_code == 200 and "complete" not in partial.json()[-1]
    account.expiring_at = datetime.now(UTC) - timedelta(seconds=1)
    assert client.post(path, json=body, headers=headers).status_code == 401
