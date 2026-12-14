# Auto-fix log — todo-crud-endpoints

**Spec:** docs/sdd/todo-crud-endpoints-sdd.md (design v2)

Phase E applied three triage-approved fixes to the todo-crud-endpoints Feature. No status, message or evaluation order of the request outcome table changed.

### Fix 1: Deterministic test for request-outcome row U7

- **Finding Reference:** Finding-patch-row-u7-Z06F
- **Severity:** medium
- **What Changed:** Added the subtest `deleted before update applies` inside `TestPatchUnknownIDReturns404BeforeValidation`. It also adds the test helper `tbDeleteOnFirstRead`, an `io.Reader` whose first `Read` sends `DELETE /todos/1` through the same router and then serves `{"completed":true}`. The subtest checks that the DELETE answered 204, the PATCH answers 404 `{"error":"todo not found"}` with `application/json`, and a later `GET /todos/1` answers 404. The test's row comment now cites U1 and U7. The handler's behaviour did not change.
- **Files Modified:** internal/api/todos_test.go
- **Governing Principle:** docs/sdd/todo-crud-endpoints-sdd.md §Request outcome table row U7 (concurrent DELETE won → 404 todo not found). The test-plan ids name the top-level test functions exactly, so the new case is a subtest, not a new top-level test.
- **Verification:** `go test -race -count=1 -v -run 'TestPatchUnknownIDReturns404BeforeValidation/deleted_before_update_applies' ./internal/api/` shows the subtest RUN and PASS. If the handler ignored the `ok == false` result of `store.update` and wrote 200, or wrote a different status or message, `tbAssertError` would fail. The `body.deleted` guard makes the test fail if the U1 check ever stopped reading the body.

### Fix 2: decodeRequest signals failure with an error

- **Finding Reference:** Finding-decoderequest-signals-failure-7EZ1
- **Severity:** low
- **What Changed:** `decodeRequest` now returns `(todoRequest, error)`, with nil meaning success. The new unexported sentinels `errInvalidJSON`, `errNotObject`, `errTitleNotString` and `errCompletedNotBool` are built from the existing `msg*` constants. `typeErrorMessage` is renamed `typeError` and returns the matching sentinel. `create` and `patch` write `err.Error()` with 400. Response bytes and check order are unchanged, and no symbol was exported.
- **Files Modified:** internal/api/todos.go
- **Governing Principle:** Go error-handling convention (a failure is an `error`, not an empty-string sentinel). The SDD's closed message set and rows P1–P7, U1–U9 and C-2/C-3/C-8 are kept byte-identical.
- **Verification:** compiles clean, `go vet` clean. `TestCreateTodoRejectsInvalidBodies` and `TestPatchTodoRejectsInvalidBodies` still pass on every message.

### Fix 3: One package-level block of expected messages

- **Finding Reference:** Finding-two-invalid-body-CXTV
- **Severity:** low
- **What Changed:** Replaced the two abbreviated local const blocks with one package-level test const block of string literals: `wantInvalidJSON`, `wantNotObject`, `wantTitleNotString`, `wantCompletedNotBool`, `wantTitleRequired`, `wantTitleEmpty` and `wantNotFound`. Every repeated `"todo not found"` literal in the test file now uses `wantNotFound`. The tests do not reference the production `msg*` constants, so they stay black-box.
- **Files Modified:** internal/api/todos_test.go
- **Governing Principle:** DRY test fixtures with clear names, from the craftsman review. The black-box testing rule of the test plan.
- **Verification:** no name collides with anything in package api, `gofmt -l` prints nothing, and all tests pass.

### Triaged NOT AN ISSUE: SA-WP-todo-crud-endpoints-002-001

The builder's self-assessment noted that a body read error, or an Unmarshal error that is not a type error, is answered 400 `invalid JSON body`. Triage ruled this NOT AN ISSUE, confirmed by the Core QE, Consistency and Strategic reviews. That behaviour keeps the SDD's closed error-message set and its rule that no request outcome is a 500. No change was made.

### Verification summary

- `gofmt -l internal/api`: exit 0, no output
- `go vet ./internal/api/`: exit 0
- `go test -race -count=1 -v ./internal/api/`: exit 0, all 17 top-level tests pass
- U7 subtest run alone with `-run`: exit 0, RUN and PASS
