package api

import (
	"strconv"
	"sync"
	"testing"
	"time"
)

// fakeClock is a deterministic, race-safe clock that only moves when the
// test advances it. Its zone is deliberately non-UTC so the tests can check
// that the store converts stored timestamps to UTC.
type fakeClock struct {
	mu sync.Mutex
	t  time.Time
}

func newFakeClock() *fakeClock {
	zone := time.FixedZone("UTC+5", 5*60*60)
	return &fakeClock{t: time.Date(2026, 1, 2, 3, 4, 5, 6, zone)}
}

func (c *fakeClock) now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

func (c *fakeClock) advance(d time.Duration) time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.t = c.t.Add(d)
	return c.t
}

// assertUTCEqual checks that got is stored in UTC and is the same instant as want.
func assertUTCEqual(t *testing.T, field string, got, want time.Time) {
	t.Helper()
	if got.Location() != time.UTC {
		t.Errorf("%s location = %v, want UTC", field, got.Location())
	}
	if !got.Equal(want) {
		t.Errorf("%s = %v, want instant %v", field, got, want)
	}
}

func strPtr(s string) *string { return &s }
func boolPtr(b bool) *bool    { return &b }

// SDD: §Data model (create, list, copies), §Invariants I-1, I-2, I-6; st-0022d0091b9f S1, S2.
func TestStoreCreateAssignsSequentialIDs(t *testing.T) {
	t.Parallel()
	clock := newFakeClock()
	s := newStore(clock.now)

	empty := s.list()
	if empty == nil || len(empty) != 0 {
		t.Fatalf("list on new store = %#v, want non-nil empty slice", empty)
	}

	inputs := []struct {
		title     string
		completed bool
	}{{"a", false}, {"b", true}, {"c", false}}
	var created []todo
	for i, in := range inputs {
		at := clock.advance(time.Minute)
		got := s.create(in.title, in.completed)
		wantID := strconv.Itoa(i + 1)
		if got.ID != wantID || got.Title != in.title || got.Completed != in.completed {
			t.Errorf("create #%d = %+v, want id %q title %q completed %v", i+1, got, wantID, in.title, in.completed)
		}
		assertUTCEqual(t, "created_at", got.CreatedAt, at)
		assertUTCEqual(t, "updated_at", got.UpdatedAt, at)
		if !got.CreatedAt.Equal(got.UpdatedAt) {
			t.Errorf("create #%d created_at %v != updated_at %v", i+1, got.CreatedAt, got.UpdatedAt)
		}
		created = append(created, got)
	}

	list := s.list()
	if len(list) != len(created) {
		t.Fatalf("list len = %d, want %d", len(list), len(created))
	}
	for i := range created {
		if list[i] != created[i] {
			t.Errorf("list[%d] = %+v, want %+v", i, list[i], created[i])
		}
	}

	// SDD: §Data model "Every method returns copies".
	// Copy semantics: mutating returned values must not change store state.
	list[0].Title = "mutated"
	list[0].Completed = true
	created[1].Title = "mutated too"
	if got, ok := s.get("1"); !ok || got.Title != "a" || got.Completed {
		t.Errorf("get(1) after mutating list element = %+v, %v; want title a, completed false", got, ok)
	}
	if got, ok := s.get("2"); !ok || got.Title != "b" {
		t.Errorf("get(2) after mutating create result = %+v, %v; want title b", got, ok)
	}
	if again := s.list(); again[0].Title != "a" {
		t.Errorf("second list[0].Title = %q, want a", again[0].Title)
	}
}

// SDD: §Data model (counter never reset; get/delete false when absent), §Invariants I-1; st-0022d0091b9f S4.
func TestStoreDeletedIDsAreNeverReused(t *testing.T) {
	t.Parallel()
	s := newStore(newFakeClock().now)
	for _, title := range []string{"a", "b", "c"} {
		s.create(title, false)
	}

	if !s.delete("3") {
		t.Fatal("delete(3) = false, want true")
	}
	if _, ok := s.get("3"); ok {
		t.Error("get(3) after delete = true, want false")
	}
	if s.delete("3") {
		t.Error("second delete(3) = true, want false")
	}
	if got := s.create("d", false); got.ID != "4" {
		t.Errorf("create after deleting highest id = %q, want 4", got.ID)
	}

	// A middle id deleted is not re-issued either.
	if !s.delete("2") {
		t.Fatal("delete(2) = false, want true")
	}
	if got := s.create("e", false); got.ID != "5" {
		t.Errorf("create after deleting id 2 = %q, want 5", got.ID)
	}
	if s.delete("99") {
		t.Error("delete of never-issued id 99 = true, want false")
	}

	var ids []string
	for _, td := range s.list() {
		ids = append(ids, td.ID)
	}
	want := []string{"1", "4", "5"}
	if len(ids) != len(want) {
		t.Fatalf("list ids = %v, want %v", ids, want)
	}
	for i := range want {
		if ids[i] != want[i] {
			t.Fatalf("list ids = %v, want %v", ids, want)
		}
	}
}

// SDD: §Data model (update semantics, now() stored as UTC), §Invariants I-6; st-0022d0091b9f S3.
func TestStoreUpdateTimestamps(t *testing.T) {
	t.Parallel()
	clock := newFakeClock()
	s := newStore(clock.now)
	orig := s.create("a", false)

	steps := []struct {
		name          string
		patch         todoPatch
		wantTitle     string
		wantCompleted bool
	}{
		{"all-nil patch", todoPatch{}, "a", false},
		{"completed only", todoPatch{Completed: boolPtr(true)}, "a", true},
		{"title only", todoPatch{Title: strPtr("b")}, "b", true},
		{"both fields", todoPatch{Title: strPtr("c"), Completed: boolPtr(false)}, "c", false},
		{"all-nil patch again", todoPatch{}, "c", false},
	}
	for _, st := range steps {
		at := clock.advance(time.Hour)
		got, ok := s.update("1", st.patch)
		if !ok {
			t.Fatalf("%s: update(1) ok = false, want true", st.name)
		}
		if got.ID != "1" || got.Title != st.wantTitle || got.Completed != st.wantCompleted {
			t.Errorf("%s: update = %+v, want id 1 title %q completed %v", st.name, got, st.wantTitle, st.wantCompleted)
		}
		assertUTCEqual(t, st.name+" updated_at", got.UpdatedAt, at)
		if !got.CreatedAt.Equal(orig.CreatedAt) {
			t.Errorf("%s: created_at = %v, want unchanged %v", st.name, got.CreatedAt, orig.CreatedAt)
		}
		stored, ok := s.get("1")
		if !ok || stored != got {
			t.Errorf("%s: get(1) = %+v, %v; want %+v", st.name, stored, ok, got)
		}
	}

	// An update of an absent id reports false and leaves the store untouched.
	before, _ := s.get("1")
	clock.advance(time.Hour)
	if _, ok := s.update("2", todoPatch{Title: strPtr("x")}); ok {
		t.Error("update(2) on absent id = true, want false")
	}
	if after, _ := s.get("1"); after != before {
		t.Errorf("todo 1 changed by update of absent id: %+v, want %+v", after, before)
	}
}

// SDD: §Invariants I-1, I-3; st-3fb56cf54449 S1, S2 (zero races under go test -race).
func TestStoreConcurrentAccess(t *testing.T) {
	t.Parallel()
	const writers, perWriter, readers = 50, 20, 10
	s := newStore(newFakeClock().now)

	results := make([][]string, writers)
	var wg sync.WaitGroup
	for w := 0; w < writers; w++ {
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			for i := 0; i < perWriter; i++ {
				results[w] = append(results[w], s.create("t", false).ID)
			}
		}(w)
	}
	for r := 0; r < readers; r++ {
		wg.Add(1)
		go func(r int) {
			defer wg.Done()
			for i := 0; i < perWriter; i++ {
				id := strconv.Itoa(r*perWriter + i + 1)
				_ = s.list()
				s.get(id)
				s.update(id, todoPatch{Completed: boolPtr(true)})
				if i%4 == 0 {
					s.delete(id)
				}
			}
		}(r)
	}
	wg.Wait()

	seen := make(map[string]bool, writers*perWriter)
	maxID := 0
	for _, ids := range results {
		for _, id := range ids {
			if seen[id] {
				t.Fatalf("id %q issued twice", id)
			}
			seen[id] = true
			n, err := strconv.Atoi(id)
			if err != nil {
				t.Fatalf("id %q is not a decimal number: %v", id, err)
			}
			if n > maxID {
				maxID = n
			}
		}
	}
	if len(seen) != writers*perWriter {
		t.Errorf("distinct ids = %d, want %d", len(seen), writers*perWriter)
	}
	if maxID != writers*perWriter {
		t.Errorf("highest id = %d, want %d", maxID, writers*perWriter)
	}
}
