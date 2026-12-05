package cache

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"
	"unsafe"
)

func TestALifetimeChangeAppliesToKeptEntries(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 10, 4, 12, 0, 0, 0, time.UTC)
	lifetime := 10 * time.Minute
	c := NewLasting[string, int](10, func() time.Duration { return lifetime }, func() time.Time { return now })
	c.Put("kept", 1)

	now = now.Add(10 * time.Minute)
	if v, ok := c.Get("kept"); !ok || v != 1 {
		t.Fatalf("at its lifetime: %d %v", v, ok)
	}
	// A longer lifetime keeps the entry longer.
	lifetime = time.Hour
	now = now.Add(30 * time.Minute)
	if _, ok := c.Get("kept"); !ok {
		t.Fatal("lengthened lifetime: dropped")
	}
	// A shorter one drops it at once.
	lifetime = 5 * time.Minute
	if _, ok := c.Get("kept"); ok {
		t.Fatal("shortened lifetime: still kept")
	}
	// A value put again is kept from then on.
	c.Put("kept", 2)
	now = now.Add(5 * time.Minute)
	if v, ok := c.Get("kept"); !ok || v != 2 {
		t.Fatalf("put again: %d %v", v, ok)
	}
	now = now.Add(time.Second)
	if _, ok := c.Get("kept"); ok {
		t.Fatal("past its lifetime: still kept")
	}
}

func TestNewKeepsEntriesForItsTTL(t *testing.T) {
	t.Parallel()
	c := New[string, int](1, time.Hour)
	c.Put("first", 1)
	c.Put("second", 2)
	if _, ok := c.Get("first"); ok {
		t.Error("beyond the capacity, the oldest entry was kept")
	}
	if v, ok := c.Get("second"); !ok || v != 2 {
		t.Errorf("second: %d %v", v, ok)
	}
	c.now = func() time.Time { return time.Now().Add(time.Hour + time.Second) }
	if _, ok := c.Get("second"); ok {
		t.Error("kept past its time to live")
	}
}

func TestUpdateReplacesWhatIsKeptAsChangeDecides(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 10, 6, 12, 0, 0, 0, time.UTC)
	c := NewLasting[string, int](10, func() time.Duration { return 10 * time.Minute }, func() time.Time { return now })
	// larger keeps value over a smaller kept one, and only over a kept one.
	larger := func(value int) func(int, bool) (int, bool) {
		return func(kept int, ok bool) (int, bool) { return value, ok && value > kept }
	}
	c.Put("kept", 2)
	if c.Update("kept", larger(1)) {
		t.Error("a refused value replaced the one kept")
	}
	now = now.Add(9 * time.Minute)
	if !c.Update("kept", larger(3)) {
		t.Error("an accepted value was refused")
	}
	// Replaced, the value is kept from then on.
	now = now.Add(9 * time.Minute)
	if v, ok := c.Get("kept"); !ok || v != 3 {
		t.Fatalf("updated: %d %v", v, ok)
	}
	// Deleted or expired, a key is not kept: change is told, and need not
	// bring it back.
	c.Delete("kept")
	if c.Update("kept", larger(4)) {
		t.Error("a deleted key was brought back")
	}
	c.Put("expiring", 1)
	now = now.Add(11 * time.Minute)
	if c.Update("expiring", larger(5)) {
		t.Error("an expired key was brought back")
	}
	if _, ok := c.Get("kept"); ok {
		t.Error("deleted, still kept")
	}
	if _, ok := c.Get("expiring"); ok {
		t.Error("expired, still kept")
	}
	// A change may store a value where none is kept.
	if !c.Update("new", func(kept int, ok bool) (int, bool) { return kept + 6, !ok }) {
		t.Error("a value for a key not kept was refused")
	}
	if v, ok := c.Get("new"); !ok || v != 6 {
		t.Errorf("stored where none was kept: %d %v", v, ok)
	}
}

// clock is a test's time, and the lifetime of its cache's entries.
type clock struct {
	now      time.Time
	lifetime time.Duration
}

// sized returns a cache of at most 100 strings, of maxBytes bytes, each
// string's size being its length, its entries lasting k's lifetime on k's
// time.
func (k *clock) sized(maxBytes int) *Cache[string, string] {
	return NewLasting[string, string](100, func() time.Duration { return k.lifetime }, func() time.Time { return k.now }).
		Sized(maxBytes, func(value string) int { return len(value) })
}

func newClock(lifetime time.Duration) *clock {
	return &clock{now: time.Date(2026, 10, 6, 12, 0, 0, 0, time.UTC), lifetime: lifetime}
}

// keeps lists those of keys c keeps, reading them in turn.
func keeps(c *Cache[string, string], keys ...string) []string {
	var found []string
	for _, key := range keys {
		if _, ok := c.Get(key); ok {
			found = append(found, key)
		}
	}
	return found
}

func TestBeyondItsBytesACacheEvictsTheLeastRecentlyUsed(t *testing.T) {
	t.Parallel()
	c := newClock(time.Hour).sized(10)
	c.Put("a", "aaaa")
	c.Put("b", "bbbb")
	c.Get("a")
	// 12 bytes: b, the least recently used, goes.
	c.Put("c", "cccc")
	if got := keeps(c, "a", "b", "c"); !slices.Equal(got, []string{"a", "c"}) || c.Bytes() != 8 {
		t.Errorf("past the bound: %v kept, %d bytes", got, c.Bytes())
	}
	// As many go as the value needs room for.
	c.Put("d", "dddddddddd")
	if got := keeps(c, "a", "c", "d"); !slices.Equal(got, []string{"d"}) || c.Bytes() != 10 {
		t.Errorf("a value of the whole bound: %v kept, %d bytes", got, c.Bytes())
	}
}

func TestDeleteFuncForgetsWhatItReports(t *testing.T) {
	t.Parallel()
	c := newClock(time.Hour).sized(100)
	c.Put("a", "kept")
	c.Put("b", "dropped")
	c.Put("c", "dropped")
	c.DeleteFunc(func(key, value string) bool { return value == "dropped" && key != "c" })
	if got := keeps(c, "a", "b", "c"); !slices.Equal(got, []string{"a", "c"}) || c.Bytes() != 11 || c.Len() != 2 {
		t.Errorf("%v kept, %d bytes, %d entries", got, c.Bytes(), c.Len())
	}
}

// ChangeFunc changes the values it reports in place: they expire when
// they would have, and the others stay as they were.
func TestChangeFuncChangesWhatItReportsInPlace(t *testing.T) {
	t.Parallel()
	k := newClock(time.Hour)
	c := k.sized(100)
	c.Put("a", "old")
	k.now = k.now.Add(30 * time.Minute)
	c.Put("b", "old")
	c.ChangeFunc(func(key, value string) (string, bool) { return "new", key == "a" })
	if a, _ := c.Get("a"); a != "new" {
		t.Errorf("a: %q, want new", a)
	}
	if b, _ := c.Get("b"); b != "old" {
		t.Errorf("b: %q, want old", b)
	}
	if c.Bytes() != 6 || c.Len() != 2 {
		t.Errorf("%d bytes, %d entries", c.Bytes(), c.Len())
	}
	// a was stored first, and expires first.
	k.now = k.now.Add(31 * time.Minute)
	if got := keeps(c, "a", "b"); !slices.Equal(got, []string{"b"}) {
		t.Errorf("kept past a's lifetime: %v", got)
	}
}

func TestASizedCacheKeepsItsCapacity(t *testing.T) {
	t.Parallel()
	c := NewLasting[string, string](2, func() time.Duration { return time.Hour }, time.Now).Sized(100, func(value string) int { return len(value) })
	c.Put("a", "a")
	c.Put("b", "b")
	c.Put("c", "c")
	if got := keeps(c, "a", "b", "c"); !slices.Equal(got, []string{"b", "c"}) || c.Bytes() != 2 {
		t.Errorf("past the capacity: %v kept, %d bytes", got, c.Bytes())
	}
}

func TestAValueLargerThanTheBytesIsNotKept(t *testing.T) {
	t.Parallel()
	c := newClock(time.Hour).sized(10)
	c.Put("a", "aaaa")
	c.Put("b", "bbbb")
	c.Put("large", strings.Repeat("x", 11))
	if got := keeps(c, "a", "b", "large"); !slices.Equal(got, []string{"a", "b"}) || c.Bytes() != 8 {
		t.Errorf("a value too large: %v kept, %d bytes", got, c.Bytes())
	}
	// Put for a key, a value too large forgets the value it replaces.
	c.Put("a", strings.Repeat("x", 11))
	if got := keeps(c, "a", "b"); !slices.Equal(got, []string{"b"}) || c.Bytes() != 4 {
		t.Errorf("a key given a value too large: %v kept, %d bytes", got, c.Bytes())
	}
	// So does Update, which tells it did not keep it.
	if c.Update("b", func(string, bool) (string, bool) { return strings.Repeat("x", 11), true }) {
		t.Error("Update kept a value too large")
	}
	if c.Len() != 0 || c.Bytes() != 0 {
		t.Errorf("updated with a value too large: %d entries, %d bytes", c.Len(), c.Bytes())
	}
	c.Put("full", strings.Repeat("x", 10))
	if got := keeps(c, "full"); len(got) != 1 {
		t.Error("a value of the whole bound was not kept")
	}
}

// PutIfRoom keeps a value only where it evicts nothing, by bytes or by
// count, and never replaces a value kept; expired entries leave room.
func TestPutIfRoomEvictsNothing(t *testing.T) {
	t.Parallel()
	k := newClock(time.Hour)
	c := k.sized(10)
	c.Put("a", "aaaa")
	if !c.PutIfRoom("b", "bbbb") {
		t.Error("a value that fits was not kept")
	}
	if c.PutIfRoom("c", "ccc") {
		t.Error("a value past the bytes was kept")
	}
	if c.PutIfRoom("a", "x") {
		t.Error("a kept value was replaced")
	}
	if got := keeps(c, "a", "b", "c"); !slices.Equal(got, []string{"a", "b"}) || c.Bytes() != 8 {
		t.Errorf("%v kept, %d bytes", got, c.Bytes())
	}
	if v, _ := c.Get("a"); v != "aaaa" {
		t.Errorf("a: %q", v)
	}
	k.now = k.now.Add(2 * time.Hour)
	if !c.PutIfRoom("c", "ccc") || c.Bytes() != 3 {
		t.Errorf("past the lifetime, no room: %d bytes", c.Bytes())
	}

	counted := NewLasting[string, string](2, func() time.Duration { return time.Hour }, time.Now)
	counted.Put("a", "a")
	counted.Put("b", "b")
	if counted.PutIfRoom("c", "c") {
		t.Error("a value past the count was kept")
	}
	if got := keeps(counted, "a", "b", "c"); !slices.Equal(got, []string{"a", "b"}) {
		t.Errorf("by count: %v kept", got)
	}
}

func TestAReplacedValueCountsForItsNewSize(t *testing.T) {
	t.Parallel()
	c := newClock(time.Hour).sized(10)
	c.Put("a", "aa")
	c.Put("b", "bbbb")
	c.Put("a", "aaaaaa")
	if c.Len() != 2 || c.Bytes() != 10 {
		t.Errorf("a value replaced by a larger one: %d entries, %d bytes", c.Len(), c.Bytes())
	}
	// 11 bytes: b, now the least recently used, goes.
	c.Put("c", "c")
	if got := keeps(c, "a", "b", "c"); !slices.Equal(got, []string{"a", "c"}) || c.Bytes() != 7 {
		t.Errorf("past the bound: %v kept, %d bytes", got, c.Bytes())
	}
	// A smaller value frees what the larger one took.
	c.Put("a", "a")
	if c.Bytes() != 2 {
		t.Errorf("a value replaced by a smaller one: %d bytes", c.Bytes())
	}
}

func TestExpiredEntriesAreDroppedAsOthersAreStored(t *testing.T) {
	t.Parallel()
	k := newClock(10 * time.Minute)
	c := k.sized(1000)
	c.Put("a", "aaaa")
	k.now = k.now.Add(time.Minute)
	c.Put("b", "bbbb")
	// Stored again, a ages from then on.
	k.now = k.now.Add(7 * time.Minute)
	c.Put("a", "aaaa")
	k.now = k.now.Add(150 * time.Second)
	c.Put("c", "cccc")
	if c.Len() != 3 || c.Bytes() != 12 {
		t.Errorf("none expired: %d entries, %d bytes", c.Len(), c.Bytes())
	}
	// b, never read again, is past its lifetime; a, stored after it, is not.
	k.now = k.now.Add(time.Minute)
	c.Put("d", "dddd")
	if c.Len() != 3 || c.Bytes() != 12 {
		t.Errorf("one expired: %d entries, %d bytes", c.Len(), c.Bytes())
	}
	if got := keeps(c, "a", "c", "d"); len(got) != 3 {
		t.Errorf("entries in their lifetime dropped: %v kept", got)
	}
	// Every expired entry goes at the next one stored.
	k.now = k.now.Add(time.Hour)
	c.Put("e", "e")
	if c.Len() != 1 || c.Bytes() != 1 {
		t.Errorf("all expired: %d entries, %d bytes", c.Len(), c.Bytes())
	}
}

// In a sliding cache, each read keeps an entry its lifetime again: one
// read within its lifetime outlives it, one left unread expires, and
// DropExpired drops it without another entry stored.
func TestASlidingCacheKeepsWhatIsReadAgain(t *testing.T) {
	t.Parallel()
	k := newClock(10 * time.Minute)
	c := k.sized(1000).Sliding()
	c.Put("read", "aaaa")
	c.Put("unread", "bbbb")
	for range 5 {
		k.now = k.now.Add(8 * time.Minute)
		if _, ok := c.Get("read"); !ok {
			t.Fatalf("an entry read every 8 minutes expired at %v", k.now)
		}
	}
	if _, ok := c.Get("unread"); ok {
		t.Errorf("an entry unread for 40 minutes is kept")
	}
	k.now = k.now.Add(11 * time.Minute)
	c.DropExpired()
	if c.Len() != 0 || c.Bytes() != 0 {
		t.Errorf("unread for 11 minutes: %d entries, %d bytes", c.Len(), c.Bytes())
	}
}

func TestAShorterLifetimeDropsOlderEntriesAtTheNextPut(t *testing.T) {
	t.Parallel()
	k := newClock(time.Hour)
	c := k.sized(1000)
	for _, key := range []string{"a", "b", "c"} {
		c.Put(key, key+key)
		k.now = k.now.Add(20 * time.Minute)
	}
	// a is 60 minutes old, b 40 and c 20.
	k.lifetime = 30 * time.Minute
	c.Put("d", "dd")
	if c.Len() != 2 || c.Bytes() != 4 {
		t.Errorf("past the shorter lifetime: %d entries, %d bytes", c.Len(), c.Bytes())
	}
	if got := keeps(c, "c", "d"); len(got) != 2 {
		t.Errorf("entries in the shorter lifetime dropped: %v kept", got)
	}
}

func TestUpdateKeepsTheBytesCounted(t *testing.T) {
	t.Parallel()
	k := newClock(10 * time.Minute)
	c := k.sized(10)
	add := func(more string) func(string, bool) (string, bool) {
		return func(value string, _ bool) (string, bool) { return value + more, true }
	}
	c.Update("a", add("aaaa"))
	c.Update("a", add("aaaa"))
	c.Update("a", func(string, bool) (string, bool) { return "", false })
	if c.Len() != 1 || c.Bytes() != 8 {
		t.Errorf("updated twice, then refused: %d entries, %d bytes", c.Len(), c.Bytes())
	}
	// 11 bytes: a, the least recently used, goes.
	c.Put("b", "bb")
	if !c.Update("b", add("b")) {
		t.Error("b grown was refused")
	}
	if got := keeps(c, "a", "b"); !slices.Equal(got, []string{"b"}) || c.Bytes() != 3 {
		t.Errorf("updated past the bound: %v kept, %d bytes", got, c.Bytes())
	}
	// Expired, what was kept counts no more.
	k.now = k.now.Add(11 * time.Minute)
	if !c.Update("b", func(_ string, ok bool) (string, bool) { return "c", !ok }) {
		t.Error("an expired key's new value was refused")
	}
	if c.Len() != 1 || c.Bytes() != 1 {
		t.Errorf("updated once expired: %d entries, %d bytes", c.Len(), c.Bytes())
	}
	c.Delete("b")
	if c.Len() != 0 || c.Bytes() != 0 {
		t.Errorf("deleted: %d entries, %d bytes", c.Len(), c.Bytes())
	}
}

func TestJSONSizeIsTheLengthOfTheEncoding(t *testing.T) {
	t.Parallel()
	value := struct {
		Name   string
		Tags   []string
		hidden string
	}{"<b>Name</b>", []string{"one", "two"}, "not encoded"}
	encoded, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	if got := JSONSize(value); got != len(encoded) {
		t.Errorf("JSONSize %d, encoded in %d bytes", got, len(encoded))
	}
	if got := JSONSize(make(chan int)); got != 0 {
		t.Errorf("a value JSON cannot encode: %d", got)
	}
}

// MemorySize counts a value for what it holds in memory: an element that
// holds nothing for its size, where its JSON is a few bytes, a text for
// its bytes, a slice for its capacity, and what maps and pointers lead to.
func TestMemorySizeCountsWhatAValueHolds(t *testing.T) {
	t.Parallel()
	type element struct {
		Name  string
		Tags  []string
		Next  *element
		Bytes []byte
		Named map[string]string
		count int
	}
	const size, text, header = int(unsafe.Sizeof(element{})), int(unsafe.Sizeof("")), int(unsafe.Sizeof([]element{}))
	empties := make([]element, 1000)
	if got := MemorySize(empties); got != header+1000*size {
		t.Errorf("1000 empty elements: %d, want %d", got, header+1000*size)
	}
	if written := JSONSize(empties); written >= 1000*size {
		t.Errorf("the JSON of 1000 empty elements is %d bytes, no less than they take", written)
	}
	full := element{Name: "four", Tags: append(make([]string, 0, 8), "a", "bc"), Next: &element{Name: "x"}, Bytes: make([]byte, 3, 10),
		Named: map[string]string{"k": "vv"}, count: 7}
	want := size + len("four") + (8*text + len("a") + len("bc")) + (size + len("x")) + 10 + (2*text + len("k") + len("vv"))
	if got := MemorySize(full); got != want {
		t.Errorf("a full element: %d, want %d", got, want)
	}
	if got := MemorySize[any](full); got != int(unsafe.Sizeof(any(nil)))+want {
		t.Errorf("behind an interface: %d", got)
	}
	// A value that leads to itself is followed no further than maxDepth.
	loop := &element{Name: "loop"}
	loop.Next = loop
	if got := MemorySize(loop); got < size || got > 2*maxDepth*size {
		t.Errorf("a value that leads to itself: %d", got)
	}
}

// A budget keeps the share of its bytes set for a small memory limit, a
// byte at least, and all of them otherwise.
func TestABudgetKeepsItsShare(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		budget int
		share  float64
		want   int
	}{
		{96 << 20, 1, 96 << 20},
		{96 << 20, 0.125, 12 << 20},
		{128 << 20, 1.0 / 32, 4 << 20},
		{10, 0.01, 1},
		{0, 0.5, 0},
	} {
		if got := scaled(tc.budget, tc.share); got != tc.want {
			t.Errorf("%d at %v: %d, want %d", tc.budget, tc.share, got, tc.want)
		}
	}
}

// A cache made once a smaller share is set keeps that share of its
// bytes.
//
//nolint:paralleltest // sets the process's budget share, which the parallel tests, paused until the others end, do not see changed
func TestACacheMadeUnderASmallerShareKeepsLess(t *testing.T) {
	SetBudgetShare(0.5)
	defer SetBudgetShare(1)
	c := newClock(time.Hour).sized(100)
	c.Put("a", strings.Repeat("a", 30))
	c.Put("b", strings.Repeat("b", 30))
	if _, ok := c.Get("a"); ok {
		t.Error("60 bytes kept within half of 100")
	}
	if _, ok := c.Get("b"); !ok {
		t.Error("the newest value was evicted")
	}
	if got := Budget(128 << 20); got != 64<<20 {
		t.Errorf("budget %d, want %d", got, 64<<20)
	}
}
