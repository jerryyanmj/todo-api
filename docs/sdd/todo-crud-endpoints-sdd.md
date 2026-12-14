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
- Every successful update sets the item's "last updated" time, including an update that carries no field to change (an empty update, or one whose fields are all empty values or unknown). Such an update leaves the title and done flag as they were; that is what we read "an empty update returns the item unchanged" to mean. The product decision says both that and "every successful update sets the last-updated time"; this reading honours the second rule literally. The alternative is that an empty update leaves the "last updated" time alone too; the owner can switch to it by changing one row of the design (row C-1), and the rows that cite it follow.
- Adding an item with a done flag that is not true or false (for example the text "yes") is refused, as the product decision states for updates.
- The design fixes the exact wording of every error message, which the product decision left open, so tests can check them.
- When a request has several wrong-type fields, the error names the first of them in the request.
- A request body that is valid but is not a JSON object (for example a list) is refused as the wrong type, and a body followed by extra text is refused as malformed.
- Time stamps carry fractions of a second, so a change made within the same second as the item's creation still shows a different "last updated" time.
- Titles are trimmed of all surrounding white space (tabs and line breaks too, not only spaces), on both add and update.

**Honesty points and risks.**
- The repository readiness scan was not run, so this design relies only on what was read directly from the repository: one router, two tests, one CI check.
- Builder's own identity is allowed to bypass the required check on the main branch, so the merge rule is checked from records, not enforced by the repository: before the merge, the independent verifier reads that the CI check passed on the pull request's final commit; after the merge, the Epic's integration check, which runs once the Epic's Features have landed on main, records from the repository's merged pull-request record (and the platform's close-out record of the merge) that Builder merged it, and the acceptance stage reads that record.
- The Epic's exit goal (the endpoints behave as agreed and merge with the check green, with no human intervention) is traced as follows: the behaviour and merge parts through this Feature's seven criteria; the no-human-intervention part through the record of intervention Findings that the product decision's owner, jerry.yan@accenture.com, keeps. No Story can discharge that part.
- The service has no limit on request size; that is outside the agreed contract and nothing is deployed, so it is recorded here rather than added.

**What we checked, and what we could not.**
- Checked: the product decision and its origin idea; the existing router, its health check and its two tests; the program entry point; the CI check's four steps; that the module has no dependencies.
- Could not check: the readiness scan (not run); how the service behaves under real traffic, since nothing is deployed and no speed or volume target exists.

**Decisions this contradicts or depends on.**
- Todo CRUD endpoints and contract for the first Builder trial — owned by Jerry Yan — this design implements its endpoint contract, but two of its sentences about an update with an empty body `{}` ("returns the item unchanged" and "last updated is set on every successful update") pull against each other; the design reads "unchanged" as title and done-flag unchanged and still sets the last-updated time, and the owner may choose the other reading (contract reading C-1).

**Dependencies.**
- Ready: the Go standard library.
- In design: none.
- Not started: none.

**What happens next.** Design review checks this document; after approval Builder builds the two Stories in one pull request, expected to merge with the CI check green by 21 December 2026; the check result and the merge are confirmed from their records as described above.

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

`additionalProperties: true` is the contract's "unknown JSON fields are ignored". A body member named `id`, `created_at` or `updated_at` is an unknown field of the request and is ignored. Key matching follows `encoding/json` struct decoding (§Contract readings, row C-2).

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

This table is the single home of every status code, error message and evaluation order. Rows of one route are evaluated top to bottom and the first matching row decides. "Trim" means Go `strings.TrimSpace`. "Present" means the body object holds a member that `encoding/json` matches to the field (row C-2) with a non-null value. "First wrong-typed member" is the known member (`title` or `completed`) that, in body order, first holds a non-null value of the wrong JSON type; it is the member named by the `*json.UnmarshalTypeError` that `json.Unmarshal` returns when decoding the object into the request struct, which reports the earliest such error.

| Row | Route | Condition | Status | Body | Notes |
|---|---|---|---|---|---|
| P1 | `POST /todos` | body is not exactly one valid JSON value (zero bytes, syntax error, or non-white-space text after the value) | 400 | `{"error": "invalid JSON body"}` | |
| P2 | `POST /todos` | body is valid JSON but not an object (array, string, number, boolean, `null`) | 400 | `{"error": "request body must be a JSON object"}` | |
| P3 | `POST /todos` | the first wrong-typed member is `title` (not a JSON string) | 400 | `{"error": "title must be a string"}` | |
| P4 | `POST /todos` | the first wrong-typed member is `completed` (not a JSON boolean) | 400 | `{"error": "completed must be a boolean"}` | row C-7 |
| P5 | `POST /todos` | `title` absent or `null` | 400 | `{"error": "title is required"}` | |
| P6 | `POST /todos` | trimmed `title` is empty | 400 | `{"error": "title must not be empty"}` | |
| P7 | `POST /todos` | otherwise | 201 | the new Todo | `Location: /todos/{id}`; title stored trimmed; `completed` false unless present; `created_at` = `updated_at` = clock now |
| L1 | `GET /todos` | always | 200 | JSON array of every Todo in creation order; `[]` when empty | |
| G1 | `GET /todos/{id}` | `{id}` is not a key of the store (exact string match) | 404 | `{"error": "todo not found"}` | `"01"`, `"abc"`, `"0"` are never keys |
| G2 | `GET /todos/{id}` | otherwise | 200 | the Todo | |
| U1 | `PATCH /todos/{id}` | `{id}` is not a key of the store | 404 | `{"error": "todo not found"}` | decided before the body is read; the body is never validated |
| U2 | `PATCH /todos/{id}` | body is not exactly one valid JSON value | 400 | `{"error": "invalid JSON body"}` | |
| U3 | `PATCH /todos/{id}` | body is valid JSON but not an object | 400 | `{"error": "request body must be a JSON object"}` | |
| U4 | `PATCH /todos/{id}` | the first wrong-typed member is `title` (not a JSON string) | 400 | `{"error": "title must be a string"}` | |
| U5 | `PATCH /todos/{id}` | the first wrong-typed member is `completed` (not a JSON boolean) | 400 | `{"error": "completed must be a boolean"}` | |
| U6 | `PATCH /todos/{id}` | `title` present and trimmed `title` is empty | 400 | `{"error": "title must not be empty"}` | |
| U7 | `PATCH /todos/{id}` | the todo was deleted after U1 passed and before the update applied | 404 | `{"error": "todo not found"}` | concurrent DELETE won |
| U8 | `PATCH /todos/{id}` | neither `title` nor `completed` present (`{}`, all-null, or unknown members only) | 200 | the Todo with `id`, `title`, `completed` and `created_at` unchanged | `updated_at` = clock now (§Contract readings, row C-1) |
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
    req, err := decodeRequest(r.Body)              # no store lock held while reading
    if err == errSyntax:  writeError(w, 400, "invalid JSON body"); return              # U2
    if err == errNotObj:  writeError(w, 400, "request body must be a JSON object"); return  # U3
    if err is a type error on "title":     writeError(w, 400, "title must be a string"); return       # U4
    if err is a type error on "completed": writeError(w, 400, "completed must be a boolean"); return  # U5
    patch := {}
    if req.Title != nil:
        t := TrimSpace(*req.Title)
        if t == "": writeError(w, 400, "title must not be empty"); return                     # U6
        patch.Title = &t
    patch.Completed = req.Completed                # nil when absent or null
    todo, ok := store.update(id, patch)            # lock taken; re-checks existence; always sets updated_at
    if not ok: writeError(w, 404, "todo not found"); return                               # U7
    writeJSON(w, 200, todo)                        # U8 / U9

handleCreate(w, r):
    req, err := decodeRequest(r.Body)
    if err == errSyntax:  writeError(w, 400, "invalid JSON body"); return              # P1
    if err == errNotObj:  writeError(w, 400, "request body must be a JSON object"); return  # P2
    if err is a type error on "title":     writeError(w, 400, "title must be a string"); return       # P3
    if err is a type error on "completed": writeError(w, 400, "completed must be a boolean"); return  # P4
    if req.Title == nil: writeError(w, 400, "title is required"); return                           # P5
    t := TrimSpace(*req.Title)
    if t == "": writeError(w, 400, "title must not be empty"); return                              # P6
    completed := req.Completed != nil and *req.Completed
    todo := store.create(t, completed)
    w.Header().Set("Location", "/todos/" + todo.id)
    writeJSON(w, 201, todo)                        # P7

decodeRequest(body):                               # request struct: Title *string `json:"title"`, Completed *bool `json:"completed"`
    bytes := readAll(body)
    if bytes is not exactly one JSON value (white space allowed around it): return errSyntax
    if that value is not an object: return errNotObj   # pre-check: json.Unmarshal of null into a struct is a silent no-op
    err := json.Unmarshal(bytes, &req)             # default key matching; null leaves a field nil; unknown members ignored
    return req, err                                # err is nil or the earliest *json.UnmarshalTypeError
```

The pseudocode fixes order and outcomes; its helper names and shapes are delegated (§Delegated decisions).

## Contract readings

The PDR fixes the contract; these rows record how this design reads the points it leaves to the implementer. Each is resolved here because it changes an observable response.

| Row | Contract text | Reading | Why |
|---|---|---|---|
| C-1 | "An empty body `{}` returns 200 with the todo unchanged" and "`updated_at` is set on every successful PATCH" | Every PATCH that returns 200 sets `updated_at` to the clock now, including `{}`, all-null and unknown-members-only bodies and values equal to the current ones; "returns the todo unchanged" means `title` and `completed` are unchanged (`id` and `created_at` never change) | Reads "every successful PATCH" literally, so the rule needs no exception; the alternative (an empty body also leaves `updated_at` alone) is a change to this row and to the rows that cite it (U8, the store's all-nil rule, fc-f1239a3c5408 S2) |
| C-2 | "Unknown JSON fields are ignored" | The body object is decoded with `json.Unmarshal` into a struct whose fields are `title` (`*string`) and `completed` (`*bool`); key matching is the `encoding/json` default (exact match first, otherwise case-insensitive), and a member that matches neither field is unknown and ignored | The standard decoder already meets the contract; null leaves a pointer nil (absent) and a wrong type is a `*json.UnmarshalTypeError` |
| C-3 | "Malformed JSON returns 400" | Zero bytes, a syntax error, or trailing non-white-space after the value is malformed (P1, U2); a non-object value is the wrong JSON type for the body (P2, U3) | A `null` or `[]` body is not a request object; treating it as `{}` would turn a client mistake into a silent 200 |
| C-4 | "non-empty after trimming spaces", "stored trimmed" | Trim is `strings.TrimSpace` (all Unicode white space); PATCH stores the trimmed title as POST does | One trim rule for both writes; a title of tabs is empty |
| C-5 | "`created_at`/`updated_at`: RFC3339" | UTC, Go layout `time.RFC3339Nano` (the default `time.Time` JSON encoding of a UTC value); valid RFC 3339 | Second precision would make a same-second PATCH indistinguishable from no PATCH |
| C-6 | "Any id not in the store, numeric or not, returns 404" | Lookup is an exact string match on the path segment; no numeric parse | `"01"` and `"1"` are different strings; only issued ids are keys |
| C-7 | For a POST, `completed` given with a wrong type | 400 (P4), as PATCH does | The PDR states the wrong-type rule for PATCH; POST takes the same rule so one decoder serves both |
| C-8 | The PDR orders no two body errors | Type errors are checked before presence and emptiness (P3–P4 before P5–P6, U4–U5 before U6); with two wrong-typed members, the first in body order decides | `json.Unmarshal` reports only the earliest type error, and a wrong-typed member decodes to a non-nil zero value (`{"title":5}` gives `Title` = `""`), so checking type first keeps `{"title":5}` from being misreported as `title must not be empty` |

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

// todoPatch: a nil field is absent. An all-nil patch changes only updated_at.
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

- `now` is called once per `create` and once per `update` that finds the id; its value is stored converted to UTC. Production passes `time.Now`.
- `create` issues the next id: the decimal rendering of a counter that starts at 1 and increases by 1 on every `create`, never decreases and is never reset; `created_at` and `updated_at` are equal.
- `update` applies each non-nil field and sets `updated_at` to `now()`, an all-nil patch included (row C-1); it never changes `id` or `created_at`.
- The store does no validation and no trimming; the handlers pass only validated, trimmed titles.
- Every method returns copies; no caller can mutate store state through a returned value.

## Invariants

- **I-1 Ids.** Ids are `"1"`, `"2"`, … in creation order; an id once issued is never issued again, whatever is deleted.
- **I-2 List.** `GET /todos` returns todos in creation order (ascending id); the empty store serializes as `[]`, never `null`.
- **I-3 Synchronization.** Every read and write of store state happens under the store's single mutex; `go test -race ./...` reports zero races.
- **I-4 Lock scope.** The store lock is never held while reading a request body or writing a response.
- **I-5 Errors.** Every error a todo handler writes is `application/json` with the Error body of §Endpoint contract and a message from §Request outcome table; rows R1 and R2 stay ServeMux plain text.
- **I-6 Timestamps.** `created_at` never changes after create; at create `updated_at` equals `created_at`; `updated_at` changes only per rows U8 and U9.
- **I-7 Titles.** Every stored title is trimmed and non-empty.
- **I-8 Existing surface.** `func NewRouter() http.Handler` keeps its signature; `GET /health` keeps its behaviour; `TestHealthReturnsOK` and `TestUnknownRouteReturns404` pass unmodified; each `NewRouter()` call owns a new, empty store.
- **I-9 Dependencies and placement.** Every import of a non-test Go file in `internal/api` is a standard-library path (its first path element contains no `.`), so `internal/api` imports no other package of this module and the store and handlers that `NewRouter` serves are declared in package `api`; `go.mod` is unchanged; every Go file this Feature adds or changes is under `internal/api`.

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
- Body decoding uses `encoding/json` only and meets rows C-2, C-3 and C-8: a non-object pre-check, then `json.Unmarshal` into the `*string`/`*bool` request struct of the pseudocode, with null as absent, the earliest `*json.UnmarshalTypeError` mapped to its member's message, and one JSON value per body.
- Code placement: store in `internal/api/store.go`, handlers in `internal/api/todos.go`, registration in `internal/api/router.go`; tests beside them. No other package, file outside `internal/api`, or `go.mod` change. The repository carries no `buildguard/testdata/package_budget.tsv`, so no package is frozen.
- gofmt-clean, `go vet`-clean; Go 1.24 per `go.mod`.

## Stories

| # | Story | Delivers | owns_files | Depends on | Story criteria |
|---|---|---|---|---|---|
| 1 | In-memory todo store | The store type of §Data model with its unit tests | `internal/api/store.go`, `internal/api/store_test.go` | — | st-0022d0091b9f, st-3fb56cf54449 |
| 2 | Todo web endpoints and their tests | The five handlers, their registration in the router, and the handler, router and module tests | `internal/api/todos.go`, `internal/api/todos_test.go`, `internal/api/module_test.go`, `internal/api/router.go` | 1 | st-baa580e49774, st-d909e0c823c0, st-f789b50d73ae |

Both Stories build in one lane and merge in one pull request (PDR: one Feature, one pull request); the dependency is build order only. `internal/api/router_test.go` is read, never edited.

Story criteria (the WorkPackage `acceptance_criteria` lines; scenarios in §Acceptance criteria):

- **st-0022d0091b9f** (Story 1, formerly ST-1): the store issues ids "1", "2", "3" in creation order, never re-issues an id after `delete`, lists todos in creation order as a non-nil slice, and every `update` that finds the id, an all-nil one included, sets `updated_at` to the clock value while an all-nil `update` keeps `title`, `completed` and `created_at`.
- **st-3fb56cf54449** (Story 1, formerly ST-2): 50 goroutines each calling `create` 20 times, interleaved with `list`, `get`, `update` and `delete`, finish under `go test -race` with zero races and 1000 distinct ids.
- **st-baa580e49774** (Story 2, formerly ST-3): `POST /todos`, `GET /todos` and `GET /todos/{id}` return the statuses, bodies and headers of rows P1–P7, L1, G1 and G2 of the request outcome table.
- **st-d909e0c823c0** (Story 2, formerly ST-4): `PATCH /todos/{id}` and `DELETE /todos/{id}` return the statuses and bodies of rows U1–U9, D1 and D2, with an unknown id answered 404 before any body check.
- **st-f789b50d73ae** (Story 2, formerly ST-5): an unrouted path and a wrong method still get ServeMux plain-text 404 and 405, the two existing router tests pass unmodified, and every import of a non-test Go file in `internal/api` is a standard-library path, so the store and handlers live in package `api`.

Coverage the Phase 5 cover step records (Story criterion discharges Feature criterion):

| Feature criterion | Discharged by |
|---|---|
| fc-089ed27aeddb | st-baa580e49774 |
| fc-a1acaeb7f25f | st-0022d0091b9f, st-baa580e49774 |
| fc-0b44a5cc5239 | st-baa580e49774 |
| fc-f1239a3c5408 | st-0022d0091b9f, st-d909e0c823c0 |
| fc-35a46d6ae709 | st-0022d0091b9f, st-d909e0c823c0 |
| fc-4de53ee3d606 | st-3fb56cf54449, st-baa580e49774, st-d909e0c823c0, st-f789b50d73ae |
| fc-8e8ed9eef694 | st-f789b50d73ae (standard library; store and handlers in `internal/api`) |

No Story criterion can discharge the two merge-time clauses of fc-8e8ed9eef694; the Feature criterion carries them directly through two observation rows of §Test plan: "Go Gate check green" through `obs/todo-crud-endpoints/go-gate-green-on-pr-head` (producer `verifier`, before merge) and "merges to main by Builder" through `obs/todo-crud-endpoints/merged-to-main-by-builder` (producer `integration_verify`, after merge). Two of the Phase G diff checks of §Test plan (no Go file outside `internal/api`, `go.mod` unchanged) back the placement and standard-library clauses for this Feature's diff.

Epic exit criterion ec-bfdda7f9a2f6 traces to this Feature as follows: its behaviour and merge clauses through the seven Feature criteria above; its no-human-intervention clause through the record of intervention Findings that PDR-todo-crud-endpoint-WNE0's Acceptance Conditions assign to the decision authority (owner jerry.yan@accenture.com). That clause is a property of the whole trial, and no Story discharges it.

## Acceptance criteria

Feature criteria are referenced by id and their statements are not restated. Scenario wording uses the rows of §Request outcome table.

### fc-089ed27aeddb

- S1 (negative: false): given an empty router, when a client sends POST /todos with {"title": "  buy milk  "}, then the response is 201 with header Location: /todos/1 and a Todo body whose id is "1", title is "buy milk", completed is false and created_at equals updated_at.
- S2 (negative: false): given an empty router, when a client sends POST /todos with {"title": "   "}, then the response is 400 with body {"error": "title must not be empty"}.
- S3 (negative: false): given an empty router, when a client sends POST /todos with {}, then the response is 400 with body {"error": "title is required"}.
- S4 (negative: true): given an empty router, when a client sends POST /todos with a missing or blank title, then a todo is stored and the response is 201.

### fc-a1acaeb7f25f

- S1 (negative: false): given an empty router, when a client sends GET /todos, then the response is 200 and the body text begins with [ and decodes to an array of length 0.
- S2 (negative: false): given todos "1", "2", "3" created in that order and "2" deleted, when a client sends GET /todos, then the body is an array whose ids are ["1", "3"] in that order.
- S3 (negative: true): given an empty router, when a client sends GET /todos, then the response body is null.

### fc-0b44a5cc5239

- S1 (negative: false): given todo "1" exists, when a client sends GET /todos/1, then the response is 200 with the same Todo the create returned.
- S2 (negative: false): given todo "1" exists, when a client sends GET /todos/01, then the response is 404 with body {"error": "todo not found"}.
- S3 (negative: true): given an empty router, when a client sends GET /todos/abc, then the response is 200 with a todo.

### fc-f1239a3c5408

- S1 (negative: false): given todo "1" with title "a", completed false, and the test clock advanced after create, when a client sends PATCH /todos/1 with {"completed": true, "title": null}, then the response is 200 with title "a", completed true and updated_at equal to the advanced clock value.
- S2 (negative: false): given todo "1" and the test clock advanced after create, when a client sends PATCH /todos/1 with {}, then the response is 200 with id, title, completed and created_at equal to the Todo before the request and updated_at equal to the advanced clock value.
- S3 (negative: false): given todo "1" exists, when a client sends PATCH /todos/1 with {"completed": "yes"}, then the response is 400 with body {"error": "completed must be a boolean"}.
- S4 (negative: true): given an empty router, when a client sends PATCH /todos/7 with the malformed body {"title":, then the response is 400 because the body was validated before the unknown id was answered.

### fc-35a46d6ae709

- S1 (negative: false): given todo "1" exists, when a client sends DELETE /todos/1, then the response is 204 with an empty body and a following GET /todos/1 returns 404.
- S2 (negative: false): given todo "1" already deleted, when a client sends DELETE /todos/1 again, then the response is 404 with body {"error": "todo not found"}.
- S3 (negative: true): given todos "1" and "2" created and "2" deleted, when a client sends POST /todos with {"title": "c"}, then the new todo is issued the reused id "2".

### fc-4de53ee3d606

- S1 (negative: false): given the Story 1 and Story 2 tests in internal/api, when go test -race ./... runs, then it exits 0 with the planned success, 400 and 404 tests of every endpoint passing.
- S2 (negative: false): given the changed router, when the existing TestHealthReturnsOK and TestUnknownRouteReturns404 run unmodified, then both pass.
- S3 (negative: true): given the concurrent store and request tests, when go test -race ./... runs, then the race detector reports a data race.

### fc-8e8ed9eef694

- S1 (negative: false): given the Feature's open pull request, when the verifier reads the forge check runs of its head commit, then the check run named Go Gate has conclusion success.
- S2 (negative: false): given the Feature's pull request merged, when the acceptance lane reads the conductor close-out record of the Feature's merged autonomous_build attempt, then the record shows the merge to main performed by Builder's identity.
- S3 (negative: false): given the built tree, when the module test parses every non-test .go file in internal/api, then every import path's first element contains no dot.
- S4 (negative: true): given the Feature's merged change, when its diff against the merge base is read, then a Go file outside internal/api or a non-standard-library import is present.

### st-0022d0091b9f

- S1 (negative: false): given newStore with a fixed clock, when create is called three times, then the ids are "1", "2", "3" and list returns them in that order.
- S2 (negative: false): given a new store, when list is called, then it returns a non-nil slice of length 0.
- S3 (negative: false): given todo "1" in the store and the clock advanced after create, when update is called with an all-nil patch, then updated_at equals the clock value and title, completed and created_at are unchanged.
- S4 (negative: true): given todo "2" deleted from the store, when create is called, then the id "2" is issued again.

### st-3fb56cf54449

- S1 (negative: false): given one store and 50 goroutines each calling create 20 times while others call list, get, update and delete, when all goroutines finish, then 1000 distinct ids were issued and the highest is "1000".
- S2 (negative: true): given the same workload, when it runs under go test -race, then the race detector reports a data race or two creates return the same id.

### st-baa580e49774

- S1 (negative: false): given an empty router, when a client sends POST /todos with {"title": "x"} and then GET /todos/1, then the responses are 201 with Location: /todos/1 and 200 with an equal Todo.
- S2 (negative: false): given an empty router, when a client sends POST /todos with the body [], then the response is 400 with body {"error": "request body must be a JSON object"}.
- S3 (negative: false): given an empty router, when a client sends POST /todos with {"completed": "yes"} and no title, then the response is 400 with body {"error": "completed must be a boolean"}.
- S4 (negative: true): given an empty router, when a client sends POST /todos with the body [], then a todo is created and the response is 201.

### st-d909e0c823c0

- S1 (negative: false): given todo "1" with title "a", when a client sends PATCH /todos/1 with {"title": "  b  "}, then the response is 200 with title "b".
- S2 (negative: false): given todo "1" exists, when a client sends PATCH /todos/1 with {"title": " "}, then the response is 400 with body {"error": "title must not be empty"}.
- S3 (negative: false): given a store that never issued id "5", when a client sends DELETE /todos/5, then the response is 404 with body {"error": "todo not found"}.
- S4 (negative: true): given an empty router, when a client sends PATCH /todos/5 with {"completed": "yes"}, then the response is 400 instead of 404.

### st-f789b50d73ae

- S1 (negative: false): given the changed router, when a client sends GET /nope, then the response is 404 with a non-JSON plain-text body.
- S2 (negative: false): given the changed router, when a client sends PUT /todos, then the response is 405 with an Allow header and a plain-text body.
- S3 (negative: false): given the built tree, when the module test runs, then every import of a non-test Go file in internal/api has a first path element with no dot.
- S4 (negative: true): given the changed router, when a client sends GET /nope or PUT /todos, then the response carries a JSON {"error": ...} body.

## Test plan

```test-plan
# test-plan:v1
tests:
  - id: internal/api#TestStoreCreateAssignsSequentialIDs
    layer: unit
    scope: feature
    verifies: [st-0022d0091b9f, fc-a1acaeb7f25f]
    asserts: "three creates on a new store yield ids 1, 2, 3 with created_at equal to updated_at, and list returns them in creation order as a non-nil slice"
  - id: internal/api#TestStoreDeletedIDsAreNeverReused
    layer: unit
    scope: feature
    verifies: [st-0022d0091b9f, fc-35a46d6ae709]
    asserts: "after deleting the highest id the next create issues the following number, and get and delete report false for the deleted id"
  - id: internal/api#TestStoreUpdateTimestamps
    layer: unit
    scope: feature
    verifies: [st-0022d0091b9f, fc-f1239a3c5408]
    asserts: "with an advancing fake clock every update of an existing id, an all-nil patch included, sets updated_at to the clock value and keeps id and created_at, and an all-nil patch keeps title and completed"
  - id: internal/api#TestStoreConcurrentAccess
    layer: unit
    scope: feature
    verifies: [st-3fb56cf54449, fc-4de53ee3d606]
    asserts: "50 goroutines each creating 20 todos, interleaved with list, get, update and delete, produce 1000 distinct ids with no race reported under go test -race"
  - id: internal/api#TestCreateTodo
    layer: component
    scope: feature
    verifies: [st-baa580e49774, fc-089ed27aeddb, fc-4de53ee3d606]
    asserts: "POST /todos through NewRouter returns 201, Location /todos/{id}, a trimmed title, completed defaulting to false or taken from the body, and ignores client-sent id"
  - id: internal/api#TestCreateTodoRejectsInvalidBodies
    layer: component
    scope: feature
    verifies: [st-baa580e49774, fc-089ed27aeddb, fc-4de53ee3d606]
    asserts: "each body of rows P1 to P6 (empty, malformed, trailing text, non-object, non-string title, non-boolean completed, both wrong-typed in either order, missing or null title, blank title) returns 400 with the pinned JSON error message"
  - id: internal/api#TestListTodos
    layer: component
    scope: feature
    verifies: [st-baa580e49774, fc-a1acaeb7f25f, fc-4de53ee3d606]
    asserts: "GET /todos on an empty router returns 200 with a body starting with [ and, after creates and a delete, returns the remaining todos in creation order"
  - id: internal/api#TestGetTodo
    layer: component
    scope: feature
    verifies: [st-baa580e49774, fc-0b44a5cc5239, fc-4de53ee3d606]
    asserts: "GET /todos/{id} returns 200 with the created todo and 404 with the todo-not-found JSON error for ids 01, abc, 0 and a deleted id"
  - id: internal/api#TestPatchTodo
    layer: component
    scope: feature
    verifies: [st-d909e0c823c0, fc-f1239a3c5408, fc-4de53ee3d606]
    asserts: "PATCH applies title and completed independently, treats null as absent, trims the title, sets updated_at from the test clock on every 200, and keeps id, title, completed and created_at for an empty, all-null or unknown-fields-only body"
  - id: internal/api#TestPatchTodoRejectsInvalidBodies
    layer: component
    scope: feature
    verifies: [st-d909e0c823c0, fc-f1239a3c5408, fc-4de53ee3d606]
    asserts: "each body of rows U2 to U6 sent to an existing id returns 400 with the pinned JSON error message and leaves the stored todo unchanged"
  - id: internal/api#TestPatchUnknownIDReturns404BeforeValidation
    layer: component
    scope: feature
    verifies: [st-d909e0c823c0, fc-f1239a3c5408, fc-4de53ee3d606]
    asserts: "PATCH on an unknown id returns 404 todo not found for a valid body, a malformed body and a wrong-type body alike"
  - id: internal/api#TestDeleteTodo
    layer: component
    scope: feature
    verifies: [st-d909e0c823c0, fc-35a46d6ae709, fc-4de53ee3d606]
    asserts: "DELETE returns 204 with an empty body, a repeat returns 404 with the JSON error, and the next create issues a fresh id"
  - id: internal/api#TestRouterFallbacksStayPlainText
    layer: component
    scope: feature
    verifies: [st-f789b50d73ae, fc-4de53ee3d606]
    asserts: "GET /todos/ and GET /todos/1/x return the ServeMux plain-text 404 and PUT /todos returns 405 with an Allow header, none with a JSON content type"
  - id: internal/api#TestConcurrentRequests
    layer: component
    scope: feature
    verifies: [st-baa580e49774, st-d909e0c823c0, fc-4de53ee3d606]
    asserts: "parallel POST, GET, PATCH and DELETE requests through one router finish under go test -race with distinct ids for every 201"
  - id: internal/api#TestHealthReturnsOK
    layer: component
    scope: feature
    verifies: [st-f789b50d73ae, fc-4de53ee3d606]
    asserts: "the existing health test, unmodified, still gets 200 and status ok from GET /health on the changed router"
  - id: internal/api#TestUnknownRouteReturns404
    layer: component
    scope: feature
    verifies: [st-f789b50d73ae, fc-4de53ee3d606]
    asserts: "the existing unknown-route test, unmodified, still gets the router's 404 for GET /nope on the changed router"
  - id: internal/api#TestModuleUsesStandardLibraryOnly
    layer: contract
    scope: feature
    verifies: [st-f789b50d73ae, fc-8e8ed9eef694]
    asserts: "every import of every non-test Go file in internal/api has a first path element with no dot, so the package imports only the standard library and no other package of this module"
  - id: obs/todo-crud-endpoints/go-gate-green-on-pr-head
    kind: observation
    scope: feature
    verifies: [fc-8e8ed9eef694, fc-4de53ee3d606]
    asserts: "before merge, the Go Gate check run on the head commit of the Feature's pull request has concluded success"
    producer: verifier
    evidence: "the forge check-run record named Go Gate on the pull request's head commit, with conclusion success"
  - id: obs/todo-crud-endpoints/merged-to-main-by-builder
    kind: observation
    scope: feature
    verifies: [fc-8e8ed9eef694]
    asserts: "after merge, the Feature's pull request is merged to main and the merging identity is Builder's"
    producer: integration_verify
    evidence: "the forge's merged pull-request record of the Feature's pull request on main (merge commit on main, merged-by identity), corroborated by the graph fact of the conductor close-out record of the merged autonomous_build attempt"
```

`TestHealthReturnsOK` and `TestUnknownRouteReturns404` already exist and are planned here as regression rows; no lane edits them.

Phase G diff checks (one-time, run by the build lane with `git diff --name-only` against the merge base, recorded, and checked again at review; never shipped as tests):

- `internal/api/router_test.go` is unchanged (I-8, existing tests unmodified).
- `go.mod` is unchanged and no `go.sum` is added (I-9).
- every added or changed `.go` path starts with `internal/api/` (I-9, placement clause of fc-8e8ed9eef694).

`TestModuleUsesStandardLibraryOnly` is trial-scoped: it encodes the PDR's "use only the Go standard library" constraint for this Feature's package only. It reads non-test files of `internal/api` and nothing else, never `go.mod`, so a later Feature that adds a dependency elsewhere in the module leaves it green.

Binding of the two observation rows (*Where a runtime fact binds*). Both facts are records, not signals of a running system, so neither needs an Operational design signal or a Sign-off binding. `go-gate-green-on-pr-head` is read by the verifier before the merge, from the forge check-run record that exists once Go Gate finishes on the head commit; it asserts nothing about the merge. `merged-to-main-by-builder` is a fact that exists only after the merge, so its producer is `integration_verify`: the Epic's integration verification runs after the Epic's member Features land and reads main, so it is a producing surface that exists after the merge; it records the observation from the forge's merged pull-request record (merge commit on main, merged-by identity), corroborated by the conductor close-out record of the merged `autonomous_build` attempt. The acceptance lane produces nothing here: the Epic integration verification records the observation, and the acceptance lane reads that record when judging S2 of fc-8e8ed9eef694. No person confirms either fact.

## Operational design

NONE - NO RUNTIME SURFACE: this Feature deploys nothing (deployment is excluded by PDR-todo-crud-endpoint-WNE0), so there is no running environment, log sink, metric or health endpoint for a watcher to read; its only post-build evidence is two records the test plan's observation rows read: the Go Gate check-run record on the pull request's head commit (verifier, before merge) and the forge's merged pull-request record on main, corroborated by the conductor close-out record (Epic integration verification, after merge).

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
- Store internals (map plus order slice, slice plus index, or other) — bounded by I-1, I-2 and the §Data model semantics; `list` is allowed to cost time linear in the store size.
- Counter type — bounded by I-1: decimal rendering without leading zeros starting at "1".
- How the non-object pre-check and the one-value check are made (`json.Valid` plus first non-space byte `{`, a `json.Decoder` with `More`, or other) and how the request struct is named — bounded by rows C-2, C-3 and C-8: the request struct holds `*string` `title` and `*bool` `completed`, decoding is `encoding/json` with default key matching, and the outcome order is the PATCH and POST pseudocode's.
- How the type error is mapped to its member (`errors.As` to `*json.UnmarshalTypeError` and its `Field` value, or other) — bounded by rows P3, P4, U4 and U5 and row C-8.
- How `TestModuleUsesStandardLibraryOnly` lists and parses files (`go/parser` with `parser.ImportsOnly` over a directory listing, or other) — bounded by I-9's predicate (first path element contains no `.`), non-test `.go` files of `internal/api` only, no read of `go.mod`, and no `go` command or network call.
- Error-writing helper name and shape — bounded by I-5; it calls `writeJSON` and adds no header beyond it.
- How "exists" is checked before reading the PATCH body (`get` or a dedicated method) — bounded by row U1 and I-4; it adds no exported symbol.
- The unexported clock-injecting router constructor's name and signature — bounded by I-8: `NewRouter()` keeps its signature and passes `time.Now`.
- Handler decomposition (one handler per route, or shared helpers) and private naming — bounded by §Request outcome table; no exported symbol is added to package `api`.
- Test file split within each Story's `owns_files`, table-driven or not, subtest names — bounded by the test-plan ids, which name the top-level test functions exactly.
- Fake clock design for tests — bounded by: deterministic values, advancing only when the test advances it.
- Field order of the Todo JSON object — bounded by the Todo schema; the struct field order of §Data model is the expected order and tests never depend on it.

## Assumptions and risks

- **Readiness not scanned.** Facts come from direct reads (§Architecture verification); a readiness gap in the checkout (for example a missing toolchain on the runner) would surface at build, not here.
- **Merge check bypass.** Builder's GitHub identity is allowed to bypass the required Go Gate check on main (brief). The verifier reads the Go Gate conclusion on the pull request's head commit before merge, and the Epic integration verification records the merged pull-request record on main (merged-by identity, corroborated by the conductor close-out record) after merge; a merge whose head commit lacks a green Go Gate is therefore detected, not prevented.
- **Unbounded request body.** No size cap exists, by the PDR's "no validation beyond the contract" and "no deployment"; a body is read in full into memory.
- **C-1 reading.** This design sets `updated_at` on every 200 PATCH, `{}` included, and reads "returns the todo unchanged" as `title` and `completed` unchanged. If the PDR owner reads the empty-body rule as also leaving `updated_at` alone, the owner flips row C-1; U8, the store's all-nil rule, fc-f1239a3c5408 S2 and the `TestStoreUpdateTimestamps` and `TestPatchTodo` rows follow it, and nothing else changes.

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
| 1 | attempt:todo-crud-endpoints:design_author:w1:a1 | 2026-12-14T04:30:22Z | 46347 | 54011 | 8 | 0 |
| 2 | attempt:todo-crud-endpoints:design_author:w1:a1 | 2026-12-14T04:51:41Z | 54795 | 55917 | 3 | 0 |
