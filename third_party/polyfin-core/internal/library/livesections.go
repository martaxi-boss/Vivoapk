package library

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/moodiness/polyfin/internal/addons"
	"github.com/moodiness/polyfin/internal/stremio"
)

// Live TV catalogs too large to be read whole.
//
// An addon's TV catalog is read whole, its pages as any catalog's. Some
// addons build that whole list by reading each of their sections in turn,
// which they also offer as the catalog's genres, and answer it too late
// or too large to be read (see stremio.Client): such a catalog would list
// no channels at all. When its whole list fails for that, too large or
// too slow, before any of it could be read, and it offers from 1 to
// liveSectionsMost genres, it is read
// by section instead, each section as a library narrowed to that genre
// reads it, and it is remembered so for tooLargeWait, in memory, so that
// its refreshes go straight to its sections without paying the whole
// list's limits each time. After that wait the whole list is read again,
// and the catalog is read whole again once it answers. Any other failure
// of the whole list is that of any catalog, the sections left unread.
//
// A catalog that requires a genre and offers several, often one per
// language or country, has no whole list: asked for one, it answers its
// first genre's channels only. Such a catalog is always read by section,
// its first liveSectionsMost genres, each section a request per refresh.
//
// Read by section, a channel several sections list is kept once, in the
// first of them, and channels are numbered in the order the manifest
// offers the sections. A channel takes its section as its group (see
// channelGroup), unless the addon gives it a genre, which stays its
// group. A section that cannot be read lists the channels before its
// failure only, its pages kept still showing, and the other sections
// list as ever; the list is then incomplete, which keeps the guide
// mappings of the channels it lacks (see automap). A section's first page
// is read alone, and the rest of it only when that page is full: as long
// as the longest first page of the catalog's sections. The rest is then
// read a page at a time, and ends at a page shorter than that (see
// source.stepwise).

const (
	// liveSectionsMost is the most sections a live TV catalog is read by.
	liveSectionsMost = 30
	// tooLargeWait is how long a live TV catalog whose whole list was too
	// large or too slow is read by section before its whole list is read
	// again.
	tooLargeWait = 24 * time.Hour
)

// liveSections returns the sections src's live TV catalog may be read
// by, in the order its manifest offers them, or none: from 1 to
// liveSectionsMost of them, or the first liveSectionsMost of a catalog
// that requires a genre (see genreRequired).
func liveSections(src source) []string {
	if src.genre != "" || own(src.addon.addon) {
		return nil
	}
	var sections []string
	for _, option := range addons.Genres(src.catalog) {
		if strings.TrimSpace(option) != "" && !slices.Contains(sections, option) {
			sections = append(sections, option)
		}
	}
	if len(sections) > liveSectionsMost {
		if !genreRequired(src.catalog) {
			return nil
		}
		sections = sections[:liveSectionsMost]
	}
	return sections
}

// genreRequired reports whether a live TV catalog requires a genre and
// offers several: its whole list, asked for with its first genre as
// Stremio requires, holds that genre's channels only, so it is always
// read by section. A catalog that requires its only genre is read whole,
// with that genre.
func genreRequired(catalog stremio.Catalog) bool {
	for _, extra := range catalog.Extra {
		if extra.Name == "genre" {
			return extra.IsRequired && len(extra.Options) > 1
		}
	}
	return false
}

// liveChannels lists the channels of src's live TV catalog, at most the
// view's channel limit, and whether they are all it lists: read whole,
// or by section when it requires a genre or once the whole list was too
// large or too slow before any of it could be read. A catalog read whole
// fails as any catalog, with the channels before its failure, which a
// whole list failing past its first pages keeps; read by section, it
// fails only when no section could be read, and logs the sections that
// could not be.
func (s *Service) liveChannels(ctx context.Context, v view, src source) ([]stremio.Meta, bool, error) {
	limit := v.limit(src)
	sections := liveSections(src)
	if len(sections) == 0 || !genreRequired(src.catalog) && !s.readsBySection(src) {
		metas, _, err := s.window(ctx, v, src, 0, limit)
		if err == nil || len(metas) > 0 || len(sections) == 0 || ctx.Err() != nil || !tooLargeOrSlow(err) {
			return metas, err == nil, err
		}
		s.noteTooLarge(src, err)
	}
	return s.sectionChannels(ctx, v, src, sections, limit)
}

// tooLargeOrSlow reports whether err is a page larger than Polyfin reads,
// or one the addon did not answer in time.
func tooLargeOrSlow(err error) bool {
	return errors.Is(err, stremio.ErrTooLarge) || stremio.FailureOf(err) == stremio.FailureTimeout
}

func tooLargeRef(src source) catalogRef {
	return catalogRef{src.addon.addon.ID, src.catalog.Type, src.catalog.ID, ""}
}

// readsBySection reports whether src's catalog is read by section, its
// whole list too large or too slow within tooLargeWait.
func (s *Service) readsBySection(src source) bool {
	_, ok := s.tooLarge.Get(tooLargeRef(src))
	return ok
}

// noteTooLarge remembers that the whole list of src's catalog was too
// large or too slow for err, and logs it once a wait.
func (s *Service) noteTooLarge(src source, err error) {
	ref := tooLargeRef(src)
	s.tooLargeMu.Lock()
	_, noted := s.tooLarge.Get(ref)
	if !noted {
		s.tooLarge.Put(ref, s.now())
	}
	s.tooLargeMu.Unlock()
	if !noted {
		s.logger.Info("A live TV catalog is too large or too slow to read whole: it is read by section for a day",
			"addon", src.addon.addon.LogName(), "catalog", src.catalog.ID, "error", err)
	}
}

// sectionChannels lists the channels of src's catalog by section (see
// liveChannels).
func (s *Service) sectionChannels(ctx context.Context, v view, src source, sections []string, limit int) ([]stremio.Meta, bool, error) {
	lists := make([][]stremio.Meta, len(sections))
	errs := make([]error, len(sections))
	firsts := make([]int, len(sections))
	read := func(each func(i int, narrowed source)) {
		var group errgroup.Group
		group.SetLimit(catalogHostFetches)
		for i, section := range sections {
			if errs[i] != nil {
				continue
			}
			narrowed := src
			narrowed.genre = section
			group.Go(func() error {
				each(i, narrowed)
				return nil
			})
		}
		_ = group.Wait()
	}
	// The first pages, then, a page at a time, the rest of the sections
	// whose first page is full.
	read(func(i int, narrowed source) {
		first := narrowed
		first.first = true
		lists[i], _, errs[i] = s.window(ctx, v, first, 0, limit)
		if errs[i] == nil && narrowed.paged() {
			if page, err := s.readPage(ctx, narrowed, 0); err == nil {
				firsts[i] = len(page)
			}
		}
	})
	if err := ctx.Err(); err != nil {
		return nil, false, err
	}
	full := slices.Max(firsts)
	read(func(i int, narrowed source) {
		if firsts[i] > 0 && firsts[i] >= full {
			narrowed.stepwise = true
			lists[i], _, errs[i] = s.window(ctx, v, narrowed, 0, limit)
		}
	})
	if err := ctx.Err(); err != nil {
		return nil, false, err
	}
	var metas []stremio.Meta
	seen := map[string]bool{}
	answered := 0
	for i, list := range lists {
		if errs[i] != nil {
			if ctx.Err() == nil {
				s.logger.Warn("A section of a live TV catalog could not be listed", "addon", src.addon.addon.LogName(),
					"catalog", src.catalog.ID, "section", sections[i], "error", errs[i])
			}
		} else {
			answered++
		}
		for _, meta := range list {
			if len(metas) == limit {
				break
			}
			if meta.ID != "" && seen[meta.ID] {
				continue
			}
			seen[meta.ID] = true
			metas = append(metas, inSection(meta, sections[i]))
		}
	}
	complete := answered == len(sections)
	if answered == 0 {
		return metas, false, fmt.Errorf("no section could be listed: %w", errors.Join(errs...))
	}
	return metas, complete, nil
}

// inSection gives a channel without a genre its section as its genre,
// and so as its group; a channel the addon gives a genre keeps it.
func inSection(meta stremio.Meta, section string) stremio.Meta {
	if len(meta.Genres) > 0 && strings.TrimSpace(meta.Genres[0]) != "" {
		return meta
	}
	meta.Genres = append([]string{section}, meta.Genres...)
	return meta
}
