# Core QE Review: Feature todo-crud-endpoints

- **Feature:** todo-crud-endpoints (Todo CRUD endpoints over an in-memory store)
- **Spec:** docs/sdd/todo-crud-endpoints-sdd.md (design v2)
- **Review pass:** Phase C code review, Core QE (functional correctness, edge cases, error paths, test coverage)
- **Change reviewed:** the whole assembled change against base `0f533b9`: `internal/api/store.go`, `internal/api/todos.go`, `internal/api/router.go`, `internal/api/store_test.go`, `internal/api/todos_test.go`, `internal/api/module_test.go` (`internal/api/router_test.go` is unchanged)

## Verdict: ACCEPTABLE

Summary: no CRITICAL or HIGH findings. Every row of the request outcome table (P1-P7, L1, G1-G2, U1-U9, D1-D2, R1-R2) is implemented as specified, as are the store semantics and invariants I-1 to I-9. There is one MEDIUM test-coverage gap, QC-001: no test reaches row U7, the PATCH that loses a race with a DELETE. The production code for that row is correct.

## Method

I read the SDD before the code. Then I traced each outcome-table row and each contract reading (C-1 to C-8) through `decodeRequest`, `typeErrorMessage`, the five handlers and the store, checking how `encoding/json` behaves at each step. I checked every test-plan row against the test function with that name to see what it actually asserts. In this session I could not run `go test -race`, so the results below come from reading and tracing the code, not from a test run.

## Findings

### QC-001 | MEDIUM | Row U7 has no test (Finding-patch-row-u7-Z06F)

- **Evidence:** `internal/api/todos.go` lines 135-139, `t, ok := h.store.update(id, p)` followed by `if !ok { writeError(w, http.StatusNotFound, msgNotFound) ... }`.
- **Finding:** Story criterion st-d909e0c823c0 requires rows U1 to U9. Coverage today:
  - U1: `TestPatchUnknownIDReturns404BeforeValidation`
  - U2-U6: `TestPatchTodoRejectsInvalidBodies`
  - U8 and U9: `TestPatchTodo`

  Nothing deletes the todo after the `h.store.get` pre-check has passed. `TestConcurrentRequests` deletes each id only from the goroutine that created it, and only after that goroutine's own PATCH, so it never reaches this branch.
- **Impact:** the code is correct today: `store.update` re-checks the id under the lock. But a regression, such as dropping the `ok` check or writing a zero `todo` with status 200, would pass CI.
- **Recommendation:** in `internal/api/todos_test.go`, send the PATCH with a request body whose `io.Reader`, on its first `Read`, issues `DELETE /todos/1` through the same router and then returns `{"completed":true}`. Assert a 404 with `todo not found`. This tests the row deterministically, with no reliance on timing.

## Verified without findings

- **Body decoding (P1-P6, U2-U6):**
  - `json.Valid` rejects an empty body, a whitespace-only body, syntax errors, trailing text and `{}{}`.
  - The first-byte check runs after trimming JSON whitespace, and `json.Valid` passing guarantees a non-empty slice, so `trimmed[0]` cannot panic.
  - `null`, arrays and scalars return the not-an-object message.
  - `json.Unmarshal` keeps the earliest `*json.UnmarshalTypeError`, and its `Field` is the struct's tag name even when the key was matched case-insensitively. Either body order of two wrong-typed members is tested.
- **Order of checks:**
  - Type errors are checked before presence and emptiness (C-8), so `{"title":5}` gets `title must be a string`.
  - A PATCH to an unknown id returns 404 before the body is read (U1), tested with malformed, wrong-type and blank-title bodies against the ids `7`, `2` (deleted), `01` and `abc`.
- **Trimming (C-4):** `strings.TrimSpace` is applied on both POST and PATCH. Tab and newline titles are tested.
- **Timestamps (C-1, C-5, I-6):**
  - `now()` is called exactly once per create and once per successful update, and the value is stored converted to UTC.
  - Updates with an empty body, an all-null body, unknown fields only, or the same values all move `updated_at`.
  - A rejected PATCH leaves the stored todo unchanged, including `updated_at`. This is tested with a clock that advances between steps.
- **Ids and the list (I-1, I-2):**
  - The counter is a `uint64` that only goes up and is never reused after a delete, whether the deleted id was in the middle or the highest. Tested at both the store and HTTP level.
  - The empty list encodes as `[]`, never `null`.
  - Lookups use the exact string, so `01`, `0` and `abc` return 404.
- **DELETE (D1, D2):** returns 204 with no body and no `Content-Type`. A repeat DELETE, or a DELETE of an id never issued, returns 404 with the JSON error.
- **Router fallbacks (R1, R2):** `/todos/`, `/todos/1/x` and `/nope` return the ServeMux plain-text 404. `PUT /todos` and `POST /todos/1` return 405 with an `Allow` header. `NewRouter()` keeps its signature, and each call creates a fresh store.
- **Concurrency (I-3, I-4):** every store method holds the single mutex and returns copies. The handlers never hold the lock while reading the body or writing the response. The store test runs 50 goroutines x 20 creates and checks for exactly 1000 distinct ids, with the highest being 1000.
- **Existing OPEN self-assessment SA-WP-todo-crud-endpoints-002-001:** maps a body read error, or a decode error that is not a type error, to `invalid JSON body`. I agree with it: it keeps the set of error messages closed, and it is consistent with the Error taxonomy, which allows no 500 responses. No separate finding raised.

## Plausibility check

The change is about 300 lines of production code and about 800 lines of tests, and I raised one finding. That is not because I reviewed lightly. I traced every outcome row and contract reading through the code, including the edge cases of `encoding/json`. The production code matches the specification, and the tests check exact error messages, UTC zones and the state left behind after a rejected request. The only part of the specification without a test is row U7.

## Deferred to Other Reviewers

- [Performance QE] `store.delete` scans the order slice, which takes time proportional to the number of todos. The SDD (§Delegated decisions) allows this, so it is not assessed here.
- [Reliability/Security QE] Request bodies are read with no size limit. This is accepted in the SDD's §Assumptions and risks and is not assessed here.
