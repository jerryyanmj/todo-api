# Handoff: todo-crud-endpoints

**Feature:** todo-crud-endpoints — Todo CRUD endpoints over an in-memory store
**Epic:** d46f661f-b5be-4272-bcf9-8f5adc408f55 (single-Feature Epic)
**Governed by:** PDR-todo-crud-endpoint-WNE0 (owner jerry.yan@accenture.com); origin CIR-todo-crud-api-1C7T
**Design attempt:** attempt:todo-crud-endpoints:design_author:w1:a1 (autonomous design v2, 2 converge rounds; resumed after the decision authority's keep-wording ruling, with enactment edits only)

## Where the design is

- SDD: `docs/sdd/todo-crud-endpoints-sdd.md` (graph Document `todo-crud-endpoints-sdd`). Scope class: leaf. Deployables: none.
- Delegated decisions: 13, each bounded by a named invariant, outcome row or contract reading (SDD `## Delegated decisions`).
- Size level: normal — 55573 bytes, 2 Stories, SDD body version 2 (recorded on Document todo-crud-endpoints-sdd; it warns and stops nothing).
- Readiness freshness: NO SECTION — the brief's §3a carries no readiness scorecard (readiness scan NOT RUN); a named unknown the design worked around.
- Test plan: SDD ## Test plan — 18 rows; layers unit, component, contract (+1 observation row); block sha256 4465ab1d025d78c3ad8efda3173931368deb522f2e1a55dea7cb692da9e6e537. The test-plan block is design-owned: an sdd_synchronized amendment leaves it byte-identical; a planned test you cannot build as named is a Finding with fix_locus design.

## Stories

| Story | Title | owns_files | Depends on | Criteria |
|---|---|---|---|---|
| WP-todo-crud-endpoints-001 | In-memory todo store | `internal/api/store.go`, `internal/api/store_test.go` | — | st-0022d0091b9f, st-3fb56cf54449 |
| WP-todo-crud-endpoints-002 | Todo web endpoints and their tests | `internal/api/todos.go`, `internal/api/todos_test.go`, `internal/api/module_test.go`, `internal/api/router.go` | WP-todo-crud-endpoints-001 (build order only) | st-baa580e49774, st-d909e0c823c0, st-f789b50d73ae |

Both Stories build in one lane and land in one pull request (PDR: one Feature, one pull request). `internal/api/router_test.go` is read, never edited. The Feature declares `story_order: declared`; no merge boundary is marked.

Coverage: the seven Feature criteria (fc-089ed27aeddb, fc-a1acaeb7f25f, fc-0b44a5cc5239, fc-f1239a3c5408, fc-35a46d6ae709, fc-4de53ee3d606, fc-8e8ed9eef694) each carry 2-4 scenarios with one negative scenario and are covered by the Story criteria per the SDD coverage table; the Feature covers Epic exit criterion ec-bfdda7f9a2f6. The "Go Gate check green" clause of fc-8e8ed9eef694 rides one observation row (Go Gate green on the PR head, producer `verifier`, before merge). Its "merges to main by Builder" clause has no plan row: no lane of this Feature produces that fact, so acceptance judges it from the merged pull request on main and the conductor close-out record, and Epic exit ec-bfdda7f9a2f6 carries it. The requirement keeps its wording by Jerry Yan's ruling `keep-wording` on escalation 9c58b2b1-c5b7-4689-875d-e7fa2308f090.

Phase G diff checks the build lane runs and records (never shipped as tests): `internal/api/router_test.go` unchanged; `go.mod` unchanged and no `go.sum` added; every added or changed `.go` path starts with `internal/api/`.

## Decisions made during design

- **PATCH `{}` and `updated_at` (row C-1).** PDR-todo-crud-endpoint-WNE0 says both "`{}` returns the todo unchanged" and "updated_at is set on every successful PATCH". The Team Lead chose, by an act-then-tell notice on the Feature (Comment b50f824a), that every PATCH returning 200 sets `updated_at`, `{}` included, and "unchanged" means `title` and `completed` unchanged. The owner may flip it at row C-1; one outcome row (U8), one scenario of fc-f1239a3c5408 and one test case follow.
- **Request decoding (rows C-2, C-8).** Default `encoding/json` key matching into a `*string`/`*bool` struct; type errors are checked before presence, and the first wrong-typed member in body order decides the 400 message.
- **Wrong-type `completed` on POST returns 400 (row C-7)**, consistent with the PDR's PATCH rule.

## Deferred items

None. No ExternalDependency is needed.

## Known risks

- Builder's GitHub identity is allowed to bypass the required Go Gate check on main, so "merged with Go Gate green" is confirmed from records (before merge by the verifier, after merge by acceptance reading the merged pull-request record), not enforced at merge time.
- The request body size and title length are unbounded, by the PDR's exclusion of validation beyond the Endpoint Contract.
- The governance-binding reconciler could not run on this tenant (no decision records on disk): Finding-governance-binding-skipped-XQAH (process, medium).

## Findings

All 11 design-review findings are terminal for this stage: 8 fixed in converge round 1 (PENDING_MERGE on this attempt), 3 low findings routed to the backlog bucket `design-findings-backlog-2026` at the end of round 1 (Finding-c-8-rationale-T1QW, Finding-merged-main-by-XGSV, Finding-client-summary-says-355R) and then fixed in converge round 2. No RIDER-2 carried residuals.

UD-1 (Finding-merged-main-by-RSJC, medium) is resolved by the decision authority's `keep-wording` ruling on escalation 9c58b2b1-c5b7-4689-875d-e7fa2308f090: the unbindable `merged-to-main-by-builder` observation row was removed as an enactment edit (no converge round consumed), and the requirement text is unchanged.
