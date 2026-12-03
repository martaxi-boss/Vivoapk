-- Searches read the movies and series Polyfin keeps named as the term
-- through this index of their names (see library.Service.storedTitles):
-- the index of their trigrams (0220_search_indexes.sql) rechecks every
-- name holding the term's letters, thousands for a word as common as
-- "the". Its operator class compares bytes, whatever the database's
-- collation.
--
-- Names are cut at 1 KiB as Polyfin keeps them, but one kept before may
-- be longer than an index entry takes: the index leaves the names past
-- 1 KiB out, so that it is always made, and a backup holding one
-- restores.
CREATE INDEX IF NOT EXISTS items_title_name ON items (lower(data->'meta'->>'name') text_pattern_ops)
    WHERE kind IN ('movie', 'series') AND octet_length(data->'meta'->>'name') <= 1024;
