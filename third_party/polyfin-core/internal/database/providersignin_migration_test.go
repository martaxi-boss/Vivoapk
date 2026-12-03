package database

import (
	"context"
	"io/fs"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/moodiness/polyfin/internal/testdb"
)

// migratedUpTo returns an empty database migrated up to, without, the
// migration named name, and the migrations.
func migratedUpTo(t *testing.T, name string) (*pgxpool.Pool, []migration) {
	t.Helper()
	files, err := fs.Sub(embedded, "migrations")
	if err != nil {
		t.Fatal(err)
	}
	migrations, err := loadMigrations(files)
	if err != nil {
		t.Fatal(err)
	}
	at := slices.IndexFunc(migrations, func(m migration) bool { return m.name == name })
	if at < 0 {
		t.Fatalf("no %s migration", name)
	}
	pool := testdb.Empty(t)
	if err := migrate(t.Context(), pool, migrations[:at]); err != nil {
		t.Fatal(err)
	}
	return pool, migrations
}

// Every permission to link at the next provider sign-in ends, whatever
// the account is named: the administrator gives the person's email again.
// Accounts linked already stay linked. One email waits for one account,
// regardless of the case of its ASCII letters, which no other letter
// stands for.
func TestProviderLinkEmailMigrationEndsPendingPermissions(t *testing.T) {
	t.Parallel()
	pool, migrations := migratedUpTo(t, "provider_link_email")
	ctx := t.Context()
	for _, user := range []struct {
		name                            string
		allowed, administrator, twoStep bool
		linked                          bool
	}{
		{name: "carol@example.org", allowed: true},
		{name: "alice", allowed: true},
		{name: "boss@example.org", allowed: true, administrator: true},
		{name: "dora@example.org", allowed: true, twoStep: true},
		{name: "erin@example.org"},
		{name: "frank", linked: true},
	} {
		var issuer, subject *string
		if user.linked {
			issuer, subject = new("https://id.example.org"), new("frank-at-provider")
		}
		if _, err := pool.Exec(ctx, `INSERT INTO users (id, name, password_hash, is_administrator, two_step, provider_link_allowed, provider_issuer, provider_subject)
			VALUES (gen_random_uuid(), $1, 'x', $2, $3, $4, $5, $6)`, user.name, user.administrator, user.twoStep, user.allowed, issuer, subject); err != nil {
			t.Fatal(err)
		}
	}
	if err := migrate(ctx, pool, migrations); err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	rows, err := pool.Query(ctx, "SELECT name, coalesce(provider_link_email, ''), coalesce(provider_subject, '') FROM users")
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var name, email, subject string
		if err := rows.Scan(&name, &email, &subject); err != nil {
			t.Fatal(err)
		}
		got[name] = email + "|" + subject
	}
	if rows.Err() != nil {
		t.Fatal(rows.Err())
	}
	want := map[string]string{
		"carol@example.org": "|", "alice": "|", "boss@example.org": "|", "dora@example.org": "|",
		"erin@example.org": "|", "frank": "|frank-at-provider",
	}
	for name, value := range want {
		if got[name] != value {
			t.Errorf("%s: %q, want %q", name, got[name], value)
		}
	}
	set := func(name, email string) error {
		_, err := pool.Exec(ctx, "UPDATE users SET provider_link_email = $2 WHERE name = $1", name, email)
		return err
	}
	if err := set("carol@example.org", "kate@example.org"); err != nil {
		t.Fatal(err)
	}
	if err := set("erin@example.org", "alice@example.org"); err != nil {
		t.Fatal(err)
	}
	if err := set("alice", "KATE@example.org"); err == nil {
		t.Error("one email waits for two accounts")
	}
	// The Kelvin sign and the dotted capital I are no ASCII letters.
	for _, email := range []string{"\u212Aate@example.org", "AL\u0130CE@example.org"} {
		if err := set("alice", email); err != nil {
			t.Errorf("%q taken for an ASCII email: %v", email, err)
		}
	}
	assertColumnGone(ctx, t, pool, "users", "provider_link_allowed")
}

// An issuer at an http:// address off this machine keeps signing in: the
// setting accepting it is turned on. An https:// issuer, an http:// one on
// this machine, and none leave it off.
func TestProviderAllowHTTPMigrationKeepsHTTPIssuersSigningIn(t *testing.T) {
	t.Parallel()
	for issuer, want := range map[string]bool{
		"":                                     false,
		"https://id.example.org":               false,
		"http://localhost:9000":                false,
		"http://127.0.0.1:9000/application/o/": false,
		"http://[::1]:9000":                    false,
		"http://id.example.org":                true,
		"HTTP://192.168.1.20:9000/realms/home": true,
		"http://localhost.example.org":         true,
		"http://127.0.0.1.example.org":         true,
	} {
		t.Run(issuer, func(t *testing.T) {
			t.Parallel()
			pool, migrations := migratedUpTo(t, "provider_allow_http")
			ctx := t.Context()
			if _, err := pool.Exec(ctx, "UPDATE settings SET provider_issuer = $1", issuer); err != nil {
				t.Fatal(err)
			}
			if err := migrate(ctx, pool, migrations); err != nil {
				t.Fatal(err)
			}
			var got bool
			if err := pool.QueryRow(ctx, "SELECT provider_allow_http FROM settings").Scan(&got); err != nil {
				t.Fatal(err)
			}
			if got != want {
				t.Errorf("allowed %v, want %v", got, want)
			}
		})
	}
}

func assertColumnGone(ctx context.Context, t *testing.T, pool *pgxpool.Pool, table, column string) {
	t.Helper()
	var left bool
	if err := pool.QueryRow(ctx, `SELECT EXISTS (SELECT FROM information_schema.columns
		WHERE table_schema = current_schema() AND table_name = $1 AND column_name = $2)`, table, column).Scan(&left); err != nil || left {
		t.Errorf("the column %s.%s is left: %v %v", table, column, left, err)
	}
}
