# Consistency review — todo-crud-endpoints

**Spec:** docs/sdd/todo-crud-endpoints-sdd.md (design v2)
**Feature:** todo-crud-endpoints — Todo CRUD endpoints over an in-memory store
**Lenses:** Semantic Reviewer (SDD-to-code alignment) and Contract Compliance (schemas, payloads, status codes, shared code)
**Change reviewed:** the whole assembled change since base `0f533b9`: Story WP-todo-crud-endpoints-001 (`92ca970`, in-memory store) and Story WP-todo-crud-endpoints-002 (`8f6d454`, endpoints and tests)
**Files read in full:** `internal/api/store.go`, `internal/api/todos.go`, `internal/api/router.go`, `internal/api/store_test.go`, `internal/api/todos_test.go`, `internal/api/module_test.go`, `internal/api/router_test.go`, `main.go`, `go.mod`

**Verdict: ACCEPTABLE** (semantic: ACCEPTABLE; contract compliance: ACCEPTABLE). No new Findings registered.

---

## 1. SDD decomposition summary

Specification elements extracted: 52
- Request outcome table rows: 23 (P1–P7, L1, G1–G2, U1–U9, D1–D2, R1–R2)
- Contract readings: 8 (C-1..C-8)
- Data model / store semantics: 7 (store surface, and the `now`, `create`, `update`, no-validation, copies, and non-nil `list` rules)
- Invariants: 9 (I-1..I-9)
- Response conventions and implementation constraints: 5 (writeJSON reuse, `Location`, 204 without body or Content-Type, Go 1.22 patterns with `PathValue`, unexported clock constructor)

Events: none (the SDD specifies none). Database: none (in-memory only, "No schema change").

## 2. Requirement-by-requirement table (Semantic lens)

| # | SDD element | Code location | Status | Evidence |
|---|---|---|---|---|
| P1 | POST body not exactly one JSON value → 400 `invalid JSON body` | `internal/api/todos.go:47-50` | ALIGNED | `io.ReadAll` then `!json.Valid(b)`. `json.Valid` rejects zero bytes, white space only, syntax errors and trailing text (`{"a":1} x`, `{}{}`). Tested in `TestCreateTodoRejectsInvalidBodies`. |
| P2 | valid JSON but not an object → 400 `request body must be a JSON object` | `todos.go:51-53` | ALIGNED | The first byte after JSON white space (`" \t\r\n"`, exactly the JSON white-space set) must be `{`. Indexing is safe because `json.Valid` guarantees a non-empty value. `null` is caught here, before `Unmarshal`'s silent no-op, as the pseudocode requires. |
| P3 | first wrong-typed member `title` → `title must be a string` | `todos.go:54-55, 63-74` | ALIGNED | `errors.As` to `*json.UnmarshalTypeError`, then switch on `te.Field`. `Field` carries the struct tag name, so case-variant keys map correctly. |
| P4 | first wrong-typed member `completed` → `completed must be a boolean` | same | ALIGNED | Both body orders are tested (`{"title":5,"completed":"yes"}` and the reverse). |
| P5 | `title` absent or null → `title is required` | `todos.go:83-86` | ALIGNED | `req.Title == nil` |
| P6 | trimmed title empty → `title must not be empty` | `todos.go:87-91` | ALIGNED | `strings.TrimSpace` (C-4) |
| P7 | 201, Location, trimmed title, `completed` default false, `created_at` = `updated_at` | `todos.go:92-95`, `store.go:49-66` | ALIGNED | `req.Completed != nil && *req.Completed`. The header is set before `writeJSON`. A single `ts` value feeds both timestamps. |
| L1 | 200 array in creation order, `[]` when empty | `todos.go:99-101`, `store.go:70-79` | ALIGNED | `make([]todo, 0, len(s.order))` is never nil, so it encodes as `[]`. |
| G1 | id not a key (exact string) → 404 `todo not found` | `todos.go:104-109` | ALIGNED | Map lookup on `r.PathValue("id")` with no numeric parse (C-6). Tested with `01`, `abc`, `0`, a deleted id and a never-issued id. |
| G2 | otherwise 200 Todo | `todos.go:110` | ALIGNED | |
| U1 | unknown id → 404 before the body is read | `todos.go:116-120` | ALIGNED | `h.store.get(id)` runs before `decodeRequest`. `TestPatchUnknownIDReturns404BeforeValidation` sends malformed, wrong-type, non-object, empty and blank-title bodies. |
| U2 | malformed → 400 `invalid JSON body` | `todos.go:121-125` (shared `decodeRequest`) | ALIGNED | |
| U3 | non-object → 400 | same | ALIGNED | |
| U4 | wrong-typed `title` first → 400 | same | ALIGNED | |
| U5 | wrong-typed `completed` first → 400 | same | ALIGNED | |
| U6 | `title` present and trimmed empty → 400 | `todos.go:127-133` | ALIGNED | |
| U7 | deleted between U1 and apply → 404 | `todos.go:135-139`, `store.go:99-102` | ALIGNED | `update` re-checks existence under the lock and returns `false`. No deterministic test covers this, and the test plan has no row for it. |
| U8 | no field present → 200 with title and completed unchanged, `updated_at` = now | `store.go:103-109` | ALIGNED | An all-nil `todoPatch` still sets `t.UpdatedAt = s.now().UTC()` (C-1). Tested with `{}`, all-null and unknown-only bodies. |
| U9 | otherwise → present fields applied, `updated_at` = now even when values are equal | `store.go:103-111` | ALIGNED | The same-values step in `TestPatchTodo` asserts that `updated_at` moves. |
| D1 | unknown id, including a repeat delete → 404 | `todos.go:146-149` | ALIGNED | |
| D2 | 204, empty body, id never reissued | `todos.go:150`, `store.go:116-131` | ALIGNED | `w.WriteHeader(http.StatusNoContent)` with no Content-Type set. The counter `nextID` is never decremented. |
| R1 | unrouted path → ServeMux plain-text 404 | `router.go:19-26` | ALIGNED | `/todos/` does not match `{id}` because a wildcard needs a non-empty segment. `/todos/1/x` matches nothing. Tested. |
| R2 | wrong method → 405 with `Allow` | `router.go:19-26` | ALIGNED | `PUT /todos` and `POST /todos/1` are tested, and `Allow` contains GET and POST. |
| C-1 | every 200 PATCH sets `updated_at` | `store.go:109` | ALIGNED | |
| C-2 | `json.Unmarshal` into `*string`/`*bool` struct, default key matching | `todos.go:26-29, 54` | ALIGNED | `todoRequest`. `{"Title":"case"}` is tested. |
| C-3 | zero bytes / syntax / trailing text = malformed; non-object = wrong type | `todos.go:48-53` | ALIGNED | |
| C-4 | `strings.TrimSpace` on both writes | `todos.go:87, 128` | ALIGNED | Tab and newline titles are tested. |
| C-5 | UTC, RFC3339Nano | `store.go:55, 109` | ALIGNED | The `.UTC()` value encodes through the default `time.Time` JSON form, which is RFC3339Nano with `Z`. The tests use a UTC+5 fake clock to prove the conversion. |
| C-6 | exact string id match | `store.go:87` | ALIGNED | |
| C-7 | POST wrong-typed `completed` → 400 | `todos.go:69-70` | ALIGNED | `{"completed":"yes"}` with no title gives `completed must be a boolean`. |
| C-8 | type errors before presence and emptiness; first in body order wins | `todos.go:54-55` before `83-91` / `127-133` | ALIGNED | `json.Unmarshal` keeps the first saved error. `{"title":5}` reports `title must be a string`, not empty. |
| DM-1 | store surface (`todo`, `todoPatch`, six funcs) | `store.go:11-131` | ALIGNED | Names, field types, JSON tags and signatures match §Data model exactly. |
| DM-2 | `now` called once per create and once per update that finds the id, stored UTC | `store.go:55, 99-109` | ALIGNED | `now` is not called on an absent id. |
| DM-3 | counter starts at 1, +1 per create, never reset | `store.go:41, 53-54` | ALIGNED | |
| DM-4 | store does no validation or trimming | `store.go` | ALIGNED | |
| DM-5 | every method returns copies | `store.go` | ALIGNED | The store holds `map[string]todo` values with no pointer fields. Copy behavior is tested. |
| I-1 | sequential ids, never reissued | `store.go:53-54` | ALIGNED | `TestStoreDeletedIDsAreNeverReused`, `TestDeleteTodo` |
| I-2 | creation order; `[]` never `null` | `store.go:70-79` | ALIGNED | |
| I-3 | single mutex for all state | `store.go:30, 50-51, 71-72, 84-85, 96-97, 117-118` | ALIGNED | Every method takes `s.mu`. Concurrency is tested at store and router level for `-race`. |
| I-4 | lock never held across body read or response write | `todos.go:117-135` | ALIGNED | The store methods take the lock internally and do no I/O. `decodeRequest` and `writeJSON` run outside every lock. |
| I-5 | todo-handler errors are JSON `{"error"}`; R1/R2 stay plain text | `todos.go:37-39` | ALIGNED | `writeError` calls `writeJSON` and adds no header. |
| I-6 | timestamp rules | `store.go` | ALIGNED | |
| I-7 | stored titles trimmed and non-empty | `todos.go:87-91, 127-133` | ALIGNED | Only the handlers pass titles to the store. |
| I-8 | `NewRouter()` signature kept; health kept; new store per call | `router.go:11-27` | ALIGNED | `NewRouter` delegates to unexported `newRouter(time.Now)`. `main.go` still calls `api.NewRouter()`. `router_test.go` holds the two original tests (see §4 on how this was checked). |
| I-9 | stdlib-only imports in non-test `internal/api` files; `go.mod` unchanged | `store.go:3-7`, `todos.go:3-10`, `router.go:4-8`, `go.mod` | ALIGNED | All imports are standard library. `go.mod` has no `require` and there is no `go.sum`. Every Go file sits under `internal/api/` apart from the untouched `main.go`. `TestModuleUsesStandardLibraryOnly` enforces the import rule. |
| IC-1 | Go 1.22 method+path patterns, `r.PathValue("id")` | `router.go:21-25`, `todos.go:105,116,146` | ALIGNED | |
| IC-2 | responses through `writeJSON`, unchanged | `router.go:33-37` | ALIGNED | `writeJSON` is byte-identical to the behavior described in §Architecture verification. |
| IC-3 | file placement per Story `owns_files` | tree | ALIGNED | |
| RC-1 | `Location: /todos/{id}` as a path only | `todos.go:94` | ALIGNED | |
| RC-2 | 204 without body or Content-Type | `todos.go:150` | ALIGNED | Asserted in `TestDeleteTodo`. |
| RC-3 | request `Content-Type` not inspected | `todos.go` | ALIGNED | No header read. |
| TP | every test-plan id exists as a top-level test | `*_test.go` | ALIGNED | All 17 code test ids are present by exact name. The observation row is the verifier's. |

Undocumented behavior: none. The only behavior outside the outcome table is that an `io.ReadAll` failure, or a non-type `Unmarshal` error, maps to `invalid JSON body`. The builder recorded this in self-assessment `SA-WP-todo-crud-endpoints-002-001`. I confirm it is consistent with the Error taxonomy ("no handler writes 500") and keeps the message set closed. It is not a deviation.

```
Total specification elements:  52
  ALIGNED:                     52  (100%)
  DIVERGENT:                    0
  MISSING:                      0
  UNDOCUMENTED:                 0
```

## 3. Contract compliance (Contract lens)

### Contract inventory

| # | Contract | Type | Direction | Graph result |
|---|---|---|---|---|
| 1 | contract-todo-crud-endpoints-post-todos | API | Produced | Found |
| 2 | contract-todo-crud-endpoints-get-todos | API | Produced | Found |
| 3 | contract-todo-crud-endpoints-get-todo | API | Produced | Found |
| 4 | contract-todo-crud-endpoints-patch-todo | API | Produced | Found |
| 5 | contract-todo-crud-endpoints-delete-todo | API | Produced | Found |

Queried: 5. Found: 5. Not found: 0.

### API contract verification

| Endpoint | Aspect | Contract specifies | Code implements | Status |
|---|---|---|---|---|
| all | Route + method | `POST /todos`, `GET /todos`, `GET /todos/{id}`, `PATCH /todos/{id}`, `DELETE /todos/{id}` | `router.go:21-25`, identical patterns; path param named `id` | MATCH |
| POST, PATCH | Request `title` | POST: string, required. PATCH: string or null | `Title *string`, with nil = absent. POST enforces required (P5) | MATCH |
| POST, PATCH | Request `completed` | boolean or null | `Completed *bool` | MATCH |
| POST, PATCH | `additionalProperties: true` | unknown keys ignored | default `json.Unmarshal`, no `DisallowUnknownFields` | MATCH |
| Todo (201/200, list items) | `id` | string, `^[1-9][0-9]*$` | `ID string`, `strconv.FormatUint` of a counter starting at 1 | MATCH |
| Todo | `title` | string, minLength 1 | `Title string`, trimmed and non-empty (I-7) | MATCH |
| Todo | `completed` | boolean | `Completed bool` | MATCH |
| Todo | `created_at` / `updated_at` | string, date-time | `time.Time` (UTC) → RFC3339Nano string | MATCH |
| Todo | `additionalProperties: false`, required set | exactly 5 members | struct has exactly 5 tagged fields; tests decode with `DisallowUnknownFields` | MATCH |
| POST | 201 + `Location` | `/todos/{id}` | `w.Header().Set("Location", "/todos/"+t.ID)` | MATCH |
| POST | 400 messages and order | P1–P6 list | `msg*` constants identical to the contract wording, evaluated in contract order | MATCH |
| GET /todos | 200 array, `[]` never null | | non-nil slice | MATCH |
| GET /todos/{id} | 404 `{"error": "todo not found"}` | | `writeError(w, 404, msgNotFound)` | MATCH |
| PATCH | 404 before body; 400 U2–U6; 404 on concurrent delete; `updated_at` on every 200 | | `todos.go:115-141`, `store.go:95-112` | MATCH |
| DELETE | 204 empty; 404 error body | | `todos.go:145-151` | MATCH |
| all errors | Error schema `{error: string(minLength 1)}`, `additionalProperties: false` | | `map[string]string{"error": msg}`, a single key with non-empty constant messages | MATCH |
| all | Status codes beyond the contract | none | 201/200/204/400/404 from handlers. The 404/405 from ServeMux are the SDD's R1/R2. No 500 path. | MATCH |

Events: none in contract or code. Database schema: none, since the store is in-memory.

### Shared code audit

| Concern | Shared library | Status | Evidence |
|---|---|---|---|
| Event publishing / consuming | none in this repo | N/A | no events |
| API client | none | N/A | no outbound calls |
| Auth middleware | none | N/A | auth out of scope (PDR Excludes) |
| Observability | none | N/A | no logging added; Operational design is NONE |
| Error types | none (stdlib only, I-9) | N/A | `writeError` is a thin wrapper over the existing `writeJSON`, as the SDD delegates |
| Middleware | none | N/A | |
| Existing JSON writer | `internal/api/router.go#writeJSON` | USED | every JSON response goes through it |

```
API contracts verified:    5
  Aspects checked:         17
  MATCH:                   17 (100%)
  MISMATCH / MISSING / EXTRA: 0
Event contracts verified:  0 (none specified)
Database schemas verified: 0 (none specified)
Shared code patterns:      USED 1, REINVENTED 0, N/A 6
```

## 4. Limits of this review

- This session had no shell. I could not run `git diff 0f533b9 HEAD`, `go test -race` or `gofmt`, so I did not perform the Phase G diff checks mechanically. Instead I read the working tree:
  - `router_test.go` contains exactly the two original tests, `TestHealthReturnsOK` and `TestUnknownRouteReturns404`.
  - `go.mod` is `module` + `go 1.24` with no `require`, and there is no `go.sum`.
  - Every Go file except `main.go` is under `internal/api/`, and `main.go` still matches the SDD's §Architecture verification reading.
- The Go Gate check-run observation remains the verifier's.
- Row U7 (a concurrent DELETE that wins between U1 and apply) is correct by construction: the existence re-check happens under the lock. No test exercises it deterministically. The test plan does not require one, so this is noted but is not a Finding.

## 5. Plausibility check

About 280 lines of production code and about 800 lines of tests were reviewed with zero findings. I re-examined the error paths the first 80% usually hides:
- `UnmarshalTypeError.Field` naming under case-insensitive keys
- that `json.Unmarshal` keeps the earliest type error
- that a nested object or array value under `title` is still reported against `title`
- `null` and white-space-only bodies
- the bounds of `trimmed[0]`
- `now` not being called on an absent id
- 204 Content-Type suppression
- `/todos/` routing

Each holds. My judgment is that the code is genuinely faithful to a very tightly specified SDD, which pins messages, order and the store surface verbatim, and that this is not a shallow pass.

## 6. Findings

No new Findings are registered from this review: no row is DIVERGENT, MISSING, MISMATCH or REINVENTED.

The existing OPEN items were reviewed, and neither is duplicated:
- `SA-WP-todo-crud-endpoints-002-001` (builder self-assessment, low): confirmed consistent with the SDD Error taxonomy; recommended to be resolved as accepted.
- `Finding-feature-todo-crud-GETZ` (process scope, criterion owner unassigned): outside both lenses; no code impact.

## 7. Verdict

Verdict: **ACCEPTABLE**

Rationale: every row of the Request outcome table, every contract reading C-1..C-8, the pinned store semantics and invariants I-1..I-9 have a faithful implementation at a cited line. All five graph Contracts match field by field in request shape, response shape, status codes and error messages. The only gap is that this session could not run git or the race test, so those checks were done by reading the working tree (see §4).
