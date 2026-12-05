package library

import (
	"cmp"
	"regexp"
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
// compatibility forms or punctuation. A word of the term a name holds
// only nearly, misspelt by a letter, counts after the words it holds as
// typed (see near): an addon that corrected the spelling found the
// right names. A title an addon found though its name matches no word of
// the term, by an alias, a translation or a name in another script,
// ranks last but is kept: the addon had a reason to find it. A name
// starting with the term as a word ranks with the other names starting
// with it: a recent "Starfall" the addons rank first keeps its place
// among the many "Star …" titles of a search for "star".

// match is how a name matches a search term, the best first.
type match int

const (
	// matchExact is the name itself.
	matchExact match = iota
	// matchBy is music by the artist the term names, or of the album it
	// names (see musicMatch).
	matchBy
	// matchPrefix is a name starting with the term.
	matchPrefix
	// matchAllWords is a name holding every word of the term.
	matchAllWords
	// matchNearWords is a name holding every word of the term, some only
	// nearly (see near).
	matchNearWords
	// matchSomeWords is a name holding some words of the term, as typed
	// or nearly.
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
	// nearable tells, for each of words, whether a name may hold it
	// nearly (see near): a word of minNearWord letters or more, but in
	// Han, Kana or Hangul, where a character is often a word of its own
	// and a Hangul syllable folds to two or three letters (see
	// iptv.Fold), and in Thai, Lao, Khmer or Burmese, whose vowel and tone
	// marks folding leaves out: a character apart there is another word.
	nearable []bool
}

func newSearchTerm(term string) searchTerm {
	folded := iptv.FoldName(term)
	t := searchTerm{folded: folded, words: strings.Fields(folded)}
	for _, r := range folded {
		if script := scriptOf(r); script != nil && !slices.Contains(t.scripts, script) {
			t.scripts = append(t.scripts, script)
		}
	}
	t.nearable = make([]bool, len(t.words))
	for i, word := range t.words {
		t.nearable[i] = utf8.RuneCountInString(word) >= minNearWord && !strings.ContainsFunc(word, func(r rune) bool {
			return unspaced(r) || unicode.In(r, unicode.Thai, unicode.Lao, unicode.Khmer, unicode.Myanmar)
		})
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
// without spaces between words (see unspaced), or nearly as one of its
// words (see near), when it may be held so (see nearable).
func (t searchTerm) wordsMatch(name string) match {
	nameWords := strings.Fields(name)
	held, nearly := 0, 0
	for i, word := range t.words {
		switch {
		case strings.ContainsFunc(word, unspaced) && strings.Contains(name, word) ||
			slices.ContainsFunc(nameWords, func(w string) bool { return strings.HasPrefix(w, word) }):
			held++
		case t.nearable[i] && slices.ContainsFunc(nameWords, func(w string) bool { return near(word, w) }):
			nearly++
		}
	}
	switch {
	case held == len(t.words):
		return matchAllWords
	case held+nearly == len(t.words):
		return matchNearWords
	case held+nearly > 0:
		return matchSomeWords
	}
	return matchNone
}

// minNearWord is the fewest letters a word of a term has for a name to
// hold it nearly: shorter words a letter apart are mostly other words
// ("love" and "live"). A word of twice as many letters, less one, may be
// two letters apart.
const minNearWord = 5

// near reports whether the folded word of a name is word misspelt, as
// typed by hand: starting with the same letter, it is one letter added,
// left out or changed, or two next to each other swapped ("lanetrna" for
// "lanterna", "rapsody" for "rhapsody"), two such for a long word. A word
// that only starts with word is held as typed, not nearly. Only the words
// of a term that are nearable are asked (see searchTerm).
func near(word, nameWord string) bool {
	a, b := []rune(word), []rune(nameWord)
	if len(a) < minNearWord || len(b) == 0 || a[0] != b[0] {
		return false
	}
	most := 1
	if len(a) >= 2*minNearWord-1 {
		most = 2
	}
	if len(a)-len(b) > most || len(b)-len(a) > most {
		return false
	}
	return editDistance(a, b) <= most
}

// editDistance is how many letters added, left out or changed, or pairs
// of letters next to each other swapped, make a of b (the optimal string
// alignment distance).
func editDistance(a, b []rune) int {
	// rows holds the distances of the two rows before the current one, and
	// the current one.
	rows := make([]int, 3*(len(b)+1))
	before, previous, current := rows[:len(b)+1], rows[len(b)+1:2*(len(b)+1)], rows[2*(len(b)+1):]
	for j := range previous {
		previous[j] = j
	}
	for i := 1; i <= len(a); i++ {
		current[0] = i
		for j := 1; j <= len(b); j++ {
			changed := 1
			if a[i-1] == b[j-1] {
				changed = 0
			}
			current[j] = min(previous[j]+1, current[j-1]+1, previous[j-1]+changed)
			if i > 1 && j > 1 && a[i-1] == b[j-2] && a[i-2] == b[j-1] {
				current[j] = min(current[j], before[j-2]+1)
			}
		}
		before, previous, current = previous, current, before
	}
	return previous[len(b)]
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
// its creator too; an artist by their name. A song, an album or a
// playlist by the artist the term names, or a song of the album it
// names, ranks after the names that are the term and before those that
// start with it (see by): a search of an artist lists the artist's songs
// before the uploads named after the artist.
func (t searchTerm) musicMatch(e *musicEntry) match {
	artists := append([]string{e.Artist, e.AlbumArtist}, e.Artists...)
	switch e.Type {
	case eclipse.TypeArtist:
		return t.match(e.Title)
	case eclipse.TypeTrack:
		m := t.matchAcross(e.Title, append(artists, e.Album)...)
		if m > matchBy && (t.by(artists) || t.folded != "" && iptv.FoldName(e.Album) == t.folded) {
			return matchBy
		}
		return m
	}
	if m := t.matchAcross(e.Title, artists...); m <= matchBy || !t.by(artists) {
		return m
	}
	return matchBy
}

// artistJoins are what an artist field joins the artists it names
// together with.
var artistJoins = regexp.MustCompile(`(?i)\s*(?:[&,/;+×＆、]|\b(?:x|feat(?:uring|\.)?|ft\.?|with|vs\.?)\s)\s*`)

// by reports whether t names one of artists: its whole name, or the
// artists of a run of the parts it joins (see artistJoins), wherever in
// the field: "velmor" names "Velmor & Amber Club" and "Amber Club feat.
// Velmor", "velmor & amber" names "Velmor & Amber, Tide", but none names
// a longer name ("Velmor Quartet", "Velmors").
func (t searchTerm) by(artists []string) bool {
	if t.folded == "" {
		return false
	}
	return slices.ContainsFunc(artists, func(artist string) bool {
		folded := iptv.FoldName(artist)
		switch {
		case folded == t.folded:
			return true
		case !strings.Contains(" "+folded+" ", " "+t.folded+" "):
			return false
		}
		// A run of parts starts at the field's start or after a joiner,
		// and ends at its end or before one.
		joins := artistJoins.FindAllStringIndex(artist, -1)
		starts, ends := []int{0}, make([]int, 0, len(joins)+1)
		for _, join := range joins {
			starts, ends = append(starts, join[1]), append(ends, join[0])
		}
		ends = append(ends, len(artist))
		for _, start := range starts {
			for _, end := range ends {
				if end <= start {
					continue
				}
				run := iptv.FoldName(artist[start:end])
				if run == t.folded {
					return true
				}
				// A longer run folds to a longer name.
				if len(run) > len(t.folded) {
					break
				}
			}
		}
		return false
	})
}
