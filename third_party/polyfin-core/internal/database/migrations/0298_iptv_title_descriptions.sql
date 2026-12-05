-- Whether a source describes with the metadata addons, after each
-- successful download, the movies and series that need it, in the
-- background (see package library, titledescriptions.go); it needs
-- enrichment. Off by default.
ALTER TABLE iptv_sources ADD COLUMN describe_after_download boolean NOT NULL DEFAULT false;

-- How describing a source's titles with the metadata addons went, for the
-- titles whose list gives a TMDB or IMDb id: key is the title's, or the
-- leader's of a group of titles; tmdb and imdb are the identifiers the
-- provider's list gave the title, or the group's TMDB id, as
-- iptv_title_names keeps them; named tells whether the source named its
-- titles after the metadata addons then. outcome is described, not_found
-- (no addon has a description of the title) or failed (an addon did not
-- answer); unserved_generation, set for a title not found as no addon
-- serves its identifiers, is the generation of metadata_addon_changes
-- then: the title is due again once the addons changed since. tries
-- counts the tries of that outcome in a row, and next_try_at is when a
-- title not described is tried again. A row goes once the provider no
-- longer lists its title nor does the title lead a group, once the title
-- or its group has other identifiers, and with its source.
CREATE TABLE iptv_title_descriptions (
    addon_id uuid NOT NULL REFERENCES iptv_sources ON DELETE CASCADE,
    type text NOT NULL CHECK (type IN ('movie', 'series')),
    key text NOT NULL CHECK (key <> ''),
    tmdb text NOT NULL,
    imdb text NOT NULL,
    named boolean NOT NULL,
    outcome text NOT NULL CHECK (outcome IN ('described', 'not_found', 'failed')),
    unserved_generation bigint CHECK (unserved_generation IS NULL OR outcome = 'not_found'),
    tries integer NOT NULL CHECK (tries > 0),
    tried_at timestamptz NOT NULL,
    next_try_at timestamptz,
    PRIMARY KEY (addon_id, type, key)
);

-- How many times the addons that may describe titles changed: an addon
-- other than an IPTV source or a local folder installed or removed,
-- turned on or off, its Used by or its users changed (a group or user
-- deleted included), or its manifest's resources, types or identifier
-- prefixes changed. Each such change may serve a title no addon served:
-- it is due again (see unserved_generation). One row, written once per
-- change, so that no description row is locked by an addon's write. The
-- triggers are deferred: the row is written as the change commits, and
-- locked only while it does, so that two writes that count, such as a
-- Used by list saved and a listed user deleted, never wait for each
-- other on it.
CREATE TABLE metadata_addon_changes (
    single boolean PRIMARY KEY DEFAULT true CHECK (single),
    generation bigint NOT NULL
);
INSERT INTO metadata_addon_changes (generation) VALUES (0);

CREATE FUNCTION metadata_addons_changed() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    EXECUTE format('UPDATE %I.metadata_addon_changes SET generation = generation + 1', TG_TABLE_SCHEMA);
    RETURN NULL;
END
$$;

CREATE CONSTRAINT TRIGGER metadata_addon_added AFTER INSERT ON addons
    DEFERRABLE INITIALLY DEFERRED
    FOR EACH ROW WHEN (NEW.kind NOT IN ('m3u', 'xtream', 'hdhomerun', 'local'))
    EXECUTE FUNCTION metadata_addons_changed();
CREATE CONSTRAINT TRIGGER metadata_addon_removed AFTER DELETE ON addons
    DEFERRABLE INITIALLY DEFERRED
    FOR EACH ROW WHEN (OLD.kind NOT IN ('m3u', 'xtream', 'hdhomerun', 'local'))
    EXECUTE FUNCTION metadata_addons_changed();
CREATE CONSTRAINT TRIGGER metadata_addon_changed AFTER UPDATE OF enabled, used_by, manifest ON addons
    DEFERRABLE INITIALLY DEFERRED
    FOR EACH ROW WHEN (NEW.kind NOT IN ('m3u', 'xtream', 'hdhomerun', 'local') AND (OLD.enabled IS DISTINCT FROM NEW.enabled
        OR OLD.used_by IS DISTINCT FROM NEW.used_by OR OLD.manifest -> 'resources' IS DISTINCT FROM NEW.manifest -> 'resources'
        OR OLD.manifest -> 'types' IS DISTINCT FROM NEW.manifest -> 'types'
        OR OLD.manifest -> 'idPrefixes' IS DISTINCT FROM NEW.manifest -> 'idPrefixes'))
    EXECUTE FUNCTION metadata_addons_changed();

-- A Used by list row of an addon other than an IPTV source or a local
-- folder, written or deleted, a group or user deleted included. Rows
-- going with their addon find it gone: its removal counted already.
CREATE FUNCTION metadata_addon_users_changed() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE
    addon uuid := CASE WHEN TG_OP = 'DELETE' THEN OLD.addon_id ELSE NEW.addon_id END;
BEGIN
    EXECUTE format('UPDATE %1$I.metadata_addon_changes SET generation = generation + 1
        WHERE EXISTS (SELECT 1 FROM %1$I.addons WHERE id = $1 AND kind NOT IN (''m3u'', ''xtream'', ''hdhomerun'', ''local''))',
        TG_TABLE_SCHEMA) USING addon;
    RETURN NULL;
END
$$;

CREATE CONSTRAINT TRIGGER metadata_addon_users_changed AFTER INSERT OR UPDATE OR DELETE ON addon_users
    DEFERRABLE INITIALLY DEFERRED
    FOR EACH ROW EXECUTE FUNCTION metadata_addon_users_changed();

-- The descriptions of a source's titles an administrator asked for, which
-- go on after a restart until they are done or stopped.
CREATE TABLE iptv_description_requests (
    addon_id uuid PRIMARY KEY REFERENCES iptv_sources ON DELETE CASCADE,
    requested_at timestamptz NOT NULL
);
