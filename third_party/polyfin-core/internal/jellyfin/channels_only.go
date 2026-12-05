package jellyfin

import (
	"net/http"
	"slices"
	"strings"
)

// The home Next Up row is optional. Preserve explicit series-context
// requests used by clients to navigate episodes, as well as Resume.
func (h *Handler) channelsOnlyNextUp(w http.ResponseWriter, r *http.Request) {
	series, _ := queryParam(r, "seriesId")
	if !h.ChannelsOnly || series != "" {
		h.nextUp(w, r)
		return
	}
	b := bindErrors{}
	if _, ok := h.viewer(w, r, b, unknownListingUser); !ok {
		return
	}
	writeJSON(w, http.StatusOK, QueryResult{Items: []BaseItemDto{}})
}

// Jellyfin Web 12.4 uses the native usersettings/emby preference to open
// Live TV. Its home LiveTV section calls Recommended Programs before it
// builds its shortcut buttons, so leave that section out entirely. The
// native Live TV library tile remains the entry to the Channels screen.
func channelsOnlyDisplayState(s displayState) displayState {
	if s.Custom == nil {
		s.Custom = map[string]*string{}
	}
	s.Custom["landing-livetv"] = new("channels")
	for i := 0; i < 10; i++ {
		position := slices.IndexFunc(s.HomeSections, func(section homeSection) bool { return section.Index == i })
		if position < 0 {
			kind := 0
			if i < len(defaultHomeSections) {
				kind = defaultHomeSections[i]
			}
			s.HomeSections = append(s.HomeSections, homeSection{Index: i, Type: kind})
		}
	}
	for i := range s.HomeSections {
		switch enumName(s.HomeSections[i].Type, homeSectionTypes) {
		case "LiveTv", "NextUp", "ActiveRecordings":
			s.HomeSections[i].Type = 0
		}
	}
	return s
}

// Jellyfin Web 12.4's modern channel grid requests StartIndex and primary
// artwork but forgets Limit. The official toolbar normally steps by 100.
// Do not change native full-lineup calls or any explicit page-size request.
// Web's custom local page size is not sent by this client; this targeted
// compatibility default requires its standard page size of 100.
const channelsOnlyDefaultPageSize = 100

func channelsOnlyWebGrid(r *http.Request, client string) bool {
	if !webClient(client) && !strings.EqualFold(client, "Jellyfin Android") {
		return false
	}
	if _, set := queryParam(r, "limit"); set {
		return false
	}
	if _, set := queryParam(r, "startIndex"); !set {
		return false
	}
	fields, _ := queryParam(r, "fields")
	images, _ := queryParam(r, "enableImageTypes")
	return strings.EqualFold(strings.TrimSpace(fields), "PrimaryImageAspectRatio") &&
		strings.EqualFold(strings.TrimSpace(images), "Primary")
}
