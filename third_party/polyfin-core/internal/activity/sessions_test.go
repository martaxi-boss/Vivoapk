package activity

import (
	"io"
	"log/slog"
	"testing"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/testdb/migrated"
)

// A device back online and each sign-out are recorded about their user,
// as Jellyfin's SessionStarted and SessionEnded: a device signed out alone
// names its device, its app, the address it was last used from and why;
// an account signed out everywhere is one entry listing its devices. The
// devices of a deleted account record nothing: the deletion is recorded.
func TestSignOutsAndAppsBackOnlineAreRecorded(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	store := New(migrated.New(t), func() accounts.Settings { return accounts.Settings{Language: "en"} },
		slog.New(slog.NewTextHandler(io.Discard, nil)))
	sam, root := accounts.User{ID: accounts.ID{1}, Name: "sam"}, accounts.User{ID: accounts.ID{2}, Name: "root"}
	tv := accounts.DeviceInfo{DeviceID: "tv", DeviceName: "Living room TV", Client: "Jellyfin Android TV", RemoteAddress: "192.0.2.1"}
	phone := accounts.DeviceInfo{DeviceID: "phone", DeviceName: "Pixel", Client: "Findroid", RemoteAddress: "192.0.2.2"}
	unnamed := accounts.DeviceInfo{DeviceID: "x", RemoteAddress: "192.0.2.3"}
	of := func(user accounts.User, devices ...accounts.DeviceInfo) []accounts.SignedOutDevice {
		out := make([]accounts.SignedOutDevice, len(devices))
		for i, d := range devices {
			out[i] = accounts.SignedOutDevice{UserID: user.ID, UserName: user.Name, DeviceInfo: d}
		}
		return out
	}

	store.BackOnline(sam, accounts.Device{UserID: sam.ID, DeviceInfo: tv})
	store.SignedOut(accounts.SignOut{Reason: accounts.SignedOutByApp, Devices: of(sam, tv)})
	store.SignedOut(accounts.SignOut{Reason: accounts.SignedOutBy, By: sam, Devices: of(sam, phone)})
	store.SignedOut(accounts.SignOut{Reason: accounts.SignedOutBy, By: root, Devices: of(sam, tv, unnamed)})
	store.SignedOut(accounts.SignOut{Reason: accounts.SignedOutBy, By: accounts.User{}, Devices: of(sam, tv)})
	store.SignedOut(accounts.SignOut{Reason: accounts.SignedOutUnused, Days: 30, Devices: of(sam, phone)})
	store.SignedOut(accounts.SignOut{Reason: accounts.SignedOutUnused, Days: 1, Devices: of(sam, phone)})
	store.SignedOut(accounts.SignOut{Reason: accounts.SignedOutLimit, Devices: of(sam, tv)})
	store.SignedOut(accounts.SignOut{Reason: accounts.SignedOutPassword, Devices: of(sam, tv, phone)})
	store.SignedOut(accounts.SignOut{Reason: accounts.SignedOutDisabled, Devices: of(sam, phone, unnamed)})
	store.SignedOut(accounts.SignOut{Reason: accounts.SignedOutDeleted, Devices: of(sam, tv)})

	type entry struct{ name, short, kind string }
	want := map[string][]entry{
		"en": {
			{"sam was disabled and signed out of their devices", "Devices: Pixel (Findroid), an unnamed app", "SessionEnded"},
			{"The new password of sam signed their devices out", "Devices: Living room TV (Jellyfin Android TV), Pixel (Findroid)", "SessionEnded"},
			{"sam was signed out of Living room TV (Jellyfin Android TV), past the limit of 100 devices", "Address: 192.0.2.1", "SessionEnded"},
			{"sam was signed out of Pixel (Findroid), unused for a day", "Address: 192.0.2.2", "SessionEnded"},
			{"sam was signed out of Pixel (Findroid), unused for 30 days", "Address: 192.0.2.2", "SessionEnded"},
			{"sam was signed out of Living room TV (Jellyfin Android TV) by an administrator", "Address: 192.0.2.1", "SessionEnded"},
			{"root signed sam out of an unnamed app", "Address: 192.0.2.3", "SessionEnded"},
			{"root signed sam out of Living room TV (Jellyfin Android TV)", "Address: 192.0.2.1", "SessionEnded"},
			{"sam signed out of Pixel (Findroid)", "Address: 192.0.2.2", "SessionEnded"},
			{"sam signed out of Living room TV (Jellyfin Android TV)", "Address: 192.0.2.1", "SessionEnded"},
			{"sam is back online on Living room TV (Jellyfin Android TV)", "Address: 192.0.2.1", "SessionStarted"},
		},
		"fr": {
			{"sam a été désactivé et déconnecté de ses appareils", "Appareils\u202f: Pixel (Findroid), une appli sans nom", "SessionEnded"},
			{"Le nouveau mot de passe de sam a déconnecté ses appareils", "Appareils\u202f: Living room TV (Jellyfin Android TV), Pixel (Findroid)", "SessionEnded"},
			{"sam a été déconnecté sur Living room TV (Jellyfin Android TV), au-delà de la limite de 100 appareils", "Adresse\u202f: 192.0.2.1", "SessionEnded"},
			{"sam a été déconnecté sur Pixel (Findroid), inutilisé depuis un jour", "Adresse\u202f: 192.0.2.2", "SessionEnded"},
			{"sam a été déconnecté sur Pixel (Findroid), inutilisé depuis 30 jours", "Adresse\u202f: 192.0.2.2", "SessionEnded"},
			{"sam a été déconnecté sur Living room TV (Jellyfin Android TV) par un administrateur", "Adresse\u202f: 192.0.2.1", "SessionEnded"},
			{"root a déconnecté sam sur une appli sans nom", "Adresse\u202f: 192.0.2.3", "SessionEnded"},
			{"root a déconnecté sam sur Living room TV (Jellyfin Android TV)", "Adresse\u202f: 192.0.2.1", "SessionEnded"},
			{"Déconnexion de sam sur Pixel (Findroid)", "Adresse\u202f: 192.0.2.2", "SessionEnded"},
			{"Déconnexion de sam sur Living room TV (Jellyfin Android TV)", "Adresse\u202f: 192.0.2.1", "SessionEnded"},
			{"sam est de retour en ligne sur Living room TV (Jellyfin Android TV)", "Adresse\u202f: 192.0.2.1", "SessionStarted"},
		},
	}
	for language, want := range want {
		page, err := store.Entries(ctx, Query{Language: language, Limit: 50})
		if err != nil {
			t.Fatal(err)
		}
		if len(page.Entries) != len(want) {
			t.Fatalf("%s: %d entries, want %d", language, len(page.Entries), len(want))
		}
		for i, e := range page.Entries {
			got := entry{e.Name, "", e.Type}
			if e.ShortOverview != nil {
				got.short = *e.ShortOverview
			}
			if got != want[i] {
				t.Errorf("%s: %+q, want %+q", language, got, want[i])
			}
			if e.UserID == nil || *e.UserID != sam.ID {
				t.Errorf("%s: %q is about %v, want sam", language, e.Name, e.UserID)
			}
		}
	}
	// German declines an unnamed app after a preposition, not in a list.
	german, err := store.Entries(ctx, Query{Language: "de", Limit: 50})
	if err != nil {
		t.Fatal(err)
	}
	if len(german.Entries) != len(want["en"]) || *german.Entries[0].ShortOverview != "Geräte: Pixel (Findroid), eine unbenannte App" ||
		german.Entries[6].Name != "root hat sam auf einer unbenannten App abgemeldet" {
		t.Errorf("de: %+v", german.Entries)
	}
}
