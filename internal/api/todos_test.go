package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// Black-box tests of the todo endpoints, written from the SDD
// (docs/sdd/todo-crud-endpoints-sdd.md §Endpoint contract, §Request outcome
// table, §Contract readings, §Invariants). Helpers carry a tb prefix.

// tbTodoJSON is the Todo representation of §Endpoint contract. Timestamps
// decode as time.Time, so a "Z" value yields time.UTC and assertUTCEqual can
// check both the zone and the instant.
type tbTodoJSON struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Completed bool      `json:"completed"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Expected error messages of the request outcome table, kept as literals so
// the tests stay black-box.
const (
	wantInvalidJSON      = "invalid JSON body"
	wantNotObject        = "request body must be a JSON object"
	wantTitleNotString   = "title must be a string"
	wantCompletedNotBool = "completed must be a boolean"
	wantTitleRequired    = "title is required"
	wantTitleEmpty       = "title must not be empty"
	wantNotFound         = "todo not found"
)

var tbIDPattern = regexp.MustCompile(`^[1-9][0-9]*$`)

func tbDo(h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(body)))
	return rec
}

func tbAssertJSONType(t *testing.T, rec *httptest.ResponseRecorder) {
	t.Helper()
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", ct)
	}
}

// tbDecodeTodo asserts the status and JSON content type, then decodes a Todo
// strictly (the schema has additionalProperties: false).
func tbDecodeTodo(t *testing.T, rec *httptest.ResponseRecorder, status int) tbTodoJSON {
	t.Helper()
	if rec.Code != status {
		t.Fatalf("status = %d, want %d; body %q", rec.Code, status, rec.Body.String())
	}
	tbAssertJSONType(t, rec)
	dec := json.NewDecoder(strings.NewReader(rec.Body.String()))
	dec.DisallowUnknownFields()
	var got tbTodoJSON
	if err := dec.Decode(&got); err != nil {
		t.Fatalf("decode todo %q: %v", rec.Body.String(), err)
	}
	if !tbIDPattern.MatchString(got.ID) {
		t.Errorf("id = %q, want decimal without leading zero", got.ID)
	}
	return got
}

func tbAssertError(t *testing.T, rec *httptest.ResponseRecorder, status int, msg string) {
	t.Helper()
	if rec.Code != status {
		t.Fatalf("status = %d, want %d; body %q", rec.Code, status, rec.Body.String())
	}
	tbAssertJSONType(t, rec)
	dec := json.NewDecoder(strings.NewReader(rec.Body.String()))
	dec.DisallowUnknownFields()
	var body struct {
		Error *string `json:"error"`
	}
	if err := dec.Decode(&body); err != nil {
		t.Fatalf("decode error body %q: %v", rec.Body.String(), err)
	}
	if body.Error == nil || *body.Error != msg {
		t.Errorf("error body = %q, want {\"error\": %q}", rec.Body.String(), msg)
	}
}

func tbCreate(t *testing.T, h http.Handler, body string) tbTodoJSON {
	t.Helper()
	return tbDecodeTodo(t, tbDo(h, http.MethodPost, "/todos", body), http.StatusCreated)
}

func tbList(t *testing.T, h http.Handler) []tbTodoJSON {
	t.Helper()
	rec := tbDo(h, http.MethodGet, "/todos", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /todos status = %d, want 200", rec.Code)
	}
	tbAssertJSONType(t, rec)
	if !strings.HasPrefix(rec.Body.String(), "[") {
		t.Fatalf("GET /todos body %q does not begin with [", rec.Body.String())
	}
	var got []tbTodoJSON
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode list %q: %v", rec.Body.String(), err)
	}
	return got
}

func tbAssertSameTodo(t *testing.T, got, want tbTodoJSON) {
	t.Helper()
	if got.ID != want.ID || got.Title != want.Title || got.Completed != want.Completed ||
		!got.CreatedAt.Equal(want.CreatedAt) || !got.UpdatedAt.Equal(want.UpdatedAt) {
		t.Errorf("todo = %+v, want %+v", got, want)
	}
}

// tbDeleteOnFirstRead is a PATCH body whose first Read sends DELETE path
// through h, then serves body. It deletes the todo after the handler's
// existence check passed and before the update applies (row U7).
type tbDeleteOnFirstRead struct {
	h          http.Handler
	path       string
	body       *strings.Reader
	deleted    bool
	deleteCode int
}

func (r *tbDeleteOnFirstRead) Read(p []byte) (int, error) {
	if !r.deleted {
		r.deleted = true
		r.deleteCode = tbDo(r.h, http.MethodDelete, r.path, "").Code
	}
	return r.body.Read(p)
}

// SDD rows P7; st-baa580e49774 S1; fc-089ed27aeddb S1; §Endpoint contract (client id ignored).
func TestCreateTodo(t *testing.T) {
	t.Parallel()

	// Through the exported NewRouter (real clock).
	pub := NewRouter()
	rec := tbDo(pub, http.MethodPost, "/todos", `{"title":"x"}`)
	got := tbDecodeTodo(t, rec, http.StatusCreated)
	if loc := rec.Header().Get("Location"); loc != "/todos/1" {
		t.Errorf("Location = %q, want /todos/1", loc)
	}
	if got.ID != "1" || got.Title != "x" || got.Completed {
		t.Errorf("NewRouter create = %+v, want id 1 title x completed false", got)
	}
	if got.CreatedAt.Location() != time.UTC || !got.CreatedAt.Equal(got.UpdatedAt) {
		t.Errorf("created_at %v / updated_at %v: want equal UTC values", got.CreatedAt, got.UpdatedAt)
	}

	// Controlled clock.
	clock := newFakeClock()
	h := newRouter(clock.now)
	cases := []struct {
		body          string
		wantTitle     string
		wantCompleted bool
	}{
		{`{"title": "  buy milk  "}`, "buy milk", false},
		{`{"title":"\t x \n","completed":true,"id":"99","created_at":"2000-01-01T00:00:00Z","updated_at":"2000-01-01T00:00:00Z"}`, "x", true},
		{`{"title":"y","completed":null}`, "y", false},
		{`{"title":"z","completed":false,"extra":[1,2]}`, "z", false},
		{`{"Title":"case"}`, "case", false}, // C-2: encoding/json default key matching
	}
	for i, c := range cases {
		at := clock.advance(time.Second)
		rec := tbDo(h, http.MethodPost, "/todos", c.body)
		got := tbDecodeTodo(t, rec, http.StatusCreated)
		wantID := strconv.Itoa(i + 1)
		if got.ID != wantID || got.Title != c.wantTitle || got.Completed != c.wantCompleted {
			t.Errorf("POST %s = %+v, want id %q title %q completed %v", c.body, got, wantID, c.wantTitle, c.wantCompleted)
		}
		if loc := rec.Header().Get("Location"); loc != "/todos/"+wantID {
			t.Errorf("POST %s Location = %q, want /todos/%s", c.body, loc, wantID)
		}
		assertUTCEqual(t, "created_at", got.CreatedAt, at)
		assertUTCEqual(t, "updated_at", got.UpdatedAt, at)
	}
}

// SDD rows P1-P6; §Contract readings C-3, C-7, C-8; fc-089ed27aeddb S2, S3; st-baa580e49774 S2, S3.
func TestCreateTodoRejectsInvalidBodies(t *testing.T) {
	t.Parallel()
	cases := []struct{ body, msg string }{
		{``, wantInvalidJSON},
		{`   `, wantInvalidJSON},
		{`{"title":`, wantInvalidJSON},
		{`{"title":"a",}`, wantInvalidJSON},
		{`{"title":"a"} x`, wantInvalidJSON},
		{`{"title":"a"}{}`, wantInvalidJSON},
		{`[]`, wantNotObject},
		{`"x"`, wantNotObject},
		{`5`, wantNotObject},
		{`true`, wantNotObject},
		{`null`, wantNotObject},
		{`{"title":5}`, wantTitleNotString},
		{`{"title":["a"]}`, wantTitleNotString},
		{`{"title":true,"completed":true}`, wantTitleNotString},
		{`{"completed":"yes"}`, wantCompletedNotBool},
		{`{"title":"a","completed":1}`, wantCompletedNotBool},
		{`{"title":5,"completed":"yes"}`, wantTitleNotString},
		{`{"completed":"yes","title":5}`, wantCompletedNotBool},
		{`{}`, wantTitleRequired},
		{`{"title":null}`, wantTitleRequired},
		{`{"completed":true}`, wantTitleRequired},
		{`{"name":"a"}`, wantTitleRequired},
		{`{"title":""}`, wantTitleEmpty},
		{`{"title":"   "}`, wantTitleEmpty},
		{`{"title":"\t\n "}`, wantTitleEmpty},
	}
	h := newRouter(newFakeClock().now)
	for _, c := range cases {
		t.Run(c.body, func(t *testing.T) {
			tbAssertError(t, tbDo(h, http.MethodPost, "/todos", c.body), http.StatusBadRequest, c.msg)
		})
	}
	if got := tbList(t, h); len(got) != 0 {
		t.Errorf("after rejected creates, list = %+v, want empty", got)
	}
}

// SDD rows L1; §Invariants I-1, I-2; fc-a1acaeb7f25f S1, S2.
func TestListTodos(t *testing.T) {
	t.Parallel()
	h := newRouter(newFakeClock().now)
	if got := tbList(t, h); got == nil || len(got) != 0 {
		t.Fatalf("empty list = %#v, want [] of length 0", got)
	}
	var created []tbTodoJSON
	for _, title := range []string{"a", "b", "c"} {
		created = append(created, tbCreate(t, h, `{"title":"`+title+`"}`))
	}
	if rec := tbDo(h, http.MethodDelete, "/todos/2", ""); rec.Code != http.StatusNoContent {
		t.Fatalf("DELETE /todos/2 status = %d, want 204", rec.Code)
	}
	got := tbList(t, h)
	if len(got) != 2 || got[0].ID != "1" || got[1].ID != "3" {
		t.Fatalf("list ids = %+v, want [1 3]", got)
	}
	tbAssertSameTodo(t, got[0], created[0])
	tbAssertSameTodo(t, got[1], created[2])
}

// SDD rows G1, G2; §Contract readings C-6; st-baa580e49774 S1; fc-0b44a5cc5239 S1, S2.
func TestGetTodo(t *testing.T) {
	t.Parallel()
	clock := newFakeClock()
	h := newRouter(clock.now)
	first := tbCreate(t, h, `{"title":"x","completed":true}`)
	clock.advance(time.Minute)
	tbCreate(t, h, `{"title":"y"}`)
	if rec := tbDo(h, http.MethodDelete, "/todos/2", ""); rec.Code != http.StatusNoContent {
		t.Fatalf("DELETE /todos/2 status = %d, want 204", rec.Code)
	}

	got := tbDecodeTodo(t, tbDo(h, http.MethodGet, "/todos/1", ""), http.StatusOK)
	tbAssertSameTodo(t, got, first)

	for _, id := range []string{"01", "abc", "0", "2", "5"} {
		tbAssertError(t, tbDo(h, http.MethodGet, "/todos/"+id, ""), http.StatusNotFound, wantNotFound)
	}
}

// SDD rows U8, U9; §Contract readings C-1, C-4; §Invariants I-6; st-d909e0c823c0 S1; fc-f1239a3c5408 S1, S2.
func TestPatchTodo(t *testing.T) {
	t.Parallel()
	clock := newFakeClock()
	h := newRouter(clock.now)
	cur := tbCreate(t, h, `{"title":"a"}`)
	created := cur.CreatedAt

	steps := []struct {
		body          string
		wantTitle     string
		wantCompleted bool
	}{
		{`{"completed": true, "title": null}`, "a", true},
		{`{"title": "  b  "}`, "b", true},
		{`{"completed": false}`, "b", false},
		{`{"title":"\tc\n","completed":true}`, "c", true},
		{`{"title":"c","completed":true}`, "c", true}, // same values still move updated_at
		{`{}`, "c", true},
		{`{"title":null,"completed":null}`, "c", true},
		{`{"foo":1,"id":"9","created_at":"2000-01-01T00:00:00Z","updated_at":"2000-01-01T00:00:00Z"}`, "c", true},
	}
	for _, s := range steps {
		at := clock.advance(time.Second)
		got := tbDecodeTodo(t, tbDo(h, http.MethodPatch, "/todos/1", s.body), http.StatusOK)
		if got.ID != "1" || got.Title != s.wantTitle || got.Completed != s.wantCompleted {
			t.Errorf("PATCH %s = %+v, want id 1 title %q completed %v", s.body, got, s.wantTitle, s.wantCompleted)
		}
		assertUTCEqual(t, "created_at", got.CreatedAt, created)
		assertUTCEqual(t, "updated_at", got.UpdatedAt, at)
		cur = got
	}

	stored := tbDecodeTodo(t, tbDo(h, http.MethodGet, "/todos/1", ""), http.StatusOK)
	tbAssertSameTodo(t, stored, cur)
}

// SDD rows U2-U6; §Contract readings C-3, C-8; st-d909e0c823c0 S2; fc-f1239a3c5408 S3.
func TestPatchTodoRejectsInvalidBodies(t *testing.T) {
	t.Parallel()
	cases := []struct{ body, msg string }{
		{``, wantInvalidJSON},
		{`{"title":`, wantInvalidJSON},
		{`{"title":"z"} x`, wantInvalidJSON},
		{`{}{}`, wantInvalidJSON},
		{`[]`, wantNotObject},
		{`"x"`, wantNotObject},
		{`5`, wantNotObject},
		{`true`, wantNotObject},
		{`null`, wantNotObject},
		{`{"title":5}`, wantTitleNotString},
		{`{"title":false,"completed":true}`, wantTitleNotString},
		{`{"completed":"yes"}`, wantCompletedNotBool},
		{`{"title":"z","completed":"yes"}`, wantCompletedNotBool},
		{`{"title":5,"completed":"yes"}`, wantTitleNotString},
		{`{"completed":"yes","title":5}`, wantCompletedNotBool},
		{`{"title":""}`, wantTitleEmpty},
		{`{"title":" "}`, wantTitleEmpty},
		{`{"title":"\t\n","completed":true}`, wantTitleEmpty},
	}
	clock := newFakeClock()
	h := newRouter(clock.now)
	orig := tbCreate(t, h, `{"title":"a"}`)
	for _, c := range cases {
		t.Run(c.body, func(t *testing.T) {
			clock.advance(time.Second)
			tbAssertError(t, tbDo(h, http.MethodPatch, "/todos/1", c.body), http.StatusBadRequest, c.msg)
			stored := tbDecodeTodo(t, tbDo(h, http.MethodGet, "/todos/1", ""), http.StatusOK)
			tbAssertSameTodo(t, stored, orig)
		})
	}
}

// SDD rows U1, U7; fc-f1239a3c5408 S4 (negative); st-d909e0c823c0 S4 (negative).
func TestPatchUnknownIDReturns404BeforeValidation(t *testing.T) {
	t.Parallel()
	h := newRouter(newFakeClock().now)
	tbCreate(t, h, `{"title":"a"}`)
	tbCreate(t, h, `{"title":"b"}`)
	if rec := tbDo(h, http.MethodDelete, "/todos/2", ""); rec.Code != http.StatusNoContent {
		t.Fatalf("DELETE /todos/2 status = %d, want 204", rec.Code)
	}
	bodies := []string{`{"title":"x"}`, `{"title":`, `{"completed":"yes"}`, `{"title":5}`, `[]`, ``, `{"title":" "}`}
	for _, id := range []string{"7", "2", "01", "abc"} {
		for _, body := range bodies {
			rec := tbDo(h, http.MethodPatch, "/todos/"+id, body)
			if rec.Code != http.StatusNotFound {
				t.Errorf("PATCH /todos/%s %q status = %d, want 404", id, body, rec.Code)
				continue
			}
			tbAssertError(t, rec, http.StatusNotFound, wantNotFound)
		}
	}

	// Row U7: the todo is deleted after the existence check passed and
	// before the update applies.
	t.Run("deleted before update applies", func(t *testing.T) {
		h := newRouter(newFakeClock().now)
		tbCreate(t, h, `{"title":"a"}`)
		body := &tbDeleteOnFirstRead{h: h, path: "/todos/1", body: strings.NewReader(`{"completed":true}`)}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodPatch, "/todos/1", body))
		if !body.deleted {
			t.Fatal("PATCH handler never read the body; DELETE was not sent")
		}
		if body.deleteCode != http.StatusNoContent {
			t.Fatalf("DELETE /todos/1 during body read status = %d, want 204", body.deleteCode)
		}
		tbAssertError(t, rec, http.StatusNotFound, wantNotFound)
		tbAssertError(t, tbDo(h, http.MethodGet, "/todos/1", ""), http.StatusNotFound, wantNotFound)
	})
}

// SDD rows D1, D2; §Invariants I-1; fc-35a46d6ae709 S1, S2, S3 (negative); st-d909e0c823c0 S3.
func TestDeleteTodo(t *testing.T) {
	t.Parallel()
	h := newRouter(newFakeClock().now)
	tbCreate(t, h, `{"title":"a"}`)
	tbCreate(t, h, `{"title":"b"}`)

	rec := tbDo(h, http.MethodDelete, "/todos/2", "")
	if rec.Code != http.StatusNoContent {
		t.Fatalf("DELETE /todos/2 status = %d, want 204", rec.Code)
	}
	if rec.Body.Len() != 0 {
		t.Errorf("204 body = %q, want empty", rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); ct != "" {
		t.Errorf("204 Content-Type = %q, want none", ct)
	}
	tbAssertError(t, tbDo(h, http.MethodGet, "/todos/2", ""), http.StatusNotFound, wantNotFound)
	tbAssertError(t, tbDo(h, http.MethodDelete, "/todos/2", ""), http.StatusNotFound, wantNotFound)
	tbAssertError(t, tbDo(h, http.MethodDelete, "/todos/5", ""), http.StatusNotFound, wantNotFound)

	rec = tbDo(h, http.MethodPost, "/todos", `{"title":"c"}`)
	next := tbDecodeTodo(t, rec, http.StatusCreated)
	if next.ID != "3" || rec.Header().Get("Location") != "/todos/3" {
		t.Errorf("create after delete: id %q Location %q, want fresh id 3", next.ID, rec.Header().Get("Location"))
	}
	if got := tbList(t, h); len(got) != 2 || got[0].ID != "1" || got[1].ID != "3" {
		t.Errorf("list after delete = %+v, want ids [1 3]", got)
	}
}

// SDD rows R1, R2; §Invariants I-5; st-f789b50d73ae S1, S2, S4 (negative).
func TestRouterFallbacksStayPlainText(t *testing.T) {
	t.Parallel()
	h := NewRouter()
	for _, path := range []string{"/todos/", "/todos/1/x", "/nope"} {
		rec := tbDo(h, http.MethodGet, path, "")
		if rec.Code != http.StatusNotFound {
			t.Errorf("GET %s status = %d, want 404", path, rec.Code)
		}
		if ct := rec.Header().Get("Content-Type"); strings.Contains(ct, "json") {
			t.Errorf("GET %s Content-Type = %q, want plain text", path, ct)
		}
		if !strings.Contains(rec.Body.String(), "404 page not found") {
			t.Errorf("GET %s body = %q, want ServeMux 404 text", path, rec.Body.String())
		}
	}
	for _, r := range []struct{ method, path string }{{http.MethodPut, "/todos"}, {http.MethodPost, "/todos/1"}} {
		rec := tbDo(h, r.method, r.path, `{"title":"x"}`)
		if rec.Code != http.StatusMethodNotAllowed {
			t.Errorf("%s %s status = %d, want 405", r.method, r.path, rec.Code)
		}
		if rec.Header().Get("Allow") == "" {
			t.Errorf("%s %s has no Allow header", r.method, r.path)
		}
		if ct := rec.Header().Get("Content-Type"); strings.Contains(ct, "json") {
			t.Errorf("%s %s Content-Type = %q, want plain text", r.method, r.path, ct)
		}
		if strings.Contains(rec.Body.String(), `"error"`) {
			t.Errorf("%s %s body = %q, want no JSON error body", r.method, r.path, rec.Body.String())
		}
	}
	if allow := tbDo(h, http.MethodPut, "/todos", "").Header().Get("Allow"); !strings.Contains(allow, "GET") || !strings.Contains(allow, "POST") {
		t.Errorf("PUT /todos Allow = %q, want GET and POST", allow)
	}
}

// SDD §Invariants I-1, I-3, I-4; st-baa580e49774, st-d909e0c823c0; fc-4de53ee3d606 S1.
func TestConcurrentRequests(t *testing.T) {
	t.Parallel()
	h := NewRouter()
	const workers, perWorker = 20, 10

	var (
		mu  sync.Mutex
		ids []string
		wg  sync.WaitGroup
	)
	deleted := make([]int, workers)
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			for i := 0; i < perWorker; i++ {
				rec := tbDo(h, http.MethodPost, "/todos", `{"title":"t"}`)
				if rec.Code != http.StatusCreated {
					t.Errorf("POST status = %d, want 201", rec.Code)
					continue
				}
				var td tbTodoJSON
				if err := json.Unmarshal(rec.Body.Bytes(), &td); err != nil {
					t.Errorf("decode create: %v", err)
					continue
				}
				mu.Lock()
				ids = append(ids, td.ID)
				mu.Unlock()
				if c := tbDo(h, http.MethodGet, "/todos/"+td.ID, "").Code; c != http.StatusOK {
					t.Errorf("GET /todos/%s status = %d, want 200", td.ID, c)
				}
				if c := tbDo(h, http.MethodPatch, "/todos/"+td.ID, `{"completed":true}`).Code; c != http.StatusOK {
					t.Errorf("PATCH /todos/%s status = %d, want 200", td.ID, c)
				}
				if i%2 == 0 {
					if c := tbDo(h, http.MethodDelete, "/todos/"+td.ID, "").Code; c != http.StatusNoContent {
						t.Errorf("DELETE /todos/%s status = %d, want 204", td.ID, c)
					} else {
						deleted[w]++
					}
				}
				if c := tbDo(h, http.MethodGet, "/todos", "").Code; c != http.StatusOK {
					t.Errorf("GET /todos status = %d, want 200", c)
				}
			}
		}(w)
	}
	wg.Wait()

	total := workers * perWorker
	if len(ids) != total {
		t.Fatalf("collected %d ids from 201 responses, want %d", len(ids), total)
	}
	seen := make(map[string]bool, total)
	for _, id := range ids {
		if seen[id] {
			t.Errorf("id %q issued twice", id)
		}
		seen[id] = true
	}
	for n := 1; n <= total; n++ {
		if !seen[strconv.Itoa(n)] {
			t.Errorf("id %d never issued; want ids 1..%d", n, total)
		}
	}
	del := 0
	for _, d := range deleted {
		del += d
	}
	if got := tbList(t, h); len(got) != total-del {
		t.Errorf("final list length = %d, want %d", len(got), total-del)
	}
}
