package jellyfin

import (
	"net/http"
	"slices"
)

func valueOrZero(p *int) int {
	if p == nil {
		return 0
	}
	return *p
}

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
