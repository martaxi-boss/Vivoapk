package iptv

import (
	"context"
	"fmt"
	"slices"
	"sort"
	"testing"
	"time"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/addons"
)

// The native counted catalogue query must remain usable with the same
// restricted database role and without the optional trigram extension.
func assertPrivateSearchWithoutTrigram(t *testing.T, e env, source accounts.ID) {
	t.Helper()
	ctx := t.Context()
	if _, err := e.service.db.Exec(ctx, "DROP EXTENSION IF EXISTS pg_trgm CASCADE"); err != nil {
		t.Fatal("cannot simulate absent pg_trgm in disposable fixture", err)
	}
	var installed bool
	if err := e.service.db.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM pg_extension WHERE extname='pg_trgm')").Scan(&installed); err != nil || installed {
		t.Fatal("pg_trgm absence not established", err)
	}
	for _, tc := range []struct{ typ, catalog, term string }{
		{typeMovie, "movies", "Unique Movie Needle"},
		{typeSeries, "series", "Unique Series Needle"},
	} {
		queryCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
		start := time.Now()
		page, total, err := e.service.CatalogWindow(queryCtx, source, tc.typ, tc.catalog, "", tc.term, 0, 20)
		elapsed := time.Since(start)
		cancel()
		if err != nil || total != 1 || len(page) != 1 {
			t.Fatalf("private native search %s: total=%d page=%d err=%v", tc.typ, total, len(page), err)
		}
		var plan string
		// Count uses the original native catalogue predicates, including
		// the optional learned-name branch. This is diagnostic, not a new
		// search implementation.
		explain := "EXPLAIN (FORMAT JSON) SELECT count(*) FROM vivoapk_iptv_titles t JOIN iptv_sources i ON i.addon_id=t.addon_id WHERE t.addon_id=$1 AND t.type=$2 AND " +
			shownTitle + " AND " + notGroupedAway + " AND (t.search LIKE $3 OR " + learnedMatch("3") + ")"
		if err := e.service.db.QueryRow(ctx, explain, source, tc.typ, likePattern(tc.term)).Scan(&plan); err != nil {
			t.Fatal("native search plan", err)
		}
		t.Logf("SEARCH_NO_PG_TRGM type=%s total=%d elapsed=%s", tc.typ, total, elapsed)
		t.Logf("SEARCH_PLAN type=%s %s", tc.typ, plan)
	}
}

// Examine the derived native SQL records after actual channel playback
// address recovery and health update, without ever printing row contents.
func assertPrivateFixtureCredentials(t *testing.T, e env, source accounts.ID) {
	t.Helper()
	ctx := t.Context()
	for _, table := range []string{"addons", "iptv_sources", "vivoapk_iptv_entries", "vivoapk_iptv_titles", "iptv_episodes", "iptv_details", "iptv_streams", "live_guides", "libraries"} {
		key := "addon_id"
		if table == "addons" { key = "id" }
		q := fmt.Sprintf("SELECT count(*) FROM %s r WHERE %s=$1 AND (strpos(to_jsonb(r)::text, 'password=secret')>0 OR strpos(to_jsonb(r)::text, '/live/user/secret/')>0 OR strpos(to_jsonb(r)::text, '/movie/user/secret/')>0 OR strpos(to_jsonb(r)::text, '/series/user/secret/')>0)", table, key)
		var clear int
		if err := e.service.db.QueryRow(ctx, q, source).Scan(&clear); err != nil || clear != 0 {
			t.Fatalf("credential marker in %s: rows=%d err=%v", table, clear, err)
		}
	}
}

// Exercise the native SQL deletion (not a source recorder) after revocation.
func assertRetiredFixture(t *testing.T, e env, a addons.Addon, user accounts.User, token string) {
	t.Helper()
	ctx := t.Context()
	if _, err := e.addons.Remove(ctx, addons.Personal(user.ID), a.ID); err != nil {
		t.Fatal("native retired catalogue removal", err)
	}
	for _, table := range []string{"iptv_sources", "vivoapk_iptv_entries", "vivoapk_iptv_titles", "iptv_episodes", "iptv_details", "iptv_streams", "live_guides", "libraries"} {
		var n int
		if err := e.service.db.QueryRow(ctx, "SELECT count(*) FROM "+table+" WHERE addon_id=$1", a.ID).Scan(&n); err != nil || n != 0 {
			t.Fatalf("retired rows in %s: %d / %v", table, n, err)
		}
	}
	var remaining int
	if err:=e.service.db.QueryRow(ctx,"SELECT count(*) FROM vivoapk_title_sets WHERE owner_id=$1",user.ID).Scan(&remaining);err!=nil||remaining!=0{t.Fatal("retired owner retained physical title sets",err)}
	if err:=e.service.db.QueryRow(ctx,"SELECT count(*) FROM vivoapk_aux_sets WHERE owner_id=$1",user.ID).Scan(&remaining);err!=nil||remaining!=0{t.Fatal("retired owner retained auxiliary snapshots",err)}
	if _, err := e.users.User(ctx, user.ID); err != nil {
		t.Fatal("retirement removed native account", err)
	}
	if _, _, err := e.users.DeviceByToken(ctx, token, ""); err == nil {
		t.Fatal("retired native token remains usable")
	}
}

// Stop the real COPY inside PostgreSQL using a test-only statement trigger.
// The old generation must not publish even if the account is renewed
// before the transaction resumes. No hooks or permissions are added to
// production.
func TestVivoAPKRevocationDuringCatalogueCOPY(t *testing.T) {
	for _, renew := range []bool{false,true} {
		t.Run(fmt.Sprintf("renew=%t",renew),func(t *testing.T) {
			e, _, a, user, token, _ := newPrivateCatalogueFixture(t,12,4,50,5)
			ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
			defer cancel()
			if _, err := e.service.db.Exec(ctx, `CREATE FUNCTION vivoapk_test_pause_copy() RETURNS trigger LANGUAGE plpgsql AS $$
				BEGIN PERFORM pg_advisory_xact_lock(904303, 1); RETURN NULL; END $$;
				CREATE TRIGGER vivoapk_test_pause_copy BEFORE INSERT ON vivoapk_title_rows
				FOR EACH STATEMENT EXECUTE FUNCTION vivoapk_test_pause_copy()`); err != nil {
				t.Fatal(err)
			}
			gate, err := e.service.db.Acquire(ctx)
			if err != nil { t.Fatal(err) }
			defer gate.Release()
			if _, err := gate.Exec(ctx, "SELECT pg_advisory_lock(904303,1)"); err != nil { t.Fatal(err) }
			unlock := func() {
				releaseCtx, releaseCancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer releaseCancel()
				_, _ = gate.Exec(releaseCtx,"SELECT pg_advisory_unlock(904303,1)")
			}
			defer unlock()
			done := make(chan error,1)
			go func(){ done <- e.service.RefreshPending(ctx) }()
			for {
				var waiting bool
				err := e.service.db.QueryRow(ctx,`SELECT EXISTS(SELECT 1 FROM pg_locks WHERE locktype='advisory'
					AND database=(SELECT oid FROM pg_database WHERE datname=current_database())
					AND classid=904303 AND objid=1 AND objsubid=2 AND NOT granted)`).Scan(&waiting)
				if err != nil { t.Fatal("COPY did not reach test barrier",err) }
				if waiting { break }
				select {
				case err := <-done: t.Fatal("refresh exited before COPY barrier",err)
				case <-ctx.Done(): t.Fatal("COPY barrier timeout")
				case <-time.After(10*time.Millisecond):
				}
			}
			if err := e.users.EndProviderSubscription(ctx,user.ID,accounts.MegaOTTIssuer,"fixture-private-scale",time.Now().Add(-time.Second)); err != nil { t.Fatal(err) }
			if renew {
				if _,err := e.users.UpdateUser(ctx,user.ID,accounts.UserChanges{EndsAt:new(time.Now().Add(time.Hour))},nil);err != nil { t.Fatal(err) }
			}
			unlock()
			select {
			case err := <-done:
				if err != nil { t.Fatal("refresh did not roll back cleanly",err) }
			case <-ctx.Done(): t.Fatal("refresh did not finish")
			}
			var fetched *time.Time
			if err:=e.service.db.QueryRow(ctx,"SELECT fetched_at FROM iptv_sources WHERE addon_id=$1",a.ID).Scan(&fetched);err!=nil||fetched!=nil {
				t.Fatal("revoked generation published fetched_at",err)
			}
			for _, table := range []string{"vivoapk_iptv_entries","vivoapk_iptv_titles","iptv_streams","iptv_details"} {
				var n int
				if err := e.service.db.QueryRow(ctx,"SELECT count(*) FROM "+table+" WHERE addon_id=$1",a.ID).Scan(&n);err!=nil||n!=0 {
					t.Fatalf("revoked generation published %s: %d / %v",table,n,err)
				}
			}
			if _,_,err:=e.users.DeviceByToken(ctx,token,"");err==nil { t.Fatal("old token revived") }
		})
	}
}

 // Concurrent searches use the original counted catalogue queries, with
 // broad and selective terms. A fixed number of workers limits fixture
 // pressure; latency is measured, not declared to be a production SLO.
func assertConcurrentPrivateSearch(t *testing.T, e env, source accounts.ID) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	type query struct { typ, catalog, term string; total int; ids []string }
	queries := []query{
		{typ:typeMovie,catalog:"movies",term:"0"},
		{typ:typeSeries,catalog:"series",term:"Show"},
		{typ:typeMovie,catalog:"movies",term:"Unique Movie Needle"},
		{typ:typeSeries,catalog:"series",term:"Unique Series Needle"},
	}
	for n := range queries {
		q:= &queries[n]
		page,total,err:=e.service.CatalogWindow(ctx,source,q.typ,q.catalog,"",q.term,0,20)
		if err!=nil||total<=0||len(page)==0 {t.Fatalf("concurrent search baseline %s: %d / %v",q.typ,total,err)}
		q.total=total
		for _, m:=range page {q.ids=append(q.ids,m.ID)}
	}
	type result struct { elapsed time.Duration; err error }
	const workers,rounds=4,3
	done:=make(chan result,workers*rounds)
	start:=make(chan struct{})
	for worker:=range workers {
		go func(){
			<-start
			for r:=range rounds {
				q:=queries[(worker+r)%len(queries)]
				begin:=time.Now()
				page,total,err:=e.service.CatalogWindow(ctx,source,q.typ,q.catalog,"",q.term,0,20)
				ids:=make([]string,0,len(page))
				for _,m:=range page {ids=append(ids,m.ID)}
				if err==nil&&(total!=q.total||!slices.Equal(ids,q.ids)){err=fmt.Errorf("native concurrent query changed its count or page")}
				done<-result{time.Since(begin),err}
			}
		}()
	}
	close(start)
	var durations []time.Duration
	var firstErr error
	for range workers*rounds {
		res:=<-done
		if res.err!=nil&&firstErr==nil{firstErr=res.err}
		durations=append(durations,res.elapsed)
	}
	if firstErr!=nil{t.Fatal(firstErr)}
	sort.Slice(durations,func(i,j int)bool{return durations[i]<durations[j]})
	t.Logf("SEARCH_CONCURRENT_NO_PG_TRGM workers=%d requests=%d broad_movie=%d broad_series=%d median=%s max=%s",workers,len(durations),queries[0].total,queries[1].total,durations[len(durations)/2],durations[len(durations)-1])
}
