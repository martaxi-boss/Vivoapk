"""Private catalogue image reference contract; no playback or network service."""
from app.clients.catalog import _parse_items
from app.schemas import CatalogKind
from app.services.artwork_reference import ArtworkReference


def test_private_reference_is_scoped_authenticated_and_expires():
    now = [360000]
    ref = ArtworkReference("fixture-key-not-used-in-production", clock=lambda: now[0])
    scope = (1, "android", "http://origin.example", "account", "vod", "3", "7", None)
    url = "https://image.example/poster.jpg?private=example"
    value = ref.seal(url, scope)
    assert value == ref.seal(url, scope)
    assert "image.example" not in value and "private" not in value
    assert ref.open(value, scope) == url
    assert ref.open(value, (2, *scope[1:])) is None
    assert ref.open(value, (*scope[:-2], "8", None)) is None
    assert ref.open(value, (*scope[:-1], "1")) is None
    changed = value[:-4] + ("A" if value[-4] != "A" else "B") + value[-3:]
    assert ref.open(changed, scope) is None
    now[0] += 24 * 3600
    assert ref.open(value, scope) is None


def test_parser_preserves_only_authorized_opaque_image_references():
    scope = (1, "android", "http://origin.example", "account", "vod", "3")
    cipher = ArtworkReference("fixture-key-not-used-in-production")
    rows = [
        {"stream_id": 7, "name": "Filme", "category_id": 3,
         "stream_icon": "https://image.example/poster.jpg?private=example",
         "direct_source": "https://private.example/video"},
        {"stream_id": 8, "name": "Sem cartaz", "category_id": 3,
         "stream_icon": "file:///etc/passwd"},
    ]
    items = _parse_items(
        rows, CatalogKind.VOD, "stream_id",
        artwork_reference=lambda asset, image: cipher.seal(image, (*scope, asset, None)),
    )
    assert cipher.open(items[0]["artwork_ref"], (*scope, "7", None)).endswith("private=example")
    assert "https://" not in str(items)
    assert "artwork_ref" not in items[1]
    assert "artwork_ref" not in _parse_items(rows, CatalogKind.VOD, "stream_id")[0]
