package api

import (
	"strconv"
	"sync"
	"time"
)

// todo is one stored todo item. It is a value type: every store method
// returns a copy, so a caller can never mutate store state through it.
type todo struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Completed bool      `json:"completed"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// todoPatch describes a partial update: a nil field is absent. An all-nil
// patch changes only updated_at.
type todoPatch struct {
	Title     *string
	Completed *bool
}

// store is the in-memory todo store. All state is guarded by mu; the store
// performs no I/O, so the lock is never held across a request read or a
// response write.
type store struct {
	mu     sync.Mutex
	now    func() time.Time
	nextID uint64
	items  map[string]todo
	order  []string
}

// newStore returns an empty store that reads the current time from now.
func newStore(now func() time.Time) *store {
	return &store{
		now:    now,
		nextID: 1,
		items:  make(map[string]todo),
		order:  []string{},
	}
}

// create stores a new todo with the next id and returns a copy of it.
// created_at and updated_at are both set to one call of now, in UTC.
func (s *store) create(title string, completed bool) todo {
	s.mu.Lock()
	defer s.mu.Unlock()

	id := strconv.FormatUint(s.nextID, 10)
	s.nextID++
	ts := s.now().UTC()
	t := todo{
		ID:        id,
		Title:     title,
		Completed: completed,
		CreatedAt: ts,
		UpdatedAt: ts,
	}
	s.items[id] = t
	s.order = append(s.order, id)
	return t
}

// list returns copies of all todos in creation order. The returned slice is
// freshly allocated and non-nil, with length 0 when the store is empty.
func (s *store) list() []todo {
	s.mu.Lock()
	defer s.mu.Unlock()

	out := make([]todo, 0, len(s.order))
	for _, id := range s.order {
		out = append(out, s.items[id])
	}
	return out
}

// get returns a copy of the todo with the given id and true, or the zero
// todo and false when the id is absent.
func (s *store) get(id string) (todo, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	t, ok := s.items[id]
	return t, ok
}

// update applies each non-nil field of p to the todo with the given id, sets
// updated_at to now in UTC (an all-nil patch included) and returns a copy of
// the result and true. It returns false, without calling now, when the id is
// absent. It never changes id or created_at.
func (s *store) update(id string, p todoPatch) (todo, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	t, ok := s.items[id]
	if !ok {
		return todo{}, false
	}
	if p.Title != nil {
		t.Title = *p.Title
	}
	if p.Completed != nil {
		t.Completed = *p.Completed
	}
	t.UpdatedAt = s.now().UTC()
	s.items[id] = t
	return t, true
}

// delete removes the todo with the given id and returns true, or returns
// false when the id is absent. A deleted id is never issued again.
func (s *store) delete(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.items[id]; !ok {
		return false
	}
	delete(s.items, id)
	for i, oid := range s.order {
		if oid == id {
			s.order = append(s.order[:i], s.order[i+1:]...)
			break
		}
	}
	return true
}
