// Extracted from Polyfin v0.100.1 (MIT), tree 6ef232102a6a6886d6a643713fddb3be09f8895a.
// License: ../../third_party/polyfin/LICENSE. Adaptations in PROVENANCE.md.
package polyfiniptv

import (
 "context"
 "crypto/sha256"
 "encoding/hex"
 "errors"
 "strconv"
 "strings"
 "time"

 "github.com/jackc/pgx/v5"
 "github.com/jackc/pgx/v5/pgtype"
)

// Entry retains only Xtream list metadata. URLs and credentials are
// resolved by the authorised session at playback time, never in SQL.
type Entry struct {
 JellyfinID pgtype.UUID // original connector's opaque client ID
 ID, Name, Logo, Group, GuideID string
 Number int
 GuideNumber string
 Favorite bool
 Catchup Catchup
}
type Catchup struct { Type string; Days int }

func validLive(entries []Entry) bool {
 if entries==nil || len(entries)>maxChannels{return false}
 seen:=make(map[string]bool,len(entries))
 for _,e:=range entries{
  if e.ID==""||e.Name==""||len(e.ID)>128||strings.ContainsRune(e.ID,0)||seen[e.ID]||e.Number<0{return false}
  if e.Catchup.Type!=""&&e.Catchup.Type!="xc"||e.Catchup.Days<0||e.Catchup.Days>365{return false}
  seen[e.ID]=true
 }
 return true
}

// storeList replaces a source's stored list with a list fetched at at.
func storeList(ctx context.Context, tx pgx.Tx, source pgtype.UUID, entries []Entry, at time.Time) error {
	if _, err := tx.Exec(ctx, "DELETE FROM iptv_entries WHERE addon_id = $1", source); err != nil {
		return err
	}
	if err := copyEntryRows(ctx, tx, pgx.Identifier{"iptv_entries"}, source, entries, 0, map[string]bool{}); err != nil { return err }
	_, err := tx.Exec(ctx, "UPDATE iptv_sources SET checked_at = $2, fetched_at = $2, error = '', failures = 0, next_try_at = NULL WHERE addon_id = $1", source, at)
	return err
}

// Original Polyfin entry row encoding and COPY, with a target and offset.
// The key map is shared across batches to preserve upstream duplicate rules.
func copyEntryRows(ctx context.Context, tx pgx.Tx, target pgx.Identifier, source pgtype.UUID, entries []Entry, offset int, keys map[string]bool) error {
	rows := make([][]any, 0, len(entries))
	for _, e := range entries {
		key := entryKey(e)
		for n := 2; keys[key]; n++ {
			key = entryKey(e) + "-" + strconv.Itoa(n)
		}
		keys[key] = true
		var number *int
		if e.Number > 0 {
			number = &e.Number
		}
		rows = append(rows, []any{source, key, offset + len(rows) + 1, e.Name, number, e.Logo, e.Group, e.GuideID, "", map[string]string{}, kindLive, "", nil, nil,
			e.Catchup.Type, e.Catchup.Days, "", e.GuideNumber, e.Favorite, nil, e.JellyfinID})
	}
	_, err := tx.CopyFrom(ctx, target,
		[]string{"addon_id", "key", "position", "name", "number", "logo", "group_title", "guide_id", "url", "headers", "kind", "series_name", "season", "episode",
			"catchup", "catchup_days", "catchup_source", "guide_number", "favorite", "protection", "jellyfin_id"},
		pgx.CopyFromRows(rows))
	return err
}

// entryKey identifies an entry within its source: by the provider's own
// identifier, else by its name, group and guide identifier, which keep an
// entry's identity when its address, holding credentials, changes.
func entryKey(e Entry) string {
	if e.ID != "" {
		return e.ID
	}
	sum := sha256.Sum256([]byte(e.Name + "\x00" + e.Group + "\x00" + e.GuideID))
	return hex.EncodeToString(sum[:8])
}

const channelColumns = `l.id, coalesce(l.name, l.provider_name), coalesce(l.logo, l.provider_logo), l.description,
	coalesce(c.name, c.provider_name), coalesce(l.number, CASE WHEN i.numbering = 'provider' THEN l.provider_number END, 0), l.guide_id,
	CASE WHEN l.number IS NULL AND i.numbering = 'provider' THEN l.provider_guide_number ELSE '' END, c.key`

const channelJoins = `FROM iptv_lineup l JOIN iptv_sources i ON i.addon_id = l.addon_id
	JOIN iptv_categories c ON c.id = coalesce(l.moved_to, l.category_id)`

// shownSQL selects, joined as l with its category as c, the channels apps
// show: enabled, in an enabled category, with an enabled stream that Polyfin
// can play (see playableSQL). A channel whose every enabled stream names
// a DRM Polyfin does not support stays out of apps.
const shownSQL = `l.enabled AND c.enabled AND EXISTS (SELECT 1 FROM iptv_streams s
	LEFT JOIN iptv_entries e ON e.addon_id = s.addon_id AND e.key = s.key
	WHERE s.addon_id = l.addon_id AND s.channel_id = l.id AND s.enabled AND ` + playableSQL + `)`

// playableSQL tells a stream s, joined with its entry as e, whose list
// names no licence Polyfin cannot have (see drm.Protection.Unsupported). A
// custom stream has no entry, so names none.
const playableSQL = `coalesce(e.protection->>'license', '') IN ('', 'clearkey')`

type Category struct {
	ID              pgtype.UUID
	Key             string
	Name            string
	ProviderName    string
	Custom          bool
	Enabled         bool
	Position        int
	Channels        int
	EnabledChannels int
}

const categoryQuery = `SELECT c.id, c.key, coalesce(c.name, c.provider_name), c.provider_name, c.custom, c.enabled, c.position,
	count(l.id), count(l.id) FILTER (WHERE l.enabled)
	FROM iptv_categories c LEFT JOIN iptv_lineup l ON l.addon_id = c.addon_id AND coalesce(l.moved_to, l.category_id) = c.id
	WHERE c.addon_id = $1`

func scanCategory(row pgx.CollectableRow) (Category, error) {
	var c Category
	err := row.Scan(&c.ID, &c.Key, &c.Name, &c.ProviderName, &c.Custom, &c.Enabled, &c.Position, &c.Channels, &c.EnabledChannels)
	return c, err
}

type Channel struct {
 ID, Name, Logo, Description, Category, GuideID, GuideNumber, Group string
 Number int
}
func scanChannel(row pgx.CollectableRow)(Channel,error){
 var c Channel
 err:=row.Scan(&c.ID,&c.Name,&c.Logo,&c.Description,&c.Category,&c.Number,&c.GuideID,&c.GuideNumber,&c.Group)
 return c,err
}

// Channels uses Polyfin's actual enabled-channel query and line-up order.
func(s *Store) Channels(ctx context.Context,source pgtype.UUID)([]Channel,error){
 if !validScope(source){return nil,errors.New("invalid source")}
 rows,e:=s.db.Query(ctx,"SELECT "+channelColumns+" "+channelJoins+" WHERE l.addon_id = $1 AND i.live_tv AND "+shownSQL+" ORDER BY c.position, l.sort, l.id",source)
 if e!=nil{return nil,e}
 list,e:=pgx.CollectRows(rows,scanChannel)
 if list==nil{list=[]Channel{}}
 return list,e
}

func(s *Store) Categories(ctx context.Context,source pgtype.UUID,q string)([]Category,error){
 if !validScope(source){return nil,errors.New("invalid source")}
 filter,args:="",[]any{source}
 if strings.TrimSpace(q)!=""{filter,args=` AND (lower(coalesce(c.name, c.provider_name)) LIKE $2 OR lower(c.key) LIKE $2)`,append(args,likePattern(q))}
 rows,e:=s.db.Query(ctx,categoryQuery+filter+" GROUP BY c.id ORDER BY c.position",args...)
 if e!=nil{return nil,e}
 list,e:=pgx.CollectRows(rows,scanCategory)
 if list==nil{list=[]Category{}}
 return list,e
}
