// Adapted pure preference codecs from Polyfin v0.100.1,
// internal/jellyfin/{configuration,auxiliary,dto}.go (MIT).
// See ../../third_party/polyfin/LICENSE. No SQL or server dependency.
package clientprefs

import (
 "bytes"
 "crypto/md5"
 "encoding/binary"
 "encoding/hex"
 "encoding/json"
 "errors"
 "fmt"
 "mime"
 "net/http"
 "slices"
 "strconv"
 "strings"
 "unicode/utf16"
)

type CastReceiverApplication struct { Id, Name string }
type guidID [16]byte
func(id guidID) String()string{return hex.EncodeToString(id[:])}
func parseGuidBytes(value string)(guidID,bool){
 var id guidID
 if len(value)==36&&value[8]=='-'&&value[13]=='-'&&value[18]=='-'&&value[23]=='-'{value=strings.ReplaceAll(value,"-","")}
 if len(value)!=32{return id,false}
 n,e:=hex.Decode(id[:],[]byte(value));return id,e==nil&&n==16
}
func stringPointer(v string)*string{return &v}

var castReceivers = []CastReceiverApplication{{Id: "F007D354", Name: "Stable"}, {Id: "6F511C87", Name: "Unstable"}}

type UserConfiguration struct {
	AudioLanguagePreference    *string `json:",omitempty"`
	PlayDefaultAudioTrack      bool
	SubtitleLanguagePreference string
	DisplayMissingEpisodes     bool
	GroupedFolders             []string
	SubtitleMode               string
	DisplayCollectionsView     bool
	EnableLocalPassword        bool
	OrderedViews               []string
	LatestItemsExcludes        []string
	MyMediaExcludes            []string
	HidePlayedInLatest         bool
	RememberAudioSelections    bool
	RememberSubtitleSelections bool
	EnableNextEpisodeAutoPlay  bool
	CastReceiverId             string
}

var subtitleModes = []string{"Default", "Always", "OnlyForced", "None", "Smart"}

// DefaultConfiguration is a new Jellyfin user's configuration, which
// users keep until they save one.
func DefaultConfiguration() UserConfiguration {
	return UserConfiguration{
		PlayDefaultAudioTrack:      true,
		GroupedFolders:             []string{},
		SubtitleMode:               subtitleModes[0],
		OrderedViews:               []string{},
		LatestItemsExcludes:        []string{},
		MyMediaExcludes:            []string{},
		HidePlayedInLatest:         true,
		RememberAudioSelections:    true,
		RememberSubtitleSelections: true,
		EnableNextEpisodeAutoPlay:  true,
		CastReceiverId:             castReceivers[0].Id,
	}
}

// ParseConfiguration reads a UserConfiguration as Jellyfin's JSON
// settings do: property names in any letter case, the last of duplicates
// winning, unknown properties ignored, strings also read from numbers and
// booleans, the subtitle mode from its name or number. A Cast receiver
// Jellyfin does not offer leaves the first one. Errors are keyed like
// ASP.NET's.
func ParseConfiguration(body []byte) (UserConfiguration, map[string][]string) {
	configuration := DefaultConfiguration()
	required := []string{"The userConfig field is required."}
	trimmed := bytes.TrimSpace(body)
	if len(trimmed) == 0 || string(trimmed) == "null" {
		return configuration, map[string][]string{
			"":           {"A non-empty request body is required."},
			"userConfig": required,
		}
	}
	fail := func(path, message string, offset int64) (UserConfiguration, map[string][]string) {
		line, column := jsonPosition(body, offset)
		return configuration, map[string][]string{
			path:         {fmt.Sprintf("%s Path: %s | LineNumber: %d | BytePositionInLine: %d.", message, path, line, column)},
			"userConfig": required,
		}
	}
	failSyntax := func(err error, expectingName bool) (UserConfiguration, map[string][]string) {
		message, offset := syntaxProblem(body, err, expectingName)
		return fail("$", message, offset)
	}
	decoder := json.NewDecoder(bytes.NewReader(body))
	if token, err := decoder.Token(); err != nil {
		return failSyntax(err, false)
	} else if token != json.Delim('{') {
		return fail("$", jsonCannotConvert("MediaBrowser.Model.Configuration.UserConfiguration"), decoder.InputOffset())
	}
	for decoder.More() {
		token, err := decoder.Token()
		if err != nil {
			return failSyntax(err, true)
		}
		name := token.(string)
		var raw json.RawMessage
		if err := decoder.Decode(&raw); err != nil {
			return failSyntax(err, false)
		}
		message := ""
		switch strings.ToLower(name) {
		case "audiolanguagepreference":
			configuration.AudioLanguagePreference, message = jsonString(raw)
		case "subtitlelanguagepreference":
			var text *string
			text, message = jsonString(raw)
			configuration.SubtitleLanguagePreference = ""
			if text != nil {
				configuration.SubtitleLanguagePreference = *text
			}
		case "subtitlemode":
			var mode int
			mode, message = jsonEnum(raw, subtitleModes, "Jellyfin.Database.Implementations.Enums.SubtitlePlaybackMode")
			if message == "" && (mode < 0 || mode >= len(subtitleModes)) {
				message = jsonCannotConvert("Jellyfin.Database.Implementations.Enums.SubtitlePlaybackMode")
			} else if message == "" {
				configuration.SubtitleMode = subtitleModes[mode]
			}
		case "castreceiverid":
			var text *string
			text, message = jsonString(raw)
			configuration.CastReceiverId = castReceivers[0].Id
			if text != nil && slices.ContainsFunc(castReceivers, func(c CastReceiverApplication) bool { return c.Id == *text }) {
				configuration.CastReceiverId = *text
			}
		case "playdefaultaudiotrack":
			configuration.PlayDefaultAudioTrack, message = jsonBool(raw)
		case "displaymissingepisodes":
			configuration.DisplayMissingEpisodes, message = jsonBool(raw)
		case "displaycollectionsview":
			configuration.DisplayCollectionsView, message = jsonBool(raw)
		case "enablelocalpassword":
			configuration.EnableLocalPassword, message = jsonBool(raw)
		case "hideplayedinlatest":
			configuration.HidePlayedInLatest, message = jsonBool(raw)
		case "rememberaudioselections":
			configuration.RememberAudioSelections, message = jsonBool(raw)
		case "remembersubtitleselections":
			configuration.RememberSubtitleSelections, message = jsonBool(raw)
		case "enablenextepisodeautoplay":
			configuration.EnableNextEpisodeAutoPlay, message = jsonBool(raw)
		case "groupedfolders":
			configuration.GroupedFolders, message = jsonGUIDs(raw)
		case "orderedviews":
			configuration.OrderedViews, message = jsonGUIDs(raw)
		case "latestitemsexcludes":
			configuration.LatestItemsExcludes, message = jsonGUIDs(raw)
		case "mymediaexcludes":
			configuration.MyMediaExcludes, message = jsonGUIDs(raw)
		}
		if message != "" {
			return fail("$."+name, message, decoder.InputOffset())
		}
	}
	if _, err := decoder.Token(); err != nil {
		return failSyntax(err, true)
	}
	// .NET reports the first byte after the object.
	trailing := bytes.TrimLeft(body[decoder.InputOffset():], " \t\r\n")
	if len(trailing) > 0 {
		offset := int64(len(body) - len(trailing))
		return fail("$", fmt.Sprintf("'%c' is invalid after a single JSON value. Expected end of data.", trailing[0]), offset)
	}
	return configuration, nil
}

// jsonGUIDs reads a list of identifiers, null giving an empty one. They are
// kept in Polyfin's form, the one item DTOs carry.
func jsonGUIDs(raw json.RawMessage) ([]string, string) {
	var texts []string
	if err := json.Unmarshal(raw, &texts); err != nil {
		return nil, jsonCannotConvert("System.Guid[]")
	}
	ids := make([]string, 0, len(texts))
	for _, text := range texts {
		id, ok := parseGUID(text)
		if !ok {
			return nil, jsonCannotConvert("System.Guid[]")
		}
		ids = append(ids, id.String())
	}
	return ids, ""
}

var (
	scrollDirections   = []string{"Horizontal", "Vertical"}
	sortOrders         = []string{"Ascending", "Descending"}
	indexingKinds      = []string{"PremiereDate", "ProductionYear", "CommunityRating"}
	chromecastVersions = []string{"Stable", "Unstable"}
	homeSectionTypes   = []string{"None", "SmallLibraryTiles", "LibraryButtons", "ActiveRecordings", "Resume",
		"ResumeAudio", "LatestMedia", "NextUp", "LiveTv", "ResumeBook"}
	// defaultHomeSections are the sections, by position, that an
	// unrecognised home section value falls back to; later positions are
	// None.
	defaultHomeSections = []int{1, 4, 5, 9, 8, 7, 6}
)

const homeSectionPrefix = "homesection"

type DisplayState struct {
	SortBy                     string
	IndexBy                    *string
	RememberIndexing           bool
	ScrollDirection            int
	ShowBackdrop               bool
	RememberSorting            bool
	SortOrder                  int
	ShowSidebar                bool
	HomeSections               []homeSection
	ChromecastVersion          int
	SkipForwardLength          int
	SkipBackLength             int
	EnableNextVideoInfoOverlay bool
	TvHome                     *string
	DashboardTheme             *string
	Custom                     map[string]*string
}

type homeSection struct {
	Index int
	Type  int
}

// DefaultDisplay is what Jellyfin answers for preferences never saved.
func DefaultDisplay() DisplayState {
	return DisplayState{
		SortBy:            "SortName",
		ShowBackdrop:      true,
		SkipForwardLength: 30000,
		SkipBackLength:    10000,
	}
}

type displayPreferencesDto struct {
	Id                 string
	SortBy             string
	IndexBy            *string `json:",omitempty"`
	RememberIndexing   bool
	PrimaryImageHeight int
	PrimaryImageWidth  int
	CustomPrefs        orderedPrefs
	ScrollDirection    json.RawMessage
	ShowBackdrop       bool
	RememberSorting    bool
	SortOrder          json.RawMessage
	ShowSidebar        bool
	Client             string
}

type orderedPrefs []pref

type pref struct {
	key   string
	value *string
}

func (p orderedPrefs) MarshalJSON() ([]byte, error) {
	var b bytes.Buffer
	b.WriteByte('{')
	for i, entry := range p {
		if i > 0 {
			b.WriteByte(',')
		}
		key, _ := json.Marshal(entry.key)
		value, _ := json.Marshal(entry.value)
		b.Write(key)
		b.WriteByte(':')
		b.Write(value)
	}
	b.WriteByte('}')
	return b.Bytes(), nil
}

// enumName names an enum value as .NET formats it: its name when defined,
// its number otherwise.
func enumName(value int, names []string) string {
	if value >= 0 && value < len(names) {
		return names[value]
	}
	return strconv.Itoa(value)
}

func enumJSON(value int, names []string) json.RawMessage {
	if value >= 0 && value < len(names) {
		encoded, _ := json.Marshal(names[value])
		return encoded
	}
	return json.RawMessage(strconv.Itoa(value))
}

// parseEnum parses like .NET's Enum.TryParse ignoring case: a number, or
// names separated by commas, combined.
func parseEnum(text string, names []string) (int, bool) {
	text = strings.TrimSpace(text)
	if text == "" {
		return 0, false
	}
	if c := text[0]; c >= '0' && c <= '9' || c == '-' || c == '+' {
		return parseDotNetInt(text)
	}
	combined := 0
	for _, part := range strings.Split(text, ",") {
		index := slices.IndexFunc(names, func(name string) bool { return strings.EqualFold(name, strings.TrimSpace(part)) })
		if index < 0 {
			return 0, false
		}
		combined |= index
	}
	return combined, true
}

func (s DisplayState) DTO(id, client string) displayPreferencesDto {
	prefs := orderedPrefs{}
	for _, section := range s.HomeSections {
		value := strings.ToLower(enumName(section.Type, homeSectionTypes))
		prefs = append(prefs, pref{homeSectionPrefix + strconv.Itoa(section.Index), &value})
	}
	chromecast := strings.ToLower(enumName(s.ChromecastVersion, chromecastVersions))
	skipForward := strconv.Itoa(s.SkipForwardLength)
	skipBack := strconv.Itoa(s.SkipBackLength)
	overlay := "False"
	if s.EnableNextVideoInfoOverlay {
		overlay = "True"
	}
	prefs = append(prefs,
		pref{"chromecastVersion", &chromecast},
		pref{"skipForwardLength", &skipForward},
		pref{"skipBackLength", &skipBack},
		pref{"enableNextVideoInfoOverlay", &overlay},
		pref{"tvhome", s.TvHome},
		pref{"dashboardTheme", s.DashboardTheme},
	)
	keys := make([]string, 0, len(s.Custom))
	for key := range s.Custom {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	for _, key := range keys {
		prefs = append(prefs, pref{key, s.Custom[key]})
	}
	return displayPreferencesDto{
		Id:                 id,
		SortBy:             s.SortBy,
		IndexBy:            s.IndexBy,
		RememberIndexing:   s.RememberIndexing,
		PrimaryImageHeight: 250,
		PrimaryImageWidth:  250,
		CustomPrefs:        prefs,
		ScrollDirection:    enumJSON(s.ScrollDirection, scrollDirections),
		ShowBackdrop:       s.ShowBackdrop,
		RememberSorting:    s.RememberSorting,
		SortOrder:          enumJSON(s.SortOrder, sortOrders),
		ShowSidebar:        s.ShowSidebar,
		Client:             client,
	}
}

// DisplayID is the identifier Jellyfin files preferences under:
// the item identifier when the id is one, otherwise an MD5 digest of the
// id's UTF-16 encoding read as a .NET Guid. It is also the Id answered.
func DisplayID(id string) string {
	if parsed, ok := parseGUID(id); ok {
		return hyphenated(parsed)
	}
	units := utf16.Encode([]rune(id))
	encoded := make([]byte, 2*len(units))
	for i, unit := range units {
		binary.LittleEndian.PutUint16(encoded[2*i:], unit)
	}
	sum := md5.Sum(encoded)
	// .NET reads the first three fields of a Guid as little-endian.
	var guid guidID
	copy(guid[:], sum[:])
	slices.Reverse(guid[0:4])
	slices.Reverse(guid[4:6])
	slices.Reverse(guid[6:8])
	return hyphenated(guid)
}

func parseDotNetInt(text string) (int, bool) {
	text = strings.TrimSpace(text)
	digits := strings.TrimLeft(text, "+-")
	if len(text)-len(digits) > 1 || digits == "" || strings.Trim(digits, "0123456789") != "" {
		return 0, false
	}
	value, err := strconv.ParseInt(text, 10, 32)
	if err != nil {
		return 0, false
	}
	return int(value), true
}

// parseDotNetBool parses like .NET's bool.Parse.
func parseDotNetBool(text string) (bool, bool) {
	switch strings.ToLower(strings.Trim(text, " \t\n\v\f\r\x00")) {
	case "true":
		return true, true
	case "false":
		return false, true
	}
	return false, false
}

// parseGUID accepts the identifier forms of .NET's Guid.Parse that apps
// send: 32 digits, hyphenated, and hyphenated within braces or
// parentheses, with surrounding blanks.
func parseGUID(value string) (guidID, bool) {
	value = strings.TrimSpace(value)
	if len(value) == 38 && (value[0] == '{' && value[37] == '}' || value[0] == '(' && value[37] == ')') {
		value = value[1:37]
	}
	return parseGuidBytes(value)
}

// hyphenated formats an identifier as .NET's Guid.ToString() does.
func hyphenated(id guidID) string {
	s := id.String()
	return s[:8] + "-" + s[8:12] + "-" + s[12:16] + "-" + s[16:20] + "-" + s[20:]
}

// JSONContent reports whether ASP.NET's JSON input formatter reads a body
// of this content type.
func JSONContent(contentType string) bool {
	mediaType, _, err := mime.ParseMediaType(contentType)
	if err != nil {
		return false
	}
	return mediaType == "application/json" || mediaType == "text/json" ||
		strings.HasPrefix(mediaType, "application/") && strings.HasSuffix(mediaType, "+json")
}

// DisplayUpdate is a DisplayPreferencesDto as an app posts it.
type DisplayUpdate struct {
	sortBy           *string
	indexBy          *string
	rememberIndexing bool
	scrollDirection  int
	showBackdrop     bool
	rememberSorting  bool
	sortOrder        int
	showSidebar      bool
	customPrefs      []pref // in document order
}

// ParseDisplay reads the body as Jellyfin's JSON settings do:
// property names in any letter case, the last of duplicates winning,
// strings also read from numbers and booleans, integers also from strings,
// enums from names or numbers. Errors are keyed like ASP.NET's.
func ParseDisplay(body []byte) (DisplayUpdate, map[string][]string) {
	update := DisplayUpdate{showBackdrop: true}
	required := []string{"The displayPreferences field is required."}
	trimmed := bytes.TrimSpace(body)
	if len(trimmed) == 0 || string(trimmed) == "null" {
		return update, map[string][]string{
			"":                   {"A non-empty request body is required."},
			"displayPreferences": required,
		}
	}
	fail := func(path, message string, offset int64) (DisplayUpdate, map[string][]string) {
		line, column := jsonPosition(body, offset)
		return update, map[string][]string{
			path:                 {fmt.Sprintf("%s Path: %s | LineNumber: %d | BytePositionInLine: %d.", message, path, line, column)},
			"displayPreferences": required,
		}
	}
	failSyntax := func(err error, expectingName bool) (DisplayUpdate, map[string][]string) {
		message, offset := syntaxProblem(body, err, expectingName)
		return fail("$", message, offset)
	}
	decoder := json.NewDecoder(bytes.NewReader(body))
	if token, err := decoder.Token(); err != nil {
		return failSyntax(err, false)
	} else if token != json.Delim('{') {
		return fail("$", "The JSON value could not be converted to MediaBrowser.Model.Dto.DisplayPreferencesDto.", decoder.InputOffset())
	}
	customPrefsNull := false
	for decoder.More() {
		token, err := decoder.Token()
		if err != nil {
			return failSyntax(err, true)
		}
		name := token.(string)
		var raw json.RawMessage
		if err := decoder.Decode(&raw); err != nil {
			return failSyntax(err, false)
		}
		end, path := decoder.InputOffset(), "$."+name
		message := ""
		switch strings.ToLower(name) {
		case "sortby":
			update.sortBy, message = jsonString(raw)
		case "indexby":
			var text *string
			text, message = jsonString(raw)
			update.indexBy = nil
			if text != nil {
				if kind, ok := parseEnum(*text, indexingKinds); ok {
					kindName := enumName(kind, indexingKinds)
					update.indexBy = &kindName
				}
			}
		case "id", "viewtype", "client":
			_, message = jsonString(raw)
		case "rememberindexing":
			update.rememberIndexing, message = jsonBool(raw)
		case "showbackdrop":
			update.showBackdrop, message = jsonBool(raw)
		case "remembersorting":
			update.rememberSorting, message = jsonBool(raw)
		case "showsidebar":
			update.showSidebar, message = jsonBool(raw)
		case "primaryimageheight", "primaryimagewidth":
			// Jellyfin answers 250 whatever was saved.
			_, message = jsonInt32(raw)
		case "scrolldirection":
			update.scrollDirection, message = jsonEnum(raw, scrollDirections, "Jellyfin.Database.Implementations.Enums.ScrollDirection")
		case "sortorder":
			update.sortOrder, message = jsonEnum(raw, sortOrders, "Jellyfin.Database.Implementations.Enums.SortOrder")
		case "customprefs":
			var prefs []pref
			var errPath string
			var errOffset int64
			prefs, errPath, errOffset, message = jsonPrefs(raw)
			if errPath != "" {
				path += "." + errPath
				end += errOffset - int64(len(raw))
			}
			customPrefsNull = message == "" && prefs == nil
			update.customPrefs = prefs
		}
		if message != "" {
			return fail(path, message, end)
		}
	}
	if _, err := decoder.Token(); err != nil {
		return failSyntax(err, true)
	}
	// .NET reports the first byte after the object.
	trailing := bytes.TrimLeft(body[decoder.InputOffset():], " \t\r\n")
	if len(trailing) > 0 {
		offset := int64(len(body) - len(trailing))
		return fail("$", fmt.Sprintf("'%c' is invalid after a single JSON value. Expected end of data.", trailing[0]), offset)
	}
	if customPrefsNull {
		return update, map[string][]string{"CustomPrefs": {"The CustomPrefs field is required."}}
	}
	return update, nil
}

// syntaxProblem describes malformed JSON as .NET does, with the offset of
// the offending byte. expectingName tells whether a property name was due.
func syntaxProblem(body []byte, err error, expectingName bool) (string, int64) {
	var syntax *json.SyntaxError
	end := int64(len(bytes.TrimRight(body, " \t\r\n")))
	if !errors.As(err, &syntax) || syntax.Offset <= 0 || syntax.Offset > end || strings.Contains(syntax.Error(), "unexpected end") {
		if expectingName {
			return "Expected start of a property name or value, but instead reached end of data.", max(end-1, 0)
		}
		return "Expected a value, but instead reached end of data.", end
	}
	offset := syntax.Offset - 1
	if expectingName {
		return fmt.Sprintf("'%c' is an invalid start of a property name. Expected a '\"'.", body[offset]), offset
	}
	return fmt.Sprintf("'%c' is an invalid start of a value.", body[offset]), offset
}

// jsonPosition converts a byte offset into .NET's zero-based line number
// and byte position in that line.
func jsonPosition(body []byte, offset int64) (line, column int) {
	before := body[:min(int(offset), len(body))]
	line = bytes.Count(before, []byte{'\n'})
	return line, len(before) - (bytes.LastIndexByte(before, '\n') + 1)
}

func jsonCannotConvert(typeName string) string {
	return "The JSON value could not be converted to " + typeName + "."
}

// jsonString reads a string as Jellyfin's string converter does: numbers
// and booleans give their JSON text.
func jsonString(raw json.RawMessage) (*string, string) {
	switch raw[0] {
	case 'n':
		return nil, ""
	case '"':
		var text string
		_ = json.Unmarshal(raw, &text)
		return &text, ""
	case '{', '[':
		return nil, "The converter 'Jellyfin.Extensions.Json.Converters.JsonStringConverter' read too much or not enough."
	default:
		text := string(raw)
		return &text, ""
	}
}

func jsonBool(raw json.RawMessage) (bool, string) {
	switch string(raw) {
	case "true":
		return true, ""
	case "false":
		return false, ""
	}
	return false, jsonCannotConvert("System.Boolean")
}

func jsonInt32(raw json.RawMessage) (int, string) {
	text := string(raw)
	if raw[0] == '"' {
		_ = json.Unmarshal(raw, &text)
	}
	digits := strings.TrimPrefix(text, "-")
	if digits != "" && strings.Trim(digits, "0123456789") == "" {
		if value, err := strconv.ParseInt(text, 10, 32); err == nil {
			return int(value), ""
		}
	}
	return 0, jsonCannotConvert("System.Int32")
}

func jsonEnum(raw json.RawMessage, names []string, typeName string) (int, string) {
	switch raw[0] {
	case '"':
		var text string
		_ = json.Unmarshal(raw, &text)
		if value, ok := parseEnum(text, names); ok {
			return value, ""
		}
	case '-', '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
		if value, err := strconv.ParseInt(string(raw), 10, 32); err == nil {
			return int(value), ""
		}
	}
	return 0, jsonCannotConvert(typeName)
}

// jsonPrefs reads CustomPrefs: null, or an object of string values. On
// error it returns the failing key, relative to CustomPrefs, and the offset
// in raw .NET reports for it: just past the start of the value.
func jsonPrefs(raw json.RawMessage) (prefs []pref, errPath string, errOffset int64, message string) {
	if string(raw) == "null" {
		return nil, "", 0, ""
	}
	dictionary := "System.Collections.Generic.Dictionary`2[System.String,System.String]"
	if raw[0] != '{' {
		return nil, "", 0, jsonCannotConvert(dictionary)
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	_, _ = decoder.Token()
	prefs = []pref{}
	for decoder.More() {
		token, _ := decoder.Token()
		key := token.(string)
		var value json.RawMessage
		_ = decoder.Decode(&value)
		text, message := jsonString(value)
		if message != "" {
			return nil, key, decoder.InputOffset() - int64(len(value)) + 1, message
		}
		prefs = append(prefs, pref{key, text})
	}
	return prefs, "", 0, ""
}

// apply turns an update into the state Jellyfin saves, merging home
// sections into the existing ones. A non-zero status reports the failure
// Jellyfin answers for an unreadable app setting.
func (u DisplayUpdate) Apply(existing DisplayState) (DisplayState, int) {
	sections := existing.HomeSections
	state := DisplayState{
		SortBy:                     "SortName",
		IndexBy:                    u.indexBy,
		RememberIndexing:           u.rememberIndexing,
		ScrollDirection:            u.scrollDirection,
		ShowBackdrop:               u.showBackdrop,
		RememberSorting:            u.rememberSorting,
		SortOrder:                  u.sortOrder,
		ShowSidebar:                u.showSidebar,
		HomeSections:               slices.Clone(sections),
		SkipForwardLength:          15000,
		SkipBackLength:             15000,
		EnableNextVideoInfoOverlay: true,
		TvHome:                     stringPointer(""),
		DashboardTheme:             stringPointer(""),
		Custom:                     map[string]*string{},
	}
	if u.sortBy != nil {
		state.SortBy = *u.sortBy
	}
	known := map[string]*string{}
	var homeSections []pref
	for _, entry := range u.customPrefs {
		switch {
		case len(entry.key) >= len(homeSectionPrefix) && strings.EqualFold(entry.key[:len(homeSectionPrefix)], homeSectionPrefix):
			homeSections = append(homeSections, entry)
		case slices.Contains([]string{"chromecastVersion", "skipForwardLength", "skipBackLength",
			"enableNextVideoInfoOverlay", "tvhome", "dashboardTheme"}, entry.key):
			known[entry.key] = entry.value
		default:
			state.Custom[entry.key] = entry.value
		}
	}
	text := func(key string) (string, bool) {
		value := known[key]
		if value == nil || *value == "" {
			return "", false
		}
		return *value, true
	}
	if value, ok := text("chromecastVersion"); ok {
		version, valid := parseEnum(value, chromecastVersions)
		if !valid {
			return DisplayState{}, http.StatusBadRequest
		}
		state.ChromecastVersion = version
	}
	for key, length := range map[string]*int{"skipForwardLength": &state.SkipForwardLength, "skipBackLength": &state.SkipBackLength} {
		if value, ok := text(key); ok {
			parsed, valid := parseDotNetInt(value)
			if !valid {
				return DisplayState{}, http.StatusInternalServerError
			}
			*length = parsed
		}
	}
	if value, ok := text("enableNextVideoInfoOverlay"); ok {
		enabled, valid := parseDotNetBool(value)
		if !valid {
			return DisplayState{}, http.StatusInternalServerError
		}
		state.EnableNextVideoInfoOverlay = enabled
	}
	for key, setting := range map[string]**string{"tvhome": &state.TvHome, "dashboardTheme": &state.DashboardTheme} {
		if value, sent := known[key]; sent {
			*setting = value
		}
	}
	for _, entry := range homeSections {
		index, valid := parseDotNetInt(entry.key[len(homeSectionPrefix):])
		if !valid {
			return DisplayState{}, http.StatusInternalServerError
		}
		kind, recognised := 0, false
		if entry.value != nil {
			kind, recognised = parseEnum(*entry.value, homeSectionTypes)
		}
		if !recognised {
			// Jellyfin fails to find a default for a negative position.
			if index < 0 {
				return DisplayState{}, http.StatusInternalServerError
			}
			kind = 0
			if index < len(defaultHomeSections) {
				kind = defaultHomeSections[index]
			}
		}
		position := slices.IndexFunc(state.HomeSections, func(s homeSection) bool { return s.Index == index })
		if position >= 0 {
			state.HomeSections[position].Type = kind
		} else {
			state.HomeSections = append(state.HomeSections, homeSection{Index: index, Type: kind})
		}
	}
	return state, 0
}
