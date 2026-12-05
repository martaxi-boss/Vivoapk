package database

import "testing"

// Albums only songs name (named albums) are matched to their songs by the
// key a song's album has (see library.musicEntry.albumRef): their artwork
// moves to borrowed, and the albums the addon lists keep theirs.
func TestMusicBorrowedArtworkMigrationMovesNamedAlbums(t *testing.T) {
	t.Parallel()
	pool, _, sql := before0300(t)
	ctx := t.Context()
	one := musicAddon(t, pool, "eclipse")
	var addonHex string
	if err := pool.QueryRow(ctx, "SELECT replace($1, '-', '')", one).Scan(&addonHex); err != nil {
		t.Fatal(err)
	}
	// A named album, as 0.100's stub stored it, and its explicit song.
	musicItemRow(t, pool, "album|"+addonHex+"|~noor hale\x1fnight ink", "album", one,
		`{"type": "album", "title": "Night Ink", "artist": "Noor Hale", "artwork": "https://art.example/ink.png"}`, `{}`)
	musicItemRow(t, pool, "track|"+addonHex+"|x1", "track", one, `{"type": "track", "id": "x1", "title": "Loud Verse", "artist": "Noor Hale",
		"album": "Night Ink", "explicit": true, "artwork": "https://art.example/ink.png"}`, `{}`)
	// An album the addon lists with its cover, its songs showing it too.
	musicItemRow(t, pool, "album|"+addonHex+"|sun", "album", one, `{"type": "album", "id": "sun", "title": "Day Sun", "artist": "Noor Hale",
		"artwork": "https://art.example/sun.png"}`, `{}`)
	musicItemRow(t, pool, "track|"+addonHex+"|c1", "track", one, `{"type": "track", "id": "c1", "title": "Clean Verse", "artist": "Noor Hale",
		"album": "Day Sun", "albumId": "sun", "explicit": true, "artwork": "https://art.example/sun.png"}`, `{}`)
	// Another artist's album of the same title, with a placeholder image a
	// song of the first one shows too.
	musicItemRow(t, pool, "album|"+addonHex+"|~rae lin\x1fnight ink", "album", one,
		`{"type": "album", "title": "Night Ink", "artist": "Rae Lin", "artwork": "https://art.example/ink.png"}`, `{}`)
	tag, err := pool.Exec(ctx, sql)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("updated %d", tag.RowsAffected())
	for key, want := range map[string][2]string{
		"album|" + addonHex + "|~noor hale\x1fnight ink": {"", "https://art.example/ink.png"},
		"album|" + addonHex + "|sun":                     {"https://art.example/sun.png", ""},
		"album|" + addonHex + "|~rae lin\x1fnight ink":   {"https://art.example/ink.png", ""},
	} {
		data, _ := musicItemData(t, pool, key)
		music := data["music"].(map[string]any)
		artwork, _ := music["artwork"].(string)
		borrowed, _ := music["borrowed"].(string)
		if artwork != want[0] || borrowed != want[1] {
			t.Errorf("%q: artwork %q, borrowed %q, want %q and %q", key, artwork, borrowed, want[0], want[1])
		}
	}
	if tag, err := pool.Exec(ctx, sql); err != nil || tag.RowsAffected() != 0 {
		t.Errorf("second run: %v %v", tag.RowsAffected(), err)
	}
}
