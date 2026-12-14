# SDD: todo-crud-endpoints — Todo CRUD endpoints over an in-memory store

**Responsibility:** todo-crud-endpoints (Feature, domain `todo`, variant `backend`)
**Epic:** d46f661f-b5be-4272-bcf9-8f5adc408f55
**Brief:** todo-brief v1
**Scope class:** leaf
**Classification rationale (this Responsibility):** a leaf: it adds no container, no service account, no Terraform or other infrastructure, no new authentication or authorization surface, no new package outside `internal/api`, no new dependency and no deployed artifact; it adds five handlers and an in-memory store to the existing router of the one existing binary.
**Deployables:** none

## Summary for the client

**The plan in short.** The todo service gains five ways to work with to-do items over the web: add one, list them all, look one up, change its title or mark it done, and delete one. Items live only in the service's memory, so they disappear when it restarts, as the product decision asks. The work is split into two Stories built and merged together: first the in-memory list itself, then the five web endpoints with their tests. Every rule of the agreed endpoint contract (which status code, which error message, which edge case) is written down exactly so Builder can build it without asking.

**Judgment calls.**
- An update that carries no field to change (an empty update, or one whose fields are all empty values) leaves the item exactly as it was, including its "last updated" time. The product decision says both "an empty update returns the item unchanged" and "every successful update sets the last-updated time"; we read the first, more specific rule as winning for the empty case, because an item that reports a new update time after nothing changed is not unchanged.
- Field names in a request must match exactly: "Title" with a capital letter is treated as an unknown field and ignored, as the contract says unknown fields are. The Go standard tool for reading requests would otherwise accept it silently.
- A request body that is valid but is not a JSON object (for example a list) is refused as the wrong type, and a body followed by extra text is refused as malformed.
- Time stamps carry fractions of a second, so a change made within the same second as the item's creation still shows a different "last updated" time.
- Titles are trimmed of all surrounding white space (tabs and line breaks too, not only spaces), on both add and update.

**Honesty points and risks.**
- The repository readiness scan was not run, so this design relies only on what was read directly from the repository: one router, two tests, one CI check.
- Builder's own identity may bypass the required check on the main branch, so "merged with the check green" is confirmed after the merge from the check's record, not enforced at merge time.
- The service has no limit on request size; that is outside the agreed contract and nothing is deployed, so it is recorded here rather than added.

**What we checked, and what we could not.**
- Checked: the product decision and its origin idea; the existing router, its health check and its two tests; the program entry point; the CI check's four steps; that the module has no dependencies.
- Could not check: the readiness scan (not run); how the service behaves under real traffic, since nothing is deployed and no speed or volume target exists.

**Decisions this contradicts or depends on.**
- Todo CRUD endpoints and contract for the first Builder trial — owned by Jerry Yan — this design implements its endpoint contract exactly and contradicts nothing in it.

**Dependencies.**
- Ready: the Go standard library.
- In design: none.
- Not started: none.

**What happens next.** Design review checks this document; after approval Builder builds the two Stories in one pull request, which merges only with the CI check green, by 21 December 2026.

## Intent and scope

todo-api serves only `GET /health` today. This Feature delivers, verbatim from the brief: "create, list, read, update and delete for todo items over HTTP, backed by an in-memory store", as the subject of the first end-to-end Builder trial on this tenant. The behaviour is fixed by the Endpoint Contract of PDR-todo-crud-endpoint-WNE0; this SDD transcribes that contract into machine-checkable form, resolves the readings the contract leaves to the implementer (§Contract readings), and bounds the implementation. It does not reopen the contract.

**In scope:** the five endpoints `POST /todos`, `GET /todos`, `GET /todos/{id}`, `PATCH /todos/{id}`, `DELETE /todos/{id}`; a mutex-guarded in-memory store; their tests; all in `internal/api`.

**Out of scope** (PDR scope Excludes, binding): persistence or any database; authentication or per-user data; pagination, filtering or sorting; a full-replace `PUT`; shipped OpenAPI documentation (the OpenAPI text in §Endpoint contract is the design contract only, and no OpenAPI file ships); deployment; input validation beyond the Endpoint Contract (so no request-size cap, no title-length cap, no `Content-Type` check); new dependencies or packages outside `internal/api`.

**Readiness:** the brief's §3a readiness scan was NOT RUN (a named unknown). The design depends only on facts read directly from the checkout and listed in §Architecture verification; it assumes nothing a scorecard would have established.

## Governing Records Disposition

| Record ID | Disposition | Basis |
|---|---|---|
| PDR-todo-crud-endpoint-WNE0 | governs | The anchor: its Endpoint Contract, constraints and scope Excludes bind every section of this SDD; the Responsibility already carries the `GOVERNED_BY` edge. |
| CIR-todo-crud-api-1C7T | context | Origin of the PDR; its framing of the trial is inherited through the PDR, which supersedes its concept text for design purposes. |

## Endpoint contract

The Endpoint Contract of PDR-todo-crud-endpoint-WNE0 is binding and fixed. This section restates it as schemas and an OpenAPI description; the status code, error message and evaluation order of every request is pinned once, in §Request outcome table, which this section references and never restates.

### Todo representation

```json
{
  "$schema": "https://json-schema.org/draft/2020-12/schema",
  "$id": "todo-api/todo.schema.json",
  "title": "Todo",
  "type": "object",
  "additionalProperties": false,
  "required": ["id", "title", "completed", "created_at", "updated_at"],
  "properties": {
    "id":         {"type": "string", "pattern": "^[1-9][0-9]*$", "description": "server-generated, sequential, decimal, never reused"},
    "title":      {"type": "string", "minLength": 1, "description": "stored with surrounding white space removed; never empty"},
    "completed":  {"type": "boolean"},
    "created_at": {"type": "string", "format": "date-time", "description": "RFC 3339, UTC, fractional seconds kept (Go layout time.RFC3339Nano)"},
    "updated_at": {"type": "string", "format": "date-time", "description": "RFC 3339, UTC, fractional seconds kept (Go layout time.RFC3339Nano)"}
  }
}
```

Example: `{"id": "1", "title": "buy milk", "completed": false, "created_at": "2026-12-14T09:30:00.123456789Z", "updated_at": "2026-12-14T09:30:00.123456789Z"}`.

### Error body

```json
{
  "$schema": "https://json-schema.org/draft/2020-12/schema",
  "$id": "todo-api/error.schema.json",
  "title": "Error",
  "type": "object",
  "additionalProperties": false,
  "required": ["error"],
  "properties": {"error": {"type": "string", "minLength": 1}}
}
```

The message set is closed and listed in §Request outcome table.

### Request bodies

```json
{
  "$schema": "https://json-schema.org/draft/2020-12/schema",
  "$id": "todo-api/create-request.schema.json",
  "title": "CreateTodoRequest",
  "type": "object",
  "required": ["title"],
  "properties": {
    "title":     {"type": "string", "description": "non-empty after white-space trim"},
    "completed": {"type": ["boolean", "null"], "description": "absent or null means false"}
  },
  "additionalProperties": true
}
```

```json
{
  "$schema": "https://json-schema.org/draft/2020-12/schema",
  "$id": "todo-api/patch-request.schema.json",
  "title": "PatchTodoRequest",
  "type": "object",
  "properties": {
    "title":     {"type": ["string", "null"], "description": "null means absent; a string must be non-empty after white-space trim"},
    "completed": {"type": ["boolean", "null"], "description": "null means absent"}
  },
  "additionalProperties": true
}
```

`additionalProperties: true` is the contract's "unknown JSON fields are ignored". A body member named `id`, `created_at` or `updated_at` is an unknown field of the request and is ignored. Key matching is exact and case-sensitive (§Contract readings, row C-2).

### OpenAPI description (design contract; not shipped)

```yaml
openapi: 3.1.0
info: {title: todo-api todo endpoints, version: "1"}
paths:
  /todos:
    post:
      operationId: createTodo
      requestBody:
        required: true
        content: {application/json: {schema: {$ref: "#/components/schemas/CreateTodoRequest"}}}
      responses:
        "201":
          description: created
          headers:
            Location: {schema: {type: string, example: /todos/1}, description: "/todos/{id} of the created todo"}
          content: {application/json: {schema: {$ref: "#/components/schemas/Todo"}}}
        "400": {description: invalid body, content: {application/json: {schema: {$ref: "#/components/schemas/Error"}}}}
    get:
      operationId: listTodos
      responses:
        "200":
          description: every todo in creation order; [] when empty, never null
          content: {application/json: {schema: {type: array, items: {$ref: "#/components/schemas/Todo"}}}}
  /todos/{id}:
    parameters:
      - {name: id, in: path, required: true, schema: {type: string}}
    get:
      operationId: getTodo
      responses:
        "200": {description: found, content: {application/json: {schema: {$ref: "#/components/schemas/Todo"}}}}
        "404": {description: id not in store, content: {application/json: {schema: {$ref: "#/components/schemas/Error"}}}}
    patch:
      operationId: patchTodo
      requestBody:
        required: true
        content: {application/json: {schema: {$ref: "#/components/schemas/PatchTodoRequest"}}}
      responses:
        "200": {description: updated or unchanged, content: {application/json: {schema: {$ref: "#/components/schemas/Todo"}}}}
        "400": {description: invalid body (only for an id in the store), content: {application/json: {schema: {$ref: "#/components/schemas/Error"}}}}
        "404": {description: id not in store, decided before the body is read, content: {application/json: {schema: {$ref: "#/components/schemas/Error"}}}}
    delete:
      operationId: deleteTodo
      responses:
        "204": {description: deleted; empty body}
        "404": {description: id not in store, content: {application/json: {schema: {$ref: "#/components/schemas/Error"}}}}
components:
  schemas:
    Todo: {$ref: "todo-api/todo.schema.json"}
    Error: {$ref: "todo-api/error.schema.json"}
    CreateTodoRequest: {$ref: "todo-api/create-request.schema.json"}
    PatchTodoRequest: {$ref: "todo-api/patch-request.schema.json"}
```

Graph Contracts registered for this surface (owner `todo-crud-endpoints`): `contract-todo-crud-endpoints-post-todos`, `contract-todo-crud-endpoints-get-todos`, `contract-todo-crud-endpoints-get-todo`, `contract-todo-crud-endpoints-patch-todo`, `contract-todo-crud-endpoints-delete-todo`.

### Response conventions

- Every JSON response (success and todo-handler error) is written through the existing `internal/api/router.go#writeJSON`: header `Content-Type: application/json`, the status, then the JSON value followed by the encoder's newline. Tests decode the body; they never compare raw bytes, except to assert that the empty list body begins with `[` (never `null`).
- `201` carries `Location: /todos/{id}` (a path, no scheme or host).
- `204` carries no body and no `Content-Type`.
- The request `Content-Type` header is not inspected.

## Request outcome table

This table is the single home of every status code, error message and evaluation order. Rows of one route are evaluated top to bottom and the first matching row decides. "Trim" means Go `strings.TrimSpace`. "Present" means the key exists in the body object with a non-null value.

| Row | Route | Condition | Status | Body | Notes |
|---|---|---|---|---|---|
| P1 | `POST /todos` | body is not exactly one valid JSON value (zero bytes, syntax error, or non-white-space text after the value) | 400 | `{"error": "invalid JSON body"}` | |
| P2 | `POST /todos` | body is valid JSON but not an object (array, string, number, boolean, `null`) | 400 | `{"error": "request body must be a JSON object"}` | |
| P3 | `POST /todos` | `title` absent or `null` | 400 | `{"error": "title is required"}` | |
| P4 | `POST /todos` | `title` present and not a JSON string | 400 | `{"error": "title must be a string"}` | |
| P5 | `POST /todos` | trimmed `title` is empty | 400 | `{"error": "title must not be empty"}` | |
| P6 | `POST /todos` | `completed` present and not a JSON boolean | 400 | `{"error": "completed must be a boolean"}` | |
| P7 | `POST /todos` | otherwise | 201 | the new Todo | `Location: /todos/{id}`; title stored trimmed; `completed` false unless present; `created_at` = `updated_at` = clock now |
| L1 | `GET /todos` | always | 200 | JSON array of every Todo in creation order; `[]` when empty | |
| G1 | `GET /todos/{id}` | `{id}` is not a key of the store (exact string match) | 404 | `{"error": "todo not found"}` | `"01"`, `"abc"`, `"0"` are never keys |
| G2 | `GET /todos/{id}` | otherwise | 200 | the Todo | |
| U1 | `PATCH /todos/{id}` | `{id}` is not a key of the store | 404 | `{"error": "todo not found"}` | decided before the body is read; the body is never validated |
| U2 | `PATCH /todos/{id}` | body is not exactly one valid JSON value | 400 | `{"error": "invalid JSON body"}` | |
| U3 | `PATCH /todos/{id}` | body is valid JSON but not an object | 400 | `{"error": "request body must be a JSON object"}` | |
| U4 | `PATCH /todos/{id}` | `title` present and not a JSON string | 400 | `{"error": "title must be a string"}` | |
| U5 | `PATCH /todos/{id}` | `title` present and trimmed `title` is empty | 400 | `{"error": "title must not be empty"}` | |
| U6 | `PATCH /todos/{id}` | `completed` present and not a JSON boolean | 400 | `{"error": "completed must be a boolean"}` | |
| U7 | `PATCH /todos/{id}` | the todo was deleted after U1 passed and before the update applied | 404 | `{"error": "todo not found"}` | concurrent DELETE won |
| U8 | `PATCH /todos/{id}` | neither `title` nor `completed` present | 200 | the Todo, byte-for-byte unchanged | `updated_at` not changed (§Contract readings, row C-1) |
| U9 | `PATCH /todos/{id}` | otherwise | 200 | the updated Todo | present fields applied (title trimmed); `updated_at` = clock now, even when the values equal the old ones |
| D1 | `DELETE /todos/{id}` | `{id}` is not a key of the store | 404 | `{"error": "todo not found"}` | a repeat DELETE lands here |
| D2 | `DELETE /todos/{id}` | otherwise | 204 | empty | the id is never issued again |
| R1 | any | path matches no registered pattern (`/nope`, `/todos/`, `/todos/1/x`) | 404 | ServeMux plain text `404 page not found` | router-generated; untouched |
| R2 | any | path matches a pattern but not its method (`PUT /todos`, `POST /todos/1`) | 405 | ServeMux plain text with `Allow` header | router-generated; untouched |

`HEAD` requests on the `GET` patterns are answered by net/http's GET matching with no body; this Feature adds nothing for them.

### PATCH and POST evaluation (pseudocode)

```
handlePatch(w, r):
    id := r.PathValue("id")
    if not store.exists(id):                       # store lock taken and released inside
        writeError(w, 404, "todo not found")       # row U1: body never read
        return
    obj, err := decodeObject(r.Body)               # no store lock held while reading
    if err == errSyntax:  writeError(w, 400, "invalid JSON body"); return              # U2
    if err == errNotObj:  writeError(w, 400, "request body must be a JSON object"); return  # U3
    patch := {}
    if obj has key "title" and obj["title"] != null:
        if obj["title"] is not a string: writeError(w, 400, "title must be a string"); return     # U4
        t := TrimSpace(obj["title"])
        if t == "": writeError(w, 400, "title must not be empty"); return                     # U5
        patch.title = t
    if obj has key "completed" and obj["completed"] != null:
        if obj["completed"] is not a boolean: writeError(w, 400, "completed must be a boolean"); return  # U6
        patch.completed = obj["completed"]
    todo, ok := store.update(id, patch)            # lock taken; re-checks existence; sets updated_at only if patch non-empty
    if not ok: writeError(w, 404, "todo not found"); return                               # U7
    writeJSON(w, 200, todo)                        # U8 / U9

handleCreate(w, r):
    obj, err := decodeObject(r.Body)
    if err == errSyntax:  writeError(w, 400, "invalid JSON body"); return              # P1
    if err == errNotObj:  writeError(w, 400, "request body must be a JSON object"); return  # P2
    if obj lacks "title" or obj["title"] == null: writeError(w, 400, "title is required"); return  # P3
    if obj["title"] is not a string: writeError(w, 400, "title must be a string"); return          # P4
    t := TrimSpace(obj["title"])
    if t == "": writeError(w, 400, "title must not be empty"); return                              # P5
    completed := false
    if obj has key "completed" and obj["completed"] != null:
        if obj["completed"] is not a boolean: writeError(w, 400, "completed must be a boolean"); return  # P6
        completed = obj["completed"]
    todo := store.create(t, completed)
    w.Header().Set("Location", "/todos/" + todo.id)
    writeJSON(w, 201, todo)                        # P7

decodeObject(body):
    bytes := readAll(body)
    if bytes is not exactly one JSON value (white space allowed around it): return errSyntax
    if that value is not an object: return errNotObj
    return map of key -> raw value, exact (case-sensitive) keys; for a repeated key the last occurrence wins
```

The pseudocode fixes order and outcomes; its helper names and shapes are delegated (§Delegated decisions).

## Contract readings

The PDR fixes the contract; these rows record how this design reads the points it leaves to the implementer. Each is resolved here because it changes an observable response.

| Row | Contract text | Reading | Why |
|---|---|---|---|
| C-1 | "An empty body `{}` returns 200 with the todo unchanged" and "`updated_at` is set on every successful PATCH" | A PATCH with at least one present field sets `updated_at`, even if the values equal the current ones; a PATCH with no present field (`{}`, all-null, or unknown fields only) changes nothing, `updated_at` included | The empty-body rule is the specific case; an unchanged todo whose `updated_at` moved is not unchanged |
| C-2 | "Unknown JSON fields are ignored" | Keys match exactly and case-sensitively; `"Title"` is an unknown field and is ignored | Go `encoding/json` struct decoding matches keys case-insensitively, which would make `"Title"` a known field |
| C-3 | "Malformed JSON returns 400" | Zero bytes, a syntax error, or trailing non-white-space after the value is malformed (P1, U2); a non-object value is the wrong JSON type for the body (P2, U3) | A `null` or `[]` body is not a request object; treating it as `{}` would turn a client mistake into a silent 200 |
| C-4 | "non-empty after trimming spaces", "stored trimmed" | Trim is `strings.TrimSpace` (all Unicode white space); PATCH stores the trimmed title as POST does | One trim rule for both writes; a title of tabs is empty |
| C-5 | "`created_at`/`updated_at`: RFC3339" | UTC, Go layout `time.RFC3339Nano` (the default `time.Time` JSON encoding of a UTC value); valid RFC 3339 | Second precision would make a same-second PATCH indistinguishable from no PATCH |
| C-6 | "Any id not in the store, numeric or not, returns 404" | Lookup is an exact string match on the path segment; no numeric parse | `"01"` and `"1"` are different strings; only issued ids are keys |
| C-7 | For a POST, `completed` given with a wrong type | 400 (P6), as PATCH does | The PDR states the wrong-type rule for PATCH; POST takes the same rule so one decoder serves both |

## Data model

No schema change: there is no database, no DDL and no new table. State is an in-memory store owned by one router value and lost on restart (PDR scope). The store's Go surface is a cross-Story seam and is pinned here:

```go
// internal/api/store.go (Story 1). Unexported; package api.
type todo struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Completed bool      `json:"completed"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// todoPatch: a nil field is absent. An all-nil patch changes nothing.
type todoPatch struct {
	Title     *string
	Completed *bool
}

func newStore(now func() time.Time) *store
func (s *store) create(title string, completed bool) todo
func (s *store) list() []todo                       // creation order; non-nil, len 0 when empty
func (s *store) get(id string) (todo, bool)
func (s *store) update(id string, p todoPatch) (todo, bool) // false when id absent
func (s *store) delete(id string) bool              // false when id absent
```

Store semantics (binding on Story 1, relied on by Story 2):

- `now` is called once per `create` and once per non-empty `update`; its value is stored converted to UTC. Production passes `time.Now`.
- `create` issues the next id: the decimal rendering of a counter that starts at 1 and increases by 1 on every `create`, never decreases and is never reset; `created_at` and `updated_at` are equal.
- `update` with an all-nil patch returns the current value unchanged and does not call `now`.
- The store does no validation and no trimming; the handlers pass only validated, trimmed titles.
- Every method returns copies; no caller can mutate store state through a returned value.

## Invariants

- **I-1 Ids.** Ids are `"1"`, `"2"`, … in creation order; an id once issued is never issued again, whatever is deleted.
- **I-2 List.** `GET /todos` returns todos in creation order (ascending id); the empty store serializes as `[]`, never `null`.
- **I-3 Synchronization.** Every read and write of store state happens under the store's single mutex; `go test -race ./...` reports zero races.
- **I-4 Lock scope.** The store lock is never held while reading a request body or writing a response.
- **I-5 Errors.** Every error a todo handler writes is `application/json` with the Error body of §Endpoint contract and a message from §Request outcome table; rows R1 and R2 stay ServeMux plain text.
- **I-6 Timestamps.** `created_at` never changes after create; at create `updated_at` equals `created_at`; `updated_at` changes only per row U9.
- **I-7 Titles.** Every stored title is trimmed and non-empty.
- **I-8 Existing surface.** `func NewRouter() http.Handler` keeps its signature; `GET /health` keeps its behaviour; `TestHealthReturnsOK` and `TestUnknownRouteReturns404` pass unmodified; each `NewRouter()` call owns a new, empty store.
- **I-9 Dependencies.** Only the Go standard library is imported; `go.mod` gains no `require`; no package is added outside `internal/api`.

## Error taxonomy

| Class | Surfaces as | Rows |
|---|---|---|
| Client body error (malformed, wrong type, empty title) | 400 + Error body | P1–P6, U2–U6 |
| Unknown id | 404 + Error body | G1, U1, U7, D1 |
| Unrouted path or method | ServeMux plain-text 404 / 405 | R1, R2 |
| Response encode failure after the header is sent | discarded, as `internal/api/router.go#writeJSON` does today; no status change is possible | — |
| Store failure | none exists: in-memory operations cannot fail, so no handler writes 500 | — |

## Implementation constraints

- Handlers register on the existing `http.ServeMux` in `internal/api/router.go#NewRouter` with Go 1.22+ method-and-path patterns: `POST /todos`, `GET /todos`, `GET /todos/{id}`, `PATCH /todos/{id}`, `DELETE /todos/{id}`; the path id is read with `r.PathValue("id")`. The existing `GET /health` registration stays.
- `NewRouter` creates the store, so each router (and each test) starts empty. Tests that need a controlled clock reach the same handlers through an unexported constructor that `NewRouter` delegates to; `NewRouter` itself passes `time.Now`.
- Responses go through `internal/api/router.go#writeJSON`; its signature and behaviour do not change.
- Body decoding uses `encoding/json` only and meets rows C-2 and C-3 (exact keys, null as absent, wrong type detected per field, one JSON value per body).
- Code placement: store in `internal/api/store.go`, handlers in `internal/api/todos.go`, registration in `internal/api/router.go`; tests beside them. No other package, file outside `internal/api`, or `go.mod` change. The repository carries no `buildguard/testdata/package_budget.tsv`, so no package is frozen.
- gofmt-clean, `go vet`-clean; Go 1.24 per `go.mod`.

## Stories

| # | Story | Delivers | owns_files | Depends on | Story criteria |
|---|---|---|---|---|---|
| 1 | In-memory todo store | The store type of §Data model with its unit tests | `internal/api/store.go`, `internal/api/store_test.go` | — | ST-1, ST-2 |
| 2 | Todo web endpoints and their tests | The five handlers, their registration in the router, and the handler, router and module tests | `internal/api/todos.go`, `internal/api/todos_test.go`, `internal/api/module_test.go`, `internal/api/router.go` | 1 | ST-3, ST-4, ST-5 |

Both Stories build in one lane and merge in one pull request (PDR: one Feature, one pull request); the dependency is build order only. `internal/api/router_test.go` is read, never edited.

Story criteria (the WorkPackage `acceptance_criteria` lines; scenarios in §Acceptance criteria):

- **ST-1** (Story 1): the store issues ids "1", "2", "3" in creation order, never re-issues an id after `delete`, lists todos in creation order as a non-nil slice, and an all-nil `update` returns the todo with `updated_at` unchanged.
- **ST-2** (Story 1): 50 goroutines each calling `create` 20 times, interleaved with `list`, `get`, `update` and `delete`, finish under `go test -race` with zero races and 1000 distinct ids.
- **ST-3** (Story 2): `POST /todos`, `GET /todos` and `GET /todos/{id}` return the statuses, bodies and headers of rows P1–P7, L1, G1 and G2 of the request outcome table.
- **ST-4** (Story 2): `PATCH /todos/{id}` and `DELETE /todos/{id}` return the statuses and bodies of rows U1–U9, D1 and D2, with an unknown id answered 404 before any body check.
- **ST-5** (Story 2): an unrouted path and a wrong method still get ServeMux plain-text 404 and 405, the two existing router tests pass unmodified, and the module imports only the standard library.

Coverage the Phase 5 cover step records (Story criterion discharges Feature criterion):

| Feature criterion | Discharged by |
|---|---|
| fc-089ed27aeddb | ST-3 |
| fc-a1acaeb7f25f | ST-1, ST-3 |
| fc-0b44a5cc5239 | ST-3 |
| fc-f1239a3c5408 | ST-1, ST-4 |
| fc-35a46d6ae709 | ST-1, ST-4 |
| fc-4de53ee3d606 | ST-2, ST-3, ST-4, ST-5 |
| fc-8e8ed9eef694 | ST-5 |

## Acceptance criteria

Feature criteria are referenced by id and their statements are not restated. Scenario wording uses the rows of §Request outcome table.

### fc-089ed27aeddb

- S1 (negative: false): given an empty router, when a client sends `POST /todos` with `{"title": "  buy milk  "}`, then the response is 201 with `Location: /todos/1` and a Todo body whose `id` is `"1"`, `title` is `"buy milk"`, `completed` is false and `created_at` equals `updated_at`.
- S2 (negative: false): given an empty router, when a client sends `POST /todos` with `{"title": "a", "completed": true, "id": "99"}`, then the response is 201 with `id` `"1"` and `completed` true.
- S3 (negative: true): given an empty router, when a client sends `POST /todos` with `{"title": "   "}`, then the handler responds 400 with `{"error": "title must not be empty"}`.
- S4 (negative: true): given an empty router, when a client sends `POST /todos` with `{}`, then the handler responds 400 with `{"error": "title is required"}`.

### fc-a1acaeb7f25f

- S1 (negative: false): given an empty router, when a client sends `GET /todos`, then the response is 200 and the body text begins with `[` and decodes to an array of length 0.
- S2 (negative: false): given todos "1", "2", "3" created in that order and "2" deleted, when a client sends `GET /todos`, then the body is an array whose ids are `["1", "3"]` in that order.
- S3 (negative: true): given a build whose list path serializes a nil slice, when a client sends `GET /todos` to an empty router, then the response body is `null` and `TestListTodos` fails the run.

### fc-0b44a5cc5239

- S1 (negative: false): given todo "1" exists, when a client sends `GET /todos/1`, then the response is 200 with the same Todo the create returned.
- S2 (negative: true): given todo "1" exists, when a client sends `GET /todos/01`, then the handler responds 404 with `{"error": "todo not found"}`.
- S3 (negative: true): given an empty router, when a client sends `GET /todos/abc`, then the handler responds 404 with `{"error": "todo not found"}`.

### fc-f1239a3c5408

- S1 (negative: false): given todo "1" with title "a", completed false and the test clock advanced after create, when a client sends `PATCH /todos/1` with `{"completed": true, "title": null}`, then the response is 200 with title "a", completed true and `updated_at` equal to the advanced clock value.
- S2 (negative: false): given todo "1" and the test clock advanced after create, when a client sends `PATCH /todos/1` with `{}`, then the response is 200 with a body equal to the Todo before the request, `updated_at` included.
- S3 (negative: true): given todo "1", when a client sends `PATCH /todos/1` with `{"completed": "yes"}`, then the handler responds 400 with `{"error": "completed must be a boolean"}`.
- S4 (negative: true): given an empty router, when a client sends `PATCH /todos/7` with the malformed body `{"title":`, then the handler responds 404 with `{"error": "todo not found"}`.

### fc-35a46d6ae709

- S1 (negative: false): given todo "1", when a client sends `DELETE /todos/1`, then the response is 204 with an empty body and a following `GET /todos/1` returns 404.
- S2 (negative: false): given todos "1" and "2" created and "2" deleted, when a client sends `POST /todos` with `{"title": "c"}`, then the new todo's id is `"3"`.
- S3 (negative: true): given todo "1" already deleted, when a client sends `DELETE /todos/1` again, then the handler responds 404 with `{"error": "todo not found"}`.

### fc-4de53ee3d606

- S1 (negative: false): given the Story 1 and Story 2 tests in `internal/api`, when `go test -race ./...` runs, then it exits 0 with the planned success, 400 and 404 tests of every endpoint passing.
- S2 (negative: false): given the changed router, when `TestHealthReturnsOK` and `TestUnknownRouteReturns404` run unmodified, then both pass.
- S3 (negative: true): given a store method that touched state outside the mutex, when `go test -race ./...` runs the concurrent tests, then the race detector reports a data race and the run fails.

### fc-8e8ed9eef694

- S1 (negative: false): given the Feature's pull request, when it merges to main, then the Go Gate check run on its head commit has conclusion success and the merge is performed by Builder's identity.
- S2 (negative: false): given the merged tree, when the module test reads `go.mod` and every non-test `.go` file in `internal/api`, then `go.mod` has no `require` directive and every import path is a standard-library path.
- S3 (negative: true): given a change that adds a non-standard-library import in `internal/api`, when the module test runs, then it reports the offending import path and fails.

### ST-1

- S1 (negative: false): given `newStore` with a fixed clock, when `create` is called three times, then the ids are "1", "2", "3" and `list` returns them in that order.
- S2 (negative: false): given a new store, when `list` is called, then it returns a non-nil slice of length 0.
- S3 (negative: true): given todo "2" deleted from the store, when `get("2")` and `delete("2")` are called, then both report not found (false).

### ST-2

- S1 (negative: false): given one store and 50 goroutines each calling `create` 20 times while others call `list`, `get`, `update` and `delete`, when all goroutines finish, then 1000 distinct ids were issued and the highest is "1000".
- S2 (negative: true): given the same workload, when it runs under `go test -race`, then any unsynchronized access makes the race detector report a data race and fail the run.

### ST-3

- S1 (negative: false): given an empty router, when a client sends `POST /todos` with `{"title": "x"}` and then `GET /todos/1`, then the responses are 201 with `Location: /todos/1` and 200 with an equal Todo.
- S2 (negative: true): given an empty router, when a client sends `POST /todos` with the body `[]`, then the handler responds 400 with `{"error": "request body must be a JSON object"}`.
- S3 (negative: true): given a router holding no todos, when a client sends `POST /todos` whose only key is the capitalised `{"Title": "x"}`, then the create handler answers 400 with `{"error": "title is required"}`, because that key is unknown.

### ST-4

- S1 (negative: false): given todo "1" with title "a", when a client sends `PATCH /todos/1` with `{"title": "  b  "}`, then the response is 200 with title "b".
- S2 (negative: true): given todo "1", when a client sends `PATCH /todos/1` with `{"title": " "}`, then the handler responds 400 with `{"error": "title must not be empty"}`.
- S3 (negative: true): given a store that never issued id "5", when `DELETE /todos/5` arrives, then the delete handler answers 404 with `{"error": "todo not found"}`.

### ST-5

- S1 (negative: false): given the changed router, when a client sends `GET /nope`, then the response is 404 with a non-JSON plain-text body.
- S2 (negative: true): given the changed router, when a client sends `PUT /todos`, then ServeMux responds 405 with an `Allow` header and a plain-text body.
- S3 (negative: false): given the merged tree, when the module test runs, then every import in `internal/api` is a standard-library path or the module's own path.

## Test plan

```test-plan
# test-plan:v1
tests:
  - id: internal/api#TestStoreCreateAssignsSequentialIDs
    layer: unit
    scope: feature
    verifies: [ST-1, fc-a1acaeb7f25f]
    asserts: "three creates on a new store yield ids 1, 2, 3 with created_at equal to updated_at, and list returns them in creation order as a non-nil slice"
  - id: internal/api#TestStoreDeletedIDsAreNeverReused
    layer: unit
    scope: feature
    verifies: [ST-1, fc-35a46d6ae709]
    asserts: "after deleting the highest id the next create issues the following number, and get and delete report false for the deleted id"
  - id: internal/api#TestStoreUpdateTimestamps
    layer: unit
    scope: feature
    verifies: [ST-1, fc-f1239a3c5408]
    asserts: "with an advancing fake clock a non-empty patch sets updated_at to the clock value and keeps created_at, and an all-nil patch leaves updated_at unchanged"
  - id: internal/api#TestStoreConcurrentAccess
    layer: unit
    scope: feature
    verifies: [ST-2, fc-4de53ee3d606]
    asserts: "50 goroutines each creating 20 todos, interleaved with list, get, update and delete, produce 1000 distinct ids with no race reported under go test -race"
  - id: internal/api#TestCreateTodo
    layer: component
    scope: feature
    verifies: [ST-3, fc-089ed27aeddb, fc-4de53ee3d606]
    asserts: "POST /todos through NewRouter returns 201, Location /todos/{id}, a trimmed title, completed defaulting to false or taken from the body, and ignores client-sent id"
  - id: internal/api#TestCreateTodoRejectsInvalidBodies
    layer: component
    scope: feature
    verifies: [ST-3, fc-089ed27aeddb, fc-4de53ee3d606]
    asserts: "each body of rows P1 to P6 (empty, malformed, trailing text, non-object, missing, null, non-string, blank title, Title key, non-boolean completed) returns 400 with the pinned JSON error message"
  - id: internal/api#TestListTodos
    layer: component
    scope: feature
    verifies: [ST-3, fc-a1acaeb7f25f, fc-4de53ee3d606]
    asserts: "GET /todos on an empty router returns 200 with a body starting with [ and, after creates and a delete, returns the remaining todos in creation order"
  - id: internal/api#TestGetTodo
    layer: component
    scope: feature
    verifies: [ST-3, fc-0b44a5cc5239, fc-4de53ee3d606]
    asserts: "GET /todos/{id} returns 200 with the created todo and 404 with the todo-not-found JSON error for ids 01, abc, 0 and a deleted id"
  - id: internal/api#TestPatchTodo
    layer: component
    scope: feature
    verifies: [ST-4, fc-f1239a3c5408, fc-4de53ee3d606]
    asserts: "PATCH applies title and completed independently, treats null as absent, trims the title, sets updated_at from the test clock, and returns the todo unchanged for an empty or unknown-fields-only body"
  - id: internal/api#TestPatchTodoRejectsInvalidBodies
    layer: component
    scope: feature
    verifies: [ST-4, fc-f1239a3c5408, fc-4de53ee3d606]
    asserts: "each body of rows U2 to U6 sent to an existing id returns 400 with the pinned JSON error message and leaves the stored todo unchanged"
  - id: internal/api#TestPatchUnknownIDReturns404BeforeValidation
    layer: component
    scope: feature
    verifies: [ST-4, fc-f1239a3c5408, fc-4de53ee3d606]
    asserts: "PATCH on an unknown id returns 404 todo not found for a valid body, a malformed body and a wrong-type body alike"
  - id: internal/api#TestDeleteTodo
    layer: component
    scope: feature
    verifies: [ST-4, fc-35a46d6ae709, fc-4de53ee3d606]
    asserts: "DELETE returns 204 with an empty body, a repeat returns 404 with the JSON error, and the next create issues a fresh id"
  - id: internal/api#TestRouterFallbacksStayPlainText
    layer: component
    scope: feature
    verifies: [ST-5, fc-4de53ee3d606]
    asserts: "GET /todos/ and GET /todos/1/x return the ServeMux plain-text 404 and PUT /todos returns 405 with an Allow header, none with a JSON content type"
  - id: internal/api#TestConcurrentRequests
    layer: component
    scope: feature
    verifies: [ST-3, ST-4, fc-4de53ee3d606]
    asserts: "parallel POST, GET, PATCH and DELETE requests through one router finish under go test -race with distinct ids for every 201"
  - id: internal/api#TestHealthReturnsOK
    layer: component
    scope: feature
    verifies: [ST-5, fc-4de53ee3d606]
    asserts: "the existing health test, unmodified, still gets 200 and status ok from GET /health on the changed router"
  - id: internal/api#TestUnknownRouteReturns404
    layer: component
    scope: feature
    verifies: [ST-5, fc-4de53ee3d606]
    asserts: "the existing unknown-route test, unmodified, still gets the router's 404 for GET /nope on the changed router"
  - id: internal/api#TestModuleUsesStandardLibraryOnly
    layer: contract
    scope: feature
    verifies: [ST-5, fc-8e8ed9eef694]
    asserts: "go.mod carries no require directive and every import of every non-test Go file in internal/api is a standard-library path or the module's own path"
  - id: obs/todo-crud-endpoints/go-gate-green-at-merge
    kind: observation
    scope: feature
    verifies: [fc-8e8ed9eef694, fc-4de53ee3d606]
    asserts: "the Feature's pull request merged to main by Builder's identity with the Go Gate check concluded success on its head commit"
    producer: verifier
    evidence: "the forge check-run record named Go Gate with conclusion success on the merged pull request's head commit, and the pull request's merged-by identity"
```

`TestHealthReturnsOK` and `TestUnknownRouteReturns404` already exist and are planned here as regression rows; no lane edits them. The "existing tests unmodified" part of I-8 is a diff check, not a row: the build lane confirms at Phase G with `git diff` against the merge base that `internal/api/router_test.go` is unchanged.

## Operational design

NONE - NO RUNTIME SURFACE: this Feature deploys nothing (deployment is excluded by PDR-todo-crud-endpoint-WNE0), so there is no running environment, log sink, metric or health endpoint for a watcher to read; its only evidence is the pull request's Go Gate run, which the test plan's observation row reads from the forge check-run record.

## Deployment and environment configuration

- **Deployment:** none. No container image, manifest, pipeline or infrastructure changes; `.github/workflows/ci.yml` is not touched. The `**Deployables:** none` header records this.
- **Environment configuration:** unchanged. `main.go` still reads `PORT` (default `8080`); no new variable or flag.
- **Seed data:** none; every process starts with an empty store.
- **Human-in-the-loop surface:** none in the product. The trial's approval points are process acts of the PDR's Acceptance Conditions, not part of this Feature's code.

## Cross-Feature seams

Single-Feature Epic: this Feature owns and consumes no cross-Feature hand-off.

```seam-claims
# seam-claims:v1
# no cross-Feature seam
```

NONE - NO CROSS-RESP OWNER BINDING

The one cross-Story seam (Story 1's store surface used by Story 2) is pinned in §Data model.

## Sibling-Bound Wire Shapes

NONE - NO SHARED WIRE

## Register bindings

<!-- register-bindings:v1 -->

NONE - NO REGISTER BINDINGS

## Delegated decisions

- Mutex kind (`sync.Mutex` or `sync.RWMutex`) — bounded by I-3 and I-4 and a zero-race `go test -race` run.
- Store internals (map plus order slice, slice plus index, or other) — bounded by I-1, I-2 and the §Data model semantics; `list` may cost time linear in the store size.
- Counter type — bounded by I-1: decimal rendering without leading zeros starting at "1".
- Body decoding technique (`map[string]json.RawMessage`, `json.Decoder` with `Token`, or other) — bounded by rows C-2 and C-3 and the evaluation order of the PATCH and POST pseudocode.
- Error-writing helper name and shape — bounded by I-5; it calls `writeJSON` and adds no header beyond it.
- How "exists" is checked before reading the PATCH body (`get` or a dedicated method) — bounded by row U1 and I-4; it adds no exported symbol.
- The unexported clock-injecting router constructor's name and signature — bounded by I-8: `NewRouter()` keeps its signature and passes `time.Now`.
- Handler decomposition (one handler per route, or shared helpers) and private naming — bounded by §Request outcome table; no exported symbol is added to package `api`.
- Test file split within each Story's `owns_files`, table-driven or not, subtest names — bounded by the test-plan ids, which name the top-level test functions exactly.
- Fake clock design for tests — bounded by: deterministic values, advancing only when the test advances it.
- Field order of the Todo JSON object — bounded by the Todo schema; the struct field order of §Data model is the expected order and tests never depend on it.

## Assumptions and risks

- **Readiness not scanned.** Facts come from direct reads (§Architecture verification); a readiness gap in the checkout (for example a missing toolchain on the runner) would surface at build, not here.
- **Merge check bypass.** Builder's GitHub identity may bypass the required Go Gate check on main (brief); the observation row reads the check-run conclusion after merge, so a bypassed red merge is detected, not prevented.
- **Unbounded request body.** No size cap exists, by the PDR's "no validation beyond the contract" and "no deployment"; a body is read in full into memory.
- **C-1 reading.** If the PDR owner reads "every successful PATCH" as including `{}`, rows U8 and C-1 change and one scenario of fc-f1239a3c5408 flips; the change is local to the store's all-nil rule.

## Architecture verification

| Item | Read | Finding | Consequence for the design |
|---|---|---|---|
| Interface: `internal/api/router.go#NewRouter` | full source | `func NewRouter() http.Handler`; builds `http.NewServeMux()`, registers `GET /health` only | five patterns are added to this mux; signature kept (I-8) |
| Interface: `internal/api/router.go#writeJSON` | full source | sets `Content-Type: application/json`, writes status, encodes with `json.NewEncoder`, discards the encode error | all JSON responses reuse it unchanged |
| Interface: `internal/api/router.go#health` | full source | writes `{"status": "ok"}` via `writeJSON` | untouched |
| Callers of `NewRouter` | graft `trace_calls` plus direct read of `main.go` | `main.go#main` (as `api.NewRouter()` handler of `http.Server`), `internal/api/router_test.go#TestHealthReturnsOK`, `internal/api/router_test.go#TestUnknownRouteReturns404` | no caller passes arguments; signature must stay; per-call empty store matches test isolation |
| Callers of `writeJSON` | graft `trace_calls` | `internal/api/router.go#health` only | adding callers is safe; no behaviour change |
| Config wiring | `main.go` | `PORT` env (default `8080`), `ReadHeaderTimeout` set on the server, no other config | no new configuration |
| CI | `.github/workflows/ci.yml` | one job named Go Gate: `gofmt -l`, `go vet ./...`, `go test -race ./...`, `go build ./...` on `go-version-file: go.mod` | tests run with `-race`, which I-3 relies on; CI file not changed |
| Dependency compatibility | `go.mod` | module `github.com/jerryyanmj/todo-api`, `go 1.24`, no `require` | Go 1.22+ method/path patterns and `Request.PathValue` are available; stdlib only (I-9) |
| Package budget | checkout listing | no `buildguard/testdata/package_budget.tsv` | no frozen package; code goes in `internal/api` per PDR |
| Existing Contracts | graph `query_contract` on the five ids | all absent before this design | five Contracts registered (§Endpoint contract) |

## Converge ledger

<!-- arc-ledger:v1 -->
| Round | Attempt key | Started (UTC) | SDD bytes before | SDD bytes after | Findings closed | Findings opened |
|---|---|---|---|---|---|---|
