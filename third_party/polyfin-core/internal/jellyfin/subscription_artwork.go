package jellyfin

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/playback"
)

// Native Jellyfin image tags remain opaque. A commercial tag authorizes
// one item's artwork for one native device for at most two 12-hour buckets.
// It contains neither an origin nor provider credentials.
const artworkPurpose = "vivoapk.artwork.v1"
const artworkBucket = int64(12 * 60 * 60)
const artworkSeparator = "~vivo1~"

func signedArtworkTag(s playback.Signer, now time.Time, device accounts.ID, item, tag string) string {
	id, err := accounts.ParseID(item)
	if err != nil || device == (accounts.ID{}) || tag == "" {
		return tag
	}
	bucket := strconv.FormatInt(now.Unix()/artworkBucket, 10)
	value := device.String() + "~" + bucket + "~" + tag
	return tag + artworkSeparator + device.String() + "~" + bucket + "~" +
		s.Mark(artworkPurpose, id.String()+"~"+value)
}

func verifyArtworkTag(s playback.Signer, now time.Time, item, tag string) (string, accounts.ID, bool) {
	var zero accounts.ID
	id, err := accounts.ParseID(item)
	if err != nil || len(tag) > 4096 {
		return "", zero, false
	}
	raw, proof, found := strings.Cut(tag, artworkSeparator)
	parts := strings.Split(proof, "~")
	if !found || raw == "" || len(parts) != 3 {
		return "", zero, false
	}
	device, err := accounts.ParseID(parts[0])
	bucket, parseErr := strconv.ParseInt(parts[1], 10, 64)
	current := now.Unix()/artworkBucket
	if err != nil || device == zero || parseErr != nil || bucket > current || bucket < current-1 {
		return "", zero, false
	}
	value := id.String()+"~"+device.String()+"~"+parts[1]+"~"+raw
	if !s.VerifyMark(artworkPurpose, value, parts[2]) {
		return "", zero, false
	}
	return raw, device, true
}

func (h *Handler) protectArtworkTag(device accounts.ID, item, tag string) string {
	if h.SubscriptionUser == nil || h.Playback == nil {
		return tag
	}
	return signedArtworkTag(h.Playback.Signer(), h.now(), device, item, tag)
}

func (h *Handler) protectItemArtwork(dto *BaseItemDto, device accounts.ID) {
	if h.SubscriptionUser == nil || device == (accounts.ID{}) {
		return
	}
	sign := func(item, tag string) string { return h.protectArtworkTag(device, item, tag) }
	for kind, tag := range dto.ImageTags {
		dto.ImageTags[kind] = sign(dto.Id, tag)
	}
	for i, tag := range dto.BackdropImageTags {
		dto.BackdropImageTags[i] = sign(dto.Id, tag)
	}
	for i, tag := range dto.ParentBackdropImageTags {
		dto.ParentBackdropImageTags[i] = sign(dto.ParentBackdropItemId, tag)
	}
	dto.ParentPrimaryImageTag = sign(dto.ParentPrimaryImageItemId, dto.ParentPrimaryImageTag)
	dto.SeriesPrimaryImageTag = sign(dto.SeriesId, dto.SeriesPrimaryImageTag)
	dto.AlbumPrimaryImageTag = sign(dto.AlbumId, dto.AlbumPrimaryImageTag)
	if dto.ChannelId != nil {
		dto.ChannelPrimaryImageTag = sign(*dto.ChannelId, dto.ChannelPrimaryImageTag)
	}
	if dto.People != nil {
		for i := range *dto.People {
			person := &(*dto.People)[i]
			person.PrimaryImageTag = sign(person.Id, person.PrimaryImageTag)
		}
	}
}

// Even clients which load artwork without token headers must have a live
// device grant. Authenticated requests may use native unsigned tags.
// The original artwork ownership and source checks remain authoritative.
func (h *Handler) subscriptionArtwork(w http.ResponseWriter, r *http.Request, tag string) {
	w = privateArtworkWriter{w}
	item, err := accounts.ParseID(r.PathValue("itemId"))
	if err != nil || h.Playback == nil {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	var user accounts.User
	var device accounts.ID
	credentials := readCredentials(r, h.Accounts.Settings().LegacyAuthorization)
	if strings.Contains(tag, artworkSeparator) {
		raw, id, valid := verifyArtworkTag(h.Playback.Signer(), h.now(), item.String(), tag)
		if !valid {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		tag, device = raw, id
		native, err := h.Accounts.Device(r.Context(), device)
		if err != nil {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		user, err = h.Accounts.User(r.Context(), native.UserID)
		if err != nil {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if credentials.Token != "" {
			c, ok, err := h.signedInCaller(r)
			if err != nil || !ok || c.Device.ID != device || c.User.ID != user.ID {
				w.WriteHeader(http.StatusNotFound)
				return
			}
		}
	} else {
		c, ok, err := h.signedInCaller(r)
		if err != nil || !ok {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		user, device = c.User, c.Device.ID
	}
	if h.outsideHours(user) || remoteRefused(r, user) || !h.bindSubscriptionMedia(r, user, device) {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	subject := item
	if owner, ok := h.Library.VersionOwner(item); ok {
		subject = owner
	}
	holder, own, err := h.Library.OwnArtwork(r.Context(), subject)
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	if own {
		reaches, err := h.Library.ReachesArtwork(r.Context(), user, holder)
		if err != nil || !reaches {
			w.WriteHeader(http.StatusNotFound)
			return
		}
	}
	r = h.commercialArtworkRequest(r, user, item, tag)
	// Reuse the native authorized artwork path, including the same
	// confinement/cache/ownership checks, when a real VOD image fails.
	if h.ChannelsOnly && h.SubscriptionUser(user) && item == subject &&
		(r.PathValue("imageIndex")=="" || r.PathValue("imageIndex")=="0") &&
		commercialFallbackType(r.PathValue("imageType")) {
		h.commercialArtworkWithFallback(w,r,user,item,tag)
		return
	}
	h.taggedArtwork(w, r, tag, false, true)
}

type privateArtworkWriter struct{ http.ResponseWriter }

func (w privateArtworkWriter) WriteHeader(status int) {
	w.Header().Set("Cache-Control", "private, no-store")
	w.ResponseWriter.WriteHeader(status)
}
func (w privateArtworkWriter) Write(body []byte) (int, error) {
	w.Header().Set("Cache-Control", "private, no-store")
	return w.ResponseWriter.Write(body)
}
