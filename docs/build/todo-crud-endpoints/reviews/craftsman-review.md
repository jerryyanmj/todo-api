# Craftsman code review — todo-crud-endpoints

**Spec:** docs/sdd/todo-crud-endpoints-sdd.md (design v2)

**Scope reviewed:** the whole assembled change against base `0f533b9`: `internal/api/store.go`, `internal/api/todos.go`, `internal/api/router.go`, `internal/api/store_test.go`, `internal/api/todos_test.go`, `internal/api/module_test.go` (about 1,000 lines with tests).

**Verdict: ACCEPTABLE** (two low-severity craft items, neither affects correctness)

## Summary

The code is idiomatic, small and easy to follow. The store and the handlers are clearly separated. The handlers decode, validate and call the store; the store does no validation; `router.go` only wires routes. Names come from the domain (`todo`, `todoPatch`, `todoRequest`, `todoHandlers`, `remove`), and every unexported type and function has a doc comment that names the outcome-table rows it serves. Errors are handled consistently: the closed message set is held in one `const` block, and every error response goes through one `writeError` helper built on the existing `writeJSON`. Tests are table-driven, have descriptive names that match the test-plan ids exactly, use `t.Helper()` correctly, and check behaviour through `NewRouter`/`newRouter` rather than internals. They use a deterministic, race-safe fake clock in a non-UTC zone, which also checks the UTC conversion.

Plausibility check: I found two items in about 1,000 lines. The small count is because the code really is clean. I read every error path in `decodeRequest`, the PATCH existence check followed by the update re-check, and the store's copy semantics. I found nothing that breaks the Go idioms the craftsman mandate covers.

## Check table

| # | Category | Result |
|---|---|---|
| CR-1 | Idiomatic patterns | Mostly idiomatic. One item: `decodeRequest` returns a message string with `""` meaning success, where Go would return an `error` (F1). |
| CR-2 | Naming quality | Good. Minor: test helpers use a `tb` prefix, which usually means `testing.TB` in Go. Not worth changing. The abbreviated test consts are covered in F2. |
| CR-3 | Abstraction boundaries | Clean. Handler, store and router are layered as §Data model and §Implementation constraints require. |
| CR-4 | DRY violations | Production code: the trim-then-empty title check appears in both `create` and `patch` (four lines each). That is acceptable at this size. Tests: the same expected-message const block is duplicated (F2). |
| CR-5 | Separation of concerns | Good. Each handler does one job. `typeErrorMessage` keeps the error-to-message mapping out of the decoder flow. |
| CR-6 | Hardcoded domain values | None. Messages are named constants, and the clock is injected. |
| CR-7 | Sprint/iteration-named artifacts | None. |
| CR-8 | Error handling craft | Consistent. The discarded encode error matches the existing `writeJSON` and the SDD's error taxonomy. The read and non-type decode errors that map to "invalid JSON body" are already tracked by the builder's self-assessment SA-WP-todo-crud-endpoints-002-001, so I did not register them again. |
| CR-9 | Package/module structure | Correct. Nothing new is exported, and all code is in `internal/api` as I-9 requires. |
| CR-10 | Test craft | Strong. The only item is F2. |

Delegated choices I reviewed and accepted as the builder's call (§Delegated decisions): `sync.Mutex`, a map plus an order slice with linear removal in `delete`, a `uint64` counter, the `json.Valid` plus first-byte pre-check, existence checked with `get`, and the `newRouter(now)` constructor name.

## Findings

### F1 — `decodeRequest` signals failure through an empty-string sentinel (low, quality_shortcut)
Finding id: `Finding-decoderequest-signals-failure-7EZ1`

`internal/api/todos.go`: `func decodeRequest(body io.Reader) (todoRequest, string)`, documented as "An empty message means the body decoded cleanly", and callers branch on `if msg != ""`. This ties the decoder to the HTTP wording and gives up `errors.Is` / `errors.As`.

Suggested (illustrative only): return `(todoRequest, error)` using unexported sentinels or a `requestError` type whose `Error()` is the outcome-table message. Callers then use `if err != nil { writeError(w, http.StatusBadRequest, err.Error()); return }`.

### F2 — Duplicated expected-message const blocks in the invalid-body tests (low, quality_shortcut)
Finding id: `Finding-two-invalid-body-CXTV`

`internal/api/todos_test.go`: `TestCreateTodoRejectsInvalidBodies` and `TestPatchTodoRejectsInvalidBodies` each declare the same `invalid`, `notObj`, `titleStr`, `complBo` and `empty` constants. The `"todo not found"` literal is repeated across several tests.

Suggested: one package-level test const block with clear names (`wantInvalidJSON`, `wantCompletedNotBool`, `wantNotFound`, ...). Keep them as literals, separate from the production `msg*` constants, so the tests still pin the contract text.

## Not raised

- Linear-time removal from the order slice in `store.delete`: the SDD's delegated decisions allow it.
- Missing doc comments on `health` and `writeJSON`: these predate this change.
- `tbTodoJSON` repeats the `todo` struct fields: this is deliberate for black-box decoding with `DisallowUnknownFields`.
