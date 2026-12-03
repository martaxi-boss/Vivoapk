-- Apps find an episode by its own TVDB identifier among the episodes
-- Polyfin listed (see library.Service.LookUp): this index spares that
-- lookup a scan of every episode.
CREATE INDEX items_episode_tvdb ON items ((data->'video'->>'tvdb_id')) WHERE kind = 'episode';

-- PostgreSQL takes no statistics from a partial index (see
-- 0222_import_lookups.sql).
CREATE STATISTICS items_episode_tvdb_values ON ((data->'video'->>'tvdb_id')) FROM items;
ANALYZE items;
