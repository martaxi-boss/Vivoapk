package backup

import (
	"maps"
	"strings"
	"testing"
	"time"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/testdb"
)

// A backup is restored with the pictures Polyfin keeps only, uploaded
// artwork and profile pictures that are JPEG or PNG images by their
// bytes, given that type whatever their row said; any other, such as an
// SVG image in a backup written by hand, is left out as never uploaded.
func TestARestoreKeepsOnlyJPEGAndPNGPictures(t *testing.T) {
	t.Parallel()
	testdb.LockRestores(t)
	r := newRestoring(t)
	ctx := t.Context()
	store, err := accounts.Open(ctx, r.pool)
	if err != nil {
		t.Fatal(err)
	}
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>document.title = 'ran'</script></svg>`)
	png := []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR")
	jpeg := []byte("\xff\xd8\xff\xe0\x00\x10JFIF")
	pictures := map[string]struct {
		data        []byte
		contentType string
	}{
		"svg":      {svg, "image/svg+xml"},
		"svg-png":  {svg, "image/png"},
		"png-html": {png, "text/html"},
		"jpeg":     {jpeg, "image/jpeg"},
	}
	for name, picture := range pictures {
		user, err := store.CreateUser(ctx, accounts.NewUser{Name: name, Password: name + "'s password"})
		if err != nil {
			t.Fatal(err)
		}
		// A profile picture can only be named a JPEG or a PNG picture.
		userType := picture.contentType
		if userType != "image/jpeg" {
			userType = "image/png"
		}
		if _, err := r.pool.Exec(ctx, "UPDATE users SET image = $2, image_type = $3, image_tag = md5(name) WHERE id = $1",
			user.ID, picture.data, userType); err != nil {
			t.Fatal(err)
		}
		if _, err := r.pool.Exec(ctx, `INSERT INTO item_images (item_id, image_type, image, content_type, tag)
			VALUES ($1, 'Primary', $2, $3, md5($4))`, user.ID, picture.data, picture.contentType, name); err != nil {
			t.Fatal(err)
		}
	}
	name := r.backUp(t, time.Date(2026, 10, 1, 4, 0, 0, 0, time.Local))
	plan, err := r.service.Prepare(ctx, nil, name)
	if err != nil {
		t.Fatal(err)
	}
	r.restore(t, plan, false)

	kept := func(query string) map[string]string {
		t.Helper()
		rows, err := r.pool.Query(ctx, query)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		found := map[string]string{}
		for rows.Next() {
			var name, contentType string
			if err := rows.Scan(&name, &contentType); err != nil {
				t.Fatal(err)
			}
			found[name] = contentType
		}
		if err := rows.Err(); err != nil {
			t.Fatal(err)
		}
		return found
	}
	want := map[string]string{"png-html": "image/png", "jpeg": "image/jpeg"}
	if got := kept("SELECT u.name, i.content_type FROM item_images i JOIN users u ON u.id = i.item_id"); !maps.Equal(got, want) {
		t.Errorf("uploaded artwork restored: %v, want %v", got, want)
	}
	if got := kept("SELECT name, image_type FROM users WHERE image IS NOT NULL AND image_tag <> ''"); !maps.Equal(got, want) {
		t.Errorf("profile pictures restored: %v, want %v", got, want)
	}
	if r.count(t, "SELECT count(*) FROM users WHERE name IN ('svg', 'svg-png') AND image IS NULL AND image_type IS NULL AND image_tag = ''") != 2 {
		t.Error("the users whose picture was left out do not have none")
	}
	if !strings.Contains(r.logs.String(), "count=4") {
		t.Errorf("the pictures left out are not told of: %s", r.logs)
	}
}
