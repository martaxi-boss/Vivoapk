-- Albums only songs name were stored with the artwork of the first song
-- naming them as their own. Such an album's artwork, when a song naming
-- it by the album's key shows it, becomes the artwork the album borrowed
-- (see library.musicEntry.Borrowed), which users under parental control
-- are not shown, and which follows its songs once the album is opened.
-- The key is the one library.namedAlbumKey makes: the addon, then the
-- album artist and title in lower case, trimmed. Albums the addon lists,
-- and a music folder's albums, keep theirs.
WITH lent AS (
    SELECT DISTINCT a.id
    FROM items t
    JOIN items a ON a.key = 'album|' || (SELECT string_agg(lpad(to_hex(b::int), 2, '0'), '' ORDER BY n)
            FROM jsonb_array_elements_text(t.data->'addon') WITH ORDINALITY AS addon(b, n))
        || '|~' || lower(trim(coalesce(nullif(t.data->'music'->>'albumArtist', ''), t.data->'music'->>'artist', '')))
        || chr(31) || lower(trim(t.data->'music'->>'album'))
    WHERE t.kind IN ('track', 'audiobook') AND coalesce(t.data->'music'->>'albumId', '') = ''
        AND coalesce(t.data->'music'->>'album', '') <> ''
        AND a.kind = 'album' AND a.data->'music'->>'artwork' = t.data->'music'->>'artwork'
        AND NOT a.data->'music' ? 'borrowed'
        AND NOT EXISTS (SELECT FROM addons WHERE addons.kind = 'local'
            AND addons.id = (SELECT string_agg(lpad(to_hex(b::int), 2, '0'), '' ORDER BY n)
                FROM jsonb_array_elements_text(a.data->'addon') WITH ORDINALITY AS addon(b, n))::uuid)
)
UPDATE items SET data = jsonb_set(items.data, '{music}', ((items.data->'music') - 'artwork')
    || jsonb_build_object('borrowed', items.data->'music'->'artwork'))
FROM lent WHERE items.id = lent.id;
