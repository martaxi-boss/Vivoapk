"""Read bounded Xtream catalogue metadata from the account's approved public DNS.

No playback URLs, customer passwords, DNS origins or credentials leave this module.
The existing pinned outbound transport prevents private-network and DNS-rebinding hops.
"""
from __future__ import annotations

import base64
import binascii
import html
import re
from collections.abc import Callable, Iterator
from typing import Any
from urllib.parse import urlsplit, urlunsplit

import httpx

from app.clients.catalog_stream import MAX_TRANSFER_BYTES, iter_json_array
from app.outbound_transport import PinnedHTTPTransport
from app.schemas import CatalogKind
from app.url_safety import (
    ResolvedOutboundTarget,
    Resolver,
    UnsafeOutboundURL,
    player_api_url,
    resolve_dns_link_target,
    system_resolver,
)

_MAX_JSON_BYTES = 8 * 1024 * 1024
_MAX_ITEMS = 20000
_PREVIEW_MAX_CATEGORY_QUERIES = 6
_PREVIEW_INFO_NAMES = frozenset({
    "account information", "account info", "my account",
    "subscription information", "subscription info",
    "server information", "server info", "account status",
})


def _preview_is_information(name: str) -> bool:
    # Only exclude exact pseudo-channel labels; real news channels named
    # "Information TV" or "Info 24" must remain eligible.
    return " ".join(re.findall(r"[a-z0-9]+", name.casefold())) in _PREVIEW_INFO_NAMES


# The trial must prefer regular Portuguese television, not the first
# provider category (which can contain PPV/UFC event-only streams).
def _preview_category_rank(name: str) -> int:
    text = name.casefold()
    if re.search(r"\bportugal\b", text):
        if re.search(r"\bgeral\b", text):
            return 0
        if "24/7" not in text:
            return 1
        return 2
    return 3


def _preview_is_event_or_separator(name: str) -> bool:
    text = name.casefold()
    return (
        _preview_is_information(name)
        or any(word in text for word in ("event only", "ppv", "ufc"))
        or name.lstrip().startswith(("✦", "★", "●", "◆"))
    )


def _preview_channel_rank(name: str) -> int:
    # Test major public-service/general stations when they appear in the
    # authorized supplier listing. Never synthesize missing channels.
    text = name.casefold()
    for priority, marker in enumerate(
        (r"\brtp\s*1\b", r"\brtp\s*2\b", r"\bsic\b", r"\btvi\b", r"\brtp\s*3\b")
    ):
        if re.search(marker, text):
            return priority
    return 5


_ID = re.compile(r"^[A-Za-z0-9_-]{1,64}$")
_EXTENSION = re.compile(r"^[A-Za-z0-9]{1,12}$")
_ACTIONS = {
    CatalogKind.LIVE: ("get_live_categories", "get_live_streams", "stream_id"),
    CatalogKind.VOD: ("get_vod_categories", "get_vod_streams", "stream_id"),
    CatalogKind.SERIES: ("get_series_categories", "get_series", "series_id"),
}


class CatalogUnavailable(RuntimeError):
    """A provider catalogue cannot be trusted or reached."""


def _clean_id(value: Any) -> str | None:
    if isinstance(value, bool) or not isinstance(value, str | int):
        return None
    text = str(value)
    return text if _ID.fullmatch(text) else None


def _clean_title(value: Any) -> str | None:
    if not isinstance(value, str):
        return None
    if any(ord(c) < 32 for c in value):
        return None
    text = value.strip()
    if not text or len(text) > 250:
        return None
    return text


def _epg_title(value: Any) -> str | None:
    """Xtream guide titles may be UTF-8 Base64 or ordinary display text."""
    # 250 Unicode characters occupy at most 1000 UTF-8 bytes. Bound the
    # encoded input before decoding; do not apply this to catalogue names.
    if not isinstance(value, str) or len(value) > 1336:
        return None
    text = value.strip()
    try:
        raw = base64.b64decode(text, validate=True)
        if base64.b64encode(raw).decode("ascii") == text:
            decoded = raw.decode("utf-8")
            # Binary/control data is not a programme name. Decode once only.
            if any(ord(c) < 32 or ord(c) == 127 for c in decoded):
                return None
            text = decoded
    except (ValueError, binascii.Error, UnicodeError):
        # Suppliers also return plain text, including accented titles.
        pass
    text = html.unescape(re.sub(r"<[^>]*>", " ", text))
    if any(ord(c) < 32 or ord(c) == 127 for c in text):
        return None
    return _clean_title(" ".join(text.split()))


def _parse_categories(raw: Any) -> list[dict[str, str]]:
    if not isinstance(raw, list) or len(raw) > _MAX_ITEMS:
        raise CatalogUnavailable("Invalid provider categories")
    result: list[dict[str, str]] = []
    seen: set[str] = set()
    for entry in raw:
        if not isinstance(entry, dict):
            continue
        item_id = _clean_id(entry.get("category_id"))
        name = _clean_title(entry.get("category_name"))
        if item_id is not None and name is not None and item_id not in seen:
            result.append({"id": item_id, "name": name})
            seen.add(item_id)
    return result


def _parse_items(
    raw: Any, kind: CatalogKind, id_field: str,
    *, artwork_reference: Callable[[str, object], str | None] | None = None,
) -> list[dict[str, str | None]]:
    if not isinstance(raw, list) or len(raw) > _MAX_ITEMS:
        raise CatalogUnavailable("Invalid provider items")
    result: list[dict[str, str | None]] = []
    seen: set[str] = set()
    for entry in raw:
        if not isinstance(entry, dict):
            continue
        item_id = _clean_id(entry.get(id_field))
        title = _clean_title(entry.get("name"))
        if item_id is None or title is None or item_id in seen:
            continue
        category_id = _clean_id(entry.get("category_id"))
        extension = entry.get("container_extension") if kind is CatalogKind.VOD else None
        if extension is not None and (
            not isinstance(extension, str) or not _EXTENSION.fullmatch(extension)
        ):
            extension = None
        row = {
            "id": item_id,
            "title": title,
            "category_id": category_id,
            "container_extension": extension,
        }
        if artwork_reference is not None:
            image = (entry.get("stream_icon") if kind is CatalogKind.LIVE
                     else entry.get("cover") or entry.get("stream_icon"))
            reference = artwork_reference(item_id, image)
            if reference is not None:
                row["artwork_ref"] = reference
        result.append(row)
        seen.add(item_id)
    return result


def _native_details(info: dict[str, Any]) -> dict[str, Any]:
    overview = info.get("plot") or info.get("description") or info.get("overview")
    if isinstance(overview, str) and len(overview) <= 16000:
        overview = " ".join(re.sub(r"[\x00-\x1f\x7f]", " ", html.unescape(re.sub(r"<[^>]*>", " ", overview))).split())[:4000] or None
    else:
        overview = None
    date = info.get("releasedate") or info.get("releaseDate") or info.get("release_date") or info.get("year")
    year = re.match(r"^([0-9]{4})(?:$|[-/])", str(date or ""))
    year = int(year[1]) if year and 1800 <= int(year[1]) <= 2200 else None
    duration = str(info.get("duration_secs") or "")
    seconds = int(duration) if re.fullmatch(r"[0-9]{1,6}", duration) else 0
    ticks = seconds * 10_000_000 if 0 < seconds <= 172800 else None
    return {"overview": overview, "production_year": year, "runtime_ticks": ticks}


class XtreamCatalogClient:
    """Fetch only safe display metadata using a host/IP-pinned connection."""

    def __init__(
        self,
        *,
        resolver: Resolver = system_resolver,
        transport_factory: Callable[[ResolvedOutboundTarget], httpx.BaseTransport] | None = None,
    ) -> None:
        self._resolver = resolver
        self._transport_factory = transport_factory

    @staticmethod
    def _read(
        client: httpx.Client,
        origin: str,
        credentials: dict[str, str],
        action: str,
        *,
        extra: dict[str, str] | None = None,
    ) -> Any:
        try:
            response = client.get(
                player_api_url(origin),
                params={**credentials, "action": action, **(extra or {})},
            )
            # Applies to injected test transports as well as the bounded production one.
            if response.status_code != 200 or len(response.content) > _MAX_JSON_BYTES:
                raise CatalogUnavailable("Provider catalogue unavailable")
            return response.json()
        except (httpx.RequestError, ValueError):
            # Do not render upstream exceptions: their URLs may embed credentials.
            raise CatalogUnavailable("Provider catalogue unavailable") from None

    def list(
        self,
        *,
        dns_link: str,
        username: str,
        password: str,
        kind: CatalogKind,
    ) -> tuple[list[dict[str, str]], list[dict[str, str | None]]]:
        if not username or not password or not isinstance(kind, CatalogKind):
            raise CatalogUnavailable("Incomplete catalogue authorization")
        try:
            target = resolve_dns_link_target(dns_link, resolver=self._resolver)
        except (UnsafeOutboundURL, ValueError, RuntimeError):
            raise CatalogUnavailable("Provider destination denied") from None

        transport = (
            self._transport_factory(target)
            if self._transport_factory is not None
            else PinnedHTTPTransport(target, max_response_bytes=_MAX_JSON_BYTES)
        )
        categories_action, items_action, id_field = _ACTIONS[kind]
        credentials = {"username": username, "password": password}
        with httpx.Client(
            transport=transport,
            headers={
                "Accept": "application/json",
                "Accept-Encoding": "identity",
                "Connection": "close",
                "User-Agent": "Vivoapk/1.0",
            },
            timeout=httpx.Timeout(12),
            follow_redirects=False,
            trust_env=False,
        ) as client:
            categories = self._read(client, target.origin, credentials, categories_action)
            items = self._read(client, target.origin, credentials, items_action)
        return _parse_categories(categories), _parse_items(items, kind, id_field)



    def stream_items(
        self, *, dns_link: str, username: str, password: str, kind: CatalogKind,
        categories: dict[str, str],
        artwork_reference: Callable[[str, str, object], str | None],
    ) -> Iterator[dict[str, Any] | None]:
        """One global provider request; preserve the authorized category scope.

        A rejected row is signalled to the caller, so it cannot use a partly
        unrepresentable result for destructive reconciliation.
        """
        if not username or not password or not isinstance(kind, CatalogKind):
            raise CatalogUnavailable("Incomplete catalogue authorization")
        try:
            target = resolve_dns_link_target(dns_link, resolver=self._resolver)
        except (UnsafeOutboundURL, ValueError, RuntimeError):
            raise CatalogUnavailable("Provider destination denied") from None
        transport = (
            self._transport_factory(target) if self._transport_factory is not None
            else PinnedHTTPTransport(
                target, max_response_bytes=MAX_TRANSFER_BYTES, stream_catalogue=True
            )
        )
        _, action, id_field = _ACTIONS[kind]
        try:
            with httpx.Client(
                transport=transport,
                headers={
                    "Accept": "application/json",
                    "Accept-Encoding": "identity",
                    "Connection": "close",
                    "User-Agent": "Vivoapk/1.0",
                },
                timeout=httpx.Timeout(12),
                follow_redirects=False,
                trust_env=False,
            ) as client, client.stream(
                "GET", player_api_url(target.origin),
                params={"username": username, "password": password, "action": action},
            ) as response:
                if response.status_code != 200 or response.headers.get(
                    "content-encoding", "identity"
                ).lower() != "identity":
                    raise CatalogUnavailable("Provider catalogue unavailable")
                for raw in iter_json_array(response.iter_bytes(chunk_size=65536)):
                    category = _clean_id(raw.get("category_id"))
                    if category is None or category not in categories:
                        yield None
                        continue

                    def seal(asset: str, image: object, category_id: str = category) -> str | None:
                        return artwork_reference(category_id, asset, image)

                    rows = _parse_items([raw], kind, id_field, artwork_reference=seal)
                    if not rows:
                        yield None
                        continue
                    row: dict[str, Any] = dict(rows[0])
                    row["category_name"] = categories[category]
                    if kind is not CatalogKind.LIVE:
                        row.update(_native_details(raw))
                    yield row
        except (httpx.RequestError, ValueError, UnicodeError, RecursionError):
            raise CatalogUnavailable("Provider catalogue unavailable") from None


    def _read_one_action(
        self,
        *,
        dns_link: str,
        username: str,
        password: str,
        action: str,
        extra: dict[str, str] | None = None,
    ) -> Any:
        """Read exactly one provider action over a public-IP-pinned connection."""
        if not username or not password:
            raise CatalogUnavailable("Incomplete catalogue authorization")
        try:
            target = resolve_dns_link_target(dns_link, resolver=self._resolver)
        except (UnsafeOutboundURL, ValueError, RuntimeError):
            raise CatalogUnavailable("Provider destination denied") from None
        transport = (
            self._transport_factory(target)
            if self._transport_factory is not None
            else PinnedHTTPTransport(target, max_response_bytes=_MAX_JSON_BYTES)
        )
        with httpx.Client(
            transport=transport,
            headers={
                "Accept": "application/json",
                "Accept-Encoding": "identity",
                "Connection": "close",
                "User-Agent": "Vivoapk/1.0",
            },
            timeout=httpx.Timeout(12),
            follow_redirects=False,
            trust_env=False,
        ) as client:
            return self._read(
                client, target.origin, {"username": username, "password": password},
                action, extra=extra,
            )

    def list_categories(
        self, *, dns_link: str, username: str, password: str, kind: CatalogKind
    ) -> list[dict[str, str]]:
        """Fetch the light category index, not a giant all-items response."""
        if not isinstance(kind, CatalogKind):
            raise CatalogUnavailable("Invalid catalogue kind")
        action = _ACTIONS[kind][0]
        return _parse_categories(self._read_one_action(
            dns_link=dns_link, username=username, password=password, action=action,
        ))

    def list_category_items(
        self, *, dns_link: str, username: str, password: str,
        kind: CatalogKind, category_id: str,
        artwork_reference: Callable[[str, object], str | None] | None = None,
    ) -> list[dict[str, str | None]]:
        """Get only this category's items; strip any rows outside the category."""
        if not isinstance(kind, CatalogKind) or not isinstance(category_id, str) \
                or not _ID.fullmatch(category_id):
            raise CatalogUnavailable("Invalid category request")
        _, action, id_field = _ACTIONS[kind]
        raw = self._read_one_action(
            dns_link=dns_link, username=username, password=password,
            action=action, extra={"category_id": category_id},
        )
        if not isinstance(raw, list) or len(raw) > _MAX_ITEMS:
            raise CatalogUnavailable("Invalid provider items")
        scoped = [row for row in raw if isinstance(row, dict)
                  and _clean_id(row.get("category_id")) == category_id]
        return _parse_items(scoped, kind, id_field, artwork_reference=artwork_reference)

    def artwork(
        self, *, dns_link: str, username: str, password: str,
        kind: CatalogKind, category_id: str, asset_id: str, episode_id: str | None = None,
    ) -> tuple[bytes, str] | None:
        """Resolve an owner's provider item internally; never accept a caller URL.

        Artwork origins get the same public-address pinning as catalogues.
        Redirects, credentials in authority, non-images and large bodies fail closed.
        Upstream URLs (which may include private query fields) stay in RAM.
        """
        if not isinstance(kind, CatalogKind) or not _ID.fullmatch(category_id) \
                or not _ID.fullmatch(asset_id):
            raise CatalogUnavailable("Invalid artwork identity")
        if episode_id is not None and (kind is not CatalogKind.SERIES
                or not isinstance(episode_id, str) or not _ID.fullmatch(episode_id)):
            raise CatalogUnavailable("Invalid episode artwork identity")
        _, action, id_field = _ACTIONS[kind]
        raw = self._read_one_action(
            dns_link=dns_link, username=username, password=password,
            action=action, extra={"category_id": category_id},
        )
        if not isinstance(raw, list) or len(raw) > _MAX_ITEMS:
            raise CatalogUnavailable("Invalid artwork catalogue")
        rows = [r for r in raw if isinstance(r, dict)
                and _clean_id(r.get(id_field)) == asset_id
                and _clean_id(r.get("category_id")) == category_id]
        if len(rows) != 1:
            return None
        row = rows[0]
        url = row.get("stream_icon") if kind is CatalogKind.LIVE else row.get("cover") or row.get("stream_icon")
        if episode_id is not None:
            # The parent must belong to this account/category before requesting
            # its detail. Never search another show or accept an image URL.
            detail = self._detail_request(
                dns_link=dns_link, username=username, password=password,
                action="get_series_info", extra={"series_id": asset_id},
            )
            if not isinstance(detail, dict):
                raise CatalogUnavailable("Invalid episode artwork detail")
            groups = detail.get("episodes") or {}
            if not isinstance(groups, dict | list) or len(groups) > _MAX_ITEMS:
                raise CatalogUnavailable("Invalid episode artwork entries")
            batches = groups.values() if isinstance(groups, dict) else [groups]
            matching = []
            count = 0
            for batch in batches:
                if not isinstance(batch, list):
                    raise CatalogUnavailable("Invalid episode artwork entries")
                count += len(batch)
                if count > _MAX_ITEMS:
                    raise CatalogUnavailable("Too many episode artwork entries")
                matching.extend(item for item in batch if isinstance(item, dict)
                    and (_clean_id(item.get("id")) or _clean_id(item.get("episode_id"))) == episode_id)
            if len(matching) != 1:
                return None
            episode = matching[0]
            info = episode.get("info") if isinstance(episode.get("info"), dict) else {}
            url = (info.get("movie_image") or info.get("cover_big") or info.get("cover")
                   or episode.get("movie_image") or episode.get("thumbnail"))
        return self._fetch_artwork(url)

    def artwork_from_reference(self, url: str) -> tuple[bytes, str] | None:
        """Fetch a URL decrypted and authenticated by the private catalogue service."""
        return self._fetch_artwork(url)

    def _fetch_artwork(self, url: Any) -> tuple[bytes, str] | None:
        # Only provider metadata resolved above can supply this private value.
        if not isinstance(url, str) or not url or len(url) > 4096:
            return None
        try:
            parsed = urlsplit(url)
            if parsed.scheme not in ("http", "https") or not parsed.hostname \
                    or parsed.username is not None or parsed.password is not None \
                    or parsed.fragment or any(ord(c) < 32 for c in url):
                return None
            origin = urlunsplit((parsed.scheme, parsed.netloc, "", "", ""))
            target = resolve_dns_link_target(origin, resolver=self._resolver)
            transport = self._transport_factory(target) if self._transport_factory else \
                PinnedHTTPTransport(target, max_response_bytes=2 * 1024 * 1024)
            with httpx.Client(transport=transport, timeout=httpx.Timeout(8),
                              follow_redirects=False, trust_env=False,
                              headers={"Accept": "image/png,image/jpeg,image/webp",
                                       "Accept-Encoding": "identity"}) as client:
                response = client.get(url)
            data = response.content
            if response.status_code != 200 or not data or len(data) > 2 * 1024 * 1024:
                return None
            mime = ("image/png" if data.startswith(b"\x89PNG\r\n\x1a\n") else
                    "image/jpeg" if data.startswith(b"\xff\xd8\xff") else
                    "image/webp" if data.startswith(b"RIFF") and data[8:12] == b"WEBP" else None)
            return (data, mime) if mime else None
        except (httpx.RequestError, UnsafeOutboundURL, ValueError, RuntimeError):
            raise CatalogUnavailable("Artwork temporarily unavailable") from None

    def preview_live(
        self, *, dns_link: str, username: str, password: str
    ) -> tuple[list[dict[str, str]], list[dict[str, str | None]]]:
        """Fetch a bounded single-category live TV preview, never the full lineup."""
        if not username or not password:
            raise CatalogUnavailable("Incomplete catalogue authorization")
        try:
            target = resolve_dns_link_target(dns_link, resolver=self._resolver)
        except (UnsafeOutboundURL, ValueError, RuntimeError):
            raise CatalogUnavailable("Provider destination denied") from None
        transport = (
            self._transport_factory(target) if self._transport_factory is not None
            else PinnedHTTPTransport(target, max_response_bytes=_MAX_JSON_BYTES)
        )
        credentials = {"username": username, "password": password}
        with httpx.Client(
            transport=transport,
            headers={
                "Accept": "application/json",
                "Accept-Encoding": "identity",
                "Connection": "close",
                "User-Agent": "Vivoapk/1.0",
            },
            timeout=httpx.Timeout(12),
            follow_redirects=False,
            trust_env=False,
        ) as client:
            categories = _parse_categories(self._read(
                client, target.origin, credentials, "get_live_categories",
            ))
            if not categories:
                return [], []
            # Server order begins with event-only categories in this account.
            # Prefer EU | PORTUGAL GERAL even when it appears far beyond the
            # first six, but never query more than six categories in total.
            ranked_categories = sorted(
                categories,
                key=lambda category: _preview_category_rank(category["name"]),
            )
            queried = 0
            for category in ranked_categories:
                if _preview_is_information(category["name"]):
                    continue
                if queried >= _PREVIEW_MAX_CATEGORY_QUERIES:
                    break
                queried += 1
                items = _parse_items(self._read(
                    client, target.origin, credentials, "get_live_streams",
                    extra={"category_id": category["id"]},
                ), CatalogKind.LIVE, "stream_id")
                playable_candidates = [
                    item for item in items
                    if item["category_id"] in (category["id"], None)
                    and not _preview_is_event_or_separator(item["title"])
                ]
                if playable_candidates:
                    playable_candidates.sort(
                        key=lambda item: _preview_channel_rank(item["title"])
                    )
                    selected: list[dict[str, str | None]] = []
                    seen_stations: set[int] = set()
                    for item in playable_candidates:
                        station = _preview_channel_rank(item["title"])
                        if station < 5 and station in seen_stations:
                            continue
                        if station < 5:
                            seen_stations.add(station)
                        selected.append(item)
                        if len(selected) == 5:
                            break
                    return [category], selected
        return [], []

    def _detail_request(
        self,
        *,
        dns_link: str,
        username: str,
        password: str,
        action: str,
        extra: dict[str, str],
    ) -> Any:
        """Fetch one bounded provider response without a URL supplied by the caller."""
        if not username or not password:
            raise CatalogUnavailable("Incomplete catalogue authorization")
        try:
            target = resolve_dns_link_target(dns_link, resolver=self._resolver)
        except (UnsafeOutboundURL, ValueError, RuntimeError):
            raise CatalogUnavailable("Provider destination denied") from None
        transport = (
            self._transport_factory(target)
            if self._transport_factory is not None
            else PinnedHTTPTransport(target, max_response_bytes=_MAX_JSON_BYTES)
        )
        with httpx.Client(
            transport=transport,
            headers={
                "Accept": "application/json",
                "Accept-Encoding": "identity",
                "Connection": "close",
                "User-Agent": "Vivoapk/1.0",
            },
            timeout=httpx.Timeout(12),
            follow_redirects=False,
            trust_env=False,
        ) as client:
            return self._read(
                client,
                target.origin,
                {"username": username, "password": password},
                action,
                extra=extra,
            )

    def details(self, *, dns_link: str, username: str, password: str,
                kind: CatalogKind, asset_id: str) -> dict[str, Any]:
        if kind not in (CatalogKind.VOD, CatalogKind.SERIES) or _clean_id(asset_id) != asset_id:
            raise CatalogUnavailable("Invalid metadata identity")
        payload = self._detail_request(
            dns_link=dns_link, username=username, password=password,
            action="get_vod_info" if kind is CatalogKind.VOD else "get_series_info",
            extra={"vod_id" if kind is CatalogKind.VOD else "series_id": asset_id},
        )
        if not isinstance(payload, dict):
            raise CatalogUnavailable("Invalid metadata response")
        info = payload.get("info")
        if not isinstance(info, dict):
            info = {}
        return _native_details(info)

    def series_detail(
        self, *, dns_link: str, username: str, password: str, series_id: str,
        artwork_reference: Callable[[str, object], str | None] | None = None,
    ) -> dict[str, Any]:
        """A series is authorized by the caller's upstream list before this method."""
        if _clean_id(series_id) != series_id:
            raise CatalogUnavailable("Invalid series identifier")
        payload = self._detail_request(
            dns_link=dns_link, username=username, password=password,
            action="get_series_info", extra={"series_id": series_id},
        )
        if not isinstance(payload, dict) or not any(
            key in payload for key in ("info", "seasons", "episodes")
        ):
            raise CatalogUnavailable("Invalid series detail response")
        info = payload.get("info") if isinstance(payload.get("info"), dict) else {}
        seasons_data = payload.get("seasons") or []
        episodes_data = payload.get("episodes") or {}
        if not isinstance(seasons_data, list) or not isinstance(episodes_data, dict | list):
            raise CatalogUnavailable("Invalid series detail structure")
        if len(seasons_data) > _MAX_ITEMS or len(episodes_data) > _MAX_ITEMS:
            raise CatalogUnavailable("Series detail too large")
        seasons: list[dict[str, str]] = []
        known: set[str] = set()
        for item in seasons_data:
            if not isinstance(item, dict):
                continue
            season_id = _clean_id(item.get("season_number")) or _clean_id(item.get("id"))
            if season_id is None or season_id in known:
                continue
            title = _clean_title(item.get("name")) or ("Temporada " + season_id)
            seasons.append({"id": season_id, "title": title})
            known.add(season_id)
        rows = (
            [(str(season), ep) for season, episodes in episodes_data.items()
             if isinstance(episodes, list) for ep in episodes]
            if isinstance(episodes_data, dict)
            else [("", ep) for ep in episodes_data]
        )
        if len(rows) > _MAX_ITEMS:
            raise CatalogUnavailable("Too many episodes")
        episodes: list[dict[str, str | None]] = []
        seen: set[str] = set()
        for grouped_season, item in rows:
            if not isinstance(item, dict):
                continue
            episode_id = _clean_id(item.get("id")) or _clean_id(item.get("episode_id"))
            season_id = (
                _clean_id(grouped_season) or _clean_id(item.get("season"))
                or _clean_id(item.get("season_number"))
            )
            if episode_id is None or season_id is None or episode_id in seen:
                continue
            number = _clean_id(item.get("episode_num")) or _clean_id(item.get("episode_number"))
            title = (
                _clean_title(item.get("title")) or _clean_title(item.get("name"))
                or (("Episódio " + number) if number is not None else "Episódio")
            )
            extension = item.get("container_extension")
            if not isinstance(extension, str) or not _EXTENSION.fullmatch(extension):
                extension = None
            row = {
                "id": episode_id, "season_id": season_id,
                "episode_number": number, "title": title,
                "container_extension": extension,
            }
            if artwork_reference is not None:
                ep_info = item.get("info") if isinstance(item.get("info"), dict) else {}
                image = (ep_info.get("movie_image") or ep_info.get("cover_big")
                         or ep_info.get("cover") or item.get("movie_image")
                         or item.get("thumbnail"))
                reference = artwork_reference(episode_id, image)
                if reference is not None:
                    row["artwork_ref"] = reference
            episodes.append(row)
            seen.add(episode_id)
            if season_id not in known:
                seasons.append({"id": season_id, "title": "Temporada " + season_id})
                known.add(season_id)
        return {
            "series_id": series_id,
            "title": _clean_title(info.get("name")),
            "seasons": seasons,
            "episodes": episodes,
        }

    def short_epg(
        self, *, dns_link: str, username: str, password: str,
        stream_id: str, limit: int
    ) -> dict[str, Any]:
        """Return only a bounded display guide; no URLs or identity fields."""
        if _clean_id(stream_id) != stream_id or not 1 <= limit <= 20:
            raise CatalogUnavailable("Invalid EPG parameters")
        payload = self._detail_request(
            dns_link=dns_link, username=username, password=password,
            action="get_short_epg", extra={"stream_id": stream_id, "limit": str(limit)},
        )
        if not isinstance(payload, dict) or "epg_listings" not in payload:
            raise CatalogUnavailable("Invalid EPG response")
        raw = payload["epg_listings"]
        if raw is None:
            raw = []
        if not isinstance(raw, list) or len(raw) > 100:
            raise CatalogUnavailable("Invalid EPG items")
        result: list[dict[str, str | int | None]] = []
        for item in raw[:limit]:
            if not isinstance(item, dict):
                continue
            title = _epg_title(item.get("title"))
            if title is None:
                continue
            # Timestamps are numeric seconds; never place arbitrary upstream
            # values or links in the response.
            def seconds(value: Any) -> int | None:
                if isinstance(value, bool) or not isinstance(value, int | str):
                    return None
                try:
                    n = int(value)
                except ValueError:
                    return None
                return n if 0 < n < 20000000000 else None

            result.append({
                "title": title,
                "start_timestamp": seconds(item.get("start_timestamp")),
                "end_timestamp": seconds(item.get("stop_timestamp"))
                or seconds(item.get("end_timestamp")),
            })
        return {"stream_id": stream_id, "programmes": result}
