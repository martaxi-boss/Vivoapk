package library

import (
	"cmp"
	"context"
	"errors"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"golang.org/x/sync/errgroup"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/stremio"
	"github.com/moodiness/polyfin/internal/xmltv"
)

// guideDays is how many days of programmes a guide may span from today,
// as far as Jellyfin's guide goes by default.
const guideDays = 7

// LiveCatalog reports whether catalogs of a Stremio type list live TV
// channels rather than titles: the tv type, whose streams are live.
func LiveCatalog(catalogType string) bool { return catalogType == "tv" }

// HasChannels reports whether the user has live TV catalogs, or channels
// Polyfin airs, without asking their addons.
func (s *Service) HasChannels(ctx context.Context, user accounts.User) (bool, error) {
	v, err := s.view(ctx, user)
	return len(v.channels) > 0 || len(v.virtual) > 0, err
}

// Channels lists the user's live TV channels: those of their live TV
// catalogs, in catalog order, each once, then the channels Polyfin airs.
// Stremio gives channels no number: a channel is numbered by its place in
// the list, unless its IPTV source, or the channel Polyfin airs, gives it
// one.
func (s *Service) Channels(ctx context.Context, user accounts.User) ([]Item, error) {
	v, err := s.view(ctx, user)
	if err != nil {
		return nil, err
	}
	channels, records := s.channels(ctx, v)
	return s.overridden(channels), s.save(ctx, records)
}

// ChannelPage lists the user's channels as Channels does, but records
// none of them: the function it returns records those of a page an
// answer shows, which apps find again by their identifiers. A guide
// lists hundreds of channels a page at a time, out of thousands.
func (s *Service) ChannelPage(ctx context.Context, user accounts.User) ([]Item, func(context.Context, []Item) error, error) {
	items, record, _, err := s.channelPage(ctx, user, false)
	return items, record, err
}

// ChannelPageWithGuide supplies the normal channel listing and its guide
// reader for the same commercial request. IPTV lineups are already cached
// by the native source, but channels still builds every Item, record and
// guide-icon lookup on each call. Reuse that work for CurrentProgram only,
// not across requests or when the authorized view has been rebuilt.
func (s *Service) ChannelPageWithGuide(ctx context.Context, user accounts.User) ([]Item, func(context.Context, []Item) error,
	func(context.Context, GuideQuery) ([]Item, error), error) {
	return s.channelPage(ctx, user, true)
}

func (s *Service) channelPage(ctx context.Context, user accounts.User, reuseGuide bool) ([]Item, func(context.Context, []Item) error,
	func(context.Context, GuideQuery) ([]Item, error), error) {
	v, err := s.view(ctx, user)
	if err != nil {
		return nil, nil, nil, err
	}
	channels, records := s.channels(ctx, v)
	// ChannelPageWithGuide records the page before asking for its current
	// programmes. The guide must not serialize and fingerprint those same
	// records again when it reuses this very snapshot.
	var recordedMu sync.Mutex
	recorded := map[accounts.ID]bool{}
	recordPage := func(ctx context.Context, shown []Item) error {
		ids := make(map[accounts.ID]bool, len(shown))
		for _, channel := range shown {
			ids[channel.ID] = true
		}
		if err := s.save(ctx, slices.DeleteFunc(slices.Clone(records), func(r record) bool { return !ids[r.ID] })); err != nil {
			return err
		}
		if reuseGuide {
			recordedMu.Lock()
			for id := range ids {
				recorded[id] = true
			}
			recordedMu.Unlock()
		}
		return nil
	}
	if !reuseGuide {
		return s.overridden(channels), recordPage, nil, nil
	}
	selected, commercial := accounts.SubscriptionSource(ctx, user.ID)
	request, _ := ctx.Value(requestViewsKey{}).(*requestViews)
	guide := func(ctx context.Context, q GuideQuery) ([]Item, error) {
		// Respect the native view's lifetime and scope. No reusable global
		// cache or extra provider access is introduced.
		current, scoped := accounts.SubscriptionSource(ctx, user.ID)
		currentRequest, _ := ctx.Value(requestViewsKey{}).(*requestViews)
		if !commercial || !scoped || selected != current || request == nil || request != currentRequest ||
			q.Kept || q.Channels == nil || q.OneTwin || q.To.Sub(q.From) > time.Second {
			return s.Guide(ctx, user, q)
		}
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		fresh, err := s.view(ctx, user)
		if err != nil {
			return nil, err
		}
		if fresh.lookups != v.lookups {
			return s.Guide(ctx, user, q)
		}
		channelRecords := records
		recordedMu.Lock()
		allRecorded := true
		for _, id := range q.Channels {
			if !recorded[id] {
				allRecorded = false
				break
			}
		}
		recordedMu.Unlock()
		if allRecorded {
			// Only the already-saved channels in this exact request,
			// never a cached or differently authorized view. The guide
			// still records any native programmes it actually returns.
			channelRecords = nil
		}
		return s.guideWithChannels(ctx, user, q, fresh, channels, channelRecords)
	}
	// The HTTP favorite filter compacts its result in place. Preserve
	// the unmodified snapshot and native descriptions for the guide.
	return slices.Clone(s.overridden(channels)), recordPage, guide, nil
}

// channels lists the channels of a view, with the records that find them
// again. A catalog that cannot be read is left out, as from a collection,
// and so is a section of one read by section (see livesections.go).
// The channels the user's channel rule hides are left out too, but keep
// their place in the numbering, so that a channel shows the same number
// to every user. The channels Polyfin airs follow those of the catalogs,
// numbered after all of them.
func (s *Service) channels(ctx context.Context, v view) ([]Item, []record) {
	lists := make([][]stremio.Meta, len(v.channels))
	icons := make([]map[accounts.ID]string, len(v.channels))
	var group errgroup.Group
	group.SetLimit(catalogFetches)
	for i, src := range v.channels {
		group.Go(func() error {
			metas, _, err := s.liveChannels(ctx, v, src)
			if err != nil && ctx.Err() == nil {
				s.logger.Warn("A live TV catalog could not be listed", "addon", src.addon.addon.LogName(), "catalog", src.catalog.ID, "error", err)
			}
			lists[i] = metas
			if icons[i], err = s.guideIcons(ctx, src, metas); err != nil && ctx.Err() == nil {
				s.logger.Warn("A live TV catalog's guide icons could not be read", "addon", src.addon.addon.LogName(), "catalog", src.catalog.ID, "error", err)
			}
			return nil
		})
	}
	_ = group.Wait()
	var items []Item
	var records []record
	seen := map[string]bool{}
	place := 0
	for i, metas := range lists {
		src := v.channels[i]
		addon := src.addon.addon.ID
		for _, meta := range metas {
			if meta.ID == "" || seen[meta.ID] {
				continue
			}
			if meta.Type == "" {
				meta.Type = src.catalog.Type
			}
			group, groupName := channelGroup(src, meta)
			if meta.Poster == "" && meta.Logo == "" {
				meta.Logo = icons[i][itemID(channelKey(meta.ID))]
			}
			if !v.allowsChannel(src, group, meta.ID) {
				place++
				continue
			}
			seen[meta.ID] = true
			place++
			number := place
			if meta.ChannelNumber > 0 {
				number = meta.ChannelNumber
			}
			item := s.channelItem(meta, number, v.country)
			item.LiveGroupKey, item.LiveGroupName = group, groupName
			preview := meta
			items = append(items, item)
			records = append(records, record{ID: item.ID, Key: channelKey(meta.ID), Kind: KindChannel, Addon: &addon,
				CatalogType: src.catalog.Type, CatalogID: src.catalog.ID, Meta: &preview, Number: number, GuideNumber: meta.GuideNumber,
				ChannelGroup: group, Confined: src.addon.confined})
		}
	}
	for _, c := range v.virtual {
		place++
		item := virtualChannelItem(c, place)
		items = append(items, item)
		records = append(records, virtualChannelRecord(c, item, place))
	}
	return items, records
}

// channelItem describes a channel from its catalog entry. TV addons give a
// channel's logo as its poster, or only as its logo. A tuner's channel
// shows the tuner's number ("5.1"). Its rating is the one country gives.
func (s *Service) channelItem(meta stremio.Meta, number int, country string) Item {
	item := Item{ID: itemID(channelKey(meta.ID)), Kind: KindChannel, Number: cmp.Or(meta.GuideNumber, strconv.Itoa(number)), Available: true}
	s.fromMeta(&item, meta, country)
	item.Images = channelImages(meta)
	// A channel has no release, runtime or credits of its own.
	item.ProductionYear, item.PremiereDate, item.EndDate, item.Runtime, item.People = 0, nil, nil, 0, nil
	return item
}

func channelImages(meta stremio.Meta) Images {
	return Images{Primary: cmp.Or(meta.Poster, meta.Logo), Backdrop: meta.Background}
}

// guideIcons finds the icons of the guide channels a catalog's channels
// without a logo are mapped to, by channel: such a channel shows its guide
// channel's icon, as in Jellyfin (ListingsManager.cs, AddMetadata, lines
// 303-305), which tuners' channels need, their line-up giving no logo.
func (s *Service) guideIcons(ctx context.Context, src source, metas []stremio.Meta) (map[accounts.ID]string, error) {
	if s.channelsOnly {
		return nil, nil
	}
	var bare []accounts.ID
	for _, meta := range metas {
		if meta.ID != "" && meta.Poster == "" && meta.Logo == "" {
			bare = append(bare, itemID(channelKey(meta.ID)))
		}
	}
	if !src.guide || len(bare) == 0 {
		return nil, nil
	}
	rows, err := s.db.Query(ctx, `SELECT m.channel_id, gc.icon FROM live_guide_maps m JOIN live_guides g ON g.id = m.guide_id
		JOIN vivoapk_live_guide_channels gc ON gc.guide_id = g.id AND gc.generation = g.generation AND gc.xmltv_id = m.xmltv_id
		WHERE m.addon_id = $1 AND m.catalog_type = $2 AND m.catalog_id = $3 AND m.channel_id = ANY($4) AND gc.icon <> ''`,
		src.addon.addon.ID, src.catalog.Type, src.catalog.ID, bare)
	if err != nil {
		return nil, err
	}
	icons := map[accounts.ID]string{}
	var channel accounts.ID
	var icon string
	_, err = pgx.ForEachRow(rows, []any{&channel, &icon}, func() error { icons[channel] = s.addons.OpenAddress(icon); return nil })
	return icons, err
}

// guideIcon finds the icon of the guide channel a channel is mapped to, ""
// for none (see guideIcons): that of its first catalog's mapping.
func (s *Service) guideIcon(ctx context.Context, channel accounts.ID) (string, error) {
	if s.channelsOnly {
		return "", nil
	}
	var icon string
	err := s.db.QueryRow(ctx, `SELECT gc.icon FROM live_guide_maps m JOIN live_guides g ON g.id = m.guide_id
		JOIN vivoapk_live_guide_channels gc ON gc.guide_id = g.id AND gc.generation = g.generation AND gc.xmltv_id = m.xmltv_id
		WHERE m.channel_id = $1 AND gc.icon <> '' ORDER BY m.addon_id, m.catalog_type, m.catalog_id LIMIT 1`, channel).Scan(&icon)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	return s.addons.OpenAddress(icon), err
}

// channel describes a channel listed before, from what Polyfin remembers
// of it, when the user still has the live TV catalog that listed it and
// their channel rule shows it: players ask for it with every segment,
// which must not list the catalogs again. An IPTV source answers at once
// whether it still shows the channel, and in which category: its groups
// may have been chosen since.
func (s *Service) channel(ctx context.Context, v view, r record) (Item, error) {
	if item, ok := v.virtualChannel(r); ok {
		return item, nil
	}
	index := slices.IndexFunc(v.channels, func(src source) bool {
		return r.Addon != nil && src.addon.addon.ID == *r.Addon && src.catalog.Type == r.CatalogType && src.catalog.ID == r.CatalogID
	})
	if r.Kind != KindChannel || r.Meta == nil || index < 0 {
		return Item{}, ErrNotFound
	}
	src := v.channels[index]
	var group string
	if src.addon.addon.IPTV() {
		current, err := s.fetchMeta(ctx, src.addon, r.CatalogType, r.Meta.ID)
		if errors.Is(err, stremio.ErrNotFound) {
			return Item{}, ErrNotFound
		} else if err != nil {
			return Item{}, err
		}
		group, _ = channelGroup(src, current)
	} else {
		group, _ = channelGroup(src, *r.Meta)
	}
	if !v.allowsChannel(src, group, r.Meta.ID) {
		return Item{}, ErrNotFound
	}
	meta := *r.Meta
	meta.GuideNumber = r.GuideNumber
	return s.channelItem(meta, r.Number, v.country), nil
}

// loadListed is load, which also finds a channel of one of the user's IPTV
// sources that no listing recorded yet: apps may open it by the identifier
// its line-up gives, as the admin app shows it, before any app listed the
// channels. The user's channels are then listed and recorded, as Channels
// does, which numbers the channel; one the user does not see stays
// ErrNotFound.
func (s *Service) loadListed(ctx context.Context, v view, id accounts.ID) (record, error) {
	r, err := s.load(ctx, id)
	if !errors.Is(err, ErrNotFound) || s.iptv == nil || len(v.channels) == 0 {
		return r, err
	}
	addon, err := s.iptv.ChannelSource(ctx, id)
	if errors.Is(err, stremio.ErrNotFound) {
		return record{}, ErrNotFound
	} else if err != nil {
		return record{}, err
	}
	if !slices.ContainsFunc(v.channels, func(src source) bool { return src.addon.addon.ID == addon }) {
		return record{}, ErrNotFound
	}
	_, records := s.channels(ctx, v)
	if err := s.save(ctx, records); err != nil {
		return record{}, err
	}
	return s.load(ctx, id)
}

// Programs lists the programmes of the user's channels that overlap
// [from, to), by start time (see Guide).
func (s *Service) Programs(ctx context.Context, user accounts.User, from, to time.Time) ([]Item, error) {
	return s.Guide(ctx, user, GuideQuery{From: from, To: to})
}

// GuideQuery narrows a listing of programmes.
type GuideQuery struct {
	// From and To bound the programmes listed: those overlapping them.
	From, To time.Time
	// Channels keeps the programmes of these channels; nil keeps every
	// channel's.
	Channels []accounts.ID
	// Keep keeps the programmes it accepts; nil keeps all.
	Keep func(Item) bool
	// RequireCategories is a necessary (not sufficient) condition of Keep.
	// Only the commercial XMLTV reader uses it to avoid searching a wholly
	// unclassified guide. Native EPG and virtual channels still use Keep.
	RequireCategories bool
	// Limit, when positive, lists the first Limit programmes kept, by
	// start time then channel number (by channel number with ByChannel),
	// and reads the guide no further.
	Limit int
	// ByChannel lists the programmes by channel number, then by start
	// time, as On Now lists what airs: with a Limit, only the first
	// channels' programmes are read, as many as it takes.
	ByChannel bool
	// First, with ByChannel, lists the programmes of these channels
	// before the others', each group by channel number: On Now lists a
	// user's favorite channels first. Other identifiers count for nothing.
	First map[accounts.ID]bool
	// Shown, when set, is the part of the listing an answer shows, which
	// apps find again: only its programmes and channels are recorded. A
	// listing counted further than its page records its page.
	Shown func(programs []Item) []Item
	// Kept lists the channels and Native EPG programmes of the catalog
	// pages kept only, asking no addon, and has those missing fetched in
	// the background for the next listing (see keptOrLater): what airs
	// now on the home screen, which jellyfin-web waits for before it
	// fills any of its rows, answers at once however slow an addon is.
	Kept bool
	// OneTwin lists an XMLTV programme once among the channels mapped to
	// its guide channel: on the first one that plays, those of First
	// first, then by number (see livetwins.go). Apps show recommended
	// programmes as cards without a channel name, and play their channel.
	OneTwin bool
}

// Guide lists the programmes of the user's channels that q asks for, by
// start time, from the guides of the addons that publish one: Stremio's
// Native EPG, where a live TV catalog asked for a UTC day lists its
// channels with that day's programmes. Only the days from yesterday to
// guideDays ahead are asked for, each day's pages once in a while (see
// catalogLife). The channels without Native EPG programmes take those of
// their catalog's XMLTV guide, when it has one (see guidePrograms).
//
// Programmes of XMLTV guides are read from the guide each time and kept as
// no item: one opened by its identifier is found again from the guide (see
// unsavedProgram). Native EPG programmes, which only their addon gives
// again, are kept as items once listed.
//
// A listing waits for the addons to give the pages of the catalogs and
// days Polyfin does not keep yet, unless q.Kept.
func (s *Service) Guide(ctx context.Context, user accounts.User, q GuideQuery) ([]Item, error) {
	if s.channelsOnly {
		return nil, nil
	}
	v, err := s.view(ctx, user)
	if err != nil {
		return nil, err
	}
	read := ctx
	if q.Kept {
		read = withKeptOrLater(ctx)
	}
	all, channelRecords := s.channels(read, v)
	return s.guideWithChannels(ctx, user, q, v, all, channelRecords)
}

// guideWithChannels is the original guide construction over an already
// authorized channel snapshot. Separate reads still construct their own.
func (s *Service) guideWithChannels(ctx context.Context, user accounts.User, q GuideQuery, v view, all []Item, channelRecords []record) ([]Item, error) {
	// The commercial guide view joins deduplicated snapshots. Its measured
	// short-window path must filter the snapshot once, not use a per-channel
	// span join. Keep the upstream path for ordinary Polyfin sources.
	_, commercial := accounts.SubscriptionSource(ctx, user.ID)
	read := ctx
	if q.Kept {
		read = withKeptOrLater(ctx)
	}
	var err error
	var wanted map[accounts.ID]bool
	if q.Channels != nil {
		wanted = make(map[accounts.ID]bool, len(q.Channels))
		for _, id := range q.Channels {
			wanted[id] = true
		}
	}
	byStremioID := make(map[string]Item, len(all))
	for _, channel := range all {
		if wanted == nil || wanted[channel.ID] {
			byStremioID[channel.StremioID] = channel
		}
	}
	keep := func(p Item) bool { return q.Keep == nil || q.Keep(p) }
	from, to := q.From, q.To
	today := s.now().UTC().Truncate(24 * time.Hour)
	var guides []source
	first, last := from.UTC().Truncate(24*time.Hour), to.UTC()
	if earliest := today.AddDate(0, 0, -1); first.Before(earliest) {
		first = earliest
	}
	if latest := today.AddDate(0, 0, guideDays+1); last.After(latest) {
		last = latest
	}
	for _, src := range v.channels {
		if !src.addon.addon.Manifest.BehaviorHints.EpgProvider ||
			!slices.ContainsFunc(src.catalog.Extra, func(extra stremio.Extra) bool { return extra.Name == "date" }) {
			continue
		}
		for day := first; day.Before(last); day = day.AddDate(0, 0, 1) {
			dated := src
			dated.date = day.Format(time.DateOnly)
			guides = append(guides, dated)
		}
	}
	var mu sync.Mutex
	var natives []Item
	var records []record
	seen := map[accounts.ID]bool{}
	// native are the channels with Native EPG programmes, aired or not.
	native := map[string]bool{}
	var group errgroup.Group
	group.SetLimit(catalogFetches)
	for _, src := range guides {
		group.Go(func() error {
			metas, _, err := s.window(read, v, src, 0, v.limit(src))
			if err != nil && ctx.Err() == nil {
				s.logger.Warn("A live TV guide could not be read", "addon", src.addon.addon.LogName(), "catalog", src.catalog.ID, "date", src.date, "error", err)
			}
			mu.Lock()
			defer mu.Unlock()
			for _, meta := range metas {
				channel, ok := byStremioID[meta.ID]
				if !ok {
					continue
				}
				for _, video := range meta.Videos {
					program, ok := programItem(channel, video, "")
					if ok {
						native[meta.ID] = true
					}
					// A programme over midnight is on the guide of both days.
					if !ok || seen[program.ID] || !program.EndDate.After(from) || !program.StartDate.Before(to) || !keep(program) {
						continue
					}
					seen[program.ID] = true
					natives = append(natives, program)
					records = append(records, record{ID: program.ID, Key: programKey(channel.StremioID, programmeID(video)), Kind: KindProgram,
						Parent: &channel.ID, Channel: channel.StremioID, Video: &video, Confined: src.addon.confined})
				}
			}
			return nil
		})
	}
	_ = group.Wait()
	// The twins of a listing of each programme once (see livetwins.go):
	// which of them carries its guide channel's programmes is decided for
	// the channels a part of the listing reads only.
	var shared *twins
	if q.OneTwin {
		if shared, err = s.twinsOf(ctx, v, user, byStremioID, native, q.First); err != nil {
			return nil, err
		}
	}
	// The channels Polyfin airs have programmes over the days the guides
	// span.
	airsFrom, airsTo := from, to
	if airsFrom.Before(first) {
		airsFrom = first
	}
	if airsTo.After(last) {
		airsTo = last
	}
	// listed lists the programmes of channels, a part of byStremioID: their
	// Native EPG programmes, then those of their XMLTV guides, then those of
	// the channels Polyfin airs. The XMLTV programmes of the channels with
	// Native EPG programmes, and of twins that leave theirs to another,
	// are not listed.
	listed := func(channels map[string]Item, guideQuery GuideQuery) ([]Item, error) {
		var programs []Item
		for _, program := range natives {
			if _, ok := channels[program.Channel.StremioID]; ok {
				programs = append(programs, program)
			}
		}
		skip, err := shared.skip(ctx, channels, native)
		if err != nil {
			return nil, err
		}
		var guided []Item
		if !commercial && guideQuery.Limit <= 0 && to.Sub(from) <= airingSpan {
			guided, err = s.airingGuidePrograms(ctx, v, channels, skip, from, to, keep)
		} else {
			guided, err = s.guidePrograms(ctx, v, channels, skip, guideQuery, keep)
		}
		if err != nil {
			return nil, err
		}
		for _, program := range guided {
			if !seen[program.ID] {
				seen[program.ID] = true
				programs = append(programs, program)
			}
		}
		return append(programs, s.virtualPrograms(v, channels, airsFrom, airsTo, keep)...), nil
	}
	var programs []Item
	if q.ByChannel && q.Limit > 0 {
		programs, err = firstChannelsPrograms(byStremioID, q, firstChannels, listed)
	} else {
		programs, err = listed(byStremioID, q)
	}
	if err != nil {
		return nil, err
	}
	sortPrograms(programs, q.ByChannel, q.First)
	if q.Limit > 0 && len(programs) > q.Limit {
		programs = programs[:q.Limit]
	}
	// Only the Native EPG programmes shown are kept, and the channels of
	// the programmes shown, which their programmes are found again by.
	shown := programs
	if q.Shown != nil {
		shown = q.Shown(programs)
	}
	listedIDs, channels := map[accounts.ID]bool{}, map[string]bool{}
	for _, program := range shown {
		listedIDs[program.ID], channels[program.Channel.StremioID] = true, true
	}
	records = slices.DeleteFunc(records, func(r record) bool { return !listedIDs[r.ID] })
	for _, r := range channelRecords {
		if r.Meta != nil && channels[r.Meta.ID] {
			records = append(records, r)
		}
	}
	return s.overridden(programs), s.save(ctx, records)
}

// CompareChannelNumbers orders channel numbers, a tuner's "5.1" or a
// list's "104.5" after "5" or "104" and before "5.2" or "105".
func CompareChannelNumbers(a, b string) int {
	majorA, minorA, _ := strings.Cut(a, ".")
	majorB, minorB, _ := strings.Cut(b, ".")
	x, _ := strconv.Atoi(majorA)
	y, _ := strconv.Atoi(majorB)
	if x != y {
		return x - y
	}
	x, _ = strconv.Atoi(minorA)
	y, _ = strconv.Atoi(minorB)
	return x - y
}

// programmeID identifies a programme within its channel: by the addon's
// identifier, which the Native EPG requires, else by its start.
func programmeID(video stremio.Video) string {
	return cmp.Or(video.ID, video.StartTime)
}

// programItem describes a programme of a channel's guide, with the title
// of its episode when the guide gives one. A video is a programme when it
// has a start and a later end.
func programItem(channel Item, video stremio.Video, episodeTitle string) (Item, bool) {
	start, end := parseDate(video.StartTime), parseDate(video.EndTime)
	if start == nil || end == nil || !end.After(*start) {
		return Item{}, false
	}
	item := Item{
		ID:                itemID(programKey(channel.StremioID, programmeID(video))),
		Kind:              KindProgram,
		Name:              video.DisplayName(),
		ParentID:          channel.ID,
		Overview:          video.Overview,
		Genres:            slices.Clip(video.Genres),
		StartDate:         start,
		EndDate:           end,
		Runtime:           end.Sub(*start),
		Images:            Images{Primary: video.Thumbnail},
		IndexNumber:       video.EpisodeNumber(),
		ParentIndexNumber: int(video.Season),
		Available:         true,
		StremioType:       channel.StremioType,
		StremioID:         channel.StremioID,
		Channel:           &channel,
		EpisodeTitle:      episodeTitle,
	}
	return item, true
}

// program describes a programme listed before, on one of the user's
// channels.
func (s *Service) program(ctx context.Context, v view, r record) (Item, error) {
	if s.channelsOnly {
		return Item{}, ErrNotFound
	}
	if r.Video == nil {
		return Item{}, ErrNotFound
	}
	stored, err := s.load(ctx, itemID(channelKey(r.Channel)))
	if err != nil {
		return Item{}, err
	}
	channel, err := s.channel(ctx, v, stored)
	if err != nil {
		return Item{}, err
	}
	program, ok := programItem(channel, *r.Video, r.EpisodeTitle)
	if !ok {
		return Item{}, ErrNotFound
	}
	return program, nil
}

// programRef finds an XMLTV programme again: its channel's Stremio
// identifier, and the guide channel and start it has in the guide.
type programRef struct {
	channel string
	guide   accounts.ID
	xmltvID string
	start   time.Time
}

// rememberProgram keeps where the programme id listed is in its guide,
// for apps that open it (see programRefs).
func (s *Service) rememberProgram(id accounts.ID, ref programRef) { s.programRefs.Put(id, ref) }

// guideState sums up what an identifier is searched in among the guides'
// programmes: each guide's current download, and the channels mapped to
// them, which a mapping made or changed moves.
func (s *Service) guideState(ctx context.Context) (string, error) {
	var state string
	err := s.db.QueryRow(ctx, `SELECT (SELECT count(*) || ':' || coalesce(string_agg(id::text || '@' || generation, ',' ORDER BY id), '')
		FROM live_guides) || '|' || (SELECT count(*) || ':' || coalesce(max(xmin::text::bigint), 0) FROM live_guide_maps)`).Scan(&state)
	return state, err
}

// unsavedProgram describes an XMLTV programme of one of the user's
// channels by its identifier, which no item keeps: from the programmes
// listed lately, else from the index of the guides' programmes of the
// channels mapped to one, built again once a download or a mapping
// changed them (see programIndex). An identifier of no programme is
// ErrNotFound.
func (s *Service) unsavedProgram(ctx context.Context, v view, id accounts.ID) (Item, error) {
	if s.channelsOnly {
		return Item{}, ErrNotFound
	}
	ref, ok := s.programRefs.Get(id)
	if !ok {
		state, err := s.guideState(ctx)
		if err != nil {
			return Item{}, err
		}
		table, err := s.programTable(ctx, state)
		if err != nil {
			return Item{}, err
		}
		if ref, ok = table.find(id); !ok {
			return Item{}, ErrNotFound
		}
	}
	stored, err := s.load(ctx, itemID(channelKey(ref.channel)))
	if err != nil {
		return Item{}, err
	}
	channel, err := s.channel(ctx, v, stored)
	if err != nil {
		return Item{}, err
	}
	p, err := s.guideProgramme(ctx, ref)
	if err != nil {
		return Item{}, err
	}
	program, ok := guideItem(channel, p)
	if !ok || program.ID != id {
		return Item{}, ErrNotFound
	}
	s.rememberProgram(id, ref)
	return s.overriddenItem(program), nil
}

// ProgramArtwork returns the image of an XMLTV programme listed lately,
// which no item keeps, and whether downloading it is confined, as its
// channel's addon is; that of a programme of a channel Polyfin airs is its
// title's. Other programmes are not searched for: images are served
// without credentials, and apps list the programmes they show.
func (s *Service) ProgramArtwork(ctx context.Context, id accounts.ID, imageType string) (string, bool, error) {
	if artwork, ok, err := s.virtualArtwork(ctx, id, imageType); ok {
		return artwork.URL, artwork.Confined, err
	}
	ref, ok := s.programRefs.Get(id)
	if !ok || !strings.EqualFold(imageType, "Primary") {
		return "", false, ErrNotFound
	}
	p, err := s.guideProgramme(ctx, ref)
	if err != nil {
		return "", false, err
	}
	if p.Icon == "" {
		return "", false, ErrNotFound
	}
	channel, err := s.load(ctx, itemID(channelKey(ref.channel)))
	return p.Icon, err != nil || channel.Confined, nil
}

// guideProgramme reads the programme ref names in its guide's current
// download; none is ErrNotFound.
func (s *Service) guideProgramme(ctx context.Context, ref programRef) (xmltv.Programme, error) {
	var p xmltv.Programme
	err := s.db.QueryRow(ctx, `SELECT p.starts_at, p.ends_at, p.title, p.subtitle, p.description, p.categories, coalesce(p.season, 0),
		coalesce(p.episode, 0), p.icon, p.is_new, p.previously_shown
		FROM vivoapk_live_guide_programmes p JOIN live_guides g ON g.id = p.guide_id AND p.generation = g.generation
		WHERE p.guide_id = $1 AND p.xmltv_id = $2 AND p.starts_at = $3 LIMIT 1`, ref.guide, ref.xmltvID, ref.start).
		Scan(&p.Start, &p.Stop, &p.Title, &p.SubTitle, &p.Description, &p.Categories, &p.Season, &p.Episode, &p.Icon, &p.New, &p.PreviouslyShown)
	if errors.Is(err, pgx.ErrNoRows) {
		return xmltv.Programme{}, ErrNotFound
	}
	if err == nil {
		s.openGuideProgrammeArtwork(&p)
	}
	return p, err
}

// SweepPrograms deletes the programmes kept as items that ended more than
// two days ago and that no timer or recording names: Native EPG programmes
// listed, and those of guides kept before they no longer were; and the
// Replay programmes no archive keeps any more, past maxReplayDays. Without
// any programme kept, as on a server without Live TV, it reads only the
// index of programmes. The kinds are written in the statements, so that
// the planner uses that index (see migration items_programmes).
func (s *Service) SweepPrograms(ctx context.Context) (int64, error) {
	var kept bool
	if err := s.db.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM items WHERE kind IN ('program', 'replay'))").Scan(&kept); err != nil || !kept {
		return 0, err
	}
	tag, err := s.db.Exec(ctx, `DELETE FROM items WHERE kind = 'program'
		AND CASE WHEN data->'video'->>'endTime' ~ '^\d{4}-\d\d-\d\dT\d\d:\d\d' THEN (data->'video'->>'endTime')::timestamptz < $1 ELSE false END
		AND id NOT IN (SELECT program_id FROM live_timers WHERE program_id IS NOT NULL
			UNION SELECT program_id FROM live_series_timers WHERE program_id IS NOT NULL
			UNION SELECT program_id FROM live_recordings WHERE program_id IS NOT NULL)`, s.now().Add(-48*time.Hour))
	if err != nil {
		return 0, err
	}
	replays, err := s.db.Exec(ctx, `DELETE FROM items WHERE kind = 'replay'
		AND CASE WHEN data->'video'->>'endTime' ~ '^\d{4}-\d\d-\d\dT\d\d:\d\d' THEN (data->'video'->>'endTime')::timestamptz < $1 ELSE true END`,
		s.now().AddDate(0, 0, -maxReplayDays))
	return tag.RowsAffected() + replays.RowsAffected(), err
}
