# Decision walkthrough — todo-crud-endpoints

**Feature:** todo-crud-endpoints — Todo CRUD endpoints over an in-memory store
**Spec:** docs/sdd/todo-crud-endpoints-sdd.md (design v2)
**Governed by:** PDR-todo-crud-endpoint-WNE0
**Build attempt:** autonomous build, window 1, try 1

**Approved:** TL-decides under ADR-conductor-architecture-04YH T4-A; the merge is the approval gate (the platform arms it after the verifier's PASS where auto-merge is on; otherwise a person merges). No question was raised to the decision authority: the review found nothing that needs a person's choice.

## F.1 Deferrals

| ID | Deferred item | SDD requirement | Justification | Impossibility test | Reviewer assessment |
|---|---|---|---|---|---|
| — | none | — | — | not applicable | All four reviews found every capability of the design built; no TODO or FIXME in the code. |

## F.2 Interface contracts (as built)

| Interface | Type | SDD says | Contract says | Code does | Alignment | Sources |
|---|---|---|---|---|---|---|
| `POST /todos` | API | rows P1–P7: 400 with one of six pinned messages, else 201 + `Location: /todos/{id}` | contract-todo-crud-endpoints-post-todos: same | `todoHandlers.create` in internal/api/todos.go | CONFIRMED | SDD, graph Contract, consistency review |
| `GET /todos` | API | row L1: 200, creation order, `[]` never `null` | contract-todo-crud-endpoints-get-todos: same | `todoHandlers.list` over `store.list` (non-nil slice) | CONFIRMED | SDD, graph Contract, consistency review |
| `GET /todos/{id}` | API | rows G1–G2: exact-string id, 404 `todo not found` | contract-todo-crud-endpoints-get-todo: same | `todoHandlers.get` | CONFIRMED | SDD, graph Contract, consistency review |
| `PATCH /todos/{id}` | API | rows U1–U9: 404 before the body is read; every 200 sets `updated_at` (C-1) | contract-todo-crud-endpoints-patch-todo: same | `todoHandlers.patch` (existence check, decode, trim, `store.update`) | CONFIRMED | SDD, graph Contract, consistency review |
| `DELETE /todos/{id}` | API | rows D1–D2: 204 with no body and no Content-Type; ids never reused | contract-todo-crud-endpoints-delete-todo: same | `todoHandlers.remove` over `store.delete` | CONFIRMED | SDD, graph Contract, consistency review |

## F.3 Brief compliance

| SDD capability | Brief mandate | Delivered | Status | Finding |
|---|---|---|---|---|
| Five CRUD endpoints | create, list, read, update, delete over HTTP | five handlers registered in `newRouter` | Implemented | PASS |
| In-memory, concurrency-safe store | in-memory store, safe under `go test -race` | `store` with one `sync.Mutex`, copies on every return | Implemented | PASS |
| Tests for every success, 400 and 404 path | ship tests for every endpoint | 17 planned tests present and passing under `-race`, plus a row U7 test | Implemented | PASS |
| Standard library only, all code in internal/api | PDR constraint | `TestModuleUsesStandardLibraryOnly`; `go.mod` unchanged | Implemented | PASS |

## F.4 Logical connectivity (as built)

```mermaid
flowchart LR
  client([HTTP client]) -->|POST/GET/PATCH/DELETE /todos| router[NewRouter / newRouter<br/>internal/api/router.go]
  router -->|GET /health| health[health]
  router --> handlers[todoHandlers<br/>internal/api/todos.go]
  handlers --> store[(in-memory store<br/>internal/api/store.go)]
  main[main.go<br/>http.Server] --> router
```

AS-BUILT. No neighbouring Feature: a single-Feature Epic with no events and no cross-Feature seams.

## F.5 Findings decided by the reviewers (single correct answer)

| ID | Severity | Source | Finding | SDD spec | Code evidence | Decision | Why |
|---|---|---|---|---|---|---|---|
| Finding-patch-row-u7-Z06F | medium | Core QE | Row U7 (PATCH loses a race with DELETE) had no test | row U7; criterion st-d909e0c823c0 | `store.update` false branch in `todoHandlers.patch` | Fixed (test added) | The behaviour was right; a regression test now guards it. |
| Finding-decoderequest-signals-failure-7EZ1 | low | Craftsman | `decodeRequest` signalled failure with an empty string | helper shapes delegated | `decodeRequest` returned `(todoRequest, string)` | Fixed (returns `error`) | Idiomatic Go; responses byte-identical. |
| Finding-two-invalid-body-CXTV | low | Craftsman | Two tests duplicated the expected-message constants | test naming delegated | two local const blocks in `todos_test.go` | Fixed (one shared block) | One place to change a message. |
| SA-WP-todo-crud-endpoints-002-001 | low | Builder self-assessment | Body read error and non-type decode error answered `invalid JSON body` | P1/U2, Error taxonomy (no 500) | `decodeRequest`, `typeError` | Not an issue | Keeps the closed message set and the no-500 rule; three reviewers agreed. |

## F.6 Findings needing a decision authority choice

None.

## F.7 Strategic Architect

Verdict ALIGNED; no Finding. The review notes a ceiling, not a defect: a future Feature that needs persistence, authentication or a second user of the store should start from a new decision that adds a store interface, rather than growing this store in place.

## F.8 Reviewer verdicts

| Reviewer | Verdict | Summary |
|---|---|---|
| Skeptic (Core QE) | ACCEPTABLE | Every outcome row traced; one untested branch (U7), now tested. |
| Consistency (semantic + contract compliance) | ACCEPTABLE | All 52 spec items and all five Contracts match the code. |
| Craftsman | ACCEPTABLE | Clean and idiomatic; two low tidiness items, both fixed. |
| Strategic Architect | ALIGNED | Fits the product decision; no three-sprint regret. |

## F.9 Auto-fix log

docs/build/todo-crud-endpoints/reviews/auto-fix-log.md (three fixes, one not-an-issue note).

## Open item outside this build

Finding-feature-todo-crud-GETZ (process scope, raised by the design run): the Feature names no person to decide changes to requirements a person wrote. A decision authority sets the Feature's client owner; it does not affect this build's code.
