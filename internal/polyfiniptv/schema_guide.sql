-- Polyfin v0.100.1 guide refresh state and folded programme search.
-- Window bounds are explicit for the native Jellyfin query contract.
ALTER TABLE live_guides ADD COLUMN failures integer NOT NULL DEFAULT 0 CHECK(failures>=0),
 ADD COLUMN next_try_at timestamptz,
 ADD COLUMN window_from timestamptz,
 ADD COLUMN window_to timestamptz;
ALTER TABLE live_guides DROP CONSTRAINT live_guides_error_check,
 ADD CONSTRAINT live_guides_error_check CHECK(error IN ('','unreachable','private_network','too_large','malformed','channels_unreachable','rate_limited','file_unreadable','file_refused','empty'));
CREATE UNIQUE INDEX vivoapk_single_guide ON live_guides(addon_id,catalog_type,catalog_id);
ALTER TABLE live_guide_programmes ADD COLUMN search text;
CREATE INDEX live_guide_programmes_unfolded ON live_guide_programmes(guide_id) WHERE search IS NULL;
