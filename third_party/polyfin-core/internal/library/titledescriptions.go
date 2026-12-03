package library

import (
	"context"
	"errors"
	"time"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/addons"
	"github.com/moodiness/polyfin/internal/iptv"
	"github.com/moodiness/polyfin/internal/stremio"
)

// Describing IPTV sources' titles in the background.
//
// An IPTV source that enriches its titles describes a movie or series
// with the metadata addons once it is opened (see enrich). An
// administrator may also have an Xtream account's titles described
// without opening them (DescribeTitles), and a source may describe them
// after each successful download (iptv.Options.DescribeAfterDownload, see
// QueueTitleDescriptions): those its list, or its group, gives a TMDB or
// IMDb id, that were not described yet, are due again, or were described
// before the source named its titles (see iptv.Service.PendingTitles).
// Each title is described as opening it would describe it, by the first
// of the addons that may (see enrichers): a server's source with the
// server's addons that everyone uses, a user's own source with that
// user's. It takes the addon's name while the source names its titles,
// by the same rules (see namesFor), and a server's source keeps the age
// rating and genres the description gives the title's record, as opening
// it does (see learnTraits). The addon's description itself is not kept:
// a description kept already is used, else the addon is asked, and the
// title's page asks again once opened.
//
// The source keeps how each title went (see iptv.Service.RecordDescription):
// described, not found by any addon, a title no addon serves the
// identifiers of included, or failed; either is tried again at a later
// run once its wait passed, and a title no addon serves once the addons
// change. A title's name and how it went, and the age rating and genres
// its record keeps, are kept only while its list still gives it the
// identifiers it was described by. A run reads the titles to describe
// describedBatch at a time. Titles are described one after the other,
// each that asks an addon taking a turn of the pace it shares with the
// library refreshes, one title every LibraryRefreshPace on the server
// (see titleTurns), and reading the addons again then: an addon turned
// off, removed or limited meanwhile is no longer asked. A title described
// from a description kept, or that no addon is asked for, takes no turn.
// Their requests are marked as background work (see
// Background): users' requests go first, and an addon's server that
// refused one for its rate gets none until its pause ends. An addon that
// answers "too many requests" is waited for as a library refresh waits
// for it (see waitingOutRateLimits). Sources wait their turn: one runs
// at a time (see runQueue), beside a library refresh. A source
// asked for again while it runs, by a download, its options or an
// administrator, runs again once it ends, while titles are left. A run
// asked for by an administrator is kept until it ends or is stopped, and
// goes on after a restart (see ResumeTitleDescriptions), as do the runs
// of the sources that describe their titles after each download. A
// source that no longer describes its titles, was turned off or removed,
// ends its run as stopped at its next title, and its request is
// forgotten.

// describedBatch is how many titles to describe a run reads at a time.
const describedBatch = 200

// ErrNotDescribed is returned for a source whose titles are not
// described in the background: not an enabled Xtream account's, or one
// that does not describe its titles with the metadata addons.
var ErrNotDescribed = errors.New("this source's titles are not described")

// UseUsers sets how a user is found, the owner of an IPTV source whose
// titles are described with their own addons. It is called before the
// service is used.
func (s *Service) UseUsers(users func(ctx context.Context, id accounts.ID) (accounts.User, error)) {
	s.users = users
}

// DescribeTitles has the titles of an IPTV source to describe described
// with the metadata addons, in the background, after the runs queued
// before it, and keeps that it was asked for until it ends. A source
// waiting to be described is left as it is; one being described is
// described again once that ends. It returns ErrNotFound for an unknown
// source, ErrNotDescribed for one whose titles are not described.
func (s *Service) DescribeTitles(ctx context.Context, source accounts.ID) (DescriptionRun, error) {
	if err := s.describable(ctx, source); err != nil {
		return DescriptionRun{}, err
	}
	if err := s.iptv.RequestDescriptions(ctx, source, true); err != nil {
		return DescriptionRun{}, err
	}
	return s.queueRun(ctx, &s.titleDescriptions, source), nil
}

// describable checks that a source's titles are described in the
// background.
func (s *Service) describable(ctx context.Context, source accounts.ID) error {
	if s.iptv == nil {
		return ErrNotDescribed
	}
	addon, err := s.addons.Find(ctx, source)
	if errors.Is(err, addons.ErrNotFound) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if addon.Kind != addons.KindXtream || !addon.Enabled {
		return ErrNotDescribed
	}
	if enriched, _ := s.iptv.Enrichment(ctx, source); !enriched {
		return ErrNotDescribed
	}
	return nil
}

// StopDescribingTitles stops the description of a source's titles,
// running or waiting, forgets that it was asked for, and reports whether
// there was one. The titles described stay so; a source that describes
// its titles after each download describes them again after its next.
func (s *Service) StopDescribingTitles(ctx context.Context, source accounts.ID) (bool, error) {
	if s.iptv == nil {
		return false, nil
	}
	err := s.iptv.RequestDescriptions(ctx, source, false)
	return s.stopRun(&s.titleDescriptions, source), err
}

// TitleDescriptions tells how the descriptions of IPTV sources' titles
// asked for since the server started stand, the last one of each source.
func (s *Service) TitleDescriptions() map[accounts.ID]DescriptionRun {
	return s.titleDescriptions.snapshot()
}

// QueueTitleDescriptions has the titles of a source to describe described
// in the background, when it has some: the iptv service tells it of a
// source that describes its titles after each download, once it was
// added, or changed (see iptv.Service.UseDescribe).
func (s *Service) QueueTitleDescriptions(source accounts.ID) {
	if s.iptv == nil {
		return
	}
	s.queuePending(s.lifetime, source, false)
}

// ResumeTitleDescriptions queues, as the server starts, the descriptions
// of the sources an administrator asked for that did not end, and of
// those that describe their titles after each download.
func (s *Service) ResumeTitleDescriptions(ctx context.Context) error {
	if s.iptv == nil {
		return nil
	}
	sources, err := s.iptv.DescriptionSources(ctx)
	if err != nil {
		return err
	}
	for _, source := range sources {
		s.queuePending(ctx, source, true)
	}
	return nil
}

// queuePending queues the description of a source's titles when it has
// some to describe; asked forgets the administrator's request of one that
// has none left.
func (s *Service) queuePending(ctx context.Context, source accounts.ID, asked bool) {
	counts, err := s.iptv.Described(ctx, source)
	switch {
	case err != nil:
		if ctx.Err() == nil {
			s.logger.Warn("The titles of an IPTV source to describe could not be counted", "source", source, "error", err)
		}
	case counts.Waiting > 0:
		s.queueRun(ctx, &s.titleDescriptions, source)
	case asked:
		if err := s.iptv.RequestDescriptions(ctx, source, false); err != nil && ctx.Err() == nil {
			s.logger.Warn("The request to describe an IPTV source's titles could not be forgotten", "source", source, "error", err)
		}
	}
}

// describeTitles describes a source's titles to describe, counting them
// in state, then forgets that they were asked for, unless they were asked
// for again during the run. A source no longer described, or removed,
// ends the run as stopped, its request forgotten.
func (s *Service) describeTitles(ctx context.Context, source accounts.ID, state *DescriptionRun) error {
	addon, owner, err := s.addons.FindOwner(ctx, source)
	if errors.Is(err, addons.ErrNotFound) {
		return s.notDescribed(ctx, source)
	}
	if err != nil {
		return err
	}
	// A server's source is described with the server's addons that
	// everyone uses (see namesFor); a user's own source with that user's.
	user, shared := accounts.User{}, owner == (accounts.ID{})
	if !shared {
		if s.users == nil {
			return ErrNotDescribed
		}
		if user, err = s.users(ctx, owner); err != nil {
			return err
		}
	}
	src := installed{addon: addon, shared: shared}
	r := &s.titleDescriptions
	r.mu.Lock()
	wait, batch := r.wait, r.batch
	r.mu.Unlock()
	started := s.now()
	ctx = Background(stremio.WithOrigin(ctx, stremio.OriginDescriptions))
	handled := 0
	var after *iptv.PendingTitle
	for {
		titles, err := s.iptv.PendingTitles(ctx, source, after, batch)
		if err != nil || len(titles) == 0 {
			if err == nil {
				err = s.iptv.DescriptionsEnded(ctx, source, started)
			}
			return err
		}
		counts, err := s.iptv.Described(ctx, source)
		if err != nil {
			return err
		}
		r.mu.Lock()
		state.Titles = max(state.Titles, handled+counts.Waiting)
		state.name, state.noID = addon.LogName(), counts.NoID
		r.mu.Unlock()
		v, generation, err := s.describingAddons(ctx, user)
		if err != nil {
			return err
		}
		for i := range titles {
			title := &titles[i]
			// A title takes its turn once it asks an addon, and reads the
			// addons again then: one turned off, removed or limited
			// meanwhile is no longer asked.
			taken := false
			turn := func() (view, error) {
				if !taken {
					taken = true
					if err := s.titleTurns.take(ctx, wait); err != nil {
						return view{}, err
					}
				}
				var err error
				v, generation, err = s.describingAddons(ctx, user)
				return v, err
			}
			var outcome string
			var naming bool
			_, stopped, err := s.waitingOutRateLimits(ctx, wait, title.Meta.ID, func() (bool, error) {
				var err error
				outcome, naming, err = s.describeTitle(ctx, v, src, title, turn)
				return outcome != iptv.DescriptionFailed, err
			})
			if stopped {
				return nil
			}
			if errors.Is(err, ErrNotDescribed) {
				return s.notDescribed(ctx, source)
			}
			if outcome == "" {
				return err
			}
			if outcome == iptv.DescriptionUnserved {
				// Checked against the addons read at generation: a change
				// since leaves the title due.
				if err := s.iptv.RecordUnserved(ctx, source, title.Meta.ID, &title.Listed, naming, generation); err != nil && ctx.Err() == nil {
					s.logger.Warn("How describing an IPTV title went could not be kept", "source", addon.LogName(), "error", err)
				}
			} else {
				s.recordDescription(ctx, src, title.Meta.ID, &title.Listed, outcome, naming)
			}
			if outcome == iptv.DescriptionFailed {
				s.logger.Debug("An IPTV title could not be described: it is tried again later", "source", addon.LogName(), "title", title.Meta.ID, "error", err)
			}
			handled++
			r.mu.Lock()
			switch outcome {
			case iptv.DescriptionDescribed:
				state.Done++
			case iptv.DescriptionFailed:
				state.Failed++
			default:
				state.NotFound++
			}
			r.mu.Unlock()
		}
		after = &titles[len(titles)-1]
	}
}

// notDescribed ends the run of a source whose titles are no longer
// described, or that was removed, as stopped, and forgets its request.
func (s *Service) notDescribed(ctx context.Context, source accounts.ID) error {
	if err := s.iptv.RequestDescriptions(ctx, source, false); err != nil {
		return err
	}
	return errStopped
}

// describingAddons reads the addons that describe a run's titles, for
// user, and before them the addons' generation (see
// iptv.Service.AddonsGeneration): a title no addon of the view serves is
// due again once the addons changed since, a change made while the run
// still used this view included.
func (s *Service) describingAddons(ctx context.Context, user accounts.User) (view, int64, error) {
	generation, err := s.iptv.AddonsGeneration(ctx)
	if err != nil {
		return view{}, 0, err
	}
	v, err := s.view(ctx, user)
	return v, generation, err
}

// describeTitle describes an IPTV source's title as enrich describes it
// once opened, by the first of the view's addons that has a description
// of it: one kept, else the addon's answer, which is not kept. Before its
// first request to an addon, it takes its turn with turn, which returns
// the addons read again. A server's source is described by the addons
// everyone uses only: one that Used by limits would give every user the
// name, age rating and genres of an addon some of them do not use. The
// name, age rating and genres are learned while the list gives the title
// the identifiers it was described by. It returns the outcome (see
// iptv.DescriptionDescribed), iptv.DescriptionUnserved when no addon
// serves the title's identifiers, whether the source names its titles
// after the metadata addons, and the first failure of an addon that did
// not answer. ErrNotDescribed reports a source that no longer describes
// its titles, turned off or removed included; an empty outcome, with its
// error, a turn or addons not read.
func (s *Service) describeTitle(ctx context.Context, v view, source installed, title *iptv.PendingTitle,
	turn func() (view, error)) (outcome string, naming bool, err error) {
	meta := title.Meta
	var failure error
	served, asking := false, false
	for again := true; again; {
		// Read again once its turn came: the source may be turned off,
		// removed, or no longer describe its titles.
		current, err := s.addons.Find(ctx, source.addon.ID)
		if errors.Is(err, addons.ErrNotFound) || err == nil && !current.Enabled {
			return "", false, ErrNotDescribed
		}
		if err != nil {
			return "", false, err
		}
		var enriching bool
		if enriching, naming = s.iptv.Enrichment(ctx, source.addon.ID); !enriching {
			return "", false, ErrNotDescribed
		}
		again, served = false, false
		for candidate, id := range enrichers(v, meta, source.shared) {
			if source.shared && candidate.addon.UsedBy.Listed {
				continue
			}
			served = true
			key := metaKey{candidate.addon.ID, meta.Type, id}
			described, kept := s.keptDescription(ctx, candidate, key, inDatabase)
			if !kept {
				if s.absentFrom(candidate, key) {
					continue
				}
				if !asking {
					// Its turn come, the title is described with the
					// addons as they are then.
					asking, again = true, true
					if v, err = turn(); err != nil {
						return "", naming, err
					}
					break
				}
				if described, err = s.fetchMeta(ctx, candidate, meta.Type, id); err != nil {
					if ctx.Err() != nil {
						return "", naming, ctx.Err()
					}
					if noDescription(err) {
						s.absent.Put(key, metaAbsence{absenceOf(candidate), saidNone(err)})
					} else if failure == nil {
						failure = err
					}
					continue
				}
			}
			named := s.nameAfter(ctx, source, candidate, meta, &title.Listed, &described, naming)
			if source.shared {
				if listed, err := s.iptv.StillListed(ctx, source.addon.ID, meta.ID, title.Listed); err == nil && listed {
					s.learnDescribedTraits(ctx, v, enriched(meta, described, named))
				}
			}
			return iptv.DescriptionDescribed, naming, nil
		}
	}
	switch {
	case failure != nil:
		return iptv.DescriptionFailed, naming, failure
	case !served:
		return iptv.DescriptionUnserved, naming, nil
	}
	return iptv.DescriptionNotFound, naming, nil
}

// learnDescribedTraits keeps the age rating and genres an IPTV title's
// description gives on its record, when it has one, as opening the title
// keeps them (see completed).
func (s *Service) learnDescribedTraits(ctx context.Context, v view, meta stremio.Meta) {
	kind, ok := titleKind(meta.Type)
	if !ok {
		return
	}
	r, err := s.load(ctx, itemID(titleKey(kind, meta.ID)))
	if err != nil {
		return
	}
	s.learnTraits(ctx, r, meta, s.now(), v.country)
}

// titleDescriptionsEnded logs the end of the description of a source's
// titles.
func (s *Service) titleDescriptionsEnded(source accounts.ID, state DescriptionRun, err error) {
	if state.State == RefreshFailed {
		s.logger.Warn("An IPTV source's titles could not be described", "source", source, "name", state.name, "error", err)
	}
	s.logger.Info("The description of an IPTV source's titles ended", "source", source, "name", state.name, "state", state.State,
		"titles", state.Titles, "described", state.Done, "not_found", state.NotFound, "failed", state.Failed, "no_id", state.noID,
		"took", state.Ended.Sub(state.Started).Round(time.Second))
}
