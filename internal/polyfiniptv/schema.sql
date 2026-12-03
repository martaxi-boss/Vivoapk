-- Polyfin v0.100.1, MIT: 0034, 0040, 0290, 0291.
-- Source key is the verified, opaque VivoAPK scope UUID rather than an addons row.
-- No addon credential, URL or media data is needed to register a source.
CREATE TABLE iptv_sources (
 addon_id uuid PRIMARY KEY,
 checked_at timestamptz,
 fetched_at timestamptz,
 error text NOT NULL DEFAULT '',
 failures integer NOT NULL DEFAULT 0 CHECK (failures >= 0),
 next_try_at timestamptz,
 live_tv boolean NOT NULL DEFAULT true,
 movies boolean NOT NULL DEFAULT true,
 series boolean NOT NULL DEFAULT true,
 vod_excluded text[] NOT NULL DEFAULT '{}' CHECK (cardinality(vod_excluded) <= 5000),
 vod_libraries text NOT NULL DEFAULT 'type' CHECK (vod_libraries IN ('type','category')),
 enrichment boolean NOT NULL DEFAULT false,
 CONSTRAINT iptv_sources_imports_something CHECK (live_tv OR movies OR series)
);

CREATE TABLE iptv_titles (
    addon_id uuid NOT NULL REFERENCES iptv_sources ON DELETE CASCADE,
    type text NOT NULL CHECK (type IN ('movie', 'series')),
    key text NOT NULL CHECK (key <> ''),
    position integer NOT NULL CHECK (position > 0),
    name text NOT NULL CHECK (name <> ''),
    category text NOT NULL DEFAULT '',
    poster text NOT NULL DEFAULT '',
    year integer CHECK (year BETWEEN 1800 AND 3000),
    rating text NOT NULL DEFAULT '',
    added timestamptz,
    extension text NOT NULL DEFAULT '',
    quality text NOT NULL DEFAULT '',
    tmdb text NOT NULL DEFAULT '',
    imdb text NOT NULL DEFAULT '',
    url text,
    headers jsonb NOT NULL DEFAULT '{}' CHECK (jsonb_typeof(headers) = 'object'),
    listing jsonb NOT NULL DEFAULT '{}' CHECK (jsonb_typeof(listing) = 'object'),
    version text NOT NULL DEFAULT '',
    search text NOT NULL DEFAULT '',
    PRIMARY KEY (addon_id, type, key)
);
CREATE INDEX iptv_titles_order ON iptv_titles (addon_id, type, added DESC NULLS LAST, position);
CREATE INDEX iptv_titles_category ON iptv_titles (addon_id, type, category);

-- The episodes of an M3U source's series, by the series' key.
CREATE TABLE iptv_episodes (
    addon_id uuid NOT NULL REFERENCES iptv_sources ON DELETE CASCADE,
    series_key text NOT NULL,
    key text NOT NULL CHECK (key <> ''),
    position integer NOT NULL CHECK (position > 0),
    season integer NOT NULL CHECK (season >= 0),
    episode integer NOT NULL CHECK (episode >= 0),
    name text NOT NULL DEFAULT '',
    quality text NOT NULL DEFAULT '',
    url text NOT NULL CHECK (url <> ''),
    headers jsonb NOT NULL DEFAULT '{}' CHECK (jsonb_typeof(headers) = 'object'),
    PRIMARY KEY (addon_id, series_key, key)
);

-- The details an Xtream server gave for a title when it was opened or
-- played (get_vod_info, get_series_info), kept across list refreshes and
-- asked again once version, the title's, changed or they grew old.
CREATE TABLE iptv_details (
    addon_id uuid NOT NULL REFERENCES iptv_sources ON DELETE CASCADE,
    type text NOT NULL CHECK (type IN ('movie', 'series')),
    key text NOT NULL,
    version text NOT NULL DEFAULT '',
    fetched_at timestamptz NOT NULL,
    details jsonb NOT NULL CHECK (jsonb_typeof(details) = 'object'),
    PRIMARY KEY (addon_id, type, key)
);

-- Whether an Xtream source makes the movies, or the series, that its lists
-- give more than once with the same TMDB id one title, whose versions are
-- each entry's file (see package iptv, groups.go). Off by default.
ALTER TABLE iptv_sources ADD COLUMN title_versions boolean NOT NULL DEFAULT false;

-- A source's titles of a type grouped by their TMDB id. leader is the key
-- of the title whose identifiers the group takes, kept while the group
-- lasts, even once the provider no longer lists it; face is the key of
-- the entry whose list data describes the group and whose category lists
-- it: the leader while it is listed, else the member that joined first.
CREATE TABLE iptv_title_groups (
    addon_id uuid NOT NULL REFERENCES iptv_sources ON DELETE CASCADE,
    type text NOT NULL CHECK (type IN ('movie', 'series')),
    tmdb text NOT NULL CHECK (tmdb <> ''),
    leader text NOT NULL CHECK (leader <> ''),
    face text NOT NULL CHECK (face <> ''),
    PRIMARY KEY (addon_id, type, tmdb),
    UNIQUE (addon_id, type, leader)
);

-- The titles of each group, in the order they joined it (position): its
-- leader, listed or not, and the entries the provider lists now (listed).
CREATE TABLE iptv_title_members (
    addon_id uuid NOT NULL,
    type text NOT NULL,
    key text NOT NULL CHECK (key <> ''),
    tmdb text NOT NULL,
    position integer NOT NULL CHECK (position >= 0),
    listed boolean NOT NULL,
    PRIMARY KEY (addon_id, type, key),
    FOREIGN KEY (addon_id, type, tmdb) REFERENCES iptv_title_groups ON DELETE CASCADE
);
CREATE INDEX iptv_title_members_group ON iptv_title_members (addon_id, type, tmdb, position);

-- The titles an administrator keeps apart from the others of their TMDB
-- id, whose id the provider got wrong; kept while the option is off.
CREATE TABLE iptv_titles_apart (
    addon_id uuid NOT NULL REFERENCES iptv_sources ON DELETE CASCADE,
    type text NOT NULL CHECK (type IN ('movie', 'series')),
    key text NOT NULL CHECK (key <> ''),
    PRIMARY KEY (addon_id, type, key)
);

-- The titles of a TMDB id, which grouping and the Versions page look up.
CREATE INDEX iptv_titles_tmdb ON iptv_titles (addon_id, type, tmdb) WHERE tmdb <> '';

-- Whether a source names its movies and series after the metadata addon
-- that describes them, once opened (see package iptv, titlenames.go); it
-- needs enrichment. Off by default.
ALTER TABLE iptv_sources ADD COLUMN metadata_names boolean NOT NULL DEFAULT false;

-- The names a source's titles learned from the metadata addon that
-- described them: key is the title's, or the leader's of a group of
-- titles; search holds the folded name searches match; tmdb and imdb are
-- the identifiers the provider's list gave the title, or the group's
-- TMDB id, when it learned the name. A name goes once the provider no
-- longer lists its title nor does the title lead a group, once the title
-- or its group has other identifiers, and with its source.
CREATE TABLE iptv_title_names (
    addon_id uuid NOT NULL REFERENCES iptv_sources ON DELETE CASCADE,
    type text NOT NULL CHECK (type IN ('movie', 'series')),
    key text NOT NULL CHECK (key <> ''),
    name text NOT NULL CHECK (name <> ''),
    search text NOT NULL,
    tmdb text NOT NULL,
    imdb text NOT NULL,
    PRIMARY KEY (addon_id, type, key)
);
