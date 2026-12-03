package main

import (
	"context"
	"errors"
	"net"
	"net/http"
	"os"
	"path"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/moodiness/polyfin/internal/config"
	"github.com/moodiness/polyfin/internal/megaott"
)

// Candidate namespace in the existing database; never created here.
const nativeSchema = "vivoapk_native"

func loadVivoAPK(cfg config.Config, getenv func(string) string) (*megaott.Resolver, error) {
	if cfg.Embedded || cfg.DatabaseURL == "" || len(cfg.SecretKey) != 32 {
		return nil, errors.New("external PostgreSQL and persistent encryption key required")
	}
	host, _, err := net.SplitHostPort(cfg.Listen)
	if err != nil || net.ParseIP(host) == nil || !net.ParseIP(host).IsLoopback() {
		return nil, errors.New("customer listener must bind to loopback behind authorized HTTPS proxy")
	}
	db, err := pgxpool.ParseConfig(cfg.DatabaseURL)
	if err != nil || db.ConnConfig.RuntimeParams["search_path"] != nativeSchema {
		return nil, errors.New("explicit isolated native PostgreSQL search_path required")
	}
	httpOrigin := getenv("VIVOAPK_ALLOW_HTTP_ORIGIN")
	if httpOrigin != "" && httpOrigin != "0" && httpOrigin != "1" {
		return nil, errors.New("invalid HTTP origin setting")
	}
	return megaott.NewResolver(getenv("MEGA_OTT_API_BASE"), getenv("MEGA_OTT_API_TOKEN"),
		httpOrigin == "1", getenv("VIVOAPK_XTREAM_DOMAINS"), getenv("VIVOAPK_SMART_TV_DOMAINS"),
		getenv("VIVOAPK_XTREAM_USER_AGENT"))
}

func forgetVivoAPKCredentials(environ []string) {
	for _, entry := range environ {
		name, _, _ := strings.Cut(entry, "=")
		upper := strings.ToUpper(name)
		if strings.HasPrefix(upper, "MEGA_OTT_") || strings.HasPrefix(upper, "VIVOAPK_") {
			for _, marker := range []string{"TOKEN", "PASSWORD", "SECRET", "KEY"} {
				if strings.Contains(upper, marker) {
					_ = os.Unsetenv(name)
					break
				}
			}
		}
	}
}

func verifyNativeSchema(ctx context.Context, pool *pgxpool.Pool) error {
	var valid bool
	err := pool.QueryRow(ctx, `SELECT current_schema() = $1
		AND current_setting('search_path') = $1
		AND EXISTS (SELECT 1 FROM pg_namespace WHERE nspname=$1 AND nspowner=(SELECT oid FROM pg_roles WHERE rolname=current_user))
		AND NOT (SELECT rolsuper FROM pg_roles WHERE rolname=current_user)`, nativeSchema).Scan(&valid)
	if err != nil || !valid {
		return errors.New("vivoapk: isolated native schema or restricted role not verified; no migration performed")
	}
	return nil
}

// A loopback peer behind Nginx is not proof of administrative access.
// Keep the original customer API, WebSocket and web routes.
func customerSurface(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := strings.ToLower(path.Clean("/" + r.URL.Path))
		if p == "/jellyfin" {
			p = "/"
		} else if strings.HasPrefix(p, "/jellyfin/") {
			p = strings.TrimPrefix(p, "/jellyfin")
		}
		for _, prefix := range []string{"/admin", "/api/v2", "/activate", "/share", "/dlna", "/metrics", "/quickconnect", "/users/authenticatewithquickconnect"} {
			if p == "/quickconnect/enabled" {
				break
			}
			if p == prefix || strings.HasPrefix(p, prefix+"/") {
				http.NotFound(w, r)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}
