package iptv

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/database/unsynced"
	"github.com/moodiness/polyfin/internal/stremio"
)

// Describing titles with the metadata addons without opening them.
//
// A source that enriches its titles (Options.Enrichment) describes a
// movie or series with the metadata addons once it is opened, and names
// it after them while it names its titles so (see titlenames.go). The
// library also describes them in the background (see package library,
// titledescriptions.go): those whose list, or whose group, gives a TMDB or
// IMDb id, as an administrator asks, or after each successful download
// while Options.DescribeAfterDownload is on. The source keeps how each
// title went (iptv_title_descriptions), under the title's key, a group's
// under its leader's, with the identifiers the provider's list gave the
// title, as names are kept: described, not found by any addon, or failed,
// with when a title not described is tried again. A title not found as no
// addon serves its identifiers is due again once the addons that may
// describe titles change (metadata_addon_changes, see migration 0298). A
// title is pending, to
// be described, while it has no such row, or is due again; or while the
// source names its titles and its row was written while it did not, so
// that turning names on names the titles already described. The rows go
// with their titles, or once their titles have other identifiers (see
// forgetGoneLearned): a title the list gives another id is described
// again. What an administrator asked for is kept
// (iptv_description_requests), so that it goes on after a restart.

// The outcomes of describing a title (see RecordDescription).
// DescriptionUnserved is not found as no addon serves the title's
// identifiers: it is kept as not found by RecordUnserved, due again once
// the addons change.
const (
	DescriptionDescribed = "described"
	DescriptionNotFound  = "not_found"
	DescriptionUnserved  = "unserved"
	DescriptionFailed    = "failed"
)

// descriptionRetries are the waits before a title whose description
// failed is tried again, by its failures in a row, the last one for any
// further failure; notFoundRetry is the wait before a title no addon
// described is tried again.
var descriptionRetries = []time.Duration{time.Hour, 6 * time.Hour, 24 * time.Hour, 7 * 24 * time.Hour}

const notFoundRetry = 30 * 24 * time.Hour

// describedJoin joins, for t of source i, the group g it is the face of
// (see groupOfFace) and, as d, how describing it went, under its group's
// leader's key or its own.
const describedJoin = groupOfFace + `
	LEFT JOIN iptv_title_descriptions d ON d.addon_id = t.addon_id AND d.type = t.type AND d.key = coalesce(g.leader, t.key)`

// withID selects, for t, the titles whose list gives a TMDB or IMDb id.
const withID = `(t.tmdb <> '' OR t.imdb <> '')`

// settled selects, for d of a title of source i, at $2, a title that
// needs no description now: described while the source named its titles
// as it does now, or not described and not due yet, a title no addon
// served only while the addons did not change since. It is NULL for a
// title of no row.
const settled = `(d.outcome = 'described' AND (d.named OR NOT (i.enrichment AND i.metadata_names))
	OR d.outcome <> 'described' AND d.next_try_at > $2
		AND (d.unserved_generation IS NULL OR d.unserved_generation >= (SELECT generation FROM metadata_addon_changes)))`

// pending selects, for t of describedJoin, the titles to describe at $2:
// of a source that enriches its titles, with a TMDB or IMDb id, not
// settled.
const pending = `i.enrichment AND ` + withID + ` AND NOT coalesce(` + settled + `, false)`

// ListedIDs are the TMDB and IMDb identifiers a source's list gives a
// title, or the TMDB id of the group it leads: what its learned name and
// how describing it went are kept with (see forgetGoneLearned).
type ListedIDs struct {
	TMDB, IMDb string
}

// PendingTitle is a movie or series of a source to describe: Meta is the
// title, or the group of titles under its leader's identifier, as
// catalogs list it, from its list data; Listed are the identifiers its
// name and outcome are kept with. added, typ and key place it in
// PendingTitles' order.
type PendingTitle struct {
	Meta   stremio.Meta
	Listed ListedIDs

	added    *time.Time
	typ, key string
}

// pendingSelect lists the titles of source $1 pending at $2 with the
// identifiers of describedJoin's titles, or of the leader (lt) of the
// group a title is the face of.
const pendingSelect = `SELECT ` + titleColumns + `, g.leader, coalesce(lt.tmdb, g.tmdb, t.tmdb),
	coalesce(lt.imdb, CASE WHEN g.leader IS NULL THEN t.imdb ELSE '' END)
	FROM vivoapk_iptv_titles t JOIN iptv_sources i ON i.addon_id = t.addon_id` + describedJoin + `
	LEFT JOIN vivoapk_iptv_titles lt ON lt.addon_id = t.addon_id AND lt.type = t.type AND lt.key = g.leader
	WHERE t.addon_id = $1 AND ` + shownTitle + ` AND ` + notGroupedAway + ` AND ` + pending

// pendingOrder orders pendingSelect, the latest added first, then by key,
// at most $3: keys stay as a download moves the titles in the list.
const pendingOrder = ` ORDER BY coalesce(t.added, '-infinity') DESC, t.type, t.key LIMIT $3`

// PendingTitles lists, at most limit at a time, the movies and series of
// a source to describe with the metadata addons now, the latest added
// first: those after after, the last of the previous ones, or the first
// ones when after is nil. A title that becomes pending before after, as
// its list gives it other identifiers, is listed from the start again; a
// download that moves or removes titles leaves the others in their place.
func (s *Service) PendingTitles(ctx context.Context, source accounts.ID, after *PendingTitle, limit int) ([]PendingTitle, error) {
	query, args := pendingSelect+pendingOrder, []any{source, s.now(), limit}
	if after != nil {
		query = pendingSelect + ` AND (coalesce(t.added, '-infinity') < coalesce($4::timestamptz, '-infinity')
			OR coalesce(t.added, '-infinity') = coalesce($4::timestamptz, '-infinity') AND (t.type, t.key) > ($5::text, $6::text))` +
			pendingOrder
		args = append(args, after.added, after.typ, after.key)
	}
	rows, err := s.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (PendingTitle, error) {
		var t storedTitle
		var leader *string
		var p PendingTitle
		err := scanTitle(row, &t, &leader, &p.Listed.TMDB, &p.Listed.IMDb)
		s.openTitleArtwork(source, &t.Title)
		p.Meta = listingMeta(source, t.Title)
		if leader != nil {
			p.Meta.ID = titleID(source, t.Type, *leader)
		}
		p.added, p.typ, p.key = t.Added, t.Type, t.Key
		return p, err
	})
}

// DescriptionCounts count how describing a source's titles with the
// metadata addons went, a group of titles counting once: the titles
// whose list gives a TMDB or IMDb id, those described, not found by any
// addon, and failed, those of them that failed more than once in a row
// while the source enriches its titles (Failing), those whose list gives
// no id, and those to describe now (Waiting).
type DescriptionCounts struct {
	Titles, Described, NotFound, Failed, Failing, NoID, Waiting int
}

// failing selects, for d of a title of source i, a title whose
// description failed more than once in a row, while i enriches its
// titles: it is described again at a later description.
const failing = `i.enrichment AND d.outcome = 'failed' AND d.tries > 1`

// Described counts how describing a source's titles went.
func (s *Service) Described(ctx context.Context, source accounts.ID) (DescriptionCounts, error) {
	var c DescriptionCounts
	err := s.db.QueryRow(ctx, `SELECT count(*) FILTER (WHERE `+withID+`),
		count(*) FILTER (WHERE `+withID+` AND d.outcome = 'described'), count(*) FILTER (WHERE `+withID+` AND d.outcome = 'not_found'),
		count(*) FILTER (WHERE `+withID+` AND d.outcome = 'failed'), count(*) FILTER (WHERE `+withID+` AND `+failing+`),
		count(*) FILTER (WHERE NOT `+withID+`), count(*) FILTER (WHERE `+pending+`)
		FROM vivoapk_iptv_titles t JOIN iptv_sources i ON i.addon_id = t.addon_id`+describedJoin+`
		WHERE t.addon_id = $1 AND `+shownTitle+` AND `+notGroupedAway, source, s.now()).
		Scan(&c.Titles, &c.Described, &c.NotFound, &c.Failed, &c.Failing, &c.NoID, &c.Waiting)
	return c, err
}

// describedReuse is how long DescribedLately reuses a source's counts.
const describedReuse = 5 * time.Second

// countedDescriptions are a source's counts, and when they were counted.
type countedDescriptions struct {
	counts DescriptionCounts
	at     time.Time
}

// DescribedLately counts how describing a source's titles went, as
// Described, reusing counts at most describedReuse old: a page that
// follows a description under way counts its titles once in a while. A
// download, or a change of the source's options, counts them again.
func (s *Service) DescribedLately(ctx context.Context, source accounts.ID) (DescriptionCounts, error) {
	now := s.now()
	s.mu.Lock()
	kept, ok := s.described[source]
	s.mu.Unlock()
	if ok && !now.Before(kept.at) && now.Sub(kept.at) < describedReuse {
		return kept.counts, nil
	}
	c, err := s.Described(ctx, source)
	if err == nil {
		s.mu.Lock()
		s.described[source] = countedDescriptions{counts: c, at: now}
		s.mu.Unlock()
	}
	return c, err
}

// FailingDescriptions counts the titles a source shows whose description
// failed more than once in a row, while it enriches its titles, a group
// of titles once, as Described counts them: Health tells them, until they
// are described or no longer shown.
func (s *Service) FailingDescriptions(ctx context.Context, source accounts.ID) (int, error) {
	var n int
	err := s.db.QueryRow(ctx, `SELECT count(*) FROM vivoapk_iptv_titles t JOIN iptv_sources i ON i.addon_id = t.addon_id`+describedJoin+`
		WHERE t.addon_id = $1 AND `+shownTitle+` AND `+notGroupedAway+` AND `+withID+` AND `+failing, source).Scan(&n)
	return n, err
}

// RecordDescription keeps how describing a source's movie or series of
// Stremio identifier id went, a group's under its leader's, with the
// identifiers the provider's list gives the title, or the group's TMDB
// id, and whether the source named its titles then: outcome is one of
// the Description outcomes but DescriptionUnserved (see RecordUnserved).
// A title whose list gives no id keeps nothing,
// nor does one whose list no longer gives listed, when set: the
// identifiers it was described by. A title not described is tried again
// after a wait (see descriptionRetries), longer at each failure in a
// row. A title described again, as it is opened, writes nothing. What it
// keeps may be learned again, so its write does not wait for the disk
// (see unsynced.Exec).
func (s *Service) RecordDescription(ctx context.Context, source accounts.ID, id string, listed *ListedIDs, outcome string, named bool) error {
	return s.record(ctx, source, id, listed, outcome, named, nil)
}

// RecordUnserved keeps, as RecordDescription does, that no addon serves
// the identifiers of a source's title, checked against the addons as
// they were at generation (see AddonsGeneration), read before them: the
// title is not found, due again once the addons changed since.
func (s *Service) RecordUnserved(ctx context.Context, source accounts.ID, id string, listed *ListedIDs, named bool, generation int64) error {
	return s.record(ctx, source, id, listed, DescriptionNotFound, named, &generation)
}

// AddonsGeneration counts the changes of the addons that may describe
// titles so far (metadata_addon_changes): read before the addons, it is
// what RecordUnserved keeps.
func (s *Service) AddonsGeneration(ctx context.Context) (int64, error) {
	var generation int64
	err := s.db.QueryRow(ctx, "SELECT generation FROM metadata_addon_changes").Scan(&generation)
	return generation, err
}

// record keeps how describing a title went, with the addons' generation
// of a title no addon serves.
func (s *Service) record(ctx context.Context, source accounts.ID, id string, listed *ListedIDs, outcome string, named bool, generation *int64) error {
	of, typ, key, ok := titleOfID(id)
	if !ok || of != source {
		return nil
	}
	tries := 0
	if outcome != DescriptionDescribed {
		var previous string
		err := s.db.QueryRow(ctx, "SELECT outcome, tries FROM iptv_title_descriptions WHERE addon_id = $1 AND type = $2 AND key = $3", source, typ, key).
			Scan(&previous, &tries)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		if previous != outcome {
			tries = 0
		}
	}
	tries++
	now := s.now()
	var next *time.Time
	switch outcome {
	case DescriptionFailed:
		at := now.Add(descriptionRetries[min(tries, len(descriptionRetries))-1])
		next = &at
	case DescriptionNotFound:
		at := now.Add(notFoundRetry)
		next = &at
	}
	tmdb, imdb := listedArgs(listed)
	_, err := unsynced.Exec(ctx, s.db, `INSERT INTO iptv_title_descriptions (addon_id, type, key, tmdb, imdb, named, outcome, unserved_generation, tries,
			tried_at, next_try_at)
		SELECT i.addon_id, $2::text, $3::text, coalesce(t.tmdb, g.tmdb), coalesce(t.imdb, ''), $4, $5, $11::bigint, $6, $7, $8
		FROM iptv_sources i`+titleOfKey+`
		WHERE i.addon_id = $1 AND (t.key IS NOT NULL OR g.leader IS NOT NULL) AND (coalesce(t.tmdb, g.tmdb) <> '' OR coalesce(t.imdb, '') <> '')
			AND `+stillListed("9", "10")+`
		ON CONFLICT (addon_id, type, key) DO UPDATE SET tmdb = excluded.tmdb, imdb = excluded.imdb,
			named = excluded.named OR excluded.outcome = 'described' AND iptv_title_descriptions.outcome = 'described' AND iptv_title_descriptions.named,
			outcome = excluded.outcome, unserved_generation = excluded.unserved_generation, tries = excluded.tries, tried_at = excluded.tried_at,
			next_try_at = excluded.next_try_at
		WHERE excluded.outcome <> 'described' OR iptv_title_descriptions.outcome <> 'described' OR excluded.named AND NOT iptv_title_descriptions.named
			OR iptv_title_descriptions.tmdb <> excluded.tmdb OR iptv_title_descriptions.imdb <> excluded.imdb`,
		source, typ, key, named, outcome, tries, now, next, tmdb, imdb, generation)
	return err
}

// titleOfKey joins, for source i, the title t of type $2 and key $3, and
// the group g it leads.
const titleOfKey = `
	LEFT JOIN vivoapk_iptv_titles t ON t.addon_id = i.addon_id AND t.type = $2 AND t.key = $3
	LEFT JOIN iptv_title_groups g ON g.addon_id = i.addon_id AND g.type = $2 AND g.leader = $3`

// StillListed reports whether a source's movie or series of Stremio
// identifier id, a group's under its leader's, is still given listed by
// its list, as RecordDescription checks: what a title's description
// gives under identifiers it no longer has is not kept.
func (s *Service) StillListed(ctx context.Context, source accounts.ID, id string, listed ListedIDs) (bool, error) {
	of, typ, key, ok := titleOfID(id)
	if !ok || of != source {
		return false, nil
	}
	err := s.db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM iptv_sources i`+titleOfKey+`
		WHERE i.addon_id = $1 AND (t.key IS NOT NULL OR g.leader IS NOT NULL) AND `+stillListed("4", "5")+`)`,
		source, typ, key, listed.TMDB, listed.IMDb).Scan(&ok)
	return ok, err
}

// stillListed selects, for t, the title of a key, and g, the group it
// leads, those whose list gives the TMDB and IMDb identifiers of the
// arguments numbered tmdb and imdb, when not NULL (see listedArgs).
func stillListed(tmdb, imdb string) string {
	return `($` + tmdb + `::text IS NULL OR coalesce(t.tmdb, g.tmdb) = $` + tmdb + ` AND coalesce(t.imdb, '') = $` + imdb + `::text)`
}

// listedArgs are the arguments of stillListed for listed: NULL when nil.
func listedArgs(listed *ListedIDs) (tmdb, imdb *string) {
	if listed == nil {
		return nil, nil
	}
	return &listed.TMDB, &listed.IMDb
}

// RequestDescriptions keeps, or forgets, that an administrator asked for
// a source's titles to be described, which goes on after a restart (see
// DescriptionSources).
func (s *Service) RequestDescriptions(ctx context.Context, source accounts.ID, requested bool) error {
	if !requested {
		_, err := s.db.Exec(ctx, "DELETE FROM iptv_description_requests WHERE addon_id = $1", source)
		return err
	}
	_, err := s.db.Exec(ctx, `INSERT INTO iptv_description_requests (addon_id, requested_at) SELECT addon_id, $2 FROM iptv_sources WHERE addon_id = $1
		ON CONFLICT (addon_id) DO UPDATE SET requested_at = excluded.requested_at`, source, s.now())
	return err
}

// DescriptionsEnded forgets the request to describe a source's titles
// once a run that started at started described them all, when it was
// asked for before the run: one asked for again during the run is kept,
// and goes on after a restart.
func (s *Service) DescriptionsEnded(ctx context.Context, source accounts.ID, started time.Time) error {
	_, err := s.db.Exec(ctx, "DELETE FROM iptv_description_requests WHERE addon_id = $1 AND requested_at <= $2", source, started)
	return err
}

// DescriptionSources lists the enabled sources whose titles are to be
// described when the server starts: those an administrator asked for,
// and those that describe their titles after each download, while they
// enrich them, in the sources' order.
func (s *Service) DescriptionSources(ctx context.Context) ([]accounts.ID, error) {
	rows, err := s.db.Query(ctx, `SELECT i.addon_id FROM iptv_sources i JOIN addons a ON a.id = i.addon_id
		WHERE a.enabled AND i.enrichment AND (i.describe_after_download OR EXISTS (SELECT 1 FROM iptv_description_requests r WHERE r.addon_id = i.addon_id))
		ORDER BY a.position`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[accounts.ID])
}

// describeChanged tells UseDescribe of a source that changed, while it
// describes its titles after each download and enriches them.
func (s *Service) describeChanged(ctx context.Context, source accounts.ID) {
	if s.describe == nil {
		return
	}
	var on bool
	err := s.db.QueryRow(ctx, "SELECT describe_after_download AND enrichment FROM iptv_sources WHERE addon_id = $1", source).Scan(&on)
	switch {
	case err != nil && ctx.Err() == nil && !errors.Is(err, pgx.ErrNoRows):
		s.logger.Warn("Whether an IPTV source describes its titles after each download could not be read", "source", source, "error", err)
	case on:
		s.describe(source)
	}
}
