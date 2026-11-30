"""The provider guide must contain readable titles in native Jellyfin views."""
import base64

import pytest

from app.clients.catalog import XtreamCatalogClient


def guide(titles):
    class Client(XtreamCatalogClient):
        def _detail_request(self, **kwargs):
            return {"epg_listings": [
                {"title": title, "start_timestamp": "1830000000",
                 "stop_timestamp": "1830003600", "password": "private-value"}
                for title in titles
            ]}

    return Client().short_epg(dns_link="https://source.example", username="fixture",
                             password="private-value", stream_id="12", limit=20)


def encoded(text):
    return base64.b64encode(text.encode("utf-8")).decode("ascii")


def test_encoded_and_plain_provider_titles_remain_readable_with_same_times():
    data = guide([encoded("Telejornal"), encoded("Notícias às 20:00"),
                  "Notícias da noite", "News", encoded("<b>Jornal</b> &amp; Desporto")])
    assert data == {"stream_id": "12", "programmes": [
        {"title": title, "start_timestamp": 1830000000, "end_timestamp": 1830003600}
        for title in ("Telejornal", "Notícias às 20:00", "Notícias da noite", "News",
                      "Jornal & Desporto")
    ]}
    assert "private-value" not in str(data)


@pytest.mark.parametrize("bad", [None, [], encoded("bad\x00title"), encoded("bad\nname"),
                                 encoded("x" * 251), "x" * 1337])
def test_invalid_or_oversized_titles_do_not_become_guide_entries(bad):
    assert guide([bad])["programmes"] == []


def test_decode_once_and_keep_plain_punctuation():
    nested = encoded("Telejornal")
    assert [v["title"] for v in guide([encoded(nested), "Jornal / Desporto!"])["programmes"]] == [
        nested, "Jornal / Desporto!"]


def test_maximum_unicode_display_title_is_bounded_after_decoding():
    title = "📺" * 250
    assert guide([encoded(title)])["programmes"][0]["title"] == title
