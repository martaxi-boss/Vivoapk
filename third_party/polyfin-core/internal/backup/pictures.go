package backup

import "context"

// keptPictures are, for each table holding pictures, the statement that
// drops those keepPictures does not keep and the one that gives the
// others their type. A picture is kept when its first bytes are a JPEG or
// a PNG image's, as http.DetectContentType tells them.
var keptPictures = []struct{ drop, retype string }{
	{
		drop: `DELETE FROM item_images
			WHERE substring(image FROM 1 FOR 3) <> '\xffd8ff' AND substring(image FROM 1 FOR 8) <> '\x89504e470d0a1a0a'`,
		retype: `UPDATE item_images SET content_type = CASE WHEN substring(image FROM 1 FOR 3) = '\xffd8ff' THEN 'image/jpeg' ELSE 'image/png' END
			WHERE content_type <> CASE WHEN substring(image FROM 1 FOR 3) = '\xffd8ff' THEN 'image/jpeg' ELSE 'image/png' END`,
	},
	{
		drop: `UPDATE users SET image = NULL, image_type = NULL, image_tag = ''
			WHERE substring(image FROM 1 FOR 3) <> '\xffd8ff' AND substring(image FROM 1 FOR 8) <> '\x89504e470d0a1a0a'`,
		retype: `UPDATE users SET image_type = CASE WHEN substring(image FROM 1 FOR 3) = '\xffd8ff' THEN 'image/jpeg' ELSE 'image/png' END
			WHERE image_type <> CASE WHEN substring(image FROM 1 FOR 3) = '\xffd8ff' THEN 'image/jpeg' ELSE 'image/png' END`,
	},
}

// keepPictures checks the pictures a restored database holds, the
// artwork administrators uploaded for items and users' profile pictures,
// and returns how many it dropped. Polyfin keeps only pictures it encoded
// itself, JPEG or PNG (see accounts.NormalizeImage), which a backup it
// made holds; another file may hold anything, an SVG image among it. A
// picture Polyfin keeps is given the type its bytes tell, any other is
// dropped, as a picture that was never uploaded.
func keepPictures(ctx context.Context, db DB) (int64, error) {
	var dropped int64
	for _, table := range keptPictures {
		tag, err := db.Exec(ctx, table.drop)
		if err != nil {
			return 0, err
		}
		dropped += tag.RowsAffected()
		if _, err := db.Exec(ctx, table.retype); err != nil {
			return 0, err
		}
	}
	return dropped, nil
}
