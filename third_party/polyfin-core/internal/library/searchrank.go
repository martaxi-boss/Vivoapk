package library

import (
	"cmp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/moodiness/polyfin/internal/eclipse"
	"github.com/moodiness/polyfin/internal/iptv"
)

// Searches rank what their sources found by how its name matches the term
// (see match), instead of taking one title of each source in turn: a
// title named as the term comes first, whichever addon found it. Within a
// match, results keep the order the sources gave: each source's own
// ranking, the sources taking turns in their order (see interleave), so
// that a source's rank breaks the ties. Names compare as matching
// compares titles (see iptv.FoldName): without regard to case, accents,
// compatibility forms or punctuation. A title an addon found though its
// name matches no word of the term, by an alias, a translation or a name
// in another script, ranks last but is kept: the addon had a reason to
// find it. A name starting with the term as a word ranks with the other
// names starting with it: a recent "Starfall" the addons rank first keeps
// its place among the many "Star …" titles of a search for "star".

// match is how a name matches a search term, the best first.
type match int

const (
	// matchExact is the name itself.
	matchExact match = iota
	// matchPrefix is a name starting with the term.
	matchPrefix
	// matchAllWords is a name holding every word of the term.
	matchAllWords
	// matchSomeWords is a name holding some words of the term.
	matchSomeWords
	// matchNone is a name holding no word of the term.
	matchNone
)

// searchTerm is a term as names are matched against it: folded, its
// words, and the scripts its letters are written in (see scriptOf).
type searchTerm struct {
	folded  string
	words   []string
	scripts []*unicode.RangeTable
}

func newSearchTerm(term string) searchTerm {
	folded := iptv.FoldName(term)
	t := searchTerm{folded: folded, words: strings.Fields(folded)}
	for _, r := range folded {
		if script := scriptOf(r); script != nil && !slices.Contains(t.scripts, script) {
			t.scripts = append(t.scripts, script)
		}
	}
	return t
}

// scripts are the scripts names are told apart by (see otherScript).
var scripts = []*unicode.RangeTable{
	unicode.Latin, unicode.Cyrillic, unicode.Greek, unicode.Armenian, unicode.Georgian, unicode.Arabic, unicode.Hebrew,
	unicode.Han, unicode.Hiragana, unicode.Katakana, unicode.Hangul, unicode.Thai, unicode.Lao, unicode.Khmer,
	unicode.Myanmar, unicode.Devanagari, unicode.Bengali, unicode.Tamil, unicode.Telugu, unicode.Ethiopic,
}

// scriptOf is the script of the letter r among scripts, nil for another
// character.
func scriptOf(r rune) *unicode.RangeTable {
	for _, script := range scripts {
		if unicode.Is(script, r) {
			return script
		}
	}
	return nil
}

// otherScript reports whether name holds a letter of a script none of
// t's letters are written in: a song found under its name in another
// script, which no word of the term can match.
func (t searchTerm) otherScript(name string) bool {
	for _, r := range name {
		if script := scriptOf(r); script != nil && !slices.Contains(t.scripts, script) {
			return true
		}
	}
	return false
}

// match is how the best of names matches t.
func (t searchTerm) match(names ...string) match {
	best := matchNone
	for _, name := range names {
		if name != "" {
			best = min(best, t.matchFolded(iptv.FoldName(name)))
		}
	}
	return best
}

// matchAcross is how a name matches t, its words counted across the name
// and others too: a song's title, with its artists and album, holds every
// word of "artist title".
func (t searchTerm) matchAcross(name string, others ...string) match {
	if m := t.match(name); m <= matchPrefix {
		return m
	}
	return t.wordsMatch(iptv.FoldName(strings.Join(append([]string{name}, others...), " ")))
}

func (t searchTerm) matchFolded(name string) match {
	switch {
	case t.folded == "":
		return matchNone
	case name == t.folded:
		return matchExact
	case strings.HasPrefix(name, t.folded):
		return matchPrefix
	}
	return t.wordsMatch(name)
}

// minInnerWord is the fewest characters a word of a term has to count
// when a name holds it within a longer word: a compound, as German, Dutch
// and the Nordic languages write them ("Velmorkrieg" for "krieg"), where
// shorter words held so are mostly coincidences ("Heart" for "art").
const minInnerWord = 5

// holdsWithin reports whether name holds a word of t of minInnerWord
// characters or more within one of its words.
func (t searchTerm) holdsWithin(name string) bool {
	folded := iptv.FoldName(name)
	return slices.ContainsFunc(t.words, func(word string) bool {
		return utf8.RuneCountInString(word) >= minInnerWord && strings.Contains(folded, word)
	})
}

// wordsMatch is how many words of t a folded name holds: as the start of
// one of its words, or anywhere in it for a word of a script written
// without spaces between words (see unspaced).
func (t searchTerm) wordsMatch(name string) match {
	nameWords := strings.Fields(name)
	held := 0
	for _, word := range t.words {
		if strings.ContainsFunc(word, unspaced) && strings.Contains(name, word) ||
			slices.ContainsFunc(nameWords, func(w string) bool { return strings.HasPrefix(w, word) }) {
			held++
		}
	}
	switch {
	case held == 0:
		return matchNone
	case held == len(t.words):
		return matchAllWords
	}
	return matchSomeWords
}

// unspaced reports whether r is of a script often written without spaces
// between words, where a word or name may be a single character: Han,
// Kana or Hangul.
func unspaced(r rune) bool {
	return unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana, unicode.Hangul)
}

// ranked sorts list by the match of each element, those of a match
// keeping their order, and returns the match of each, in the new order.
func ranked[T any](list []T, matchOf func(T) match) []match {
	type ranking struct {
		m match
		v T
	}
	rankings := make([]ranking, len(list))
	for i, v := range list {
		rankings[i] = ranking{matchOf(v), v}
	}
	slices.SortStableFunc(rankings, func(a, b ranking) int { return cmp.Compare(a.m, b.m) })
	matches := make([]match, len(list))
	for i, r := range rankings {
		list[i], matches[i] = r.v, r.m
	}
	return matches
}

// musicMatch is how a music addon's result matches t: a song by its
// title, its words counted across its artists and album too; an album
// or a playlist by its title, its words counted across its artists or
// its creator too; an artist by their name.
func (t searchTerm) musicMatch(e *musicEntry) match {
	others := append([]string{e.Artist, e.AlbumArtist}, e.Artists...)
	switch e.Type {
	case eclipse.TypeArtist:
		return t.match(e.Title)
	case eclipse.TypeTrack:
		others = append(others, e.Album)
	}
	return t.matchAcross(e.Title, others...)
}
