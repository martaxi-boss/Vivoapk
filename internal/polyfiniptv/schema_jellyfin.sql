-- Original catalog rows remain the only source of truth.
-- Keep existing HMAC client IDs on those rows. Never persist credentials.
ALTER TABLE iptv_titles ADD COLUMN jellyfin_id uuid;
ALTER TABLE iptv_entries ADD COLUMN jellyfin_id uuid;
ALTER TABLE iptv_sources ADD COLUMN authorized_until timestamptz;
CREATE UNIQUE INDEX vivoapk_titles_item_id ON iptv_titles(addon_id,jellyfin_id) WHERE jellyfin_id IS NOT NULL;
CREATE UNIQUE INDEX vivoapk_entries_item_id ON iptv_entries(addon_id,jellyfin_id) WHERE jellyfin_id IS NOT NULL;
CREATE INDEX vivoapk_titles_item_prefix ON iptv_titles(addon_id,left(replace(jellyfin_id::text,'-',''),14)) WHERE jellyfin_id IS NOT NULL;
CREATE INDEX vivoapk_entries_item_prefix ON iptv_entries(addon_id,left(replace(jellyfin_id::text,'-',''),14)) WHERE jellyfin_id IS NOT NULL;
