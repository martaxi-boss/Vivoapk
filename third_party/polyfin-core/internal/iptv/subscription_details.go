package iptv

import (
	"context"
	"errors"
	"maps"
	"slices"

	"github.com/jackc/pgx/v5"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/addons"
	"github.com/moodiness/polyfin/internal/secrets"
)

var errDetailArtworkUnsealed = errors.New("commercial artwork could not be sealed")

type artworkSealer func(string) (string, error)

// Reuse the native key; do not silently write a private address in clear
// if the key is unavailable.
func (s *Service) sealPrivateArtwork(value string) (string, error) {
	if value == "" {
		return "", nil
	}
	encoded := s.addons.SealGuide(value)
	if encoded == value || !secrets.Sealed(encoded) {
		return "", errDetailArtworkUnsealed
	}
	return encoded, nil
}

func (s *Service) openTitleArtwork(source accounts.ID, t *Title) {
	if !addons.SubscriptionSourceID(source) {
		return
	}
	t.Poster = s.addons.OpenAddress(t.Poster)
	t.Listing.Background = s.addons.OpenAddress(t.Listing.Background)
	t.Listing.Trailer = s.addons.OpenAddress(t.Listing.Trailer)
}

// Seal URL-bearing detail fields using the existing native key. The stored
// copy keeps the original JSON structure, episode identifiers and numbers.
// Only the decoded, in-memory copy returned by the native provider carries
// image addresses. No new table, key, cache or image service is introduced.
func (s *Service) sealDetailArtwork(d *details) (*details, error) {
	if d == nil {
		return nil, errDetailArtworkUnsealed
	}
	stored := *d
	stored.Seasons = maps.Clone(d.Seasons)
	stored.Episodes = slices.Clone(d.Episodes)
	var err error
	for _, value := range []*string{&stored.Poster, &stored.Background, &stored.Trailer} {
		if *value, err = s.sealPrivateArtwork(*value); err != nil {
			return nil, err
		}
	}
	for season, value := range stored.Seasons {
		if stored.Seasons[season], err = s.sealPrivateArtwork(value); err != nil {
			return nil, err
		}
	}
	for i := range stored.Episodes {
		if stored.Episodes[i].Thumbnail, err = s.sealPrivateArtwork(stored.Episodes[i].Thumbnail); err != nil {
			return nil, err
		}
	}
	return &stored, nil
}

// Open only a freshly decoded private row, before it becomes shared by the
// native description cache. Legacy plain values are readable; new private
// writes always require sealing. An unreadable sealed value is empty.
func (s *Service) openDetailArtwork(d *details) {
	if d == nil {
		return
	}
	for _, value := range []*string{&d.Poster, &d.Background, &d.Trailer} {
		*value = s.addons.OpenAddress(*value)
	}
	for season, value := range d.Seasons {
		d.Seasons[season] = s.addons.OpenAddress(value)
	}
	for i := range d.Episodes {
		d.Episodes[i].Thumbnail = s.addons.OpenAddress(d.Episodes[i].Thumbnail)
	}
}

// Capture the exact authorized generation before starting a provider detail
// request. A renewal must not join an older generation's singleflight.
func (s *Service) commercialDetailEpoch(ctx context.Context, source accounts.ID) (int64, error) {
	var epoch int64
	err := s.db.QueryRow(ctx, `SELECT u.subscription_epoch FROM addons a JOIN users u ON u.id=a.owner_id
		WHERE a.id=$1 AND a.kind='xtream' AND a.enabled AND u.provider_only AND u.provider_issuer=$2
		AND NOT u.is_administrator AND NOT u.is_disabled AND u.max_playbacks>0
		AND (u.ends_at IS NULL OR u.ends_at>clock_timestamp())`, source, accounts.MegaOTTIssuer).Scan(&epoch)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, errPublicationRevoked
	}
	return epoch, err
}

// No owner lock is held during the provider download. Publication follows
// the source -> owner order and checks both the original authorization and
// the current listing version so stale work cannot repopulate deleted titles.
func (s *Service) publishCommercialDetails(ctx context.Context, source accounts.ID, t storedTitle, epoch int64, stored *details) error {
	return pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		var owner accounts.ID
		err := tx.QueryRow(ctx, `SELECT owner_id FROM addons WHERE id=$1 AND kind='xtream'
			AND enabled AND owner_id IS NOT NULL FOR SHARE`, source).Scan(&owner)
		if errors.Is(err, pgx.ErrNoRows) {
			return errPublicationRevoked
		}
		if err != nil {
			return err
		}
		var active bool
		err = tx.QueryRow(ctx, `SELECT NOT is_disabled AND max_playbacks>0
			AND (ends_at IS NULL OR ends_at>clock_timestamp()) FROM users
			WHERE id=$1 AND provider_only AND provider_issuer=$2 AND subscription_epoch=$3
			AND NOT is_administrator FOR SHARE`, owner, accounts.MegaOTTIssuer, epoch).Scan(&active)
		if errors.Is(err, pgx.ErrNoRows) || (err == nil && !active) {
			return errPublicationRevoked
		}
		if err != nil {
			return err
		}
		var present bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM vivoapk_iptv_titles
			WHERE addon_id=$1 AND type=$2 AND key=$3 AND version=$4)`, source, t.Type, t.Key, t.Version).Scan(&present); err != nil {
			return err
		}
		if !present {
			return errPublicationRevoked
		}
		_, err = tx.Exec(ctx, `INSERT INTO iptv_details (addon_id, type, key, version, fetched_at, details)
			VALUES ($1, $2, $3, $4, $5, $6)
			ON CONFLICT (addon_id, type, key) DO UPDATE SET version=excluded.version,
			fetched_at=excluded.fetched_at, details=excluded.details`, source, t.Type, t.Key, t.Version, s.now(), stored)
		return err
	})
}
