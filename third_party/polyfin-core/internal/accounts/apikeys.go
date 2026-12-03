package accounts

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
)

// ErrInvalidApp reports an API key app name that is empty, longer than
// maxNameLength or unprintable.
var ErrInvalidApp = errors.New("invalid API key app name")

// APIKey is a key tools and apps use the Jellyfin API with: administrator
// rights, and no user. Only a hash of the key is kept; the key itself is
// returned once, when it is created.
type APIKey struct {
	ID        ID
	App       string
	CreatedAt time.Time
	// LastUsedAt is when the key last authenticated a request, to the
	// minute; nil when it never did.
	LastUsedAt *time.Time
	// MadeBy is the administrator who made the key, nil for a key made
	// before keys named their maker. A key stands with its maker's
	// account (see keyStands): it goes when the account is deleted, when
	// its password changes, when it is disabled and when it is no longer
	// an administrator's.
	MadeBy *ID
	// MakerName is the name of MadeBy, as APIKeys lists it.
	MakerName string
}

const apiKeyColumns = "id, app, created_at, last_used_at, made_by"

func scanAPIKey(row pgx.Row) (APIKey, error) {
	var key APIKey
	err := row.Scan(&key.ID, &key.App, &key.CreatedAt, &key.LastUsedAt, &key.MadeBy)
	if errors.Is(err, pgx.ErrNoRows) {
		return key, ErrNotFound
	}
	return key, err
}

// CreateAPIKey issues a key for app, made by the administrator maker, and
// returns it with its record. A key made with another key is made by that
// key's maker.
func (s *Store) CreateAPIKey(ctx context.Context, app string, maker *ID) (APIKey, string, error) {
	app = strings.TrimSpace(app)
	if app == "" || utf8.RuneCountInString(app) > maxNameLength || strings.IndexFunc(app, func(r rune) bool { return !unicode.IsPrint(r) }) >= 0 {
		return APIKey{}, "", ErrInvalidApp
	}
	token, hash := newToken()
	key, err := scanAPIKey(s.db.QueryRow(ctx,
		"INSERT INTO api_keys (app, token_hash, made_by) VALUES ($1, $2, $3) RETURNING "+apiKeyColumns, app, hash, maker))
	if err != nil {
		return APIKey{}, "", err
	}
	return key, token, nil
}

// APIKeys lists the keys, newest first, with their makers' names.
func (s *Store) APIKeys(ctx context.Context) ([]APIKey, error) {
	rows, err := s.db.Query(ctx, `SELECT k.id, k.app, k.created_at, k.last_used_at, k.made_by, coalesce(u.name, '')
		FROM api_keys k LEFT JOIN users u ON u.id = k.made_by ORDER BY k.created_at DESC, k.id`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (APIKey, error) {
		var key APIKey
		err := row.Scan(&key.ID, &key.App, &key.CreatedAt, &key.LastUsedAt, &key.MadeBy, &key.MakerName)
		return key, err
	})
}

// keyStands reports whether a key made by maker stands: one made before
// keys named their maker does, until it is revoked; one made by an
// administrator does while that account is an enabled administrator's.
// What would take it back for good revokes it already (see
// revokeMadeKeys); this also holds between that change and the next
// lookup, and for an account made an administrator's again.
func (s *Store) keyStands(ctx context.Context, maker *ID) (bool, error) {
	if maker == nil {
		return true, nil
	}
	user, err := s.User(ctx, *maker)
	if errors.Is(err, ErrNotFound) {
		return false, nil
	}
	return err == nil && user.IsAdministrator && !user.Refused(s.now()), err
}

// revokeMadeKeys revokes the API keys user made: their password changed,
// they were disabled or they are no longer an administrator.
func revokeMadeKeys(ctx context.Context, tx pgx.Tx, user ID) error {
	_, err := tx.Exec(ctx, "DELETE FROM api_keys WHERE made_by = $1", user)
	return err
}

// APIKeyByToken resolves a key and records its use, at most once a minute.
// A key resolved less than signInLife ago is not looked up again. A key
// whose maker no longer stands for it (see keyStands) is not found.
func (s *Store) APIKeyByToken(ctx context.Context, token string) (APIKey, error) {
	hash := hashToken(token)
	now := s.now()
	key, ok := s.signIns.key(string(hash), now)
	if !ok {
		generation := s.signIns.current()
		var err error
		if key, err = scanAPIKey(s.db.QueryRow(ctx, "SELECT "+apiKeyColumns+" FROM api_keys WHERE token_hash = $1", hash)); err != nil {
			return APIKey{}, err
		}
		s.signIns.keepKey(string(hash), key, now, generation)
	}
	stands, err := s.keyStands(ctx, key.MadeBy)
	if err != nil {
		return APIKey{}, err
	}
	if !stands {
		return APIKey{}, ErrNotFound
	}
	if key.LastUsedAt == nil || now.Sub(*key.LastUsedAt) >= activityResolution {
		if _, err := s.db.Exec(ctx, "UPDATE api_keys SET last_used_at = $2 WHERE id = $1", key.ID, now); err != nil {
			return APIKey{}, err
		}
		key.LastUsedAt = &now
		s.signIns.used(string(hash), now)
	}
	return key, nil
}

// APIKeyExists reports whether the key of identifier id was not revoked,
// and its maker still stands for it (see keyStands): what was given to a
// key's caller stands while the key does. A key found less than
// signInLife ago is not looked up again. A lookup records the key's use,
// as APIKeyByToken does, at most once a minute: plays made with what was
// given to its caller use it.
func (s *Store) APIKeyExists(ctx context.Context, id ID) (bool, error) {
	now := s.now()
	if s.signIns.keyFound(id, now) {
		return true, nil
	}
	generation := s.signIns.current()
	var maker *ID
	var used *time.Time
	err := s.db.QueryRow(ctx, "SELECT made_by, last_used_at FROM api_keys WHERE id = $1", id).Scan(&maker, &used)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if stands, err := s.keyStands(ctx, maker); err != nil || !stands {
		return false, err
	}
	if used == nil || now.Sub(*used) >= activityResolution {
		if _, err := s.db.Exec(ctx, "UPDATE api_keys SET last_used_at = $2 WHERE id = $1", id, now); err != nil {
			return false, err
		}
	}
	s.signIns.keepKeyFound(id, now, generation)
	return true, nil
}

// RevokeAPIKey deletes a key by its identifier.
func (s *Store) RevokeAPIKey(ctx context.Context, id ID) error {
	tag, err := s.db.Exec(ctx, "DELETE FROM api_keys WHERE id = $1", id)
	s.forgetSignIns()
	if err == nil && tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}

// RevokeAPIKeyByToken deletes the key token is, if any.
func (s *Store) RevokeAPIKeyByToken(ctx context.Context, token string) error {
	_, err := s.db.Exec(ctx, "DELETE FROM api_keys WHERE token_hash = $1", hashToken(token))
	s.forgetSignIns()
	return err
}
