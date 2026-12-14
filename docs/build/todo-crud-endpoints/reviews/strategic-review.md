# Strategic review — todo-crud-endpoints

**Spec:** docs/sdd/todo-crud-endpoints-sdd.md (design v2)
**Governing decision:** PDR-todo-crud-endpoint-WNE0 (Accepted 2026-12-14)
**Reviewed change:** the whole assembled change against base `0f533b9`: `internal/api/store.go`, `internal/api/todos.go`, `internal/api/router.go`, and the tests `internal/api/store_test.go`, `internal/api/todos_test.go`, `internal/api/module_test.go` (`internal/api/router_test.go` read, not edited).
**Reviewer:** Strategic Architect (Phase C)

## Verdict: ALIGNED

The change does what the governing decision asks, in the way it asks, and does nothing more. Nothing in it is likely to need undoing within the next three sprints, given the scope the decision fixes. No findings are registered.

## Service ADRs

None. No service ADR was written during the build, and no decision was taken outside the set the SDD delegates (see §Delegated decisions). Total ADRs reviewed: 0, so there is no per-ADR table. The assessment below covers the implementation's decisions against the SDD and the PDR.

## 3-sprint regret test

| Choice in the code | Regret over 3 sprints? | Basis |
|---|---|---|
| A concrete, unexported `store` in package `api` with no `Store` interface | No, within the PDR's horizon | The PDR's Alternatives table looked at "Separate internal/todo package with a Store interface" and turned it down: "the feature is disposable, and fewer layers keep a first-run failure easy to attribute." Persistence is excluded. If a later decision adds a database, that decision has to bring in the seam. All of the store's surface is unexported and used by one file, so adding a seam later is a local refactor that changes nothing outside `internal/api`. |
| `NewRouter()` keeps its signature and delegates to an unexported `newRouter(now)` | No | This meets I-8: `main.go` and the existing tests are untouched. The clock seam stays private, so it adds no public API that would have to be supported later. |
| One store per `NewRouter()` call | No | This gives test isolation (I-8). With one binary and one router in `main.go`, nothing shares state across routers. |
| Map plus an order slice, `delete` scanning the slice in O(n) | No | This was delegated (§Delegated decisions: store internals, "`list` is allowed to cost time linear in the store size"). The store lives in memory, is never deployed and loses its data on restart, so there is no realistic growth path where this matters. |
| A `uint64` counter rendered in decimal, never reset | No | This meets I-1. It cannot overflow in practice. |
| Body reading is unbounded | Accepted risk, not a regret | The SDD records it (§Assumptions and risks: "Unbounded request body"). The PDR excludes deployment and "input validation beyond the rules in the Endpoint Contract". Adding a cap now would widen scope against the PDR. |
| Body read errors and non-type `Unmarshal` errors are answered as 400 `invalid JSON body` (builder self-assessment `SA-WP-todo-crud-endpoints-002-001`) | No | I confirm this choice is coherent at system level. It keeps the closed message set of §Request outcome table and the Error taxonomy's "no handler writes 500". The only way to read a body that fails is from the client side, because nothing in the service caps or times out the body. |

## Anti-patterns checked (AP-1 to AP-8)

- **AP-1 Premature coupling:** none. `internal/api` imports only the standard library, and `TestModuleUsesStandardLibraryOnly` checks this. No other package of the module is reached.
- **AP-2 Platform bypass:** none. The handlers register on the existing `http.ServeMux` with Go 1.22 method-and-path patterns and reuse `writeJSON` unchanged. ServeMux's plain-text 404 and 405 replies are kept, as the PDR requires.
- **AP-3 Technology drift:** none. `go.mod` is unchanged and there is no `go.sum`. Only standard-library packages are imported (`encoding/json`, `net/http`, `sync`, `strconv`, `time`, `bytes`, `errors`, `io`, `strings`).
- **AP-4 Domain erosion:** none. The single domain `todo` owns its store and its handlers, as the PDR places them.
- **AP-5 Event schema lock-in:** not applicable. The change emits and consumes no events. The wire shape is the PDR's Todo representation, which is designed around the entity, not around one consumer.
- **AP-6 Cost time bomb:** not applicable. Nothing is provisioned or deployed.
- **AP-7 Integration debt:** none. No mock or stub stands in for a real integration. The in-memory store is the product decision itself, not a placeholder.
- **AP-8 Security assumption:** none introduced. Authentication is explicitly excluded, and the code assumes no trust boundary.

## Cross-domain impact and event choreography

This is a single-Feature Epic, with no cross-Feature seams (SDD §Cross-Feature seams: "NONE - NO CROSS-RESP OWNER BINDING"). No events are produced or consumed. The five registered Contracts (`contract-todo-crud-endpoints-*`) are owned by this Feature, and the handlers implement them as the outcome table pins them. No other domain has to change.

## Decision consistency

- **PDR constraints:** there are exactly five endpoints, plus the pre-existing `GET /health`. Storage is in memory. Every store method takes one `sync.Mutex`, and no lock is held across a body read or a response write (I-3, I-4). The store and handlers are in `internal/api`, using the standard library only. Every endpoint has a test for its success path, 400 paths and 404 paths: all 17 test-plan ids are present as top-level test functions.
- **PDR scope Excludes:** none is crossed. There is no persistence, no auth, no pagination, filtering or sorting, no `PUT` (a `PUT /todos` gets ServeMux's 405), no OpenAPI file, no deployment artefact, and no validation beyond the contract (no `Content-Type` check, no size cap, no title-length cap).
- **Contract reading C-1:** the code sets `updated_at` on every successful PATCH, `{}` included, as the SDD's chosen reading says. Switching to the other reading stays a one-row change. In the code it is confined to `store.update`, which matches the SDD's statement that "nothing else changes".

## Strategic findings

None registered.

One pattern for the decision authority to note, which is not a defect: the design is deliberately disposable. It has no store interface, no package split and keeps no data. That is right for this trial, but it is a ceiling. Any follow-on Feature that wants persistence, auth or a second consumer of the store has to begin with a new decision that brings in the seam the PDR declined. It should not grow the current concrete store in place.
