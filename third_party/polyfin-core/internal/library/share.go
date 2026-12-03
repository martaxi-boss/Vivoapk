package library

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/moodiness/polyfin/internal/accounts"
)

// ErrNotShareable reports a title a share link cannot open: neither a
// movie nor an episode.
var ErrNotShareable = errors.New("only a movie or an episode can be shared")

// Shareable returns the title id names when user may give it through a
// share link: a movie or an episode they may see, parental control,
// blocked genres and the titles they hid applying. ErrNotFound reports a
// title they may not see, ErrNotShareable one of another kind.
func (s *Service) Shareable(ctx context.Context, user accounts.User, id accounts.ID) (Item, error) {
	item, err := s.Item(ctx, user, id)
	if err != nil {
		return Item{}, err
	}
	if item.Kind != KindMovie && item.Kind != KindEpisode {
		return Item{}, ErrNotShareable
	}
	hidden, err := s.HiddenTitles(ctx, user)
	if err != nil {
		return Item{}, err
	}
	if hidden.Hides(item) {
		return Item{}, ErrNotFound
	}
	return item, nil
}

// ShareTitles finds up to limit movies and series for user to share, as
// Search finds them for term: those the search catalogs of their addons
// find, and those Polyfin keeps from the catalogs of their addons, as
// their libraries and home rows listed them (see storedTitles), so that a
// catalog without a search extra is found as far as it was listed, and a
// kept title holding a long word of the term within a compound too.
// Titles their parental control, blocked genres or the addons they do not
// use (see addons.UsedBy) keep from them are left out, and so are the
// kept titles they hid; the caller leaves out those the addons found that
// they hid.
func (s *Service) ShareTitles(ctx context.Context, user accounts.User, term string, limit int) ([]Item, error) {
	term = strings.TrimSpace(term)
	if term == "" || limit <= 0 {
		return nil, nil
	}
	return s.searchFor(ctx, user, term, []Kind{KindMovie, KindSeries}, limit, true)
}

// ShareTitle names a title as share links list it: a movie with its year,
// an episode with its series, season and number.
func ShareTitle(item Item) string {
	switch {
	case item.Kind == KindEpisode:
		name := fmt.Sprintf("%s S%02dE%02d", item.SeriesName, item.ParentIndexNumber, item.IndexNumber)
		if item.Name != "" {
			name += " · " + item.Name
		}
		return name
	case item.ProductionYear > 0:
		return item.Name + " (" + strconv.Itoa(item.ProductionYear) + ")"
	}
	return item.Name
}
