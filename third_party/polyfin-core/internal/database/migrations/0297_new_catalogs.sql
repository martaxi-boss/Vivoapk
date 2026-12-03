-- The live TV catalogs a manifest downloaded again added to an addon
-- after it was installed (see addons.Addon.NewCatalogs): Polyfin makes no
-- library of them on its own, and the admin app shows them as new until
-- a save of the libraries of the addon's scope that showed them.
ALTER TABLE addons ADD COLUMN new_catalogs jsonb NOT NULL DEFAULT '[]' CHECK (jsonb_typeof(new_catalogs) = 'array');

-- Before, such a catalog, and one left off at install once the scope had
-- 20 libraries, stayed off without a word: every browsable live TV
-- catalog of a Stremio addon that is not a library is shown as new once,
-- in its manifest's order. A catalog is browsable when each extra
-- property it requires offers options (see stremio.Catalog.Browsable). A
-- manifest without catalogs is stored with "catalogs": null. Only the
-- addons that get a mark are written.
UPDATE addons a SET new_catalogs = marked.catalogs
FROM (
    SELECT o.id, jsonb_agg(jsonb_build_object('type', c->>'type', 'id', c->>'id') ORDER BY n) AS catalogs
    FROM addons o,
        jsonb_array_elements(CASE WHEN jsonb_typeof(o.manifest->'catalogs') = 'array' THEN o.manifest->'catalogs' ELSE '[]' END)
            WITH ORDINALITY AS m(c, n)
    WHERE o.kind = 'stremio' AND c->>'type' = 'tv'
        AND NOT EXISTS (SELECT 1 FROM libraries l WHERE l.addon_id = o.id AND l.catalog_type = 'tv' AND l.catalog_id = c->>'id')
        AND NOT EXISTS (SELECT 1 FROM jsonb_array_elements(coalesce(c->'extra', '[]')) e
            WHERE coalesce((e->>'isRequired')::boolean, false) AND jsonb_array_length(coalesce(e->'options', '[]')) = 0)
    GROUP BY o.id
) marked
WHERE a.id = marked.id;
