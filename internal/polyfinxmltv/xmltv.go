// Original moodiness/polyfin v0.100.1 internal/xmltv/xmltv.go (MIT).
// See third_party/polyfin/LICENSE and PROVENANCE.md.
// Package xmltv reads guides in the XMLTV format, which IPTV providers
// publish beside their channel lists, and matches their channels with the
// names channels are listed under.
package xmltv

import (
	"archive/zip"
	"bufio"
	"bytes"
	"compress/gzip"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"regexp"
	"strconv"
	"strings"
	"time"

	"golang.org/x/text/encoding/htmlindex"
)

// MaxSize is how many bytes of a guide are downloaded at most. A
// compressed guide may expand to maxExpansion times as much XML, which
// bounds the work a small file can cause. One element of the guide, a
// channel or a programme, takes maxElement bytes of that XML at most,
// and so does any comment, text or other markup around them: it is what
// is held at once. Of what an element repeats, names, titles, categories
// or icons, the first maxRepeated of each are kept.
const (
	MaxSize      = 300 << 20
	maxExpansion = 4
	maxElement   = 1 << 20
	maxRepeated  = 64
)

var (
	// ErrTooLarge reports a guide over the size limit, or holding an
	// element over its own.
	ErrTooLarge = errors.New("the guide is too large")
	// ErrMalformed reports a document that is not an XMLTV guide.
	ErrMalformed = errors.New("not an XMLTV guide")
)

// Channel is a channel of a guide, with the names it goes by and its
// icon's http or https address, if any.
type Channel struct {
	ID    string
	Names []string
	Icon  string
}

// Programme is a programme of a guide's channel. Season and Episode count
// from 1; 0 when the guide does not number it. New and PreviouslyShown
// are the guide's marks, <new/> and <previously-shown>: a programme marked
// new is not taken as previously shown.
type Programme struct {
	Channel         string
	Start, Stop     time.Time
	Title           string
	SubTitle        string
	Description     string
	Categories      []string
	Season          int
	Episode         int
	Icon            string
	New             bool
	PreviouslyShown bool
}

// Options tune Read. Limit is MaxSize when zero; Language is the language
// titles and descriptions are preferred in, when the guide has several.
// SpoolDir is the folder a ZIP archive is written to while it is read,
// as reading one needs random access; without it, ZIP archives are not
// read.
type Options struct {
	Limit    int64
	Language string
	SpoolDir string
}

var (
	gzipMagic = []byte{0x1f, 0x8b}
	zipMagic  = []byte("PK\x03\x04")
)

// Read decodes a guide from r, plain, gzip-compressed or in a ZIP archive
// (told by its content, not its name), as a stream: each channel and
// programme is decoded on its own and handed to channel or programme,
// never the whole document at once. A callback's error stops reading and
// is returned. Programmes without a channel, a title, a start or a later
// stop are skipped.
func Read(r io.Reader, options Options, channel func(Channel) error, programme func(Programme) error) error {
	limit := options.Limit
	if limit <= 0 {
		limit = MaxSize
	}
	input := bufio.NewReader(&capped{r: r, left: limit})
	var document io.Reader = input
	magic, _ := input.Peek(len(zipMagic))
	switch {
	case bytes.HasPrefix(magic, gzipMagic):
		unzipped, err := gzip.NewReader(input)
		if err != nil {
			return wrapped(err)
		}
		defer unzipped.Close()
		document = &capped{r: unzipped, left: limit * maxExpansion}
	case bytes.Equal(magic, zipMagic):
		if options.SpoolDir == "" {
			return fmt.Errorf("%w: a ZIP archive cannot be read here", ErrMalformed)
		}
		spool, err := os.CreateTemp(options.SpoolDir, "guide-*.zip")
		if err != nil {
			return err
		}
		defer func() {
			_ = spool.Close()
			_ = os.Remove(spool.Name())
		}()
		entry, err := zipEntry(spool, input)
		if err != nil {
			return wrapped(err)
		}
		defer entry.Close()
		document = &capped{r: entry, left: limit * maxExpansion}
	}
	// The decoder takes its bytes from the meter one at a time, so the
	// count is exact and an element over its bound fails before the
	// decoder holds it.
	meter := &metered{r: bufio.NewReader(document)}
	decoder := xml.NewDecoder(meter)
	decoder.Entity = xml.HTMLEntity
	decoder.CharsetReader = func(label string, _ io.Reader) (io.Reader, error) {
		encoding, err := htmlindex.Get(label)
		if err != nil {
			return nil, fmt.Errorf("unknown encoding %q", label)
		}
		// The decoder goes on reading through the meter, which now
		// counts the bytes of the converted text.
		meter.r = bufio.NewReader(encoding.NewDecoder().Reader(meter.r))
		return meter, nil
	}
	root, closed := false, false
	for {
		// What comes next has maxElement bytes: a whole child of the
		// root, whatever its name, or one piece of what stands around
		// them, a comment, a text, an instruction, the root's tag.
		meter.left = maxElement
		token, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			if !root || !closed {
				return ErrMalformed
			}
			return nil
		}
		if err != nil {
			return wrapped(err)
		}
		if end, ok := token.(xml.EndElement); ok {
			if !root || closed || end.Name.Local != "tv" { return ErrMalformed }
			closed = true
			continue
		}
		if data, ok := token.(xml.CharData); ok && strings.TrimSpace(string(data)) != "" {
			return ErrMalformed
		}
		start, ok := token.(xml.StartElement)
		if !ok {
			continue
		}
		if closed { return ErrMalformed }
		switch {
		case !root:
			if start.Name.Local != "tv" {
				return ErrMalformed
			}
			root = true
		case start.Name.Local == "channel":
			var element channelElement
			if err := decoder.DecodeElement(&element, &start); err != nil {
				return wrapped(err)
			}
			if c, ok := element.channel(); ok {
				if err := channel(c); err != nil {
					return err
				}
			}
		case start.Name.Local == "programme":
			var element programmeElement
			if err := decoder.DecodeElement(&element, &start); err != nil {
				return wrapped(err)
			}
			if p, ok := element.programme(options.Language); ok {
				if err := programme(p); err != nil {
					return err
				}
			}
		default:
			if err := decoder.Skip(); err != nil {
				return wrapped(err)
			}
		}
	}
}

// wrapped reports a reading error: the size limit, or a malformed guide.
func wrapped(err error) error {
	if errors.Is(err, ErrTooLarge) {
		return ErrTooLarge
	}
	var syntax *xml.SyntaxError
	if errors.As(err, &syntax) || errors.Is(err, io.ErrUnexpectedEOF) || errors.Is(err, gzip.ErrHeader) || errors.Is(err, gzip.ErrChecksum) ||
		errors.Is(err, zip.ErrFormat) || errors.Is(err, zip.ErrAlgorithm) || errors.Is(err, zip.ErrChecksum) {
		return fmt.Errorf("%w: %v", ErrMalformed, err)
	}
	return err
}

// errNoXML reports a ZIP archive without an XML file.
var errNoXML = fmt.Errorf("%w: the archive holds no .xml file", ErrMalformed)

// zipEntry writes a ZIP archive to spool and opens its largest .xml file.
func zipEntry(spool *os.File, archive io.Reader) (io.ReadCloser, error) {
	size, err := io.Copy(spool, archive)
	if err != nil {
		return nil, err
	}
	reader, err := zip.NewReader(spool, size)
	if err != nil {
		return nil, err
	}
	var largest *zip.File
	for _, file := range reader.File {
		if !file.FileInfo().IsDir() && strings.EqualFold(path.Ext(file.Name), ".xml") &&
			(largest == nil || file.UncompressedSize64 > largest.UncompressedSize64) {
			largest = file
		}
	}
	if largest == nil {
		return nil, errNoXML
	}
	return largest.Open()
}

// capped reads at most left bytes of r, then fails with ErrTooLarge.
type capped struct {
	r    io.Reader
	left int64
}

func (c *capped) Read(p []byte) (int, error) {
	if c.left <= 0 {
		// Only a reader with more to give is over the limit.
		var probe [1]byte
		if n, err := c.r.Read(probe[:]); n > 0 {
			return 0, ErrTooLarge
		} else if err != nil {
			return 0, err
		}
		return 0, nil
	}
	if int64(len(p)) > c.left {
		p = p[:c.left]
	}
	n, err := c.r.Read(p)
	c.left -= int64(n)
	return n, err
}

// metered hands a guide to the decoder byte by byte, left bytes at most,
// then fails with ErrTooLarge. Read sets left again before each element.
type metered struct {
	r    *bufio.Reader
	left int64
}

func (m *metered) ReadByte() (byte, error) {
	if m.left <= 0 {
		return 0, ErrTooLarge
	}
	b, err := m.r.ReadByte()
	if err == nil {
		m.left--
	}
	return b, err
}

// Read is what the decoder asks of its reader when it changes encoding;
// the decoder itself only reads bytes.
func (m *metered) Read(p []byte) (int, error) {
	return m.r.Read(p)
}

// kept is what an element repeats, a child of one name: the first
// maxRepeated are decoded, the others skipped without being held.
type kept[T any] []T

// UnmarshalXML decodes one child; the decoder calls it for each.
func (k *kept[T]) UnmarshalXML(decoder *xml.Decoder, start xml.StartElement) error {
	if len(*k) >= maxRepeated {
		return decoder.Skip()
	}
	var value T
	if err := decoder.DecodeElement(&value, &start); err != nil {
		return err
	}
	*k = append(*k, value)
	return nil
}

type text struct {
	Lang  string `xml:"lang,attr"`
	Value string `xml:",chardata"`
}

// pick returns the text in language, else the first one.
func pick(texts []text, language string) string {
	for _, t := range texts {
		if language != "" && strings.EqualFold(primary(t.Lang), primary(language)) && strings.TrimSpace(t.Value) != "" {
			return strings.TrimSpace(t.Value)
		}
	}
	for _, t := range texts {
		if value := strings.TrimSpace(t.Value); value != "" {
			return value
		}
	}
	return ""
}

// primary is the language of a tag without its region: "fr" for "fr-CA".
func primary(tag string) string {
	tag, _, _ = strings.Cut(tag, "-")
	tag, _, _ = strings.Cut(tag, "_")
	return tag
}

type iconElement struct {
	Src string `xml:"src,attr"`
}

type episodeElement struct {
	System string `xml:"system,attr"`
	Value  string `xml:",chardata"`
}

type channelElement struct {
	ID    string            `xml:"id,attr"`
	Names kept[text]        `xml:"display-name"`
	Icons kept[iconElement] `xml:"icon"`
}

func (e channelElement) channel() (Channel, bool) {
	c := Channel{ID: strings.TrimSpace(e.ID)}
	for _, name := range e.Names {
		if value := strings.TrimSpace(name.Value); value != "" {
			c.Names = append(c.Names, value)
		}
	}
	for _, icon := range e.Icons {
		if src := strings.TrimSpace(icon.Src); strings.HasPrefix(src, "http://") || strings.HasPrefix(src, "https://") {
			c.Icon = src
			break
		}
	}
	return c, c.ID != ""
}

type programmeElement struct {
	Channel         string               `xml:"channel,attr"`
	Start           string               `xml:"start,attr"`
	Stop            string               `xml:"stop,attr"`
	Titles          kept[text]           `xml:"title"`
	SubTitles       kept[text]           `xml:"sub-title"`
	Description     kept[text]           `xml:"desc"`
	Categories      kept[text]           `xml:"category"`
	Episodes        kept[episodeElement] `xml:"episode-num"`
	Icons           kept[iconElement]    `xml:"icon"`
	New             *struct{}            `xml:"new"`
	PreviouslyShown *struct{}            `xml:"previously-shown"`
}

func (e programmeElement) programme(language string) (Programme, bool) {
	start, okStart := parseTime(e.Start)
	stop, okStop := parseTime(e.Stop)
	p := Programme{
		Channel:         strings.TrimSpace(e.Channel),
		Start:           start,
		Stop:            stop,
		Title:           pick(e.Titles, language),
		SubTitle:        pick(e.SubTitles, language),
		Description:     pick(e.Description, language),
		New:             e.New != nil,
		PreviouslyShown: e.PreviouslyShown != nil && e.New == nil,
	}
	if p.Channel == "" || p.Title == "" || !okStart || !okStop || !stop.After(start) {
		return Programme{}, false
	}
	seen := map[string]bool{}
	for _, category := range e.Categories {
		value := strings.TrimSpace(category.Value)
		if value != "" && !seen[strings.ToLower(value)] {
			seen[strings.ToLower(value)] = true
			p.Categories = append(p.Categories, value)
		}
	}
	// The xmltv_ns numbering, counted from 0, is the one meant for
	// programs; the others are read as shown on screen.
	for _, episode := range e.Episodes {
		if strings.EqualFold(strings.TrimSpace(episode.System), "xmltv_ns") {
			p.Season, p.Episode = xmltvNS(episode.Value)
			break
		}
	}
	if p.Season == 0 && p.Episode == 0 {
		for _, episode := range e.Episodes {
			if p.Season, p.Episode = onScreen(episode.Value); p.Season != 0 || p.Episode != 0 {
				break
			}
		}
	}
	for _, icon := range e.Icons {
		if src := strings.TrimSpace(icon.Src); strings.HasPrefix(src, "http://") || strings.HasPrefix(src, "https://") {
			p.Icon = src
			break
		}
	}
	return p, true
}

// parseTime reads an XMLTV date: YYYYMMDDhhmmss, its trailing parts
// optional, then an optional offset such as +0100; a date without one is
// in UTC.
func parseTime(value string) (time.Time, bool) {
	value = strings.TrimSpace(value)
	digits := 0
	for digits < len(value) && digits < 14 && value[digits] >= '0' && value[digits] <= '9' {
		digits++
	}
	if digits < 8 || digits%2 != 0 {
		return time.Time{}, false
	}
	stamp := value[:digits] + "000000"[:14-digits]
	rest := strings.TrimSpace(value[digits:])
	location := time.UTC
	switch {
	case rest == "" || rest == "Z" || strings.EqualFold(rest, "UTC") || strings.EqualFold(rest, "GMT"):
	case len(rest) == 5 && (rest[0] == '+' || rest[0] == '-'):
		hours, errH := strconv.Atoi(rest[1:3])
		minutes, errM := strconv.Atoi(rest[3:5])
		if errH != nil || errM != nil || hours > 14 || minutes > 59 {
			return time.Time{}, false
		}
		offset := hours*3600 + minutes*60
		if rest[0] == '-' {
			offset = -offset
		}
		location = time.FixedZone("", offset)
	default:
		return time.Time{}, false
	}
	t, err := time.ParseInLocation("20060102150405", stamp, location)
	return t, err == nil
}

// xmltvNS reads "season.episode.part", each counted from 0 and possibly
// "n/total" or empty.
func xmltvNS(value string) (season, episode int) {
	parts := strings.Split(strings.ReplaceAll(value, " ", ""), ".")
	number := func(i int) int {
		if i >= len(parts) {
			return 0
		}
		head, _, _ := strings.Cut(parts[i], "/")
		n, err := strconv.Atoi(head)
		if err != nil || n < 0 || n > 100000 {
			return 0
		}
		return n + 1
	}
	return number(0), number(1)
}

var onScreenPattern = regexp.MustCompile(`(?i)(?:S\s*(\d{1,5}))?\s*E[pP]?\s*(\d{1,5})`)

// onScreen reads numbering such as "S02E05" or "E5".
func onScreen(value string) (season, episode int) {
	match := onScreenPattern.FindStringSubmatch(value)
	if match == nil {
		return 0, 0
	}
	season, _ = strconv.Atoi(match[1])
	episode, _ = strconv.Atoi(match[2])
	return season, episode
}
