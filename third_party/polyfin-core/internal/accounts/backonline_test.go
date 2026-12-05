package accounts

import (
	"context"
	"fmt"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// statementCount counts the statements a pool sends.
type statementCount struct{ n atomic.Int64 }

func (c *statementCount) TraceQueryStart(ctx context.Context, _ *pgx.Conn, _ pgx.TraceQueryStartData) context.Context {
	c.n.Add(1)
	return ctx
}

func (c *statementCount) TraceQueryEnd(context.Context, *pgx.Conn, pgx.TraceQueryEndData) {}

// A device that stayed signed in is told back online when it was left
// unused for BackOnlineAfter, or comes from another address after a quiet
// minute; never while in use, nor for an address changing in use. It is
// told once a request of it is served, and only once. A request that
// finds nothing changed sends no statement.
func TestDevicesBackOnlineAreToldOf(t *testing.T) {
	t.Parallel()
	counter := &statementCount{}
	store := tracedStore(t, counter)
	ctx := t.Context()
	var back []string
	store.OnBackOnline(func(user User, device Device) {
		back = append(back, user.Name+" on "+device.DeviceName+" from "+device.RemoteAddress)
	})
	alice := mustCreate(t, store, NewUser{Name: "alice", Password: "correct horse"})
	token, tv, err := store.SignInDevice(ctx, alice.ID, device("tv"))
	if err != nil {
		t.Fatal(err)
	}
	move := clockAt(store, time.Now())
	resolve := func(what, address string) (User, Device) {
		t.Helper()
		device, user, err := store.DeviceByToken(ctx, token, address)
		if err != nil {
			t.Fatalf("%s: %v", what, err)
		}
		return user, device
	}
	told := func(what string, want ...string) {
		t.Helper()
		if !slices.Equal(back, want) {
			t.Errorf("%s: told of %q, want %q", what, back, want)
		}
		back = nil
	}
	// served is a request served: it tells what its device's resolution
	// found.
	served := func(what, address string, want ...string) {
		t.Helper()
		store.TellBackOnline(resolve(what, address))
		told(what, want...)
	}

	served("just signed in", "192.0.2.1")
	sent := counter.n.Load()
	served("nothing changed", "192.0.2.1")
	if n := counter.n.Load() - sent; n != 0 {
		t.Errorf("nothing changed: %d statements, want none", n)
	}
	move(30 * time.Minute)
	served("half an hour later", "192.0.2.1")
	move(BackOnlineAfter - time.Second)
	served("unused for a second less than an hour", "192.0.2.1")
	move(BackOnlineAfter)
	served("unused for an hour", "192.0.2.1", "alice on TV from 192.0.2.1")
	served("the next request", "192.0.2.1")
	move(10 * time.Second)
	served("another address in use", "198.51.100.7")
	move(activityResolution - time.Second)
	served("back to the first address in use", "192.0.2.1")
	move(2 * activityResolution)
	served("another address after a quiet minute", "203.0.113.5", "alice on TV from 203.0.113.5")

	// An app in use, asking every 10 seconds, switches networks at each of
	// the six phases of the minute its activity is written in: never back.
	addresses := []string{"203.0.113.5", "198.51.100.7"}
	for phase := range 6 {
		for range 6 + phase {
			move(10 * time.Second)
			served("in use", addresses[0])
		}
		move(10 * time.Second)
		served("switching networks in use", addresses[1])
		addresses[0], addresses[1] = addresses[1], addresses[0]
	}

	// A request refused tells nothing: the device is told back by the next
	// one served, once.
	move(2 * BackOnlineAfter)
	resolve("refused after two hours", addresses[0])
	told("refused after two hours")
	resolve("refused again", addresses[0])
	told("refused again")
	served("served at last", addresses[0], "alice on TV from "+addresses[0])
	served("served again", addresses[0])

	// Of the requests that come back together, the first only is back:
	// the others find the device just used.
	move(2 * BackOnlineAfter)
	for i, want := range []bool{true, false} {
		if err := store.touchBack(ctx, tv.ID, addresses[0], store.now()); err != nil {
			t.Fatal(err)
		}
		if got := store.backs.take(tv.ID); got != want {
			t.Errorf("request %d together: back %v, want %v", i+1, got, want)
		}
	}
	// A device signed out meanwhile is not, nor is one found back, then
	// signed out before a request of it was served.
	move(2 * BackOnlineAfter)
	user, device := resolve("found back", addresses[0])
	if err := store.RevokeDevice(ctx, alice.ID, tv.ID, alice); err != nil {
		t.Fatal(err)
	}
	store.TellBackOnline(user, device)
	told("signed out before served")
	if err := store.touchBack(ctx, tv.ID, addresses[0], store.now()); err != nil || store.backs.take(tv.ID) {
		t.Errorf("signed out: back, %v", err)
	}
}

// A device found back online, then signed in anew before a request of it
// was served, records its sign-in only.
func TestADeviceSignedInAnewIsNotBackOnline(t *testing.T) {
	t.Parallel()
	store := newStore(t)
	ctx := t.Context()
	var back []string
	store.OnBackOnline(func(user User, device Device) { back = append(back, device.DeviceID) })
	alice := mustCreate(t, store, NewUser{Name: "alice", Password: "correct horse"})
	if _, _, err := store.SignInDevice(ctx, alice.ID, device("tv")); err != nil {
		t.Fatal(err)
	}
	token, _, err := store.SignInDevice(ctx, alice.ID, device("phone"))
	if err != nil {
		t.Fatal(err)
	}
	clockAt(store, time.Now())
	if _, err := store.db.Exec(ctx, "UPDATE devices SET last_activity_at = now() - interval '2 hours' WHERE user_id = $1", alice.ID); err != nil {
		t.Fatal(err)
	}
	if _, _, err := store.DeviceByToken(ctx, token, "192.0.2.1"); err != nil {
		t.Fatal(err)
	}
	if n := store.backs.pending.Load(); n != 1 {
		t.Fatalf("after two hours unused: %d pending, want the phone", n)
	}
	token, _, err = store.SignInDevice(ctx, alice.ID, device("phone"))
	if err != nil {
		t.Fatal(err)
	}
	device, user, err := store.DeviceByToken(ctx, token, "192.0.2.1")
	if err != nil {
		t.Fatal(err)
	}
	store.TellBackOnline(user, device)
	if len(back) != 0 || store.backs.pending.Load() != 0 {
		t.Errorf("after signing in anew: told of %q, %d pending", back, store.backs.pending.Load())
	}
}

// Requests of one device that come back together, on connections already
// open, as a busy server's are, tell it back online once.
func TestRequestsBackTogetherAreToldOnce(t *testing.T) {
	t.Parallel()
	store := newStore(t)
	ctx := t.Context()
	var told atomic.Int32
	store.OnBackOnline(func(User, Device) { told.Add(1) })
	alice := mustCreate(t, store, NewUser{Name: "alice", Password: "correct horse"})
	together := int(store.db.Config().MaxConns)
	conns := make([]*pgxpool.Conn, together)
	for i := range conns {
		conn, err := store.db.Acquire(ctx)
		if err != nil {
			t.Fatal(err)
		}
		conns[i] = conn
	}
	for _, conn := range conns {
		conn.Release()
	}
	move := clockAt(store, time.Now())
	const rounds = 5
	for round := range rounds {
		token, _, err := store.SignInDevice(ctx, alice.ID, device(fmt.Sprintf("tv-%d", round)))
		if err != nil {
			t.Fatal(err)
		}
		move(2 * BackOnlineAfter)
		start := make(chan struct{})
		var wg sync.WaitGroup
		for range together {
			wg.Go(func() {
				<-start
				device, user, err := store.DeviceByToken(ctx, token, "192.0.2.1")
				if err != nil {
					t.Error(err)
					return
				}
				store.TellBackOnline(user, device)
			})
		}
		close(start)
		wg.Wait()
		if got := told.Load(); got != int32(round+1) {
			t.Fatalf("round %d: %d requests together told back online %d times in all, want %d", round, together, got, round+1)
		}
	}
}
