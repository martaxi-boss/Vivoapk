package library

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

// Searches find the movies and series Polyfin keeps too, asking no addon:
// those the catalogs of the user's addons listed, in their libraries,
// home rows or searches, as Polyfin recorded them (see record), read
// through the indexes of their names (see migrations 0220 and 0299).
// They answer at once, while the addons search: a title a library listed
// lately that no search catalog finds, or that an addon too slow for the
// search would have found, is found still. A local folder's and an IPTV
// source's titles are left to their own search catalogs, which read their
// stored lists. What the user does not reach, hid, may not see, or waits
// for the digital release of is left out, as from every listing; the kept
// titles are judged by what is known of them, starting no lookup, so that
// the addons' titles of the same request keep every lookup they need.

// storedSearchBound bounds a search of the stored titles: one past it
// finds none, and the search answers with what the addons found.
const storedSearchBound = 500 * time.Millisecond

// storedSearchReads is how many titles holding the words of the term a
// search of the stored titles reads at most, before picking those named
// most like it: a word as common as "the" matches thousands, each read
// from its row. A title named as the term is read apart, always.
const storedSearchReads = 1000

// maxIndexedName is the longest name, in bytes, the index of the stored
// titles' names by their bytes holds (see migration 0299): names are cut
// at that length as Polyfin keeps them, but those kept before may be
// longer.
const maxIndexedName = 1 << 10

// minStoredWord is the fewest characters a word of the term has for the
// stored titles to be searched by it: the index of the names' trigrams
// serves words of three characters or more. A term without such a word
// finds the stored titles whose name starts with it, or one of its words.
const minStoredWord = 3

// maxStoredWords bounds the words a search of the stored titles matches,
// the longest ones.
const maxStoredWords = 6

// storedTerm is a term as the stored names are searched by it: in its
// compatibility form (NFKC), such as full-width letters as letters, in
// lower case, as the index holds names, accents kept.
func storedTerm(term string) string {
	return strings.ToLower(strings.TrimSpace(norm.NFKC.String(term)))
}

// storedWords are the words of a stored term (see storedTerm) the stored
// titles are searched by, apart where the ranking parts them (see
// iptv.FoldName), the longest first (see minStoredWord, maxStoredWords).
func storedWords(term string) []string {
	words := strings.FieldsFunc(term, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r) && !unicode.IsMark(r)
	})
	words = slices.DeleteFunc(words, func(word string) bool { return utf8.RuneCountInString(word) < minStoredWord })
	slices.SortFunc(words, func(a, b string) int {
		return cmp.Or(cmp.Compare(utf8.RuneCountInString(b), utf8.RuneCountInString(a)), strings.Compare(a, b))
	})
	words = slices.Compact(words)
	return words[:min(len(words), maxStoredWords)]
}

// letterOrDigit reports whether r is a letter or a digit, of any script.
func letterOrDigit(r rune) bool { return unicode.IsLetter(r) || unicode.IsNumber(r) }

// storedTitles returns up to count of the stored movies and series of the
// given kinds that the term finds: named as it, holding every word it is
// searched by (see storedWords), or, without such a word, with a word
// starting with it, without regard to case. The term is read in its
// compatibility form and as typed, so that both a full-width "ＶＥＬＭＯＲ"
// and a "9½" a name holds find it. Those named as the term come first,
// then those starting with it, those with the most words starting a word
// of their name, then those listed last; those matching no word of it
// (see searchTerm) are left out, but, when within is set, as for the
// share search, those holding a long word of it within one of theirs
// (see holdsWithin): a compound in the share search, mostly another word
// in a search ("Mother" for "other"). A term without a letter or a digit
// finds none: the index of names could not serve it. Those the user does
// not reach, has hidden, may not see, or waits for the digital release of
// are left out, as far as it is known: a title whose rating, genres or
// release is not known yet is left out, without a lookup.
func (s *Service) storedTitles(ctx context.Context, v view, term string, kinds []Kind, count int, within bool) ([]record, error) {
	var stored []string
	for _, kind := range kinds {
		if kind == KindMovie || kind == KindSeries {
			stored = append(stored, string(kind))
		}
	}
	name := storedTerm(term)
	// A record keeps its addon as JSON (see record).
	var addonIDs []string
	for _, entry := range v.addons {
		if own(entry.addon) {
			continue
		}
		data, err := json.Marshal(entry.addon.ID)
		if err != nil {
			return nil, err
		}
		addonIDs = append(addonIDs, string(data))
	}
	if count <= 0 || len(stored) == 0 || !strings.ContainsFunc(name, letterOrDigit) || len(addonIDs) == 0 {
		return nil, nil
	}
	forms := []string{name}
	if typed := strings.ToLower(strings.TrimSpace(term)); typed != name && strings.ContainsFunc(typed, letterOrDigit) {
		forms = append(forms, typed)
	}
	// Twice as many as wanted leaves room for those the user cannot reach.
	args := []any{stored, addonIDs, name, storedSearchReads, 2 * count}
	column := `lower(data->'meta'->>'name')`
	exact := column + ` = $3`
	var held []string
	for i, form := range forms {
		if i > 0 {
			args = append(args, form)
			exact += ` OR ` + column + ` = $` + strconv.Itoa(len(args))
		}
		words := storedWords(form)
		if len(words) == 0 {
			args = append(args, startingWith(form), "% "+startingWith(form))
			held = append(held, column+` LIKE $`+strconv.Itoa(len(args)-1)+` OR `+column+` LIKE $`+strconv.Itoa(len(args)))
			continue
		}
		var all []string
		for _, word := range words {
			args = append(args, containing(word))
			all = append(all, column+` LIKE $`+strconv.Itoa(len(args)))
		}
		held = append(held, strings.Join(all, " AND "))
	}
	// Those named as the term, then starting with it, then those with the
	// most words starting a word of their name.
	order := `found.name = $3 DESC, starts_with(found.name, $3) DESC, `
	if words := storedWords(name); len(words) > 0 {
		starts := make([]string, 0, len(words))
		for _, word := range words {
			args = append(args, "% "+likeEscaper.Replace(word)+"%")
			starts = append(starts, `(' ' || regexp_replace(found.name, '[^[:alnum:]]+', ' ', 'g') LIKE $`+strconv.Itoa(len(args))+`)::int`)
		}
		order += `(` + strings.Join(starts, " + ") + `) DESC, `
	}
	// The kinds are written out, for prepared plans to use the indexes of
	// the titles' names: the one of their trigrams for the words and the
	// start of a short term, the one of their bytes for the exact name,
	// which holds the names of maxIndexedName bytes at most. Names past
	// that are not read as the exact name; they are still found by their
	// words.
	where := `FROM items WHERE kind IN ('movie', 'series') AND kind = ANY($1::text[]) AND data->'addon' = ANY($2::text[]::jsonb[])`
	query := `SELECT item.id, item.key, item.data FROM (
		SELECT id, ` + column + ` AS name, updated_at ` + where + ` AND octet_length(data->'meta'->>'name') <= ` + strconv.Itoa(maxIndexedName) + ` AND (` + exact + `)
		UNION (SELECT id, ` + column + `, updated_at ` + where + ` AND ((` + strings.Join(held, ") OR (") + `)) LIMIT $4)) AS found
		JOIN items AS item ON item.id = found.id
		ORDER BY ` + order + `found.updated_at DESC, found.id LIMIT $5`
	bounded, cancel := context.WithTimeout(ctx, storedSearchBound)
	defer cancel()
	records, err := s.loadRows(bounded, query, args...)
	if err != nil {
		if ctx.Err() == nil && errors.Is(bounded.Err(), context.DeadlineExceeded) {
			s.logger.Debug("A search of the stored titles ran past its bound", "bound", storedSearchBound)
			return nil, nil
		}
		return nil, err
	}
	t := newSearchTerm(term)
	records = slices.DeleteFunc(records, func(r record) bool {
		return r.Meta == nil || v.hidden[r.ID] || !v.reaches(r) || t.match(r.Meta.Name) == matchNone && !(within && t.holdsWithin(r.Meta.Name))
	})
	// The kept titles are judged by what is known of them: they start no
	// lookup and wait for none, which the addons' titles of the same
	// request need (see lookUpTraits and held), nor ask again about the
	// releases known lately (see releasesLater).
	judged := v.withoutWait()
	judged.lookups, judged.held = new(atomic.Int32), new(atomic.Bool)
	judged.lookups.Store(maxRatingLookups)
	known := withKeptOnly(ctx)
	records, _ = s.visible(known, judged, records)
	records, _ = s.released(known, judged, records)
	return records[:min(count, len(records))], nil
}

// titleKeys are the keys a title is known by in a search: its item, its
// IMDb identifier, and its kind with its TMDB or TheTVDB identifier, as
// the identifiers of one title may differ among addons.
func titleKeys(item Item) []string {
	keys := append(listedKeys(item), item.ID.String())
	if tvdb := item.ProviderIDs["Tvdb"]; tvdb != "" {
		keys = append(keys, string(item.Kind)+"|tvdb|"+tvdb)
	}
	return keys
}

// withStored adds to the items a search found the stored titles among
// records (see storedTitles), described as stored, each once, but those
// that are one of items: a title known by a key of theirs (see
// titleKeys), which the addon that found it describes.
func (s *Service) withStored(ctx context.Context, v view, items []Item, records []record, kinds []Kind) []Item {
	found := make(map[string]bool, 3*len(items))
	for _, item := range items {
		for _, key := range titleKeys(item) {
			found[key] = true
		}
	}
	for _, item := range s.titleItems(ctx, v, records, kinds) {
		keys := titleKeys(item)
		if slices.ContainsFunc(keys, func(key string) bool { return found[key] }) {
			continue
		}
		items = append(items, item)
		for _, key := range keys {
			found[key] = true
		}
	}
	return items
}
