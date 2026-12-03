-- Polyfin v0.100.1 MIT, migrations 0034, 0036, 0040, 0065, 0134, 0169.
-- Keep original line-up and guide tables; map source to authorised scope.
-- Never persist Xtream playback or guide credentials in URL fields.
ALTER TABLE iptv_sources
 ADD COLUMN category_mode text NOT NULL DEFAULT 'original' CHECK (category_mode IN ('original','country')),
 ADD COLUMN channel_mode text NOT NULL DEFAULT 'original' CHECK (channel_mode IN ('original','merged')),
 ADD COLUMN excluded text[] NOT NULL DEFAULT '{}' CHECK (cardinality(excluded)<=5000),
 ADD COLUMN new_channels boolean NOT NULL DEFAULT true,
 ADD COLUMN numbering text NOT NULL DEFAULT 'provider' CHECK (numbering IN ('provider','sequential')),
 ADD COLUMN lineup_at timestamptz,
 ADD COLUMN included_groups text[],
 ADD COLUMN describe_after_download boolean NOT NULL DEFAULT false,
 ADD COLUMN favorites_only boolean NOT NULL DEFAULT false;

CREATE TABLE iptv_entries (
    addon_id uuid NOT NULL REFERENCES iptv_sources ON DELETE CASCADE,
    key text NOT NULL CHECK (key <> ''),
    position integer NOT NULL CHECK (position > 0),
    name text NOT NULL CHECK (name <> ''),
    number integer CHECK (number > 0),
    logo text NOT NULL DEFAULT '',
    group_title text NOT NULL DEFAULT '',
    guide_id text NOT NULL DEFAULT '',
    url text NOT NULL DEFAULT '' CHECK (url = ''),
    headers jsonb NOT NULL DEFAULT '{}' CHECK (headers = '{}'::jsonb),
    PRIMARY KEY (addon_id, key)
);
CREATE INDEX iptv_entries_order ON iptv_entries (addon_id, position);

ALTER TABLE iptv_entries
    ADD COLUMN kind text NOT NULL DEFAULT 'live' CHECK (kind IN ('live', 'movie', 'episode')),
    ADD COLUMN series_name text NOT NULL DEFAULT '',
    ADD COLUMN season integer CHECK (season >= 0),
    ADD COLUMN episode integer CHECK (episode >= 0);

-- 0065_iptv_replay.sql; catchup_source deliberately cannot retain credentials.
ALTER TABLE iptv_entries
    ADD COLUMN catchup text NOT NULL DEFAULT ''
        CHECK (catchup IN ('', 'default', 'append', 'shift', 'flussonic', 'xc')),
    ADD COLUMN catchup_days integer NOT NULL DEFAULT 0 CHECK (catchup_days BETWEEN 0 AND 365),
    ADD COLUMN catchup_source text NOT NULL DEFAULT '' CHECK (catchup_source = '');

CREATE TABLE iptv_categories (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    addon_id uuid NOT NULL REFERENCES iptv_sources ON DELETE CASCADE,
    key text NOT NULL CHECK (key <> ''),
    provider_name text NOT NULL DEFAULT '',
    name text CHECK (name IS NULL OR length(name) BETWEEN 1 AND 64),
    position integer NOT NULL CHECK (position > 0),
    enabled boolean NOT NULL DEFAULT true,
    custom boolean NOT NULL DEFAULT false,
    UNIQUE (addon_id, key),
    CHECK (NOT custom OR name IS NOT NULL)
);

-- The channels of a line-up. id never changes and is part of the channel's
-- Stremio identifier, item_id its Jellyfin identifier; key is what the
-- line-up is derived by (an entry, or a category and a name when merged)
-- and may change when the channel is adopted by another derivation.
-- category_id is its provider category, moved_to the category the
-- administrator put it in. Within a category, channels are ordered by
-- sort: the provider's order, unless sort_set (moved by the administrator).
-- name, logo and number are the administrator's, NULL for the provider's;
-- search holds the folded names and guide id that searches match.
CREATE TABLE iptv_lineup (
    addon_id uuid NOT NULL REFERENCES iptv_sources ON DELETE CASCADE,
    id text NOT NULL CHECK (id <> ''),
    item_id uuid NOT NULL UNIQUE,
    key text NOT NULL CHECK (key <> ''),
    category_id uuid NOT NULL REFERENCES iptv_categories ON DELETE CASCADE,
    moved_to uuid REFERENCES iptv_categories ON DELETE SET NULL,
    provider_name text NOT NULL,
    name text CHECK (name IS NULL OR length(name) BETWEEN 1 AND 100),
    provider_logo text NOT NULL DEFAULT '',
    logo text CHECK (logo IS NULL OR length(logo) <= 4096),
    description text NOT NULL DEFAULT '' CHECK (length(description) <= 2000),
    guide_id text NOT NULL DEFAULT '',
    provider_number integer CHECK (provider_number > 0),
    number integer CHECK (number BETWEEN 1 AND 99999),
    sort double precision NOT NULL,
    sort_set boolean NOT NULL DEFAULT false,
    enabled boolean NOT NULL DEFAULT true,
    search text NOT NULL DEFAULT '',
    PRIMARY KEY (addon_id, id),
    -- Reconciling swaps keys between channels within one statement.
    UNIQUE (addon_id, key) DEFERRABLE INITIALLY DEFERRED
);
CREATE INDEX iptv_lineup_order ON iptv_lineup (addon_id, category_id, sort);
CREATE INDEX iptv_lineup_moved ON iptv_lineup (moved_to) WHERE moved_to IS NOT NULL;

-- The streams of a channel: a provider entry (key is the entry's), or a
-- custom stream (key u:<id>, with its address). label is its quality, rank
-- the provider order of its channel's streams (best first), sort the
-- administrator's order, NULL until set.
CREATE TABLE iptv_streams (
    addon_id uuid NOT NULL,
    key text NOT NULL CHECK (key <> ''),
    channel_id text NOT NULL,
    label text NOT NULL CHECK (length(label) BETWEEN 1 AND 32),
    rank integer NOT NULL DEFAULT 0,
    sort integer,
    enabled boolean NOT NULL DEFAULT true,
    custom_url text CHECK (custom_url IS NULL OR length(custom_url) <= 4096),
    PRIMARY KEY (addon_id, key),
    FOREIGN KEY (addon_id, channel_id) REFERENCES iptv_lineup ON DELETE CASCADE ON UPDATE CASCADE,
    CHECK ((custom_url IS NOT NULL) = (key LIKE 'u:%'))
);
CREATE INDEX iptv_streams_channel ON iptv_streams (addon_id, channel_id);

-- 0134_hdhomerun_tuners.sql (line-up fields).
ALTER TABLE iptv_entries
    ADD COLUMN guide_number text NOT NULL DEFAULT '',
    ADD COLUMN favorite boolean NOT NULL DEFAULT false;
ALTER TABLE iptv_lineup
    ADD COLUMN provider_guide_number text NOT NULL DEFAULT '';

-- 0169_iptv_protection.sql; no protected key material in Xtream adapter.
ALTER TABLE iptv_entries
    ADD COLUMN protection jsonb CHECK (protection IS NULL);

CREATE TABLE live_guides (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    addon_id uuid NOT NULL,
    catalog_type text NOT NULL,
    catalog_id text NOT NULL,
    position integer NOT NULL CHECK (position > 0),
    url text NOT NULL DEFAULT '' CHECK (url = ''),
    generation integer NOT NULL DEFAULT 0,
    checked_at timestamptz,
    fetched_at timestamptz,
    channels integer NOT NULL DEFAULT 0 CHECK (channels >= 0),
    programmes integer NOT NULL DEFAULT 0 CHECK (programmes >= 0),
    error text NOT NULL DEFAULT ''
        CHECK (error IN ('', 'unreachable', 'private_network', 'too_large', 'malformed', 'channels_unreachable')),
    FOREIGN KEY (addon_id) REFERENCES iptv_sources ON DELETE CASCADE,
    CHECK (catalog_type = 'tv')
);
CREATE INDEX live_guides_catalog ON live_guides (addon_id, catalog_type, catalog_id, position);

-- The channels and programmes of a guide's downloads, by generation; search
-- holds its folded names and id.
CREATE TABLE live_guide_channels (
    guide_id uuid NOT NULL REFERENCES live_guides ON DELETE CASCADE,
    generation integer NOT NULL,
    xmltv_id text NOT NULL,
    names text[] NOT NULL DEFAULT '{}',
    icon text NOT NULL DEFAULT '',
    search text NOT NULL DEFAULT '',
    PRIMARY KEY (guide_id, generation, xmltv_id)
);

CREATE TABLE live_guide_programmes (
    guide_id uuid NOT NULL REFERENCES live_guides ON DELETE CASCADE,
    generation integer NOT NULL,
    xmltv_id text NOT NULL,
    starts_at timestamptz NOT NULL,
    ends_at timestamptz NOT NULL,
    title text NOT NULL CHECK (title <> ''),
    subtitle text NOT NULL DEFAULT '',
    description text NOT NULL DEFAULT '',
    categories text[] NOT NULL DEFAULT '{}',
    season integer CHECK (season > 0),
    episode integer CHECK (episode > 0),
    icon text NOT NULL DEFAULT '',
    CHECK (ends_at > starts_at)
);
CREATE INDEX live_guide_programmes_channel ON live_guide_programmes (guide_id, generation, xmltv_id, starts_at);

-- Which guide channel gives a catalog's channel its programmes: channel_id
-- is the channel's Jellyfin item id. manual marks a choice made by hand,
-- which only a remap changes; a manual row without a guide channel pins
-- "no guide".
CREATE TABLE live_guide_maps (
    addon_id uuid NOT NULL,
    catalog_type text NOT NULL,
    catalog_id text NOT NULL,
    channel_id uuid NOT NULL,
    guide_id uuid REFERENCES live_guides ON DELETE CASCADE,
    xmltv_id text,
    manual boolean NOT NULL DEFAULT false,
    PRIMARY KEY (addon_id, catalog_type, catalog_id, channel_id),
    FOREIGN KEY (addon_id) REFERENCES iptv_sources ON DELETE CASCADE,
    CHECK ((guide_id IS NULL) = (xmltv_id IS NULL)),
    CHECK (manual OR guide_id IS NOT NULL)
);
CREATE INDEX live_guide_maps_channel ON live_guide_maps (channel_id);
