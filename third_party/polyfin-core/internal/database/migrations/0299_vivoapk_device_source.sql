-- VivoAPK: bind a native device to its exact authorized IPTV source.
-- One account and shared playback quota; no separate token or media store.
ALTER TABLE devices ADD COLUMN subscription_source_id uuid REFERENCES addons(id) ON DELETE SET NULL;
