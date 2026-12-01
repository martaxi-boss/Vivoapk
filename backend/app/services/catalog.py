"""Per-session, fail-closed catalogue authorization.

A signed, short-lived VivoAPK session identifies exactly one subscription mapping.
Every catalogue request rechecks Mega OTT ownership, entitlement and Xtream status.
Only sanitized display metadata is returned: never stream URLs or provider secrets.
"""

from __future__ import annotations

import json
import logging
import re
from collections.abc import Callable, Iterator
from datetime import UTC, datetime
from types import SimpleNamespace

import jwt
from pydantic import SecretStr
from sqlalchemy.orm import Session

from app.auth_rate_limit import charge_auth_attempt
from app.clients.catalog import CatalogUnavailable, XtreamCatalogClient
from app.clients.mega import MegaClientError, MegaOTTClient
from app.clients.xtream import XtreamClient, XtreamError
from app.config import Settings
from app.models import SubscriptionMapping
from app.schemas import (
    CatalogDetailsResponse,
    CatalogKind,
    CatalogListResponse,
    ClientPlatform,
    EpgResponse,
    SeriesDetailResponse,
)
from app.services.artwork_reference import ArtworkReference
from app.services.media_origin import AuthorizedMediaOrigin, MediaAsset
from app.services.provider_dns import ProviderDNSUnavailable, select_provider_dns
from app.services.provider_live import ProviderLiveLocatorCache, lookup_provider_ts_source

_SUB = re.compile(r"^mapping:([1-9][0-9]{0,18})$")
_LOG = logging.getLogger(__name__)


class CatalogDenied(RuntimeError):
    """No valid and currently authorized subscription corresponds to this request."""


def mapping_id_for_token(token: str, settings: Settings) -> int:
    if not token or len(token) > 4096:
        raise CatalogDenied("Invalid session")
    try:
        claims = jwt.decode(
            token,
            settings.session_signing_key.get_secret_value(),
            algorithms=["HS256"],
            issuer="vivoapk",
            options={"require": ["sub", "iat", "exp", "iss"]},
            leeway=0,
        )
    except jwt.InvalidTokenError:
        raise CatalogDenied("Invalid session") from None
    match = _SUB.fullmatch(str(claims.get("sub", "")))
    if match is None:
        raise CatalogDenied("Invalid session")
    return int(match.group(1))


def _expired(value: datetime | None) -> bool:
    if value is None:
        return False
    if value.tzinfo is None or value.utcoffset() is None:
        # The legacy local mapping may have been imported as naive UTC.
        value = value.replace(tzinfo=UTC)
    return value <= datetime.now(UTC)


class CatalogService:
    def __init__(
        self,
        db: Session,
        settings: Settings,
        *,
        mega_client_factory: Callable[[], MegaOTTClient],
        xtream_client_factory: Callable[[], XtreamClient],
        catalog_client_factory: Callable[[], XtreamCatalogClient],
        provider_locator_cache: ProviderLiveLocatorCache | None = None,
    ) -> None:
        self._db = db
        self._settings = settings
        self._mega_client_factory = mega_client_factory
        self._xtream_client_factory = xtream_client_factory
        self._catalog_client_factory = catalog_client_factory
        self._provider_locator_cache = provider_locator_cache

    def _authorize(
        self, *, token: str, platform: ClientPlatform, required_live_format: str | None = None,
    ) -> tuple[str, str, str]:
        return self._authorize_mapping(
            mapping_id=mapping_id_for_token(token, self._settings), platform=platform,
            required_live_format=required_live_format,
        )

    def _authorize_mapping(
        self, *, mapping_id: int, platform: ClientPlatform, required_live_format: str | None = None,
    ) -> tuple[str, str, str]:
        # Only trusted in-process callers that have already authenticated a
        # signed catalogue token or an exact private media grant may call this.
        # No route accepts a mapping ID supplied by a client.
        mapping = self._db.get(SubscriptionMapping, mapping_id)
        if mapping is None or _expired(mapping.expiring_at):
            raise CatalogDenied("Subscription unavailable")

        # Existing, cross-worker admission budget; no passwords or usernames logged.
        charge_auth_attempt(self._db, self._settings, mapping.username, purpose="catalog")

        mega = self._mega_client_factory()
        try:
            try:
                subscription = mega.get_subscription(mapping.mega_subscription_id)
            except MegaClientError:
                raise CatalogUnavailable("Mega account lookup failed") from None
        finally:
            close = getattr(mega, "close", None)
            if callable(close):
                close()

        if (subscription.id != mapping.mega_subscription_id
                or subscription.username != mapping.username
                or _expired(subscription.expiring_at)):
            raise CatalogDenied("Subscription unavailable")
        # Password is obtained from the private provider API *in memory only*,
        # not saved in Jellyfin, PostgreSQL, responses or job artifacts.
        secret = subscription.password
        password = secret.get_secret_value() if secret is not None else ""
        if not password:
            raise CatalogUnavailable("Provider cannot authorize catalogue access")
        try:
            origin = select_provider_dns(
                SimpleNamespace(
                    dns_link=subscription.dns_link,
                    dns_link_samsung_lg=subscription.dns_link_for_samsung_lg,
                ),
                platform,
            )
        except ProviderDNSUnavailable:
            raise CatalogUnavailable("Provider DNS unavailable") from None

        xtream = self._xtream_client_factory()
        try:
            try:
                status = xtream.authenticate(
                    dns_link=origin, username=mapping.username, password=password
                )
            except XtreamError:
                raise CatalogUnavailable("Provider authentication unavailable") from None
        finally:
            close = getattr(xtream, "close", None)
            if callable(close):
                close()

        if status.code != "SUCCESS" or _expired(status.account_expires_at):
            raise CatalogDenied("Subscription unavailable")

        if required_live_format is not None:
            # This is a format precondition, not proof that a media request is
            # authorized. Unknown metadata never authorizes a new format.
            formats = status.allowed_output_formats
            if formats is None:
                _LOG.warning("private_live_format_metadata_unavailable")
                raise CatalogUnavailable("Authorized live format unconfirmed")
            if required_live_format not in formats:
                _LOG.warning("private_live_format_not_advertised")
                raise CatalogDenied("Required live format not advertised")

        return origin, mapping.username, password

    def authorize_media_origin(
        self, *, token: str, asset: MediaAsset, platform: ClientPlatform,
        live_format: str = "m3u8",
    ) -> AuthorizedMediaOrigin:
        """Internal-only: authorize a specific asset, never accept a caller URL."""
        if live_format not in {"m3u8", "ts"}:
            raise CatalogDenied("Unsupported live input contract")
        required_live_format = live_format if asset.kind is CatalogKind.LIVE else None
        origin, username, password = self._authorize(
            token=token, platform=platform, required_live_format=required_live_format,
        )
        entries = self._authorized_category_items(
            origin=origin, username=username, password=password,
            kind=asset.kind, category_id=asset.category_id,
        )
        if asset.kind is CatalogKind.SERIES:
            if not any(entry["id"] == asset.series_id for entry in entries):
                raise CatalogDenied("Series not authorized")
            detail = SeriesDetailResponse.model_validate(
                self._catalog_client_factory().series_detail(
                    dns_link=origin, username=username, password=password,
                    series_id=asset.series_id,
                )
            )
            if detail.series_id != asset.series_id:
                raise CatalogDenied("Series identity does not match")
            matches = [e.container_extension for e in detail.episodes if e.id == asset.asset_id]
        else:
            matches = [e["container_extension"] for e in entries if e["id"] == asset.asset_id]
        if len(matches) != 1:
            raise CatalogDenied("Media not authorized")
        extension = required_live_format if asset.kind is CatalogKind.LIVE else matches[0]
        try:
            source = AuthorizedMediaOrigin(
                asset=asset, origin=origin, username=username, password=SecretStr(password),
                extension=extension,
            )
            if (asset.kind is CatalogKind.LIVE
                    and self._settings.private_live_use_provider_playlist):
                return lookup_provider_ts_source(
                    source, allow_authorized_http=self._settings.private_media_allow_authorized_http,
                    **({"locator_cache": self._provider_locator_cache}
                       if self._provider_locator_cache is not None else {}),
                )
            return source
        except ValueError:
            raise CatalogUnavailable("Authorized media format unavailable") from None

    def list(self, *, token: str, kind: CatalogKind, platform: ClientPlatform) -> CatalogListResponse:
        origin, username, password = self._authorize(token=token, platform=platform)
        catalogue = self._catalog_client_factory()
        categories, items = catalogue.list(
            dns_link=origin, username=username, password=password, kind=kind
        )
        return CatalogListResponse(kind=kind, categories=categories, items=items)

    def native_stream(self, *, token: str, kind: CatalogKind, platform: ClientPlatform) -> Iterator[bytes]:
        # Authorize before opening the response. No user-supplied URLs,
        # additional persistent index or relaxation of the existing checks.
        origin, username, password = self._authorize(token=token, platform=platform)
        catalogue = self._catalog_client_factory()
        categories = catalogue.list_categories(
            dns_link=origin, username=username, password=password, kind=kind,
        )
        names = {row["id"]: row["name"] for row in categories}
        mapping = mapping_id_for_token(token, self._settings)
        cipher = ArtworkReference(self._settings.session_signing_key.get_secret_value())

        def seal(category: str, asset: str, image: object) -> str | None:
            scope = (mapping, platform.value, origin, username, password, kind.value,
                     category, asset, None)
            return cipher.seal(image, scope)

        def encode(row: dict) -> bytes:
            return json.dumps(row, ensure_ascii=True, separators=(",", ":")).encode("utf-8")

        def transfer() -> Iterator[bytes]:
            count = 0
            rejected = 0
            yield b"[" + encode({"kind": kind.value, "categories": categories})
            rows = catalogue.stream_items(
                dns_link=origin, username=username, password=password, kind=kind,
                categories=names, artwork_reference=seal,
            )
            try:
                for row in rows:
                    if row is None:
                        rejected += 1
                        continue
                    count += 1
                    yield b"," + encode(row)
            except CatalogUnavailable:
                # A clean HTTP status is not a completion signal. Close the
                # envelope without a commit marker; the receiver must preserve
                # its old index and retry the failed root.
                yield b"]"
                return
            finally:
                rows.close()
            yield b"," + encode({"complete": True, "count": count, "rejected": rejected}) + b"]"

        return transfer()

    def categories(
        self, *, token: str, kind: CatalogKind, platform: ClientPlatform
    ) -> CatalogListResponse:
        origin, username, password = self._authorize(token=token, platform=platform)
        categories = self._catalog_client_factory().list_categories(
            dns_link=origin, username=username, password=password, kind=kind,
        )
        return CatalogListResponse(kind=kind, categories=categories, items=[])

    def _artwork_reference(self, token: str, platform: ClientPlatform, origin: str,
                           username: str, password: str, kind: CatalogKind, category_id: str):
        mapping = mapping_id_for_token(token, self._settings)
        cipher = ArtworkReference(self._settings.session_signing_key.get_secret_value())
        # Credentials enter only the authenticated associated data in memory.
        # A rotated provider password invalidates previously issued references.
        scope = (mapping, platform.value, origin, username, password, kind.value, category_id)
        return cipher, scope

    def category_items(
        self, *, token: str, kind: CatalogKind,
        category_id: str, platform: ClientPlatform, include_artwork: bool = False,
    ) -> CatalogListResponse:
        origin, username, password = self._authorize(token=token, platform=platform)
        reference = None
        if include_artwork:
            cipher, scope = self._artwork_reference(
                token, platform, origin, username, password, kind, category_id,
            )
            def reference(asset: str, image: object) -> str | None:
                return cipher.seal(image, (*scope, asset, None))
        items = self._authorized_category_items(
            origin=origin, username=username, password=password,
            kind=kind, category_id=category_id, artwork_reference=reference,
        )
        return CatalogListResponse(kind=kind, categories=[], items=items)

    def _authorized_category_items(
        self, *, origin: str, username: str, password: str,
        kind: CatalogKind, category_id: str,
        artwork_reference: Callable[[str, object], str | None] | None = None,
    ) -> list[dict[str, str | None]]:
        catalogue = self._catalog_client_factory()
        categories = catalogue.list_categories(
            dns_link=origin, username=username, password=password, kind=kind,
        )
        # Check both the owner's current category and each stream's category.
        if not any(category["id"] == category_id for category in categories):
            raise CatalogDenied("Category not authorized for subscription")
        items = catalogue.list_category_items(
            dns_link=origin, username=username, password=password,
            kind=kind, category_id=category_id,
            **({"artwork_reference": artwork_reference} if artwork_reference is not None else {}),
        )
        return [entry for entry in items if entry["category_id"] == category_id]

    def live_preview(self, *, token: str, platform: ClientPlatform) -> CatalogListResponse:
        origin, username, password = self._authorize(token=token, platform=platform)
        catalogue = self._catalog_client_factory()
        categories, items = catalogue.preview_live(
            dns_link=origin, username=username, password=password,
        )
        return CatalogListResponse(
            kind=CatalogKind.LIVE, categories=categories, items=items,
        )

    def series_detail(
        self, *, token: str, platform: ClientPlatform,
        category_id: str, series_id: str, include_artwork: bool = False,
    ) -> SeriesDetailResponse:
        origin, username, password = self._authorize(token=token, platform=platform)
        entries = self._authorized_category_items(
            origin=origin, username=username, password=password,
            kind=CatalogKind.SERIES, category_id=category_id,
        )
        if not any(entry["id"] == series_id for entry in entries):
            raise CatalogDenied("Series not available for this subscription")
        reference = None
        if include_artwork:
            cipher, scope = self._artwork_reference(
                token, platform, origin, username, password, CatalogKind.SERIES, category_id,
            )
            def reference(episode: str, image: object) -> str | None:
                return cipher.seal(image, (*scope, series_id, episode))
        payload = self._catalog_client_factory().series_detail(
            dns_link=origin, username=username, password=password, series_id=series_id,
            **({"artwork_reference": reference} if reference is not None else {}),
        )
        return SeriesDetailResponse.model_validate(payload)

    def details(self, *, token: str, kind: CatalogKind, platform: ClientPlatform,
                category_id: str, asset_id: str) -> CatalogDetailsResponse:
        origin, username, password = self._authorize(token=token, platform=platform)
        if kind not in (CatalogKind.VOD, CatalogKind.SERIES):
            raise CatalogDenied("Metadata kind unavailable")
        entries = self._authorized_category_items(
            origin=origin, username=username, password=password, kind=kind, category_id=category_id,
        )
        if not any(entry["id"] == asset_id for entry in entries):
            raise CatalogDenied("Metadata not available for this subscription")
        payload = self._catalog_client_factory().details(
            dns_link=origin, username=username, password=password, kind=kind, asset_id=asset_id,
        )
        return CatalogDetailsResponse.model_validate(payload)

    def artwork(
        self, *, token: str, kind: CatalogKind, platform: ClientPlatform,
        category_id: str, asset_id: str, episode_id: str | None = None,
        artwork_ref: str | None = None,
    ) -> tuple[bytes, str] | None:
        if episode_id is not None and kind is not CatalogKind.SERIES:
            raise CatalogDenied("Episode artwork requires a series")
        origin, username, password = self._authorize(token=token, platform=platform)
        if artwork_ref is not None:
            # Fresh entitlement + exact account, platform, origin and item.
            # Only a previously authorized snapshot can mint a reference.
            cipher, scope = self._artwork_reference(
                token, platform, origin, username, password, kind, category_id,
            )
            url = cipher.open(artwork_ref, (*scope, asset_id, episode_id))
            if url is None:
                raise CatalogDenied("Artwork reference unavailable")
            return self._catalog_client_factory().artwork_from_reference(url)
        entries = self._authorized_category_items(
            origin=origin, username=username, password=password,
            kind=kind, category_id=category_id,
        )
        if not any(entry["id"] == asset_id for entry in entries):
            raise CatalogDenied("Artwork not available for this subscription")
        return self._catalog_client_factory().artwork(
            dns_link=origin, username=username, password=password, kind=kind,
            category_id=category_id, asset_id=asset_id,
            **({"episode_id": episode_id} if episode_id is not None else {}),
        )

    def short_epg(
        self, *, token: str, platform: ClientPlatform,
        category_id: str, stream_id: str, limit: int
    ) -> EpgResponse:
        origin, username, password = self._authorize(token=token, platform=platform)
        entries = self._authorized_category_items(
            origin=origin, username=username, password=password,
            kind=CatalogKind.LIVE, category_id=category_id,
        )
        if not any(entry["id"] == stream_id for entry in entries):
            raise CatalogDenied("Channel not available for this subscription")
        payload = self._catalog_client_factory().short_epg(
            dns_link=origin, username=username, password=password,
            stream_id=stream_id, limit=limit
        )
        return EpgResponse.model_validate(payload)


